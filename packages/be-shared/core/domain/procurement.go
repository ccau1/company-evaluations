package domain

import "time"

// --- Clients & Contracts/Plans ---

type ClientRule struct {
	ID          string        `json:"id"`
	Dimension   RuleDimension `json:"dimension"`
	Severity    string        `json:"severity"` // DEALBREAKER, MUST_HAVE, SCORED, ADVISORY
	Title       string        `json:"title"`
	Instruction string        `json:"instruction"`
	OverrideKey string        `json:"overrideKey,omitempty"`
}

type Client struct {
	ID                   string         `json:"id"`
	OrgID                string         `json:"orgId"`
	Name                 string         `json:"name"`
	Industry             string         `json:"industry"`
	Website              string         `json:"website"`
	PrimaryContactName   string         `json:"primaryContactName"`
	PrimaryContactEmail  string         `json:"primaryContactEmail"`
	Notes                string         `json:"notes"`
	AssignedUserIDs      []string       `json:"assignedUserIds"`
	AssignedTeamIDs      []string       `json:"assignedTeamIds"`
	AttachedRuleGroupIDs []string       `json:"attachedRuleGroupIds"`
	Rules                []ClientRule   `json:"rules"`
	AuditConcerns        []AuditConcern `json:"auditConcerns"`
	CreatedAt            time.Time      `json:"createdAt"`
	UpdatedAt            time.Time      `json:"updatedAt"`
}

type ContractTier string

const (
	ContractTierAdvisory            ContractTier = "ADVISORY"
	ContractTierGrowth              ContractTier = "GROWTH"
	ContractTierEnterpriseExecution ContractTier = "ENTERPRISE_EXECUTION"
)

const (
	ContractStatusDraft      = "DRAFT"
	ContractStatusActive     = "ACTIVE"
	ContractStatusPaused     = "PAUSED"
	ContractStatusExpired    = "EXPIRED"
	ContractStatusTerminated = "TERMINATED"
)

func ValidContractStatus(s string) bool {
	switch s {
	case ContractStatusDraft, ContractStatusActive, ContractStatusPaused, ContractStatusExpired, ContractStatusTerminated:
		return true
	default:
		return false
	}
}

type ContractPlan struct {
	ID                            string       `json:"id"`
	OrgID                         string       `json:"orgId"`
	ClientID                      string       `json:"clientId"`
	ClientName                    string       `json:"clientName,omitempty"`
	PlanName                      string       `json:"planName"`
	Tier                          ContractTier `json:"tier"`
	Status                        string       `json:"status"` // DRAFT, ACTIVE, PAUSED, EXPIRED, TERMINATED
	AnnualValueUSD                float64      `json:"annualValueUsd"`
	MaxProcurements               int          `json:"maxProcurements"`
	MaxEvaluationsPerProcurement  int          `json:"maxEvaluationsPerProcurement"`
	IncludesProcurementAssistance bool         `json:"includesProcurementAssistance"`
	StartDate                     string       `json:"startDate"` // ISO-8601 start date & time
	EndDate                       string       `json:"endDate"`   // ISO-8601 end date & time
	ScopeNotes                    string       `json:"scopeNotes"`
	CreatedAt                     time.Time    `json:"createdAt"`
}

// --- Rule Dimensions & Sectors ---

// RuleDimension deterministically routes base, sector, and procurement rules
// to bounded AI specialist agent slots so teams never sprawl uncontrolled.
type RuleDimension string

const (
	DimensionAll                   RuleDimension = "all"
	DimensionComplianceSecurity    RuleDimension = "compliance_security"
	DimensionFinancialHealth       RuleDimension = "financial_health"
	DimensionMarketBacking         RuleDimension = "market_backing"
	DimensionTechnicalArchitecture RuleDimension = "technical_architecture"
	DimensionLegalCommercial       RuleDimension = "legal_commercial"
)

func ValidRuleDimension(d RuleDimension) bool {
	switch d {
	case DimensionAll, DimensionComplianceSecurity, DimensionFinancialHealth, DimensionMarketBacking,
		DimensionTechnicalArchitecture, DimensionLegalCommercial:
		return true
	default:
		if len(d) >= 2 && len(d) <= 48 {
			for _, ch := range d {
				if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_' || ch == '-') {
					return false
				}
			}
			return true
		}
		return false
	}
}

type BaseRule struct {
	ID          string            `json:"id"`
	OrgID       string            `json:"orgId"`
	Title       string            `json:"title"`
	Instruction string            `json:"instruction"`
	Dimension   RuleDimension     `json:"dimension"` // "all" or targeted domain
	Severity    string            `json:"severity,omitempty"`
	OverrideKey string            `json:"overrideKey,omitempty"`
	Conditions  []ConditionClause `json:"conditions,omitempty"`
	Priority    int               `json:"priority"`
	Enabled     bool              `json:"enabled"`
	CreatedAt   time.Time         `json:"createdAt"`
}

type SectorParameters struct {
	RequiredComplianceLevel string            `json:"requiredComplianceLevel"` // e.g. "SOC2 Type II + ISO 27001", "HIPAA + HITRUST"
	AllowedCertifications   []string          `json:"allowedCertifications"`
	MaxDebtToEquity         float64           `json:"maxDebtToEquity"`
	MinRunwayMonths         int               `json:"minRunwayMonths"`
	MinMarketPresenceYears  int               `json:"minMarketPresenceYears"`
	RequiredBackingTier     string            `json:"requiredBackingTier"` // e.g. "Series B+ or Profitable Bootstrap"
	CustomThresholds        map[string]string `json:"customThresholds,omitempty"`
}

type SectorRule struct {
	ID            string            `json:"id"`
	SectorID      string            `json:"sectorId"`
	Dimension     RuleDimension     `json:"dimension"`
	Severity      string            `json:"severity,omitempty"`
	Title         string            `json:"title"`
	Instruction   string            `json:"instruction"`
	Weight        int               `json:"weight"` // 1..10
	IsDealbreaker bool              `json:"isDealbreaker"`
	OverrideKey   string            `json:"overrideKey,omitempty"`
	Conditions    []ConditionClause `json:"conditions,omitempty"`
}

type SectorTeamBinding struct {
	ID             string            `json:"id"`
	Label          string            `json:"label"`
	TeamTemplateID string            `json:"teamTemplateId"`
	Priority       int               `json:"priority"`
	Conditions     []ConditionClause `json:"conditions,omitempty"`
}

type Sector struct {
	ID                    string              `json:"id"`
	OrgID                 string              `json:"orgId"`
	Name                  string              `json:"name"`
	Slug                  string              `json:"slug"`
	Description           string              `json:"description"`
	Parameters            SectorParameters    `json:"parameters"`
	AttachedRuleGroupIDs  []string            `json:"attachedRuleGroupIds"`
	Rules                 []SectorRule        `json:"rules"`
	AuditConcerns         []AuditConcern      `json:"auditConcerns"`
	DefaultTeamTemplateID string              `json:"defaultTeamTemplateId,omitempty"`
	TeamBindings          []SectorTeamBinding `json:"teamBindings"`
	CreatedAt             time.Time           `json:"createdAt"`
	UpdatedAt             time.Time           `json:"updatedAt"`
}

// --- Procurements & Candidate Companies ---

type ProcurementStatus string

const (
	ProcurementDraft        ProcurementStatus = "DRAFT"
	ProcurementActive       ProcurementStatus = "ACTIVE"
	ProcurementEvaluating   ProcurementStatus = "EVALUATING"
	ProcurementShortlisting ProcurementStatus = "SHORTLISTING"
	ProcurementProcuring    ProcurementStatus = "PROCURING"
	ProcurementCompleted    ProcurementStatus = "COMPLETED"
	ProcurementArchived     ProcurementStatus = "ARCHIVED"
)

type ProcurementRule struct {
	ID            string        `json:"id"`
	ProcurementID string        `json:"procurementId"`
	Dimension     RuleDimension `json:"dimension"`
	Title         string        `json:"title"`
	Instruction   string        `json:"instruction"`
	Priority      string        `json:"priority"` // MUST_HAVE, NICE_TO_HAVE, DEALBREAKER
}

type Procurement struct {
	ID                   string            `json:"id"`
	OrgID                string            `json:"orgId"`
	ClientID             string            `json:"clientId"`
	ClientName           string            `json:"clientName,omitempty"`
	ContractID           string            `json:"contractId,omitempty"`
	Title                string            `json:"title"`
	Code                 string            `json:"code"`
	Status               ProcurementStatus `json:"status"`
	DefaultSectorID      string            `json:"defaultSectorId,omitempty"`
	DefaultSectorName    string            `json:"defaultSectorName,omitempty"`
	TeamTemplateID       string            `json:"teamTemplateId,omitempty"`
	BudgetRangeUSD       string            `json:"budgetRangeUsd"`
	TargetCompletionDate string            `json:"targetCompletionDate"`
	ClientExpectations   string            `json:"clientExpectations"`
	AttachedRuleGroupIDs []string          `json:"attachedRuleGroupIds"`
	Rules                []ProcurementRule `json:"rules"`
	AuditConcerns        []AuditConcern    `json:"auditConcerns"`
	SlotModelOverrides   map[string]string `json:"slotModelOverrides,omitempty"`
	CreatedBy            string            `json:"createdBy"`
	CreatedAt            time.Time         `json:"createdAt"`
	UpdatedAt            time.Time         `json:"updatedAt"`
}

// ProcurementStage tracks each candidate company through evaluation AND
// post-evaluation procurement execution (multiple companies can advance in parallel).
type ProcurementStage string

const (
	StageIdentified   ProcurementStage = "IDENTIFIED"
	StageEvaluating   ProcurementStage = "EVALUATING"
	StageEligible     ProcurementStage = "ELIGIBLE"
	StageShortlisted  ProcurementStage = "SHORTLISTED"
	StageDueDiligence ProcurementStage = "DUE_DILIGENCE"
	StageNegotiation  ProcurementStage = "NEGOTIATION"
	StageProcured     ProcurementStage = "PROCURED"
	StageRejected     ProcurementStage = "REJECTED"
)

func ValidProcurementStage(s ProcurementStage) bool {
	switch s {
	case StageIdentified, StageEvaluating, StageEligible, StageShortlisted,
		StageDueDiligence, StageNegotiation, StageProcured, StageRejected:
		return true
	default:
		return false
	}
}

type CandidateCompany struct {
	ID                       string            `json:"id"`
	OrgID                    string            `json:"orgId"`
	ProcurementID            string            `json:"procurementId"`
	SectorID                 string            `json:"sectorId"`
	SectorName               string            `json:"sectorName,omitempty"`
	Name                     string            `json:"name"`
	Website                  string            `json:"website"`
	Country                  string            `json:"country"`
	HeadcountRange           string            `json:"headcountRange"`
	EstimatedDebtToEquity    *float64          `json:"estimatedDebtToEquity,omitempty"`
	EstimatedRunwayMonths    *int              `json:"estimatedRunwayMonths,omitempty"`
	YearsInMarket            *int              `json:"yearsInMarket,omitempty"`
	ComplianceCertifications []string          `json:"complianceCertifications"`
	BackingSummary           string            `json:"backingSummary"`
	MarketConnectionNotes    string            `json:"marketConnectionNotes"`
	AdditionalContext        string            `json:"additionalContext"`
	Stage                    ProcurementStage  `json:"stage"`
	EligibleForNextStep      bool              `json:"eligibleForNextStep"`
	LatestEvaluationID       string            `json:"latestEvaluationId,omitempty"`
	LatestEvaluationStatus   string            `json:"latestEvaluationStatus,omitempty"`
	LatestScore              *int                          `json:"latestScore,omitempty"`
	LatestVerdict            string                        `json:"latestVerdict,omitempty"`
	LatestOutput             *StandardizedEvaluationOutput `json:"latestOutput,omitempty"`
	CreatedAt                time.Time                     `json:"createdAt"`
	UpdatedAt                time.Time         `json:"updatedAt"`
}

// --- Files, Notes, Meetings, and Password-Protected Share Links ---

type ProcurementFile struct {
	ID            string    `json:"id"`
	OrgID         string    `json:"orgId"`
	ProcurementID string    `json:"procurementId"`
	CompanyID     string    `json:"companyId,omitempty"`
	NoteID        string    `json:"noteId,omitempty"`
	EvaluationID  string    `json:"evaluationId,omitempty"`
	FileName      string    `json:"fileName"`
	MimeType      string    `json:"mimeType"`
	SizeBytes     int64     `json:"sizeBytes"`
	StorageKey    string    `json:"-"`
	Category      string    `json:"category"` // BRIEF, EVALUATION_DOSSIER, NOTE_ATTACHMENT, COMPLIANCE_EVIDENCE, CONTRACT_DOC
	UploadedBy    string    `json:"uploadedBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

type CompanyNote struct {
	ID                string            `json:"id"`
	OrgID             string            `json:"orgId"`
	ProcurementID     string            `json:"procurementId"`
	CompanyID         string            `json:"companyId"`
	AuthorID          string            `json:"authorId"`
	AuthorName        string            `json:"authorName"`
	Content           string            `json:"content"`
	StageAtNote       ProcurementStage  `json:"stageAtNote"`
	AttachmentFileIDs []string          `json:"attachmentFileIds"`
	Attachments       []ProcurementFile `json:"attachments,omitempty"`
	CreatedAt         time.Time         `json:"createdAt"`
	UpdatedAt         time.Time         `json:"updatedAt"`
}

type ScheduledMeeting struct {
	ID            string    `json:"id"`
	OrgID         string    `json:"orgId"`
	ProcurementID string    `json:"procurementId"`
	CompanyID     string    `json:"companyId,omitempty"`
	CompanyName   string    `json:"companyName,omitempty"`
	Title         string    `json:"title"`
	Agenda        string    `json:"agenda"`
	MeetingLink   string    `json:"meetingLink"`
	Location      string    `json:"location"`
	StartTime     time.Time `json:"startTime"`
	EndTime       time.Time `json:"endTime"`
	Attendees     []string  `json:"attendees"`
	Status        string    `json:"status"` // SCHEDULED, COMPLETED, CANCELLED
	CreatedBy     string    `json:"createdBy"`
	CreatedAt     time.Time `json:"createdAt"`
}

type ShareLink struct {
	ID                   string     `json:"id"`
	OrgID                string     `json:"orgId"`
	ProcurementID        string     `json:"procurementId"`
	Token                string     `json:"token"`
	Label                string     `json:"label"`
	PasswordHash         string     `json:"-"`
	ExpiresAt            *time.Time `json:"expiresAt,omitempty"`
	AllowDownload        bool       `json:"allowDownload"`
	IncludeCompanyScores bool       `json:"includeCompanyScores"`
	ExposedFileIDs       []string   `json:"exposedFileIds"` // empty = expose all BRIEF & EVALUATION_DOSSIER files
	AccessCount          int        `json:"accessCount"`
	LastAccessedAt       *time.Time `json:"lastAccessedAt,omitempty"`
	Revoked              bool       `json:"revoked"`
	CreatedBy            string     `json:"createdBy"`
	CreatedAt            time.Time  `json:"createdAt"`
}
