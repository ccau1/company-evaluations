package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
	sharedsvc "evals.local/shared/core/services"
)

type AuthConfigResponse struct {
	LocalEnabled bool                        `json:"localEnabled"`
	Providers    []domain.SSOProviderSummary `json:"providers"`
}

type SessionEnvelope struct {
	Token          string                `json:"token"`
	User           *domain.User          `json:"user"`
	Organizations  []domain.Organization `json:"organizations"`
	ActiveOrgID    string                `json:"activeOrgId"`
	ActiveOrgRole  domain.OrgRole        `json:"activeOrgRole"`
	AllowedActions []string              `json:"allowedActions"`
	ScopedToClient bool                  `json:"scopedToClient"`
}

type AuthUseCase struct {
	store        ports.DatastorePort
	hasher       ports.PasswordHasher
	signer       ports.SessionSigner
	sso          ports.SSOClientPort
	rbac         *sharedsvc.RBACEvaluator
	localEnabled bool
}

func NewAuthUseCase(
	store ports.DatastorePort,
	hasher ports.PasswordHasher,
	signer ports.SessionSigner,
	sso ports.SSOClientPort,
	rbac *sharedsvc.RBACEvaluator,
	localEnabled bool,
) *AuthUseCase {
	return &AuthUseCase{
		store:        store,
		hasher:       hasher,
		signer:       signer,
		sso:          sso,
		rbac:         rbac,
		localEnabled: localEnabled,
	}
}

func (a *AuthUseCase) AuthConfig() AuthConfigResponse {
	return AuthConfigResponse{
		LocalEnabled: a.localEnabled,
		Providers:    a.sso.EnabledProviders(),
	}
}

func (a *AuthUseCase) AllSSOProviders() []domain.SSOProviderSummary {
	return a.sso.AllProviders()
}

func (a *AuthUseCase) LoginPassword(ctx context.Context, identifier, password, inviteToken string) (*SessionEnvelope, error) {
	if !a.localEnabled {
		return nil, fmt.Errorf("%w: local password login is disabled", domain.ErrForbidden)
	}
	id := strings.TrimSpace(identifier)
	var u *domain.User
	var err error
	if strings.Contains(id, "@") {
		u, err = a.store.UserByEmail(ctx, id)
	} else {
		u, err = a.store.UserByUsername(ctx, id)
		if err != nil {
			u, err = a.store.UserByEmail(ctx, id)
		}
	}
	if err != nil || u.PasswordHash == "" {
		return nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
	}
	if !a.hasher.Verify(password, u.PasswordHash) {
		return nil, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
	}
	if inviteToken != "" {
		_, _ = a.AcceptInvitationForUser(ctx, u, inviteToken)
	}
	return a.BuildSessionEnvelope(ctx, u, "password", "")
}

type RegisterInput struct {
	Email            string `json:"email"`
	Name             string `json:"name"`
	Password         string `json:"password"`
	OrganizationName string `json:"organizationName"`
	InviteToken      string `json:"inviteToken"`
}

func (a *AuthUseCase) RegisterLocal(ctx context.Context, in RegisterInput) (*SessionEnvelope, error) {
	if !a.localEnabled {
		return nil, fmt.Errorf("%w: local registration is disabled", domain.ErrForbidden)
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("%w: valid email is required", domain.ErrValidation)
	}
	hash, err := a.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	u := &domain.User{
		Email:         email,
		Username:      slugify(strings.Split(email, "@")[0]),
		Name:          name,
		PasswordHash:  hash,
		EmailVerified: true,
		GlobalRole:    domain.GlobalRoleUser,
	}
	if err := a.store.CreateUser(ctx, u); err != nil {
		return nil, fmt.Errorf("%w: email is already registered", domain.ErrConflict)
	}

	activeOrgID := ""
	if in.InviteToken != "" {
		if invOrgID, err := a.AcceptInvitationForUser(ctx, u, in.InviteToken); err == nil {
			activeOrgID = invOrgID
		}
	}
	if activeOrgID == "" {
		orgName := strings.TrimSpace(in.OrganizationName)
		if orgName == "" {
			orgName = name + "'s Organization"
		}
		org := &domain.Organization{
			Name:    orgName,
			Slug:    slugify(orgName) + "-" + domain.NewID("")[1:7],
			OwnerID: u.ID,
		}
		if err := a.store.CreateOrganization(ctx, org, domain.OrgRoleAdmin); err != nil {
			return nil, err
		}
		activeOrgID = org.ID
	}
	return a.BuildSessionEnvelope(ctx, u, "password", activeOrgID)
}

func (a *AuthUseCase) BeginSSO(ctx context.Context, providerID, inviteToken string) (*domain.SSOStartResult, error) {
	return a.sso.BeginAuth(ctx, providerID, inviteToken)
}

func (a *AuthUseCase) CompleteSSO(ctx context.Context, providerID, code, stateParam, stateCookie string) (*SessionEnvelope, error) {
	ident, err := a.sso.CompleteAuth(ctx, providerID, code, stateParam, stateCookie)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
	}
	if ident.Email == "" {
		return nil, fmt.Errorf("%w: SSO provider did not return an email address", domain.ErrUnauthorized)
	}

	u, err := a.store.UserByProvider(ctx, ident.Provider, ident.Subject)
	if errors.Is(err, domain.ErrNotFound) {
		existing, emailErr := a.store.UserByEmail(ctx, ident.Email)
		if emailErr == nil {
			_ = a.store.LinkUserProvider(ctx, existing.ID, ident.Provider, ident.Subject, ident.Avatar, ident.EmailVerified)
			u, _ = a.store.UserByID(ctx, existing.ID)
		} else {
			name := ident.Name
			if name == "" {
				name = strings.Split(ident.Email, "@")[0]
			}
			u = &domain.User{
				Email:         ident.Email,
				Username:      slugify(strings.Split(ident.Email, "@")[0]),
				Name:          name,
				Provider:      ident.Provider,
				ProviderID:    ident.Subject,
				Avatar:        ident.Avatar,
				EmailVerified: ident.EmailVerified,
				GlobalRole:    domain.GlobalRoleUser,
			}
			if err := a.store.CreateUser(ctx, u); err != nil {
				return nil, err
			}
		}
	} else if err != nil {
		return nil, err
	}

	activeOrgID := ""
	// 1. Explicit org invitation token
	if ident.InviteToken != "" {
		if orgID, invErr := a.AcceptInvitationForUser(ctx, u, ident.InviteToken); invErr == nil {
			activeOrgID = orgID
		}
	}
	// 2. Match allowed SSO email domains across organizations
	if parts := strings.Split(u.Email, "@"); len(parts) == 2 {
		if domainOrgs, domErr := a.store.FindOrganizationsBySSODomain(ctx, parts[1]); domErr == nil {
			for _, org := range domainOrgs {
				if _, isMember, _ := a.store.OrgMemberRole(ctx, org.ID, u.ID); !isMember {
					_ = a.store.UpsertOrgMember(ctx, org.ID, u.ID, domain.OrgRoleViewer)
				}
				if activeOrgID == "" {
					activeOrgID = org.ID
				}
			}
		}
	}
	// 3. Ensure user belongs to at least one org
	orgs, _ := a.store.OrganizationsForUser(ctx, u.ID)
	if len(orgs) == 0 {
		org := &domain.Organization{
			Name:    u.Name + "'s Organization",
			Slug:    slugify(u.Name) + "-" + domain.NewID("")[1:7],
			OwnerID: u.ID,
		}
		if err := a.store.CreateOrganization(ctx, org, domain.OrgRoleAdmin); err == nil {
			activeOrgID = org.ID
		}
	}

	return a.BuildSessionEnvelope(ctx, u, "sso:"+ident.Provider, activeOrgID)
}

func (a *AuthUseCase) AcceptInvitationForUser(ctx context.Context, u *domain.User, token string) (string, error) {
	inv, err := a.store.InvitationByToken(ctx, token)
	if err != nil {
		return "", err
	}
	if inv.Status != domain.InvitationPending {
		return "", fmt.Errorf("%w: invitation is no longer pending", domain.ErrValidation)
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		_ = a.store.UpdateInvitationStatus(ctx, inv.ID, domain.InvitationExpired)
		return "", fmt.Errorf("%w: invitation has expired", domain.ErrValidation)
	}
	if err := a.store.UpsertOrgMember(ctx, inv.OrgID, u.ID, inv.Role); err != nil {
		return "", err
	}
	if inv.TeamID != "" {
		teams, _ := a.store.ListTeams(ctx, inv.OrgID)
		for _, t := range teams {
			if t.ID == inv.TeamID {
				members := append(t.MemberIDs, u.ID)
				_ = a.store.SetTeamMembers(ctx, t.ID, members)
				break
			}
		}
	}
	_ = a.store.UpdateInvitationStatus(ctx, inv.ID, domain.InvitationAccepted)
	return inv.OrgID, nil
}

func (a *AuthUseCase) GetInvitationPreview(ctx context.Context, token string) (*domain.OrgInvitation, error) {
	return a.store.InvitationByToken(ctx, token)
}

func (a *AuthUseCase) VerifySession(ctx context.Context, token, requestedOrgID string) (*domain.User, *SessionEnvelope, error) {
	claims, err := a.signer.VerifyUserSession(token, time.Now().UTC())
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
	}
	u, err := a.store.UserByID(ctx, claims.UserID)
	if err != nil {
		return nil, nil, domain.ErrUnauthorized
	}
	env, err := a.BuildSessionEnvelope(ctx, u, claims.AuthMethod, requestedOrgID)
	if err != nil {
		return nil, nil, err
	}
	env.Token = token
	return u, env, nil
}

func (a *AuthUseCase) BuildSessionEnvelope(ctx context.Context, u *domain.User, authMethod, preferredOrgID string) (*SessionEnvelope, error) {
	tok, err := a.signer.SignUserSession(domain.SessionClaims{
		UserID:     u.ID,
		Email:      u.Email,
		Name:       u.Name,
		GlobalRole: u.GlobalRole,
		AuthMethod: authMethod,
		ExpiresAt:  time.Now().UTC().Add(a.signer.TTL()),
	})
	if err != nil {
		return nil, err
	}
	orgs, err := a.store.OrganizationsForUser(ctx, u.ID)
	if err != nil {
		return nil, err
	}
	activeOrgID := preferredOrgID
	if activeOrgID != "" {
		found := false
		for _, o := range orgs {
			if o.ID == activeOrgID {
				found = true
				break
			}
		}
		if !found {
			activeOrgID = ""
		}
	}
	if activeOrgID == "" && len(orgs) > 0 {
		activeOrgID = orgs[0].ID
	}
	var activeRole domain.OrgRole
	var allowedActions []string
	scoped := false
	if activeOrgID != "" {
		activeRole, _, _ = a.store.OrgMemberRole(ctx, activeOrgID, u.ID)
		allowedActions, scoped, _ = a.rbac.ComputeAllowedActions(ctx, u, activeOrgID)
	}
	if allowedActions == nil {
		allowedActions = []string{}
	}
	return &SessionEnvelope{
		Token:          tok,
		User:           u,
		Organizations:  orgs,
		ActiveOrgID:    activeOrgID,
		ActiveOrgRole:  activeRole,
		AllowedActions: allowedActions,
		ScopedToClient: scoped,
	}, nil
}

var nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	v = nonSlugRe.ReplaceAllString(v, "-")
	v = strings.Trim(v, "-")
	if v == "" {
		return "org"
	}
	return v
}
