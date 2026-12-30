package services

import (
	"context"
	"strings"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
)

// RBACEvaluator ports safetrack's PermissionEvaluator.java into Go Hexagonal Domain,
// adding fine-grained Client & Team scoping for CLIENT_MANAGER roles.
type RBACEvaluator struct {
	policies ports.RolePolicySourcePort
	identity ports.IdentityRepository
	rbacRepo ports.RBACRepository
}

func NewRBACEvaluator(
	policies ports.RolePolicySourcePort,
	identity ports.IdentityRepository,
	rbacRepo ports.RBACRepository,
) *RBACEvaluator {
	return &RBACEvaluator{
		policies: policies,
		identity: identity,
		rbacRepo: rbacRepo,
	}
}

type AccessDecision struct {
	Allowed            bool
	ScopedToAssignment bool // true when policy requires assigned user/team match on target client
	OrgRole            domain.OrgRole
}

// Evaluate checks whether user has permission for requestedAction in orgID.
// Evaluation precedence: SUPER_ADMIN > Explicit Deny > Explicit Allow > Implicit Deny.
func (e *RBACEvaluator) Evaluate(ctx context.Context, user *domain.User, orgID, requestedAction string) (AccessDecision, error) {
	if user == nil || requestedAction == "" {
		return AccessDecision{}, nil
	}
	if user.GlobalRole == domain.GlobalRoleSuperAdmin {
		return AccessDecision{Allowed: true, OrgRole: domain.OrgRoleAdmin}, nil
	}

	var orgRole domain.OrgRole
	if orgID != "" {
		role, isMember, err := e.identity.OrgMemberRole(ctx, orgID, user.ID)
		if err != nil {
			return AccessDecision{}, err
		}
		if !isMember {
			return AccessDecision{Allowed: false}, nil
		}
		orgRole = role
	}

	unscopedAllow := false
	scopedAllow := false
	denied := false

	applyStmts := func(stmts []domain.PolicyStatement) {
		for _, stmt := range stmts {
			for _, pattern := range stmt.Actions {
				if MatchActionPattern(pattern, requestedAction) {
					if stmt.Effect == domain.EffectDeny {
						denied = true
					} else if stmt.Resource == "scoped:assigned_clients_and_teams" {
						scopedAllow = true
					} else {
						unscopedAllow = true
					}
				}
			}
		}
	}

	// 1. Global role statements
	applyStmts(e.policies.StatementsForGlobalRole(user.GlobalRole))

	// 2. Organization role statements
	if orgRole != "" {
		applyStmts(e.policies.StatementsForOrgRole(orgRole))
	}

	// 3. Per-user DB overrides (global + org-scoped)
	overrides, err := e.rbacRepo.ListUserPermissionOverrides(ctx, user.ID, orgID)
	if err != nil {
		return AccessDecision{}, err
	}
	for _, ov := range overrides {
		if MatchActionPattern(ov.Action, requestedAction) {
			if ov.Effect == domain.EffectDeny {
				denied = true
			} else {
				unscopedAllow = true
			}
		}
	}

	if denied {
		return AccessDecision{Allowed: false, OrgRole: orgRole}, nil
	}
	if unscopedAllow {
		return AccessDecision{Allowed: true, ScopedToAssignment: false, OrgRole: orgRole}, nil
	}
	if scopedAllow {
		return AccessDecision{Allowed: true, ScopedToAssignment: true, OrgRole: orgRole}, nil
	}
	return AccessDecision{Allowed: false, OrgRole: orgRole}, nil
}

// CanAccessClient enforces user- and team-based client visibility when ScopedToAssignment is true.
func (e *RBACEvaluator) CanAccessClient(ctx context.Context, user *domain.User, decision AccessDecision, client *domain.Client) (bool, error) {
	if !decision.Allowed || client == nil {
		return false, nil
	}
	if !decision.ScopedToAssignment {
		return true, nil
	}
	for _, uid := range client.AssignedUserIDs {
		if uid == user.ID {
			return true, nil
		}
	}
	userTeams, err := e.identity.TeamIDsForUser(ctx, client.OrgID, user.ID)
	if err != nil {
		return false, err
	}
	teamSet := make(map[string]struct{}, len(userTeams))
	for _, tid := range userTeams {
		teamSet[tid] = struct{}{}
	}
	for _, tid := range client.AssignedTeamIDs {
		if _, ok := teamSet[tid]; ok {
			return true, nil
		}
	}
	return false, nil
}

// FilterVisibleClients filters an org's client slice down to those visible under decision.
func (e *RBACEvaluator) FilterVisibleClients(ctx context.Context, user *domain.User, orgID string, decision AccessDecision, clients []domain.Client) ([]domain.Client, error) {
	if !decision.Allowed {
		return nil, nil
	}
	if !decision.ScopedToAssignment {
		return clients, nil
	}
	userTeams, err := e.identity.TeamIDsForUser(ctx, orgID, user.ID)
	if err != nil {
		return nil, err
	}
	teamSet := make(map[string]struct{}, len(userTeams))
	for _, tid := range userTeams {
		teamSet[tid] = struct{}{}
	}

	out := make([]domain.Client, 0, len(clients))
	for _, c := range clients {
		matched := false
		for _, uid := range c.AssignedUserIDs {
			if uid == user.ID {
				matched = true
				break
			}
		}
		if !matched {
			for _, tid := range c.AssignedTeamIDs {
				if _, ok := teamSet[tid]; ok {
					matched = true
					break
				}
			}
		}
		if matched {
			out = append(out, c)
		}
	}
	return out, nil
}

// ComputeAllowedActions returns concrete catalog actions allowed for the user in orgID (for frontend UI gating).
func (e *RBACEvaluator) ComputeAllowedActions(ctx context.Context, user *domain.User, orgID string) ([]string, bool, error) {
	if user == nil {
		return nil, false, nil
	}
	if user.GlobalRole == domain.GlobalRoleSuperAdmin {
		out := make([]string, 0, len(domain.DefaultPermissionCatalog()))
		for _, item := range domain.DefaultPermissionCatalog() {
			out = append(out, item.Action)
		}
		return out, false, nil
	}
	var allowed []string
	isScoped := false
	for _, item := range domain.DefaultPermissionCatalog() {
		dec, err := e.Evaluate(ctx, user, orgID, item.Action)
		if err != nil {
			return nil, false, err
		}
		if dec.Allowed {
			allowed = append(allowed, item.Action)
			if dec.ScopedToAssignment {
				isScoped = true
			}
		}
	}
	return allowed, isScoped, nil
}

// MatchActionPattern matches wildcards like "*", "eval:*", "eval:note:*" against concrete actions.
func MatchActionPattern(pattern, action string) bool {
	if pattern == "" || action == "" {
		return false
	}
	if pattern == "*" || pattern == action {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(action, prefix)
	}
	return false
}
