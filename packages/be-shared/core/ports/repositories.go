package ports

import (
	"context"
	"time"

	"evals.local/shared/core/domain"
)

type IdentityRepository interface {
	CreateUser(ctx context.Context, u *domain.User) error
	UserByID(ctx context.Context, id string) (*domain.User, error)
	UserByEmail(ctx context.Context, email string) (*domain.User, error)
	UserByUsername(ctx context.Context, username string) (*domain.User, error)
	UserByProvider(ctx context.Context, provider, providerID string) (*domain.User, error)
	LinkUserProvider(ctx context.Context, userID, provider, providerID, avatar string, verified bool) error
	UpdateUserPassword(ctx context.Context, userID, passwordHash string) error
	CountUsers(ctx context.Context) (int, error)

	CreateOrganization(ctx context.Context, org *domain.Organization, ownerRole domain.OrgRole) error
	UpdateOrganization(ctx context.Context, org *domain.Organization) error
	OrganizationByID(ctx context.Context, id string) (*domain.Organization, error)
	OrganizationsForUser(ctx context.Context, userID string) ([]domain.Organization, error)
	FindOrganizationsBySSODomain(ctx context.Context, emailDomain string) ([]domain.Organization, error)

	UpsertOrgMember(ctx context.Context, orgID, userID string, role domain.OrgRole) error
	RemoveOrgMember(ctx context.Context, orgID, userID string) error
	OrgMemberRole(ctx context.Context, orgID, userID string) (domain.OrgRole, bool, error)
	ListOrgMembers(ctx context.Context, orgID string) ([]domain.OrgMember, error)

	CreateTeam(ctx context.Context, team *domain.Team) error
	UpdateTeam(ctx context.Context, team *domain.Team) error
	DeleteTeam(ctx context.Context, orgID, teamID string) error
	ListTeams(ctx context.Context, orgID string) ([]domain.Team, error)
	SetTeamMembers(ctx context.Context, teamID string, userIDs []string) error
	TeamIDsForUser(ctx context.Context, orgID, userID string) ([]string, error)

	CreateInvitation(ctx context.Context, inv *domain.OrgInvitation) error
	InvitationByToken(ctx context.Context, token string) (*domain.OrgInvitation, error)
	ListInvitations(ctx context.Context, orgID string) ([]domain.OrgInvitation, error)
	UpdateInvitationStatus(ctx context.Context, id string, status domain.InvitationStatus) error
}

type RBACRepository interface {
	ListUserPermissionOverrides(ctx context.Context, userID, orgID string) ([]domain.UserPermissionOverride, error)
	ListOrgPermissionOverrides(ctx context.Context, orgID string) ([]domain.UserPermissionOverride, error)
	UpsertUserPermissionOverride(ctx context.Context, ov *domain.UserPermissionOverride) error
	DeleteUserPermissionOverride(ctx context.Context, orgID, overrideID string) error
}

type ModelRepository interface {
	ListModels(ctx context.Context, orgID string) ([]domain.ModelConfig, error)
	ModelByID(ctx context.Context, orgID, modelID string) (*domain.ModelConfig, error)
	UpsertModel(ctx context.Context, m *domain.ModelConfig) error
	DeleteModel(ctx context.Context, orgID, modelID string) error
	ReorderModels(ctx context.Context, orgID string, orderedIDs []string) error

	ListSlotModelDefaults(ctx context.Context, orgID string) ([]domain.SlotModelDefault, error)
	UpsertSlotModelDefault(ctx context.Context, d domain.SlotModelDefault) error
}

type ClientContractRepository interface {
	CreateClient(ctx context.Context, c *domain.Client) error
	UpdateClient(ctx context.Context, c *domain.Client) error
	DeleteClient(ctx context.Context, orgID, clientID string) error
	ClientByID(ctx context.Context, orgID, clientID string) (*domain.Client, error)
	ListClients(ctx context.Context, orgID string) ([]domain.Client, error)

	CreateContract(ctx context.Context, cp *domain.ContractPlan) error
	UpdateContract(ctx context.Context, cp *domain.ContractPlan) error
	DeleteContract(ctx context.Context, orgID, contractID string) error
	ContractByID(ctx context.Context, orgID, contractID string) (*domain.ContractPlan, error)
	ListContracts(ctx context.Context, orgID, clientID string) ([]domain.ContractPlan, error)
}

type SectorRuleRepository interface {
	ListBaseRules(ctx context.Context, orgID string) ([]domain.BaseRule, error)
	UpsertBaseRule(ctx context.Context, r *domain.BaseRule) error
	DeleteBaseRule(ctx context.Context, orgID, ruleID string) error

	ListRuleGroups(ctx context.Context, orgID string) ([]domain.RuleGroup, error)
	RuleGroupByID(ctx context.Context, orgID, groupID string) (*domain.RuleGroup, error)
	UpsertRuleGroup(ctx context.Context, rg *domain.RuleGroup) error
	DeleteRuleGroup(ctx context.Context, orgID, groupID string) error

	ListOrgAuditConcerns(ctx context.Context, orgID string) ([]domain.AuditConcern, error)
	UpsertOrgAuditConcern(ctx context.Context, c *domain.AuditConcern) error
	DeleteOrgAuditConcern(ctx context.Context, orgID, concernID string) error

	ListSectors(ctx context.Context, orgID string) ([]domain.Sector, error)
	SectorByID(ctx context.Context, orgID, sectorID string) (*domain.Sector, error)
	UpsertSector(ctx context.Context, s *domain.Sector) error
	DeleteSector(ctx context.Context, orgID, sectorID string) error

	ListAgentTemplates(ctx context.Context, orgID string) ([]domain.AgentTemplate, error)
	AgentTemplateByID(ctx context.Context, orgID, agentID string) (*domain.AgentTemplate, error)
	UpsertAgentTemplate(ctx context.Context, ag *domain.AgentTemplate) error
	DeleteAgentTemplate(ctx context.Context, orgID, agentID string) error

	ListTeamTemplates(ctx context.Context, orgID string) ([]domain.TeamTemplate, error)
	TeamTemplateByID(ctx context.Context, orgID, teamID string) (*domain.TeamTemplate, error)
	UpsertTeamTemplate(ctx context.Context, tt *domain.TeamTemplate) error
	DeleteTeamTemplate(ctx context.Context, orgID, teamID string) error

	GetTeamBlueprint(ctx context.Context, orgID string) (*domain.TeamBlueprint, error)
	SaveTeamBlueprint(ctx context.Context, bp *domain.TeamBlueprint) error
}

type ProcurementRepository interface {
	CreateProcurement(ctx context.Context, p *domain.Procurement) error
	UpdateProcurement(ctx context.Context, p *domain.Procurement) error
	DeleteProcurement(ctx context.Context, orgID, procurementID string) error
	ProcurementByID(ctx context.Context, orgID, procurementID string) (*domain.Procurement, error)
	ListProcurements(ctx context.Context, orgID, clientID string) ([]domain.Procurement, error)

	CreateCandidateCompany(ctx context.Context, c *domain.CandidateCompany) error
	UpdateCandidateCompany(ctx context.Context, c *domain.CandidateCompany) error
	CandidateCompanyByID(ctx context.Context, orgID, companyID string) (*domain.CandidateCompany, error)
	ListCandidateCompanies(ctx context.Context, orgID, procurementID string) ([]domain.CandidateCompany, error)
}

type CollaborationRepository interface {
	CreateFileRecord(ctx context.Context, f *domain.ProcurementFile) error
	FileRecordByID(ctx context.Context, orgID, fileID string) (*domain.ProcurementFile, error)
	ListProcurementFiles(ctx context.Context, orgID, procurementID, companyID string) ([]domain.ProcurementFile, error)
	DeleteFileRecord(ctx context.Context, orgID, fileID string) error

	CreateCompanyNote(ctx context.Context, n *domain.CompanyNote) error
	ListCompanyNotes(ctx context.Context, orgID, procurementID, companyID string) ([]domain.CompanyNote, error)
	DeleteCompanyNote(ctx context.Context, orgID, noteID string) error

	CreateMeeting(ctx context.Context, m *domain.ScheduledMeeting) error
	UpdateMeeting(ctx context.Context, m *domain.ScheduledMeeting) error
	ListMeetings(ctx context.Context, orgID, procurementID, companyID string) ([]domain.ScheduledMeeting, error)
	DeleteMeeting(ctx context.Context, orgID, meetingID string) error
}

type ShareLinkRepository interface {
	CreateShareLink(ctx context.Context, s *domain.ShareLink) error
	ShareLinkByToken(ctx context.Context, token string) (*domain.ShareLink, error)
	ListShareLinks(ctx context.Context, orgID, procurementID string) ([]domain.ShareLink, error)
	RevokeShareLink(ctx context.Context, orgID, shareID string) error
	IncrementShareLinkAccess(ctx context.Context, shareID string, at time.Time) error
}

type EvaluationWorkerQueuePort interface {
	CreateEvaluationRun(ctx context.Context, run *domain.EvaluationRun) error
	EvaluationRunByID(ctx context.Context, orgID, evalID string) (*domain.EvaluationRun, error)
	ListEvaluationRuns(ctx context.Context, orgID, procurementID, companyID string) ([]domain.EvaluationRun, error)

	// ClaimPendingEvaluations atomically leases up to `limit` (~3) PENDING or lease-expired IN_PROGRESS
	// evaluations for a specific worker pod, marking them IN_PROGRESS with lease_expires_at.
	ClaimPendingEvaluations(ctx context.Context, workerID string, limit int, leaseDuration time.Duration, maxAttempts int) ([]domain.EvaluationRun, error)
	RenewEvaluationLease(ctx context.Context, evalID, workerID string, leaseDuration time.Duration) error
	SaveEvaluationTeamPlan(ctx context.Context, evalID string, plan domain.CompiledTeamPlan) error
	UpsertEvaluationAgentRun(ctx context.Context, ar *domain.EvaluationAgentRun) error
	CompleteEvaluationRun(ctx context.Context, run *domain.EvaluationRun) error
	FailEvaluationRun(ctx context.Context, evalID, errMsg string) error
	AppendEvaluationSteeringNote(ctx context.Context, orgID, evalID, note string) error
}

type DatastorePort interface {
	IdentityRepository
	RBACRepository
	ModelRepository
	ClientContractRepository
	SectorRuleRepository
	ProcurementRepository
	CollaborationRepository
	ShareLinkRepository
	EvaluationWorkerQueuePort
	BackendName() string
	Close() error
}
