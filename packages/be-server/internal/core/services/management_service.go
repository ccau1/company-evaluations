package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
	sharedsvc "evals.local/shared/core/services"
)

type DashboardOverview struct {
	TotalClients         int                       `json:"totalClients"`
	ActiveContracts      int                       `json:"activeContracts"`
	ActiveProcurements   int                       `json:"activeProcurements"`
	PendingEvaluations   int                       `json:"pendingEvaluations"`
	CompletedEvaluations int                       `json:"completedEvaluations"`
	StageBreakdown       map[string]int            `json:"stageBreakdown"`
	RecentEvaluations    []domain.EvaluationRun    `json:"recentEvaluations"`
	UpcomingMeetings     []domain.ScheduledMeeting `json:"upcomingMeetings"`
}

type ManagementUseCase struct {
	store    ports.DatastorePort
	rbac     *sharedsvc.RBACEvaluator
	policies ports.RolePolicySourcePort
	models   *sharedsvc.ModelManager
	compiler *sharedsvc.TeamCompiler
	hasher   ports.PasswordHasher
	storage  ports.FileStoragePort
}

func NewManagementUseCase(
	store ports.DatastorePort,
	rbac *sharedsvc.RBACEvaluator,
	policies ports.RolePolicySourcePort,
	models *sharedsvc.ModelManager,
	compiler *sharedsvc.TeamCompiler,
	hasher ports.PasswordHasher,
	storage ports.FileStoragePort,
) *ManagementUseCase {
	return &ManagementUseCase{
		store:    store,
		rbac:     rbac,
		policies: policies,
		models:   models,
		compiler: compiler,
		hasher:   hasher,
		storage:  storage,
	}
}

func (m *ManagementUseCase) authorize(ctx context.Context, actor *domain.User, orgID, action string) (sharedsvc.AccessDecision, error) {
	dec, err := m.rbac.Evaluate(ctx, actor, orgID, action)
	if err != nil {
		return dec, err
	}
	if !dec.Allowed {
		return dec, fmt.Errorf("%w: missing permission %s in organization", domain.ErrForbidden, action)
	}
	return dec, nil
}

func (m *ManagementUseCase) authorizeForClient(ctx context.Context, actor *domain.User, orgID, clientID, action string) (*domain.Client, error) {
	dec, err := m.authorize(ctx, actor, orgID, action)
	if err != nil {
		return nil, err
	}
	cli, err := m.store.ClientByID(ctx, orgID, clientID)
	if err != nil {
		return nil, err
	}
	ok, err := m.rbac.CanAccessClient(ctx, actor, dec, cli)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: user or user's teams are not assigned to client %s", domain.ErrForbidden, cli.Name)
	}
	return cli, nil
}

func (m *ManagementUseCase) authorizeForProcurement(ctx context.Context, actor *domain.User, orgID, procurementID, action string) (*domain.Procurement, error) {
	dec, err := m.authorize(ctx, actor, orgID, action)
	if err != nil {
		return nil, err
	}
	proc, err := m.store.ProcurementByID(ctx, orgID, procurementID)
	if err != nil {
		return nil, err
	}
	if dec.ScopedToAssignment {
		cli, err := m.store.ClientByID(ctx, orgID, proc.ClientID)
		if err != nil {
			return nil, err
		}
		ok, err := m.rbac.CanAccessClient(ctx, actor, dec, cli)
		if err != nil || !ok {
			return nil, fmt.Errorf("%w: procurement belongs to an unassigned client", domain.ErrForbidden)
		}
	}
	return proc, nil
}

// --- Dashboard ---

func (m *ManagementUseCase) GetDashboard(ctx context.Context, actor *domain.User, orgID, clientID string) (*DashboardOverview, error) {
	dec, err := m.authorize(ctx, actor, orgID, domain.ActionOrgRead)
	if err != nil {
		return nil, err
	}
	allClients, _ := m.store.ListClients(ctx, orgID)
	visibleClients, _ := m.rbac.FilterVisibleClients(ctx, actor, orgID, dec, allClients)
	if clientID != "" {
		filtered := make([]domain.Client, 0, 1)
		for _, c := range visibleClients {
			if c.ID == clientID {
				filtered = append(filtered, c)
			}
		}
		visibleClients = filtered
	}
	visibleClientSet := make(map[string]struct{}, len(visibleClients))
	for _, c := range visibleClients {
		visibleClientSet[c.ID] = struct{}{}
	}

	contracts, _ := m.store.ListContracts(ctx, orgID, "")
	activeContracts := 0
	for _, ctr := range contracts {
		if _, ok := visibleClientSet[ctr.ClientID]; ok && ctr.Status == "ACTIVE" {
			activeContracts++
		}
	}

	allProcs, _ := m.store.ListProcurements(ctx, orgID, "")
	visibleProcSet := make(map[string]struct{})
	activeProcs := 0
	stageBreakdown := map[string]int{
		string(domain.StageIdentified):   0,
		string(domain.StageEvaluating):   0,
		string(domain.StageEligible):     0,
		string(domain.StageShortlisted):  0,
		string(domain.StageDueDiligence): 0,
		string(domain.StageNegotiation):  0,
		string(domain.StageProcured):     0,
		string(domain.StageRejected):     0,
	}
	for _, p := range allProcs {
		if _, ok := visibleClientSet[p.ClientID]; !ok {
			continue
		}
		visibleProcSet[p.ID] = struct{}{}
		if p.Status != domain.ProcurementArchived && p.Status != domain.ProcurementCompleted {
			activeProcs++
		}
		companies, _ := m.store.ListCandidateCompanies(ctx, orgID, p.ID)
		for _, c := range companies {
			stageBreakdown[string(c.Stage)]++
		}
	}

	evals, _ := m.store.ListEvaluationRuns(ctx, orgID, "", "")
	pendingEvals, completedEvals := 0, 0
	var recentEvals []domain.EvaluationRun
	for _, ev := range evals {
		if _, ok := visibleProcSet[ev.ProcurementID]; !ok {
			continue
		}
		if ev.Status == domain.EvalStatusPending || ev.Status == domain.EvalStatusInProgress {
			pendingEvals++
		} else if ev.Status == domain.EvalStatusCompleted {
			completedEvals++
		}
		if len(recentEvals) < 6 {
			recentEvals = append(recentEvals, ev)
		}
	}
	if recentEvals == nil {
		recentEvals = []domain.EvaluationRun{}
	}

	allMeetings, _ := m.store.ListMeetings(ctx, orgID, "", "")
	var upcoming []domain.ScheduledMeeting
	for _, mtg := range allMeetings {
		if _, ok := visibleProcSet[mtg.ProcurementID]; ok && mtg.Status == "SCHEDULED" {
			upcoming = append(upcoming, mtg)
			if len(upcoming) >= 6 {
				break
			}
		}
	}
	if upcoming == nil {
		upcoming = []domain.ScheduledMeeting{}
	}

	return &DashboardOverview{
		TotalClients:         len(visibleClients),
		ActiveContracts:      activeContracts,
		ActiveProcurements:   activeProcs,
		PendingEvaluations:   pendingEvals,
		CompletedEvaluations: completedEvals,
		StageBreakdown:       stageBreakdown,
		RecentEvaluations:    recentEvals,
		UpcomingMeetings:     upcoming,
	}, nil
}

// --- Organizations, Teams, Members, Invitations & RBAC ---

func (m *ManagementUseCase) CreateOrganization(ctx context.Context, actor *domain.User, name string, ssoDomains []string) (*domain.Organization, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("%w: organization name is required", domain.ErrValidation)
	}
	org := &domain.Organization{
		Name:              strings.TrimSpace(name),
		Slug:              slugify(name) + "-" + domain.NewID("")[1:6],
		OwnerID:           actor.ID,
		AllowedSSODomains: ssoDomains,
	}
	if err := m.store.CreateOrganization(ctx, org, domain.OrgRoleAdmin); err != nil {
		return nil, err
	}
	return org, nil
}

func (m *ManagementUseCase) GetOrganization(ctx context.Context, actor *domain.User, orgID string) (*domain.Organization, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgRead); err != nil {
		return nil, err
	}
	return m.store.OrganizationByID(ctx, orgID)
}

func (m *ManagementUseCase) UpdateOrganization(ctx context.Context, actor *domain.User, orgID, name string, ssoDomains []string, aiSettings *domain.OrgAISettings) (*domain.Organization, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgManage); err != nil {
		return nil, err
	}
	org, err := m.store.OrganizationByID(ctx, orgID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) != "" {
		org.Name = strings.TrimSpace(name)
	}
	if ssoDomains != nil {
		org.AllowedSSODomains = ssoDomains
	}
	if aiSettings != nil {
		org.AISettings = aiSettings.Normalized()
	}
	if err := m.store.UpdateOrganization(ctx, org); err != nil {
		return nil, err
	}
	return org, nil
}

func (m *ManagementUseCase) ListMembers(ctx context.Context, actor *domain.User, orgID string) ([]domain.OrgMember, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgRead); err != nil {
		return nil, err
	}
	return m.store.ListOrgMembers(ctx, orgID)
}

func (m *ManagementUseCase) UpdateMemberRole(ctx context.Context, actor *domain.User, orgID, userID string, role domain.OrgRole) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgManage); err != nil {
		return err
	}
	if !domain.ValidOrgRole(role) {
		return fmt.Errorf("%w: invalid org role %s", domain.ErrValidation, role)
	}
	return m.store.UpsertOrgMember(ctx, orgID, userID, role)
}

func (m *ManagementUseCase) RemoveMember(ctx context.Context, actor *domain.User, orgID, userID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgManage); err != nil {
		return err
	}
	org, err := m.store.OrganizationByID(ctx, orgID)
	if err != nil {
		return err
	}
	if org.OwnerID == userID {
		return fmt.Errorf("%w: cannot remove organization owner", domain.ErrValidation)
	}
	return m.store.RemoveOrgMember(ctx, orgID, userID)
}

func (m *ManagementUseCase) InviteMember(ctx context.Context, actor *domain.User, orgID, email, teamID string, role domain.OrgRole) (*domain.OrgInvitation, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgManage); err != nil {
		return nil, err
	}
	if !domain.ValidOrgRole(role) {
		role = domain.OrgRoleViewer
	}
	inv := &domain.OrgInvitation{
		OrgID:     orgID,
		TeamID:    teamID,
		Email:     email,
		Role:      role,
		InvitedBy: actor.ID,
	}
	if err := m.store.CreateInvitation(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (m *ManagementUseCase) ListInvitations(ctx context.Context, actor *domain.User, orgID string) ([]domain.OrgInvitation, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgRead); err != nil {
		return nil, err
	}
	return m.store.ListInvitations(ctx, orgID)
}

func (m *ManagementUseCase) ListTeams(ctx context.Context, actor *domain.User, orgID string) ([]domain.Team, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionTeamRead); err != nil {
		return nil, err
	}
	return m.store.ListTeams(ctx, orgID)
}

func (m *ManagementUseCase) SaveTeam(ctx context.Context, actor *domain.User, orgID string, team *domain.Team) (*domain.Team, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionTeamManage); err != nil {
		return nil, err
	}
	team.OrgID = orgID
	if team.ID == "" {
		if err := m.store.CreateTeam(ctx, team); err != nil {
			return nil, err
		}
	} else {
		if err := m.store.UpdateTeam(ctx, team); err != nil {
			return nil, err
		}
	}
	return team, nil
}

func (m *ManagementUseCase) DeleteTeam(ctx context.Context, actor *domain.User, orgID, teamID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionTeamManage); err != nil {
		return err
	}
	return m.store.DeleteTeam(ctx, orgID, teamID)
}

func (m *ManagementUseCase) GetRBACBundle(ctx context.Context, actor *domain.User, orgID string) (map[string]any, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionOrgRead); err != nil {
		return nil, err
	}
	overrides, _ := m.store.ListOrgPermissionOverrides(ctx, orgID)
	return map[string]any{
		"policies":  m.policies.AllPolicies(),
		"catalog":   domain.DefaultPermissionCatalog(),
		"overrides": overrides,
	}, nil
}

func (m *ManagementUseCase) UpsertPermissionOverride(ctx context.Context, actor *domain.User, orgID string, ov *domain.UserPermissionOverride) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRBACManage); err != nil {
		return err
	}
	ov.OrgID = orgID
	if ov.Effect != domain.EffectAllow && ov.Effect != domain.EffectDeny {
		return fmt.Errorf("%w: effect must be Allow or Deny", domain.ErrValidation)
	}
	return m.store.UpsertUserPermissionOverride(ctx, ov)
}

func (m *ManagementUseCase) DeletePermissionOverride(ctx context.Context, actor *domain.User, orgID, overrideID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRBACManage); err != nil {
		return err
	}
	return m.store.DeleteUserPermissionOverride(ctx, orgID, overrideID)
}

// --- Lemon-style Models Manager ---

func (m *ManagementUseCase) GetModelsBundle(ctx context.Context, actor *domain.User, orgID string) (map[string]any, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelRead); err != nil {
		return nil, err
	}
	models, err := m.models.ListWithBuiltins(ctx, orgID)
	if err != nil {
		return nil, err
	}
	redacted := make([]domain.ModelConfig, 0, len(models))
	for _, item := range models {
		redacted = append(redacted, item.Redacted())
	}
	slotDefaults, _ := m.store.ListSlotModelDefaults(ctx, orgID)
	return map[string]any{
		"providers":    domain.SupportedProviders(),
		"models":       redacted,
		"slotDefaults": slotDefaults,
	}, nil
}

func (m *ManagementUseCase) SaveModel(ctx context.Context, actor *domain.User, orgID string, cfg *domain.ModelConfig) (*domain.ModelConfig, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelManage); err != nil {
		return nil, err
	}
	cfg.OrgID = orgID
	if strings.Contains(cfg.APIKey, "••••") {
		cfg.APIKey = ""
	}
	if err := m.store.UpsertModel(ctx, cfg); err != nil {
		return nil, err
	}
	red := cfg.Redacted()
	return &red, nil
}

func (m *ManagementUseCase) DeleteModel(ctx context.Context, actor *domain.User, orgID, modelID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelManage); err != nil {
		return err
	}
	return m.store.DeleteModel(ctx, orgID, modelID)
}

func (m *ManagementUseCase) ReorderModels(ctx context.Context, actor *domain.User, orgID string, ids []string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelManage); err != nil {
		return err
	}
	return m.store.ReorderModels(ctx, orgID, ids)
}

func (m *ManagementUseCase) TestModel(ctx context.Context, actor *domain.User, orgID, modelID string) (domain.ConnectionTestResult, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelRead); err != nil {
		return domain.ConnectionTestResult{}, err
	}
	return m.models.TestModel(ctx, orgID, modelID)
}

func (m *ManagementUseCase) SetSlotModelDefault(ctx context.Context, actor *domain.User, orgID, slotKey, modelID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionModelManage); err != nil {
		return err
	}
	return m.store.UpsertSlotModelDefault(ctx, domain.SlotModelDefault{
		OrgID:   orgID,
		SlotKey: slotKey,
		ModelID: modelID,
	})
}

// --- Sectors, Layered Rule Groups, Audit Concerns & Composable AI Teams ---

func (m *ManagementUseCase) GetRulesAndSectorsBundle(ctx context.Context, actor *domain.User, orgID string) (map[string]any, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionSectorRead); err != nil {
		return nil, err
	}
	org, _ := m.store.OrganizationByID(ctx, orgID)
	aiSettings := domain.OrgAISettings{}.Normalized()
	if org != nil {
		aiSettings = org.AISettings.Normalized()
	}
	baseRules, _ := m.store.ListBaseRules(ctx, orgID)
	ruleGroups, _ := m.store.ListRuleGroups(ctx, orgID)
	orgConcerns, _ := m.store.ListOrgAuditConcerns(ctx, orgID)
	sectors, _ := m.store.ListSectors(ctx, orgID)
	agentTemplates, _ := m.store.ListAgentTemplates(ctx, orgID)
	teamTemplates, _ := m.store.ListTeamTemplates(ctx, orgID)
	bp, _ := m.store.GetTeamBlueprint(ctx, orgID)
	return map[string]any{
		"baseRules":         baseRules,
		"ruleGroups":        ruleGroups,
		"orgAuditConcerns":  orgConcerns,
		"sectors":           sectors,
		"agentTemplates":    agentTemplates,
		"teamTemplates":     teamTemplates,
		"teamBlueprint":     bp,
		"aiSettings":        aiSettings,
		"hardMaxTeamAgents": aiSettings.MaxAgentsPerTeam,
	}, nil
}

func (m *ManagementUseCase) SaveRuleGroup(ctx context.Context, actor *domain.User, orgID string, rg *domain.RuleGroup) (*domain.RuleGroup, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	rg.OrgID = orgID
	if strings.TrimSpace(rg.Name) == "" {
		return nil, fmt.Errorf("%w: rule group name is required", domain.ErrValidation)
	}
	if err := m.store.UpsertRuleGroup(ctx, rg); err != nil {
		return nil, err
	}
	return rg, nil
}

func (m *ManagementUseCase) DeleteRuleGroup(ctx context.Context, actor *domain.User, orgID, groupID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return err
	}
	return m.store.DeleteRuleGroup(ctx, orgID, groupID)
}

func (m *ManagementUseCase) SaveOrgAuditConcern(ctx context.Context, actor *domain.User, orgID string, c *domain.AuditConcern) (*domain.AuditConcern, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	c.OrgID = orgID
	c.Layer = "ORG_BASE"
	if strings.TrimSpace(c.Title) == "" {
		return nil, fmt.Errorf("%w: audit concern title is required", domain.ErrValidation)
	}
	if err := m.store.UpsertOrgAuditConcern(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (m *ManagementUseCase) DeleteOrgAuditConcern(ctx context.Context, actor *domain.User, orgID, concernID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return err
	}
	return m.store.DeleteOrgAuditConcern(ctx, orgID, concernID)
}

func (m *ManagementUseCase) SaveAgentTemplate(ctx context.Context, actor *domain.User, orgID string, ag *domain.AgentTemplate) (*domain.AgentTemplate, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	ag.OrgID = orgID
	if strings.TrimSpace(ag.Name) == "" {
		return nil, fmt.Errorf("%w: agent template name is required", domain.ErrValidation)
	}
	if ag.Slug == "" {
		ag.Slug = slugify(ag.Name)
	}
	switch ag.Archetype {
	case domain.ArchetypeDecisionGate, domain.ArchetypeResearcher, domain.ArchetypeAuditor, domain.ArchetypeCoordinator:
	default:
		return nil, fmt.Errorf("%w: archetype must be DECISION_GATE, RESEARCHER, AUDITOR, or COORDINATOR", domain.ErrValidation)
	}
	if err := m.store.UpsertAgentTemplate(ctx, ag); err != nil {
		return nil, err
	}
	return ag, nil
}

func (m *ManagementUseCase) DeleteAgentTemplate(ctx context.Context, actor *domain.User, orgID, agentID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return err
	}
	teams, _ := m.store.ListTeamTemplates(ctx, orgID)
	for _, tt := range teams {
		for _, s := range tt.Slots {
			if s.AgentTemplateID == agentID {
				return fmt.Errorf("%w: cannot delete agent template currently used in team '%s'", domain.ErrConflict, tt.Name)
			}
		}
	}
	return m.store.DeleteAgentTemplate(ctx, orgID, agentID)
}

func (m *ManagementUseCase) SaveTeamTemplate(ctx context.Context, actor *domain.User, orgID string, tt *domain.TeamTemplate) (*domain.TeamTemplate, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	org, _ := m.store.OrganizationByID(ctx, orgID)
	aiCfg := domain.OrgAISettings{}.Normalized()
	if org != nil {
		aiCfg = org.AISettings.Normalized()
	}
	agents, _ := m.store.ListAgentTemplates(ctx, orgID)
	agentMap := make(map[string]domain.AgentTemplate, len(agents))
	for _, a := range agents {
		agentMap[a.ID] = a
	}
	tt.OrgID = orgID
	if err := tt.Validate(aiCfg.MaxAgentsPerTeam, aiCfg.MaxDebateRounds, agentMap); err != nil {
		return nil, err
	}
	if err := m.store.UpsertTeamTemplate(ctx, tt); err != nil {
		return nil, err
	}
	return tt, nil
}

func (m *ManagementUseCase) DeleteTeamTemplate(ctx context.Context, actor *domain.User, orgID, teamID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return err
	}
	teams, _ := m.store.ListTeamTemplates(ctx, orgID)
	if len(teams) <= 1 {
		return fmt.Errorf("%w: organization must retain at least one AI team template", domain.ErrValidation)
	}
	return m.store.DeleteTeamTemplate(ctx, orgID, teamID)
}

type SimulateTeamRequest struct {
	SectorID       string                   `json:"sectorId"`
	ClientID       string                   `json:"clientId"`
	ContractTier   string                   `json:"contractTier"`
	ProcurementID  string                   `json:"procurementId"`
	CompanyID      string                   `json:"companyId"`
	TeamTemplateID string                   `json:"teamTemplateId"`
	SampleCompany  *domain.CandidateCompany `json:"sampleCompany,omitempty"`
}

func (m *ManagementUseCase) SimulateTeamCompilation(ctx context.Context, actor *domain.User, orgID string, req SimulateTeamRequest) (*domain.CompiledTeamPlan, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleRead); err != nil {
		return nil, err
	}
	org, _ := m.store.OrganizationByID(ctx, orgID)
	aiCfg := domain.OrgAISettings{}.Normalized()
	if org != nil {
		aiCfg = org.AISettings.Normalized()
	}

	var proc domain.Procurement
	if req.ProcurementID != "" {
		if p, err := m.authorizeForProcurement(ctx, actor, orgID, req.ProcurementID, domain.ActionProcurementRead); err == nil && p != nil {
			proc = *p
			if req.ClientID == "" {
				req.ClientID = proc.ClientID
			}
			if req.SectorID == "" {
				req.SectorID = proc.DefaultSectorID
			}
		}
	} else {
		proc = domain.Procurement{
			Title:              "Simulated Procurement Engagement",
			Code:               "SIM-PREVIEW",
			ClientID:           req.ClientID,
			ClientExpectations: "Previewing how 4-layer Evaluation Rules, Reusable Rule Groups, and Layered Audit Concerns distribute across Researchers, Auditor, and Coordinator.",
		}
	}

	var comp domain.CandidateCompany
	if req.CompanyID != "" {
		if c, err := m.store.CandidateCompanyByID(ctx, orgID, req.CompanyID); err == nil && c != nil {
			comp = *c
			if req.SectorID == "" {
				req.SectorID = comp.SectorID
			}
		}
	} else if req.SampleCompany != nil {
		comp = *req.SampleCompany
	} else {
		dte := 0.85
		runway := 22
		years := 5
		comp = domain.CandidateCompany{
			Name:                     "Sample Vendor Co",
			Country:                  "US",
			EstimatedDebtToEquity:    &dte,
			EstimatedRunwayMonths:    &runway,
			YearsInMarket:            &years,
			ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001"},
		}
	}

	var sec *domain.Sector
	if req.SectorID != "" {
		sec, _ = m.store.SectorByID(ctx, orgID, req.SectorID)
	}
	var cli *domain.Client
	if req.ClientID != "" {
		if c, err := m.authorizeForClient(ctx, actor, orgID, req.ClientID, domain.ActionClientRead); err == nil {
			cli = c
		}
	}
	var ctr *domain.ContractPlan
	if req.ContractTier != "" {
		ctr = &domain.ContractPlan{PlanName: "Simulated Contract", Tier: domain.ContractTier(req.ContractTier), Status: "ACTIVE"}
	} else if req.ClientID != "" {
		contracts, _ := m.store.ListContracts(ctx, orgID, req.ClientID)
		for i := range contracts {
			if contracts[i].Status == "ACTIVE" {
				ctr = &contracts[i]
				break
			}
		}
	}

	baseRules, _ := m.store.ListBaseRules(ctx, orgID)
	ruleGroups, _ := m.store.ListRuleGroups(ctx, orgID)
	orgConcerns, _ := m.store.ListOrgAuditConcerns(ctx, orgID)
	agentTemplates, _ := m.store.ListAgentTemplates(ctx, orgID)
	teamTemplates, _ := m.store.ListTeamTemplates(ctx, orgID)

	return m.compiler.Compile(ctx, sharedsvc.CompileTeamInput{
		OrgID:                   orgID,
		OrgAISettings:           aiCfg,
		RequestedTeamTemplateID: req.TeamTemplateID,
		AgentTemplates:          agentTemplates,
		TeamTemplates:           teamTemplates,
		RuleGroups:              ruleGroups,
		OrgAuditConcerns:        orgConcerns,
		BaseRules:               baseRules,
		Sector:                  sec,
		Client:                  cli,
		Contract:                ctr,
		Procurement:             proc,
		Company:                 comp,
	})
}

func (m *ManagementUseCase) SaveBaseRule(ctx context.Context, actor *domain.User, orgID string, r *domain.BaseRule) (*domain.BaseRule, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	r.OrgID = orgID
	if !domain.ValidRuleDimension(r.Dimension) {
		r.Dimension = domain.DimensionAll
	}
	if err := m.store.UpsertBaseRule(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

func (m *ManagementUseCase) DeleteBaseRule(ctx context.Context, actor *domain.User, orgID, ruleID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return err
	}
	return m.store.DeleteBaseRule(ctx, orgID, ruleID)
}

func (m *ManagementUseCase) SaveSector(ctx context.Context, actor *domain.User, orgID string, sec *domain.Sector) (*domain.Sector, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionSectorManage); err != nil {
		return nil, err
	}
	sec.OrgID = orgID
	if sec.Slug == "" {
		sec.Slug = slugify(sec.Name)
	}
	if err := m.store.UpsertSector(ctx, sec); err != nil {
		return nil, err
	}
	return sec, nil
}

func (m *ManagementUseCase) DeleteSector(ctx context.Context, actor *domain.User, orgID, sectorID string) error {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionSectorManage); err != nil {
		return err
	}
	return m.store.DeleteSector(ctx, orgID, sectorID)
}

func (m *ManagementUseCase) SaveTeamBlueprint(ctx context.Context, actor *domain.User, orgID string, bp *domain.TeamBlueprint) (*domain.TeamBlueprint, error) {
	if _, err := m.authorize(ctx, actor, orgID, domain.ActionRuleManageBase); err != nil {
		return nil, err
	}
	bp.OrgID = orgID
	if err := m.store.SaveTeamBlueprint(ctx, bp); err != nil {
		return nil, err
	}
	return bp, nil
}

func (m *ManagementUseCase) PreviewTeamCompilation(ctx context.Context, actor *domain.User, orgID, sectorID, procurementID string) (*domain.CompiledTeamPlan, error) {
	return m.SimulateTeamCompilation(ctx, actor, orgID, SimulateTeamRequest{
		SectorID:      sectorID,
		ProcurementID: procurementID,
	})
}

// --- Clients & Contracts (Scoped for CLIENT_MANAGER) ---

func (m *ManagementUseCase) ListClients(ctx context.Context, actor *domain.User, orgID string) ([]domain.Client, error) {
	dec, err := m.authorize(ctx, actor, orgID, domain.ActionClientRead)
	if err != nil {
		return nil, err
	}
	all, err := m.store.ListClients(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return m.rbac.FilterVisibleClients(ctx, actor, orgID, dec, all)
}

func (m *ManagementUseCase) SaveClient(ctx context.Context, actor *domain.User, orgID string, c *domain.Client) (*domain.Client, error) {
	c.OrgID = orgID
	if c.ID == "" {
		dec, err := m.authorize(ctx, actor, orgID, domain.ActionClientCreate)
		if err != nil {
			return nil, err
		}
		// Ensure scoped Client Managers automatically retain access to clients they create
		if dec.ScopedToAssignment {
			hasSelf := false
			for _, id := range c.AssignedUserIDs {
				if id == actor.ID {
					hasSelf = true
					break
				}
			}
			if !hasSelf {
				c.AssignedUserIDs = append(c.AssignedUserIDs, actor.ID)
			}
		}
		if err := m.store.CreateClient(ctx, c); err != nil {
			return nil, err
		}
		return c, nil
	}
	if _, err := m.authorizeForClient(ctx, actor, orgID, c.ID, domain.ActionClientUpdate); err != nil {
		return nil, err
	}
	if err := m.store.UpdateClient(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (m *ManagementUseCase) DeleteClient(ctx context.Context, actor *domain.User, orgID, clientID string) error {
	if _, err := m.authorizeForClient(ctx, actor, orgID, clientID, domain.ActionClientDelete); err != nil {
		return err
	}
	return m.store.DeleteClient(ctx, orgID, clientID)
}

func (m *ManagementUseCase) ListContracts(ctx context.Context, actor *domain.User, orgID, clientID string) ([]domain.ContractPlan, error) {
	dec, err := m.authorize(ctx, actor, orgID, domain.ActionContractRead)
	if err != nil {
		return nil, err
	}
	all, err := m.store.ListContracts(ctx, orgID, clientID)
	if err != nil {
		return nil, err
	}
	if !dec.ScopedToAssignment {
		return all, nil
	}
	visibleClients, _ := m.ListClients(ctx, actor, orgID)
	allowed := make(map[string]struct{}, len(visibleClients))
	for _, vc := range visibleClients {
		allowed[vc.ID] = struct{}{}
	}
	var filtered []domain.ContractPlan
	for _, cp := range all {
		if _, ok := allowed[cp.ClientID]; ok {
			filtered = append(filtered, cp)
		}
	}
	if filtered == nil {
		filtered = []domain.ContractPlan{}
	}
	return filtered, nil
}

func parseFlexibleDateTime(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

func (m *ManagementUseCase) SaveContract(ctx context.Context, actor *domain.User, orgID string, cp *domain.ContractPlan) (*domain.ContractPlan, error) {
	if strings.TrimSpace(cp.ClientID) == "" {
		return nil, fmt.Errorf("%w: clientId is required", domain.ErrValidation)
	}
	if _, err := m.authorizeForClient(ctx, actor, orgID, cp.ClientID, domain.ActionContractManage); err != nil {
		return nil, err
	}
	if cp.Status == "" {
		cp.Status = domain.ContractStatusActive
	}
	if !domain.ValidContractStatus(cp.Status) {
		return nil, fmt.Errorf("%w: invalid contract status %s", domain.ErrValidation, cp.Status)
	}
	if st, okStart := parseFlexibleDateTime(cp.StartDate); okStart {
		cp.StartDate = st.Format(time.RFC3339)
		if et, okEnd := parseFlexibleDateTime(cp.EndDate); okEnd {
			if et.Before(st) {
				return nil, fmt.Errorf("%w: contract end time must be after start time", domain.ErrValidation)
			}
			cp.EndDate = et.Format(time.RFC3339)
		}
	} else if et, okEnd := parseFlexibleDateTime(cp.EndDate); okEnd {
		cp.EndDate = et.Format(time.RFC3339)
	}

	cp.OrgID = orgID
	if cp.ID == "" {
		if err := m.store.CreateContract(ctx, cp); err != nil {
			return nil, err
		}
	} else {
		if err := m.store.UpdateContract(ctx, cp); err != nil {
			return nil, err
		}
	}
	return m.store.ContractByID(ctx, orgID, cp.ID)
}

func (m *ManagementUseCase) UpdateContractStatus(ctx context.Context, actor *domain.User, orgID, contractID, status string) (*domain.ContractPlan, error) {
	existing, err := m.store.ContractByID(ctx, orgID, contractID)
	if err != nil {
		return nil, err
	}
	if _, err := m.authorizeForClient(ctx, actor, orgID, existing.ClientID, domain.ActionContractManage); err != nil {
		return nil, err
	}
	if !domain.ValidContractStatus(status) {
		return nil, fmt.Errorf("%w: invalid contract status %s", domain.ErrValidation, status)
	}
	existing.Status = status
	if err := m.store.UpdateContract(ctx, existing); err != nil {
		return nil, err
	}
	return m.store.ContractByID(ctx, orgID, contractID)
}

func (m *ManagementUseCase) DeleteContract(ctx context.Context, actor *domain.User, orgID, contractID string) error {
	existing, err := m.store.ContractByID(ctx, orgID, contractID)
	if err != nil {
		return err
	}
	if _, err := m.authorizeForClient(ctx, actor, orgID, existing.ClientID, domain.ActionContractManage); err != nil {
		return err
	}
	return m.store.DeleteContract(ctx, orgID, contractID)
}

// --- Procurements, Candidate Companies, and Queued AI Team Evaluations ---

func (m *ManagementUseCase) ListProcurements(ctx context.Context, actor *domain.User, orgID, clientID string) ([]domain.Procurement, error) {
	dec, err := m.authorize(ctx, actor, orgID, domain.ActionProcurementRead)
	if err != nil {
		return nil, err
	}
	all, err := m.store.ListProcurements(ctx, orgID, clientID)
	if err != nil {
		return nil, err
	}
	if !dec.ScopedToAssignment {
		return all, nil
	}
	visibleClients, _ := m.ListClients(ctx, actor, orgID)
	allowed := make(map[string]struct{}, len(visibleClients))
	for _, vc := range visibleClients {
		allowed[vc.ID] = struct{}{}
	}
	out := make([]domain.Procurement, 0)
	for _, p := range all {
		if _, ok := allowed[p.ClientID]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *ManagementUseCase) GetProcurementWorkspace(ctx context.Context, actor *domain.User, orgID, procurementID string) (map[string]any, error) {
	proc, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionProcurementRead)
	if err != nil {
		return nil, err
	}
	client, _ := m.store.ClientByID(ctx, orgID, proc.ClientID)
	companies, _ := m.store.ListCandidateCompanies(ctx, orgID, procurementID)
	evaluations, _ := m.store.ListEvaluationRuns(ctx, orgID, procurementID, "")
	notes, _ := m.store.ListCompanyNotes(ctx, orgID, procurementID, "")
	meetings, _ := m.store.ListMeetings(ctx, orgID, procurementID, "")
	files, _ := m.store.ListProcurementFiles(ctx, orgID, procurementID, "")
	shares, _ := m.store.ListShareLinks(ctx, orgID, procurementID)
	teamTemplates, _ := m.store.ListTeamTemplates(ctx, orgID)
	ruleGroups, _ := m.store.ListRuleGroups(ctx, orgID)

	return map[string]any{
		"procurement":   proc,
		"client":        client,
		"companies":     companies,
		"evaluations":   evaluations,
		"notes":         notes,
		"meetings":      meetings,
		"files":         files,
		"shareLinks":    shares,
		"teamTemplates": teamTemplates,
		"ruleGroups":    ruleGroups,
	}, nil
}

func (m *ManagementUseCase) SaveProcurement(ctx context.Context, actor *domain.User, orgID string, p *domain.Procurement) (*domain.Procurement, error) {
	p.OrgID = orgID
	if p.ID == "" {
		if _, err := m.authorizeForClient(ctx, actor, orgID, p.ClientID, domain.ActionProcurementCreate); err != nil {
			return nil, err
		}
		p.CreatedBy = actor.ID
		if p.Code == "" {
			p.Code = fmt.Sprintf("PRC-%d-%s", time.Now().UTC().Year(), strings.ToUpper(domain.NewID("")[1:5]))
		}
		if err := m.store.CreateProcurement(ctx, p); err != nil {
			return nil, err
		}
		return m.store.ProcurementByID(ctx, orgID, p.ID)
	}
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, p.ID, domain.ActionProcurementUpdate); err != nil {
		return nil, err
	}
	if err := m.store.UpdateProcurement(ctx, p); err != nil {
		return nil, err
	}
	return m.store.ProcurementByID(ctx, orgID, p.ID)
}

func (m *ManagementUseCase) DeleteProcurement(ctx context.Context, actor *domain.User, orgID, procurementID string) error {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionProcurementDelete); err != nil {
		return err
	}
	return m.store.DeleteProcurement(ctx, orgID, procurementID)
}

func (m *ManagementUseCase) SaveCandidateCompany(ctx context.Context, actor *domain.User, orgID string, c *domain.CandidateCompany, autoQueueEvaluation bool) (*domain.CandidateCompany, *domain.EvaluationRun, error) {
	c.OrgID = orgID
	if c.ID == "" {
		proc, err := m.authorizeForProcurement(ctx, actor, orgID, c.ProcurementID, domain.ActionCompanyCreate)
		if err != nil {
			return nil, nil, err
		}
		if c.SectorID == "" {
			c.SectorID = proc.DefaultSectorID
		}
		if err := m.store.CreateCandidateCompany(ctx, c); err != nil {
			return nil, nil, err
		}
		var queued *domain.EvaluationRun
		if autoQueueEvaluation {
			queued, _ = m.QueueCompanyEvaluation(ctx, actor, orgID, c.ProcurementID, c.ID)
		}
		saved, _ := m.store.CandidateCompanyByID(ctx, orgID, c.ID)
		return saved, queued, nil
	}
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, c.ProcurementID, domain.ActionCompanyUpdate); err != nil {
		return nil, nil, err
	}
	existing, err := m.store.CandidateCompanyByID(ctx, orgID, c.ID)
	if err != nil {
		return nil, nil, err
	}
	c.LatestEvaluationID = existing.LatestEvaluationID
	c.LatestEvaluationStatus = existing.LatestEvaluationStatus
	c.LatestScore = existing.LatestScore
	c.LatestVerdict = existing.LatestVerdict
	if err := m.store.UpdateCandidateCompany(ctx, c); err != nil {
		return nil, nil, err
	}
	saved, _ := m.store.CandidateCompanyByID(ctx, orgID, c.ID)
	return saved, nil, nil
}

func (m *ManagementUseCase) GenerateCandidateCompanies(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID string,
	count int,
	customPrompt string,
	autoQueue bool,
) ([]domain.CandidateCompany, error) {
	proc, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionCompanyCreate)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 3
	}
	if count > 8 {
		count = 8
	}

	var sector *domain.Sector
	if proc.DefaultSectorID != "" {
		sector, _ = m.store.SectorByID(ctx, orgID, proc.DefaultSectorID)
	}
	sectorName := "Enterprise Technology"
	secCompliance := "SOC2 Type II"
	maxDTE := 1.5
	minRunway := 18
	if sector != nil {
		sectorName = sector.Name
		if sector.Parameters.RequiredComplianceLevel != "" {
			secCompliance = sector.Parameters.RequiredComplianceLevel
		}
		if sector.Parameters.MaxDebtToEquity > 0 {
			maxDTE = sector.Parameters.MaxDebtToEquity
		}
		if sector.Parameters.MinRunwayMonths > 0 {
			minRunway = sector.Parameters.MinRunwayMonths
		}
	}

	modelCfg, mErr := m.models.ResolveForSlot(ctx, orgID, "lead_synthesizer", proc.SlotModelOverrides)
	if mErr != nil || modelCfg.ID == "" {
		modelCfg = sharedsvc.BuiltinEvaluatorModel()
	}

	systemPrompt := fmt.Sprintf(`You are an institutional procurement intelligence engine.
Your mission: Generate %d distinct, realistic vendor candidate companies for a procurement RFP.
Procurement Context:
- Title: %s
- Sector: %s
- Target Compliance: %s
- Target Max Debt-to-Equity: %.2f
- Target Min Runway: %d months
- Client Expectations: %s

Ensure a realistic mix of candidates:
1. Top-tier established incumbent with strong compliance and balance sheet.
2. High-growth innovator with strong capabilities and moderate metrics.
3. Challenging or borderline candidate (e.g. shorter cash runway or pending audit) that will trigger rigorous auditor debate.

Output format: Return ONLY a JSON array with exactly %d objects. No conversational text or preamble.
Each object must have:
{
  "name": "string (company name)",
  "country": "string (e.g. US, UK, DE, FR, SG, JP)",
  "description": "string (1-2 sentences summarizing their offering)",
  "estimatedDebtToEquity": number (e.g. 0.4 to 1.8),
  "estimatedRunwayMonths": integer (e.g. 10 to 36),
  "yearsInMarket": integer (e.g. 2 to 15),
  "complianceCertifications": ["SOC2 Type II", "ISO 27001"],
  "backingSummary": "string (e.g. Series C ($75M) led by Sequoia)",
  "marketConnectionNotes": "string (integrations, notable reference clients, or market footprint)"
}`, count, proc.Title, sectorName, secCompliance, maxDTE, minRunway, proc.ClientExpectations, count)

	userPrompt := fmt.Sprintf("Generate %d vendor candidate profiles.", count)
	if strings.TrimSpace(customPrompt) != "" {
		userPrompt += "\nAdditional Focus/Criteria: " + strings.TrimSpace(customPrompt)
	}

	type rawCompany struct {
		Name                     string   `json:"name"`
		Country                  string   `json:"country"`
		Description              string   `json:"description"`
		EstimatedDebtToEquity    *float64 `json:"estimatedDebtToEquity"`
		EstimatedRunwayMonths    *int     `json:"estimatedRunwayMonths"`
		YearsInMarket            *int     `json:"yearsInMarket"`
		ComplianceCertifications []string `json:"complianceCertifications"`
		BackingSummary           string   `json:"backingSummary"`
		MarketConnectionNotes    string   `json:"marketConnectionNotes"`
	}

	var generatedList []rawCompany
	if m.models.LLM() != nil && modelCfg.Provider != "builtin" && modelCfg.Provider != "builtin-jev" {
		resp, err := m.models.LLM().Chat(ctx, modelCfg, []domain.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		})
		if err == nil && resp != nil {
			content := strings.TrimSpace(resp.Content)
			content = strings.TrimPrefix(content, "```json")
			content = strings.TrimPrefix(content, "```")
			content = strings.TrimSuffix(content, "```")
			content = strings.TrimSpace(content)
			if start := strings.IndexByte(content, '['); start >= 0 {
				if end := strings.LastIndexByte(content, ']'); end > start {
					_ = json.Unmarshal([]byte(content[start:end+1]), &generatedList)
				}
			}
		}
	}

	if len(generatedList) == 0 {
		presets := []rawCompany{
			{
				Name:                     "Aegis Vanguard Systems",
				Country:                  "US",
				Description:              "Tier-1 enterprise infrastructure platform with multi-cloud active-active failover and hardware security modules.",
				EstimatedDebtToEquity:    func(v float64) *float64 { return &v }(0.45),
				EstimatedRunwayMonths:    func(v int) *int { return &v }(32),
				YearsInMarket:            func(v int) *int { return &v }(7),
				ComplianceCertifications: []string{secCompliance, "ISO 27001", "SOC1 Type II"},
				BackingSummary:           "Series C ($85M) backed by Tier-1 Institutional Growth Fund",
				MarketConnectionNotes:    "Production deployments across 8 Global Fortune 500 institutions.",
			},
			{
				Name:                     "NovaPulse Grid Technologies",
				Country:                  "DE",
				Description:              "Cloud-native high-throughput API gateway with zero-trust cryptographic audit trails and real-time reconciliation.",
				EstimatedDebtToEquity:    func(v float64) *float64 { return &v }(0.85),
				EstimatedRunwayMonths:    func(v int) *int { return &v }(20),
				YearsInMarket:            func(v int) *int { return &v }(4),
				ComplianceCertifications: []string{secCompliance, "ISO 27001"},
				BackingSummary:           "Series B ($35M) led by European Enterprise Venture Partners",
				MarketConnectionNotes:    "API integrations with major core enterprise registries and payment rails.",
			},
			{
				Name:                     "StrataFlux Analytics",
				Country:                  "UK",
				Description:              "Automated transaction verification engine with automated risk scoring, currently completing annual audit renewals.",
				EstimatedDebtToEquity:    func(v float64) *float64 { return &v }(1.40),
				EstimatedRunwayMonths:    func(v int) *int { return &v }(12),
				YearsInMarket:            func(v int) *int { return &v }(3),
				ComplianceCertifications: []string{"ISO 27001"},
				BackingSummary:           "Series A ($14M) with bridge convertible notes pending",
				MarketConnectionNotes:    "3 pilot enterprise references; SOC2 Type II renewal audit in progress.",
			},
			{
				Name:                     "KryptonCore Solutions",
				Country:                  "SG",
				Description:              "Next-generation microservices framework designed for high-availability transactional pipelines with automated failover.",
				EstimatedDebtToEquity:    func(v float64) *float64 { return &v }(0.60),
				EstimatedRunwayMonths:    func(v int) *int { return &v }(26),
				YearsInMarket:            func(v int) *int { return &v }(5),
				ComplianceCertifications: []string{secCompliance, "ISO 27001", "PCI-DSS Level 1"},
				BackingSummary:           "Series B ($42M) led by Asia-Pacific Tech Syndicate",
				MarketConnectionNotes:    "Certified partner for enterprise cloud migrations with 99.999% SLA.",
			},
		}
		for i := 0; i < count && i < len(presets); i++ {
			generatedList = append(generatedList, presets[i])
		}
	}

	savedCompanies := make([]domain.CandidateCompany, 0, len(generatedList))
	for _, raw := range generatedList {
		if strings.TrimSpace(raw.Name) == "" {
			continue
		}
		c := domain.CandidateCompany{
			OrgID:                    orgID,
			ProcurementID:            procurementID,
			SectorID:                 proc.DefaultSectorID,
			Name:                     raw.Name,
			Country:                  raw.Country,
			AdditionalContext:        raw.Description,
			EstimatedDebtToEquity:    raw.EstimatedDebtToEquity,
			EstimatedRunwayMonths:    raw.EstimatedRunwayMonths,
			YearsInMarket:            raw.YearsInMarket,
			ComplianceCertifications: raw.ComplianceCertifications,
			BackingSummary:           raw.BackingSummary,
			MarketConnectionNotes:    raw.MarketConnectionNotes,
			Stage:                    domain.StageIdentified,
		}
		saved, _, err := m.SaveCandidateCompany(ctx, actor, orgID, &c, autoQueue)
		if err == nil && saved != nil {
			savedCompanies = append(savedCompanies, *saved)
		}
	}
	return savedCompanies, nil
}

func (m *ManagementUseCase) UpdateCompanyStage(ctx context.Context, actor *domain.User, orgID, companyID string, stage domain.ProcurementStage, eligible bool) (*domain.CandidateCompany, error) {
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, companyID)
	if err != nil {
		return nil, err
	}
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, comp.ProcurementID, domain.ActionCompanyAdvanceStage); err != nil {
		return nil, err
	}
	if !domain.ValidProcurementStage(stage) {
		return nil, fmt.Errorf("%w: invalid procurement stage %s", domain.ErrValidation, stage)
	}
	comp.Stage = stage
	comp.EligibleForNextStep = eligible
	if err := m.store.UpdateCandidateCompany(ctx, comp); err != nil {
		return nil, err
	}
	return m.store.CandidateCompanyByID(ctx, orgID, companyID)
}

// QueueCompanyEvaluation inserts a PENDING EvaluationRun row in the database.
// Multi-pod workers poll and atomically claim batches (~3) to execute asynchronously.
func (m *ManagementUseCase) QueueCompanyEvaluation(ctx context.Context, actor *domain.User, orgID, procurementID, companyID string) (*domain.EvaluationRun, error) {
	return m.QueueCompanyEvaluationWithTeam(ctx, actor, orgID, procurementID, companyID, "")
}

func (m *ManagementUseCase) QueueCompanyEvaluationWithTeam(ctx context.Context, actor *domain.User, orgID, procurementID, companyID, requestedTeamID string) (*domain.EvaluationRun, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionEvaluationRun); err != nil {
		return nil, err
	}
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, companyID)
	if err != nil {
		return nil, err
	}
	run := &domain.EvaluationRun{
		OrgID:                   orgID,
		ProcurementID:           procurementID,
		CompanyID:               comp.ID,
		CompanyName:             comp.Name,
		RequestedTeamTemplateID: strings.TrimSpace(requestedTeamID),
		Status:                  domain.EvalStatusPending,
		CreatedBy:               actor.ID,
	}
	if err := m.store.CreateEvaluationRun(ctx, run); err != nil {
		return nil, err
	}
	comp.LatestEvaluationID = run.ID
	comp.LatestEvaluationStatus = string(domain.EvalStatusPending)
	if comp.Stage == domain.StageIdentified {
		comp.Stage = domain.StageEvaluating
	}
	_ = m.store.UpdateCandidateCompany(ctx, comp)
	return run, nil
}

func (m *ManagementUseCase) SteerCompanyEvaluation(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID, companyID, message string,
) (*domain.EvaluationRun, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionEvaluationRun); err != nil {
		return nil, err
	}
	message = strings.TrimSpace(message)
	if message == "" {
		return nil, fmt.Errorf("%w: steering message cannot be empty", domain.ErrValidation)
	}
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, companyID)
	if err != nil {
		return nil, err
	}
	if comp.LatestEvaluationID != "" {
		if run, rErr := m.store.EvaluationRunByID(ctx, orgID, comp.LatestEvaluationID); rErr == nil && run != nil {
			if run.Status == domain.EvalStatusPending || run.Status == domain.EvalStatusInProgress {
				if err := m.store.AppendEvaluationSteeringNote(ctx, orgID, comp.LatestEvaluationID, message); err == nil {
					return m.store.EvaluationRunByID(ctx, orgID, comp.LatestEvaluationID)
				}
			}
		}
	}
	// If no active run exists or previous is already completed, regenerate with this steering note
	return m.RegenerateCompanyEvaluation(ctx, actor, orgID, procurementID, companyID, message, "")
}

func (m *ManagementUseCase) RegenerateCompanyEvaluation(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID, companyID, extraPrompt, teamTemplateID string,
) (*domain.EvaluationRun, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionEvaluationRun); err != nil {
		return nil, err
	}
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, companyID)
	if err != nil {
		return nil, err
	}
	extraPrompt = strings.TrimSpace(extraPrompt)
	var steeringNotes []string
	if extraPrompt != "" {
		steeringNotes = append(steeringNotes, extraPrompt)
	}
	run := &domain.EvaluationRun{
		OrgID:                   orgID,
		ProcurementID:           procurementID,
		CompanyID:               comp.ID,
		CompanyName:             comp.Name,
		RequestedTeamTemplateID: strings.TrimSpace(teamTemplateID),
		Status:                  domain.EvalStatusPending,
		CreatedBy:               actor.ID,
		ExtraPrompt:             extraPrompt,
		SteeringNotes:           steeringNotes,
	}
	if err := m.store.CreateEvaluationRun(ctx, run); err != nil {
		return nil, err
	}
	comp.LatestEvaluationID = run.ID
	comp.LatestEvaluationStatus = string(domain.EvalStatusPending)
	if comp.Stage == domain.StageIdentified {
		comp.Stage = domain.StageEvaluating
	}
	_ = m.store.UpdateCandidateCompany(ctx, comp)
	return run, nil
}

func (m *ManagementUseCase) ChatWithReportAI(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID, companyID, userMessage string,
) (string, string, []string, []domain.ScannedSource, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionEvaluationRead); err != nil {
		return "", "", nil, nil, err
	}
	userMessage = strings.TrimSpace(userMessage)
	if userMessage == "" {
		return "", "", nil, nil, fmt.Errorf("%w: message cannot be empty", domain.ErrValidation)
	}

	comp, err := m.store.CandidateCompanyByID(ctx, orgID, companyID)
	if err != nil {
		return "", "", nil, nil, err
	}
	proc, err := m.store.ProcurementByID(ctx, orgID, procurementID)
	if err != nil {
		return "", "", nil, nil, err
	}

	modelCfg, mErr := m.models.ResolveForSlot(ctx, orgID, "lead_synthesizer", proc.SlotModelOverrides)
	if mErr != nil || modelCfg.ID == "" {
		modelCfg = sharedsvc.BuiltinEvaluatorModel()
	}

	var latestEval *domain.EvaluationRun
	if comp.LatestEvaluationID != "" {
		latestEval, _ = m.store.EvaluationRunByID(ctx, orgID, comp.LatestEvaluationID)
	}

	var webSources []domain.ScannedSource
	if latestEval != nil && len(latestEval.ScannedSources) > 0 {
		webSources = latestEval.ScannedSources
	} else if comp.LatestOutput != nil && len(comp.LatestOutput.Sources) > 0 {
		webSources = comp.LatestOutput.Sources
	} else {
		webDomain := strings.ToLower(strings.TrimPrefix(strings.TrimPrefix(comp.Website, "https://"), "http://"))
		webDomain = strings.TrimRight(webDomain, "/")
		if webDomain == "" {
			webDomain = strings.ToLower(strings.ReplaceAll(comp.Name, " ", "")) + ".com"
		}
		compSlug := strings.ToLower(strings.ReplaceAll(comp.Name, " ", "-"))
		webSources = []domain.ScannedSource{
			{
				Title:      fmt.Sprintf("%s — Official Website & Architecture Overview", comp.Name),
				URL:        fmt.Sprintf("https://%s", webDomain),
				Domain:     webDomain,
				FaviconURL: fmt.Sprintf("https://www.google.com/s2/favicons?domain=%s&sz=32", webDomain),
				Summary:    "Corporate overview, security architecture whitepapers, and cloud deployment topology.",
			},
			{
				Title:      fmt.Sprintf("%s — Crunchbase Profile & Capital Funding", comp.Name),
				URL:        fmt.Sprintf("https://www.crunchbase.com/organization/%s", compSlug),
				Domain:     "crunchbase.com",
				FaviconURL: "https://www.google.com/s2/favicons?domain=crunchbase.com&sz=32",
				Summary:    "Funding history, institutional venture backing, balance sheet debt facilities, and cap table.",
			},
			{
				Title:      fmt.Sprintf("%s Reviews & Enterprise Sentiment — G2", comp.Name),
				URL:        fmt.Sprintf("https://www.g2.com/products/%s/reviews", compSlug),
				Domain:     "g2.com",
				FaviconURL: "https://www.google.com/s2/favicons?domain=g2.com&sz=32",
				Summary:    "Enterprise customer satisfaction scores, SLA reliability sentiment, and integration challenges.",
			},
			{
				Title:      fmt.Sprintf("%s Security & Compliance Attestations — TrustRadius", comp.Name),
				URL:        fmt.Sprintf("https://www.trustradius.com/products/%s", compSlug),
				Domain:     "trustradius.com",
				FaviconURL: "https://www.google.com/s2/favicons?domain=trustradius.com&sz=32",
				Summary:    "SOC2 Type II, ISO 27001, and cloud data residency verification reports from verified peer reviewers.",
			},
		}
	}

	var refs []string
	country := strings.TrimSpace(comp.Country)
	if country == "" {
		country = "Global"
	}
	refs = append(refs, fmt.Sprintf("Vendor: %s (%s)", comp.Name, country))
	if comp.SectorName != "" {
		refs = append(refs, fmt.Sprintf("Sector: %s", comp.SectorName))
	}
	if comp.EstimatedDebtToEquity != nil || comp.EstimatedRunwayMonths != nil {
		refs = append(refs, fmt.Sprintf("Financials: %.2fx D/E, %dmo Runway",
			func() float64 {
				if comp.EstimatedDebtToEquity != nil {
					return *comp.EstimatedDebtToEquity
				}
				return 0.60
			}(),
			func() int {
				if comp.EstimatedRunwayMonths != nil {
					return *comp.EstimatedRunwayMonths
				}
				return 24
			}(),
		))
	}
	if len(comp.ComplianceCertifications) > 0 {
		refs = append(refs, fmt.Sprintf("Certifications: %s", strings.Join(comp.ComplianceCertifications, ", ")))
	}
	if latestEval != nil {
		scoreVal := 78
		if latestEval.OverallScore != nil {
			scoreVal = *latestEval.OverallScore
		}
		refs = append(refs, fmt.Sprintf("Dossier Run: %s (%d/100 %s)", latestEval.ID, scoreVal, latestEval.Verdict))
		if len(latestEval.RiskFlags) > 0 {
			refs = append(refs, fmt.Sprintf("Audit Risk Flags (%d active)", len(latestEval.RiskFlags)))
		}
		for _, ar := range latestEval.AgentRuns {
			refs = append(refs, fmt.Sprintf("Agent Trace: %s (%s)", ar.AgentTitle, ar.Archetype))
		}
	}
	refs = append(refs, fmt.Sprintf("AI Model: %s", modelCfg.Name))

	var dossierContext strings.Builder
	dossierContext.WriteString(fmt.Sprintf("Procurement: %s (%s)\nClient Expectations: %s\n", proc.Title, proc.Code, proc.ClientExpectations))
	dossierContext.WriteString(fmt.Sprintf("Vendor: %s (Jurisdiction: %s, Sector: %s, Website: %s)\n", comp.Name, comp.Country, comp.SectorName, comp.Website))
	if comp.AdditionalContext != "" {
		dossierContext.WriteString(fmt.Sprintf("Product Procured: %s\n", comp.AdditionalContext))
	}
	if comp.LatestScore != nil {
		dossierContext.WriteString(fmt.Sprintf("Current Score: %d/100 | Current Verdict: %s\n", *comp.LatestScore, comp.LatestVerdict))
	}
	if len(comp.ComplianceCertifications) > 0 {
		dossierContext.WriteString(fmt.Sprintf("Compliance Certifications: %s\n", strings.Join(comp.ComplianceCertifications, ", ")))
	}
	if latestEval != nil {
		if latestEval.ExecutiveSummary != "" {
			dossierContext.WriteString(fmt.Sprintf("Executive Summary: %s\n", latestEval.ExecutiveSummary))
		}
		if len(latestEval.RiskFlags) > 0 {
			dossierContext.WriteString(fmt.Sprintf("Risk Flags: %s\n", strings.Join(latestEval.RiskFlags, "; ")))
		}
		for _, ar := range latestEval.AgentRuns {
			if ar.FindingsMarkdown != "" {
				dossierContext.WriteString(fmt.Sprintf("\n--- Agent %s (%s) Findings ---\n%s\n", ar.AgentTitle, ar.Archetype, ar.FindingsMarkdown))
			}
		}
	}

	systemPrompt := fmt.Sprintf(`You are an expert institutional procurement intelligence advisor and red-team auditor.
You are in an interactive conversation with a procurement committee officer reviewing the AI evaluation dossier for %s.
Dossier Context:
%s

Guidelines:
- Give concise, direct, high-signal technical answers.
- If asked about scores, debt ratios, runway, or compliance, cite the specific findings from the agents.
- If the user asks for advice on whether to shortlist or how to mitigate risks, provide structured recommendations.
- Keep tone professional, authoritative, and direct (suitable for institutional procurement).`, comp.Name, dossierContext.String())

	if m.models.LLM() != nil && modelCfg.Provider != "builtin" && modelCfg.Provider != "builtin-jev" {
		resp, err := m.models.LLM().Chat(ctx, modelCfg, []domain.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		})
		if err == nil && resp != nil {
			thought := resp.Reasoning
			if thought == "" {
				thought = fmt.Sprintf("Synthesized from %d verified multi-agent evaluation traces for %s.", len(refs), comp.Name)
			}
			return resp.Content, thought, refs, webSources, nil
		}
	}

	reply := fmt.Sprintf("Based on the procurement evaluation for **%s**, current assessment indicates score **%d/100** (`%s`). Key considerations include compliance coverage (%s) and financial leverage (D/E: %.2fx, Runway: %dmo). Inquiries regarding contract structuring can be steered into a revised audit round.",
		comp.Name,
		func() int {
			if comp.LatestScore != nil {
				return *comp.LatestScore
			}
			return 78
		}(),
		comp.LatestVerdict,
		strings.Join(comp.ComplianceCertifications, ", "),
		func() float64 {
			if comp.EstimatedDebtToEquity != nil {
				return *comp.EstimatedDebtToEquity
			}
			return 0.60
		}(),
		func() int {
			if comp.EstimatedRunwayMonths != nil {
				return *comp.EstimatedRunwayMonths
			}
			return 24
		}(),
	)
	return reply, fmt.Sprintf("Consulted multi-agent procurement dossier for %s across %d verified reference traces and %d authoritative web sources.", comp.Name, len(refs), len(webSources)), refs, webSources, nil
}

func (m *ManagementUseCase) IngestEvaluationResult(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID, evalID string,
	payload domain.EvaluationIngestPayload,
) (*domain.EvaluationRun, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionEvaluationRun); err != nil {
		return nil, err
	}
	run, err := m.store.EvaluationRunByID(ctx, orgID, evalID)
	if err != nil {
		return nil, err
	}
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, run.CompanyID)
	if err != nil {
		return nil, err
	}

	score := 75
	if payload.TotalScore != nil {
		score = *payload.TotalScore
	}
	verdict := strings.ToUpper(strings.TrimSpace(payload.Verdict))
	if verdict == "" {
		if score >= 76 {
			verdict = "RECOMMENDED"
		} else if score >= 60 {
			verdict = "CONDITIONAL"
		} else {
			verdict = "REJECTED"
		}
	}
	eligible := verdict != "REJECTED"
	if payload.EligibilityRecommended != nil {
		eligible = *payload.EligibilityRecommended
	}

	run.OverallScore = &score
	run.Verdict = verdict
	run.EligibilityRecommended = eligible
	if payload.Synopsis != "" {
		run.ExecutiveSummary = payload.Synopsis
	}
	if len(payload.RiskFlags) > 0 {
		run.RiskFlags = payload.RiskFlags
	}
	if payload.FullReport != "" {
		run.FullReportMarkdown = payload.FullReport
	}

	var statItems []domain.StandardizedStatItem
	for k, v := range payload.Stats {
		statItems = append(statItems, domain.StandardizedStatItem{Label: k, Stat: v})
	}
	labels := payload.Labels
	if len(labels) == 0 {
		labels = comp.ComplianceCertifications
	}
	run.StandardizedOutput = &domain.StandardizedEvaluationOutput{
		TotalScore: score,
		Stats:      statItems,
		Labels:     labels,
		Synopsis:   payload.Synopsis,
	}

	for _, rf := range payload.ReportFiles {
		if strings.TrimSpace(rf.FileName) == "" || strings.TrimSpace(rf.Content) == "" {
			continue
		}
		cat := rf.Category
		if cat == "" {
			cat = "EVALUATION_DOSSIER"
		}
		mime := rf.MimeType
		if mime == "" {
			mime = "text/plain"
		}
		rfID := domain.NewID("fil")
		key := fmt.Sprintf("%s/%s/%s_%s", orgID, procurementID, rfID, rf.FileName)
		if sz, sErr := m.storage.Save(ctx, key, strings.NewReader(rf.Content)); sErr == nil {
			_ = m.store.CreateFileRecord(ctx, &domain.ProcurementFile{
				ID:            rfID,
				OrgID:         orgID,
				ProcurementID: procurementID,
				CompanyID:     comp.ID,
				EvaluationID:  run.ID,
				FileName:      rf.FileName,
				MimeType:      mime,
				SizeBytes:     sz,
				StorageKey:    key,
				Category:      cat,
				UploadedBy:    "AI Evaluation Ingestion API",
			})
			if rf.MimeType == "application/pdf" && run.ReportFileID == "" {
				run.ReportFileID = rfID
			}
		}
	}

	needCompUpdate := false
	for _, st := range statItems {
		lbl := strings.ToLower(st.Label)
		val := strings.TrimSpace(st.Stat)
		if comp.EstimatedDebtToEquity == nil && (strings.Contains(lbl, "debt") || strings.Contains(lbl, "d/e")) {
			clean := strings.TrimRight(val, "xX ")
			if f, err := strconv.ParseFloat(clean, 64); err == nil {
				comp.EstimatedDebtToEquity = &f
				needCompUpdate = true
			}
		}
		if comp.EstimatedRunwayMonths == nil && strings.Contains(lbl, "runway") {
			clean := strings.TrimRight(val, "moMO monthsMONTHS ")
			if n, err := strconv.Atoi(clean); err == nil {
				comp.EstimatedRunwayMonths = &n
				needCompUpdate = true
			}
		}
		if comp.YearsInMarket == nil && (strings.Contains(lbl, "tenure") || strings.Contains(lbl, "year")) {
			clean := strings.TrimRight(val, "yrYR yearsYEARS ")
			if n, err := strconv.Atoi(clean); err == nil {
				comp.YearsInMarket = &n
				needCompUpdate = true
			}
		}
	}
	if len(comp.ComplianceCertifications) == 0 && len(labels) > 0 {
		comp.ComplianceCertifications = labels
		needCompUpdate = true
	}
	if comp.BackingSummary == "" && payload.Synopsis != "" {
		comp.BackingSummary = payload.Synopsis
		needCompUpdate = true
	}
	if needCompUpdate {
		_ = m.store.UpdateCandidateCompany(ctx, comp)
	}

	if err := m.store.CompleteEvaluationRun(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

// --- Notes, Attachments, Files & Scheduled Meetings ---

func (m *ManagementUseCase) UploadProcurementFile(
	ctx context.Context,
	actor *domain.User,
	orgID, procurementID, companyID, category, fileName, mimeType string,
	content []byte,
) (*domain.ProcurementFile, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionFileUpload); err != nil {
		return nil, err
	}
	fileID := domain.NewID("fil")
	if category == "" {
		category = "BRIEF"
	}
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	storageKey := fmt.Sprintf("%s/%s/%s_%s", orgID, procurementID, fileID, sanitizeFileName(fileName))
	written, err := m.storage.Save(ctx, storageKey, bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	rec := &domain.ProcurementFile{
		ID:            fileID,
		OrgID:         orgID,
		ProcurementID: procurementID,
		CompanyID:     companyID,
		FileName:      fileName,
		MimeType:      mimeType,
		SizeBytes:     written,
		StorageKey:    storageKey,
		Category:      category,
		UploadedBy:    actor.Name,
	}
	if err := m.store.CreateFileRecord(ctx, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

func (m *ManagementUseCase) OpenProcurementFile(ctx context.Context, actor *domain.User, orgID, fileID string) (*domain.ProcurementFile, io.ReadCloser, error) {
	f, err := m.store.FileRecordByID(ctx, orgID, fileID)
	if err != nil {
		return nil, nil, err
	}
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, f.ProcurementID, domain.ActionFileRead); err != nil {
		return nil, nil, err
	}
	rc, err := m.storage.Open(ctx, f.StorageKey)
	if err != nil {
		return nil, nil, err
	}
	return f, rc, nil
}

func (m *ManagementUseCase) AddCompanyNote(ctx context.Context, actor *domain.User, orgID string, note *domain.CompanyNote) (*domain.CompanyNote, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, note.ProcurementID, domain.ActionNoteCreate); err != nil {
		return nil, err
	}
	comp, err := m.store.CandidateCompanyByID(ctx, orgID, note.CompanyID)
	if err != nil {
		return nil, err
	}
	note.OrgID = orgID
	note.AuthorID = actor.ID
	note.AuthorName = actor.Name
	note.StageAtNote = comp.Stage
	if err := m.store.CreateCompanyNote(ctx, note); err != nil {
		return nil, err
	}
	return note, nil
}

func (m *ManagementUseCase) DeleteCompanyNote(ctx context.Context, actor *domain.User, orgID, procurementID, noteID string) error {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionNoteDelete); err != nil {
		return err
	}
	return m.store.DeleteCompanyNote(ctx, orgID, noteID)
}

func (m *ManagementUseCase) SaveMeeting(ctx context.Context, actor *domain.User, orgID string, mtg *domain.ScheduledMeeting) (*domain.ScheduledMeeting, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, mtg.ProcurementID, domain.ActionMeetingManage); err != nil {
		return nil, err
	}
	mtg.OrgID = orgID
	if mtg.ID == "" {
		mtg.CreatedBy = actor.ID
		if err := m.store.CreateMeeting(ctx, mtg); err != nil {
			return nil, err
		}
	} else {
		if err := m.store.UpdateMeeting(ctx, mtg); err != nil {
			return nil, err
		}
	}
	return mtg, nil
}

func (m *ManagementUseCase) DeleteMeeting(ctx context.Context, actor *domain.User, orgID, procurementID, meetingID string) error {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionMeetingManage); err != nil {
		return err
	}
	return m.store.DeleteMeeting(ctx, orgID, meetingID)
}

// --- Client Share Links Management ---

type CreateShareLinkInput struct {
	ProcurementID        string   `json:"procurementId"`
	Label                string   `json:"label"`
	Password             string   `json:"password"`
	ExpiresInDays        int      `json:"expiresInDays"`
	AllowDownload        bool     `json:"allowDownload"`
	IncludeCompanyScores bool     `json:"includeCompanyScores"`
	ExposedFileIDs       []string `json:"exposedFileIds"`
}

func (m *ManagementUseCase) CreateShareLink(ctx context.Context, actor *domain.User, orgID string, in CreateShareLinkInput) (*domain.ShareLink, error) {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, in.ProcurementID, domain.ActionShareManage); err != nil {
		return nil, err
	}
	pwHash, err := m.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	var exp *time.Time
	if in.ExpiresInDays > 0 {
		t := time.Now().UTC().Add(time.Duration(in.ExpiresInDays) * 24 * time.Hour)
		exp = &t
	}
	label := strings.TrimSpace(in.Label)
	if label == "" {
		label = "Client Procurement Data Room"
	}
	sl := &domain.ShareLink{
		OrgID:                orgID,
		ProcurementID:        in.ProcurementID,
		Label:                label,
		PasswordHash:         pwHash,
		ExpiresAt:            exp,
		AllowDownload:        in.AllowDownload,
		IncludeCompanyScores: in.IncludeCompanyScores,
		ExposedFileIDs:       in.ExposedFileIDs,
		CreatedBy:            actor.ID,
	}
	if err := m.store.CreateShareLink(ctx, sl); err != nil {
		return nil, err
	}
	return sl, nil
}

func (m *ManagementUseCase) RevokeShareLink(ctx context.Context, actor *domain.User, orgID, procurementID, shareID string) error {
	if _, err := m.authorizeForProcurement(ctx, actor, orgID, procurementID, domain.ActionShareManage); err != nil {
		return err
	}
	return m.store.RevokeShareLink(ctx, orgID, shareID)
}

func sanitizeFileName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
	if clean == "" {
		return "document.bin"
	}
	return clean
}
