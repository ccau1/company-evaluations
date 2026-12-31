package domain

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	// HardMaxTeamAgents is the default organizational cap (configurable per org via Organization.AISettings.MaxAgentsPerTeam).
	HardMaxTeamAgents    = 5
	DefaultTeamAgents    = 4
	MinTeamAgents        = 2
	DefaultMaxDebateLoop = 5
)

type EvaluationStatus string

const (
	EvalStatusPending    EvaluationStatus = "PENDING"
	EvalStatusInProgress EvaluationStatus = "IN_PROGRESS"
	EvalStatusCompleted  EvaluationStatus = "COMPLETED"
	EvalStatusFailed     EvaluationStatus = "FAILED"
)

// --- Unified Condition Clauses (Used on Rule Groups, Individual Rules, and Sector Team Bindings) ---

type ConditionClause struct {
	Field    string   `json:"field"`    // sectorId, clientId, contractTier, company.country, company.yearsInMarket, company.estimatedRunwayMonths, company.estimatedDebtToEquity, company.certifications
	Operator string   `json:"operator"` // IN, NOT_IN, EQ, NEQ, LT, LTE, GT, GTE, CONTAINS
	Values   []string `json:"values"`
}

type EvalConditionContext struct {
	SectorID     string
	SectorSlug   string
	ClientID     string
	ContractTier string
	Company      CandidateCompany
}

// EvaluateConditions returns true when clauses is empty ("Applies Always") or when all clauses match (AND).
func EvaluateConditions(clauses []ConditionClause, ctx EvalConditionContext) bool {
	for _, c := range clauses {
		if !evaluateSingleClause(c, ctx) {
			return false
		}
	}
	return true
}

func evaluateSingleClause(c ConditionClause, ctx EvalConditionContext) bool {
	field := strings.TrimSpace(c.Field)
	op := strings.ToUpper(strings.TrimSpace(c.Operator))
	if field == "" || len(c.Values) == 0 {
		return true
	}

	var strVal string
	var listVal []string
	var numVal *float64

	toFloatPtr := func(v float64) *float64 { return &v }

	switch field {
	case "sectorId", "sector":
		strVal = ctx.SectorID
		if ctx.SectorSlug != "" {
			listVal = []string{ctx.SectorID, ctx.SectorSlug}
		}
	case "clientId", "client":
		strVal = ctx.ClientID
	case "contractTier", "tier":
		strVal = string(ctx.ContractTier)
	case "company.country", "country":
		strVal = ctx.Company.Country
	case "company.certifications", "certifications":
		listVal = ctx.Company.ComplianceCertifications
	case "company.yearsInMarket", "yearsInMarket":
		if ctx.Company.YearsInMarket != nil {
			numVal = toFloatPtr(float64(*ctx.Company.YearsInMarket))
		}
	case "company.estimatedRunwayMonths", "estimatedRunwayMonths":
		if ctx.Company.EstimatedRunwayMonths != nil {
			numVal = toFloatPtr(float64(*ctx.Company.EstimatedRunwayMonths))
		}
	case "company.estimatedDebtToEquity", "estimatedDebtToEquity":
		if ctx.Company.EstimatedDebtToEquity != nil {
			numVal = toFloatPtr(*ctx.Company.EstimatedDebtToEquity)
		}
	default:
		return true
	}

	// Numeric operators
	if op == "LT" || op == "LTE" || op == "GT" || op == "GTE" {
		if numVal == nil {
			return false
		}
		target, err := strconv.ParseFloat(strings.TrimSpace(c.Values[0]), 64)
		if err != nil {
			return false
		}
		switch op {
		case "LT":
			return *numVal < target
		case "LTE":
			return *numVal <= target
		case "GT":
			return *numVal > target
		case "GTE":
			return *numVal >= target
		}
	}

	candidates := listVal
	if len(candidates) == 0 && strVal != "" {
		candidates = []string{strVal}
	}

	matchesAny := func() bool {
		for _, want := range c.Values {
			w := strings.TrimSpace(want)
			if w == "" {
				continue
			}
			for _, got := range candidates {
				if op == "CONTAINS" {
					if strings.Contains(strings.ToLower(got), strings.ToLower(w)) {
						return true
					}
				} else if strings.EqualFold(strings.TrimSpace(got), w) {
					return true
				}
			}
		}
		return false
	}

	switch op {
	case "NOT_IN", "NEQ":
		if len(candidates) == 0 {
			return true
		}
		return !matchesAny()
	default: // IN, EQ, CONTAINS
		if len(candidates) == 0 {
			return false
		}
		return matchesAny()
	}
}

// --- Reusable Rule Groups (Packs) & Layered Audit Concerns ---

type RuleStatement struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Instruction string            `json:"instruction"`
	Dimension   RuleDimension     `json:"dimension"`
	Severity    string            `json:"severity"` // DEALBREAKER, MUST_HAVE, SCORED, ADVISORY
	Weight      int               `json:"weight"`   // 1..10
	OverrideKey string            `json:"overrideKey,omitempty"`
	Conditions  []ConditionClause `json:"conditions,omitempty"`
	Enabled     bool              `json:"enabled"`
}

type RuleGroup struct {
	ID           string            `json:"id"`
	OrgID        string            `json:"orgId"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	LayerScope   string            `json:"layerScope"` // ORG_BASE (auto-active at Layer 1) or REUSABLE (attachable to Sector/Client/Procurement/Agent)
	DefaultTopic RuleDimension     `json:"defaultTopic"`
	Conditions   []ConditionClause `json:"conditions,omitempty"`
	Rules        []RuleStatement   `json:"rules"`
	Enabled      bool              `json:"enabled"`
	CreatedAt    time.Time         `json:"createdAt"`
	UpdatedAt    time.Time         `json:"updatedAt"`
}

type AuditConcern struct {
	ID       string `json:"id"`
	OrgID    string `json:"orgId,omitempty"`
	Layer    string `json:"layer,omitempty"` // ORG_BASE, SECTOR, CLIENT, PROCUREMENT
	Title    string `json:"title"`
	Concern  string `json:"concern"`
	Severity string `json:"severity"` // CRITICAL, HIGH, STANDARD
	Enabled  bool   `json:"enabled"`
}

// --- AutoGen-Style Agent Templates & AI Team Templates ---

type AgentArchetype string

const (
	ArchetypeDecisionGate AgentArchetype = "DECISION_GATE"
	ArchetypeResearcher   AgentArchetype = "RESEARCHER"
	ArchetypeAuditor      AgentArchetype = "AUDITOR"
	ArchetypeCoordinator  AgentArchetype = "COORDINATOR"
)

type AgentTemplate struct {
	ID                     string          `json:"id"`
	OrgID                  string          `json:"orgId"`
	Slug                   string          `json:"slug"`
	Name                   string          `json:"name"`
	Archetype              AgentArchetype  `json:"archetype"` // DECISION_GATE, RESEARCHER, AUDITOR, COORDINATOR
	RoleFocus              string          `json:"roleFocus"`
	SystemPromptAddon      string          `json:"systemPromptAddon,omitempty"`
	SubscribedDomains      []RuleDimension `json:"subscribedDomains"`    // Used by RESEARCHER / DECISION_GATE to auto-pick active rules
	AttachedRuleGroupIDs   []string        `json:"attachedRuleGroupIds"` // Direct role-attached rule groups
	DefaultModelID         string          `json:"defaultModelId,omitempty"`
	DefaultReasoningEffort string          `json:"defaultReasoningEffort,omitempty"` // none, low, medium, high
	UpdatedAt              time.Time       `json:"updatedAt"`
}

type TeamWorkflowMode string

const (
	WorkflowParallelSynthesis      TeamWorkflowMode = "PARALLEL_SYNTHESIS"       // Researchers -> Coordinator
	WorkflowResearchAuditSynthesis TeamWorkflowMode = "RESEARCH_AUDIT_SYNTHESIS" // Researchers -> Auditor -> Coordinator
	WorkflowBoundedDebate          TeamWorkflowMode = "BOUNDED_DEBATE"           // Researchers <-> Auditor (up to DebateRounds <= Org MaxDebateRounds) -> Coordinator
)

type TeamTemplateSlot struct {
	SlotKey                 string          `json:"slotKey"`
	AgentTemplateID         string          `json:"agentTemplateId"`
	TitleOverride           string          `json:"titleOverride,omitempty"`
	ModelOverrideID         string          `json:"modelOverrideId,omitempty"`
	ReasoningEffortOverride string          `json:"reasoningEffortOverride,omitempty"` // none, low, medium, high
	DomainsOverride         []RuleDimension `json:"domainsOverride,omitempty"`
	ExtraRuleGroupIDs       []string        `json:"extraRuleGroupIds,omitempty"`
	IsFallbackResearcher    bool            `json:"isFallbackResearcher,omitempty"`
	Enabled                 bool            `json:"enabled"`
	Order                   int             `json:"order"`
}

type TeamTemplate struct {
	ID                     string             `json:"id"`
	OrgID                  string             `json:"orgId"`
	Name                   string             `json:"name"`
	Description            string             `json:"description"`
	WorkflowMode           TeamWorkflowMode   `json:"workflowMode"`
	DebateRounds           int                `json:"debateRounds"` // Used when WorkflowMode == BOUNDED_DEBATE (capped by OrgAISettings.MaxDebateRounds)
	EnableGateShortCircuit bool               `json:"enableGateShortCircuit"`
	IsDefault              bool               `json:"isDefault"`
	Slots                  []TeamTemplateSlot `json:"slots"`
	UpdatedAt              time.Time          `json:"updatedAt"`
}

func (tt TeamTemplate) Validate(maxAgentsCap int, maxDebateCap int, agentMap map[string]AgentTemplate) error {
	if maxAgentsCap < MinTeamAgents {
		maxAgentsCap = HardMaxTeamAgents
	}
	if maxDebateCap <= 0 {
		maxDebateCap = DefaultMaxDebateLoop
	}
	if strings.TrimSpace(tt.Name) == "" {
		return fmt.Errorf("%w: team template name is required", ErrValidation)
	}
	switch tt.WorkflowMode {
	case WorkflowParallelSynthesis, WorkflowResearchAuditSynthesis, WorkflowBoundedDebate:
	default:
		return fmt.Errorf("%w: unsupported workflowMode %q", ErrValidation, tt.WorkflowMode)
	}
	if tt.WorkflowMode == WorkflowBoundedDebate && tt.DebateRounds > maxDebateCap {
		return fmt.Errorf("%w: debateRounds (%d) exceeds organization cap (%d)", ErrValidation, tt.DebateRounds, maxDebateCap)
	}

	enabledTotal := 0
	researchers := 0
	coordinators := 0
	for _, s := range tt.Slots {
		if !s.Enabled {
			continue
		}
		enabledTotal++
		if len(agentMap) > 0 {
			ag, ok := agentMap[s.AgentTemplateID]
			if !ok {
				return fmt.Errorf("%w: slot %q references unknown agent template %q", ErrValidation, s.SlotKey, s.AgentTemplateID)
			}
			switch ag.Archetype {
			case ArchetypeResearcher, ArchetypeDecisionGate:
				researchers++
			case ArchetypeCoordinator:
				coordinators++
			}
		}
	}

	if enabledTotal < MinTeamAgents {
		return fmt.Errorf("%w: team template requires at least %d enabled agents", ErrValidation, MinTeamAgents)
	}
	if enabledTotal > maxAgentsCap {
		return fmt.Errorf("%w: enabled agents (%d) exceed organization max cap (%d)", ErrValidation, enabledTotal, maxAgentsCap)
	}
	if len(agentMap) > 0 {
		if coordinators != 1 {
			return fmt.Errorf("%w: team template must have exactly 1 enabled Coordinator agent (got %d)", ErrValidation, coordinators)
		}
		if researchers < 1 {
			return fmt.Errorf("%w: team template requires at least 1 enabled Researcher agent", ErrValidation)
		}
	}
	return nil
}

func DefaultAgentTemplates(orgID string) []AgentTemplate {
	now := time.Now().UTC()
	return []AgentTemplate{
		{
			ID:                     "agt_jev_gate_" + orgID,
			OrgID:                  orgID,
			Slug:                   "jev_probability_gate",
			Name:                   "Jev System-1 Probability Gatekeeper",
			Archetype:              ArchetypeDecisionGate,
			RoleFocus:              "Ultra-fast System-1 calibrated probability gate (Jev noul/choice/score) that evaluates mandatory dealbreakers and quantitative thresholds in sub-second latency before invoking expensive System-2 reasoning LLMs.",
			SubscribedDomains:      []RuleDimension{DimensionAll},
			DefaultModelID:         "__builtin_jev_system1__",
			DefaultReasoningEffort: "none",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_sec_" + orgID,
			OrgID:                  orgID,
			Slug:                   "compliance_security",
			Name:                   "Security & Compliance Researcher",
			Archetype:              ArchetypeResearcher,
			RoleFocus:              "Audits regulatory compliance certifications, security posture, data governance, privacy controls, and sector-mandated compliance thresholds.",
			SubscribedDomains:      []RuleDimension{DimensionComplianceSecurity, DimensionLegalCommercial},
			DefaultReasoningEffort: "low",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_fin_" + orgID,
			OrgID:                  orgID,
			Slug:                   "financial_health",
			Name:                   "Financial Health & Debt Researcher",
			Archetype:              ArchetypeResearcher,
			RoleFocus:              "Evaluates balance-sheet resilience, debt-to-equity ratios, cash runway, burn profile, and vendor continuity risk.",
			SubscribedDomains:      []RuleDimension{DimensionFinancialHealth},
			DefaultReasoningEffort: "low",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_mkt_" + orgID,
			OrgID:                  orgID,
			Slug:                   "market_backing",
			Name:                   "Market & Technical Footprint Researcher",
			Archetype:              ArchetypeResearcher,
			RoleFocus:              "Assesses investor/institutional backing, years in market, technical architecture maturity, ecosystem integrations, and customer traction.",
			SubscribedDomains:      []RuleDimension{DimensionMarketBacking, DimensionTechnicalArchitecture},
			DefaultReasoningEffort: "low",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_tech_" + orgID,
			OrgID:                  orgID,
			Slug:                   "technical_resilience",
			Name:                   "Technical Architecture & SLA Researcher",
			Archetype:              ArchetypeResearcher,
			RoleFocus:              "Deep-dives platform uptime SLAs, disaster recovery RTO/RPO, integration architecture, API extensibility, and operational resilience.",
			SubscribedDomains:      []RuleDimension{DimensionTechnicalArchitecture},
			DefaultReasoningEffort: "medium",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_aud_" + orgID,
			OrgID:                  orgID,
			Slug:                   "red_team_auditor",
			Name:                   "Red-Team Procurement Auditor",
			Archetype:              ArchetypeAuditor,
			RoleFocus:              "Skeptical quality challenger that cross-examines Researcher draft findings against layered Org, Sector, Client, and Procurement Audit Concerns, flagging unverified claims, contradictions, and dealbreaker blind spots.",
			SubscribedDomains:      []RuleDimension{},
			DefaultReasoningEffort: "high",
			UpdatedAt:              now,
		},
		{
			ID:                     "agt_coord_" + orgID,
			OrgID:                  orgID,
			Slug:                   "lead_coordinator",
			Name:                   "Lead Procurement Coordinator",
			Archetype:              ArchetypeCoordinator,
			RoleFocus:              "Orchestrates evaluation findings and Auditor critiques against client procurement expectations to issue the final composite score, eligibility verdict, and executive dossier.",
			SubscribedDomains:      []RuleDimension{},
			DefaultReasoningEffort: "medium",
			UpdatedAt:              now,
		},
	}
}

func DefaultTeamTemplates(orgID string) []TeamTemplate {
	now := time.Now().UTC()
	return []TeamTemplate{
		{
			ID:           "tt_standard_audit_" + orgID,
			OrgID:        orgID,
			Name:         "Standard 5-Agent Research + Auditor Team",
			Description:  "3 parallel Domain Researchers + 1 Red-Team Auditor checking layered audit concerns + 1 Lead Coordinator.",
			WorkflowMode: WorkflowResearchAuditSynthesis,
			DebateRounds: 1,
			IsDefault:    true,
			UpdatedAt:    now,
			Slots: []TeamTemplateSlot{
				{SlotKey: "compliance_security", AgentTemplateID: "agt_sec_" + orgID, IsFallbackResearcher: true, Enabled: true, Order: 1},
				{SlotKey: "financial_health", AgentTemplateID: "agt_fin_" + orgID, Enabled: true, Order: 2},
				{SlotKey: "market_backing", AgentTemplateID: "agt_mkt_" + orgID, Enabled: true, Order: 3},
				{SlotKey: "red_team_auditor", AgentTemplateID: "agt_aud_" + orgID, Enabled: true, Order: 4},
				{SlotKey: "lead_synthesizer", AgentTemplateID: "agt_coord_" + orgID, Enabled: true, Order: 5},
			},
		},
		{
			ID:           "tt_regulated_debate_" + orgID,
			OrgID:        orgID,
			Name:         "Regulated Deep-Debate AutoGen Team",
			Description:  "Multi-round Researcher ↔ Red-Team Auditor critique & rebuttal loop (bounded by Org Max Debate Rounds) for high-stakes regulated procurements.",
			WorkflowMode: WorkflowBoundedDebate,
			DebateRounds: 2,
			IsDefault:    false,
			UpdatedAt:    now,
			Slots: []TeamTemplateSlot{
				{SlotKey: "compliance_security", AgentTemplateID: "agt_sec_" + orgID, IsFallbackResearcher: true, Enabled: true, Order: 1},
				{SlotKey: "financial_health", AgentTemplateID: "agt_fin_" + orgID, Enabled: true, Order: 2},
				{SlotKey: "market_backing", AgentTemplateID: "agt_mkt_" + orgID, Enabled: true, Order: 3},
				{SlotKey: "red_team_auditor", AgentTemplateID: "agt_aud_" + orgID, Enabled: true, Order: 4},
				{SlotKey: "lead_synthesizer", AgentTemplateID: "agt_coord_" + orgID, Enabled: true, Order: 5},
			},
		},
		{
			ID:                     "tt_jev_hybrid_" + orgID,
			OrgID:                  orgID,
			Name:                   "Cost-Optimized Jev Probability Gate + Hybrid Team",
			Description:            "Runs a sub-second Jev System-1 Probability Gatekeeper first (short-circuiting on high-confidence dealbreaker failures), followed by low-cost Researchers, Red-Team Auditor, and Coordinator.",
			WorkflowMode:           WorkflowResearchAuditSynthesis,
			DebateRounds:           1,
			EnableGateShortCircuit: true,
			IsDefault:              false,
			UpdatedAt:              now,
			Slots: []TeamTemplateSlot{
				{SlotKey: "jev_probability_gate", AgentTemplateID: "agt_jev_gate_" + orgID, ModelOverrideID: "__builtin_jev_system1__", ReasoningEffortOverride: "none", Enabled: true, Order: 1},
				{SlotKey: "compliance_security", AgentTemplateID: "agt_sec_" + orgID, ReasoningEffortOverride: "low", IsFallbackResearcher: true, Enabled: true, Order: 2},
				{SlotKey: "financial_health", AgentTemplateID: "agt_fin_" + orgID, ReasoningEffortOverride: "low", Enabled: true, Order: 3},
				{SlotKey: "red_team_auditor", AgentTemplateID: "agt_aud_" + orgID, ReasoningEffortOverride: "high", Enabled: true, Order: 4},
				{SlotKey: "lead_synthesizer", AgentTemplateID: "agt_coord_" + orgID, ReasoningEffortOverride: "medium", Enabled: true, Order: 5},
			},
		},
		{
			ID:           "tt_fast_screening_" + orgID,
			OrgID:        orgID,
			Name:         "Rapid 4-Agent Commercial Screening Team",
			Description:  "Single-pass parallel domain research directly into Coordinator synthesis for fast vendor triage.",
			WorkflowMode: WorkflowParallelSynthesis,
			DebateRounds: 1,
			IsDefault:    false,
			UpdatedAt:    now,
			Slots: []TeamTemplateSlot{
				{SlotKey: "compliance_security", AgentTemplateID: "agt_sec_" + orgID, IsFallbackResearcher: true, Enabled: true, Order: 1},
				{SlotKey: "financial_health", AgentTemplateID: "agt_fin_" + orgID, Enabled: true, Order: 2},
				{SlotKey: "market_backing", AgentTemplateID: "agt_mkt_" + orgID, Enabled: true, Order: 3},
				{SlotKey: "lead_synthesizer", AgentTemplateID: "agt_coord_" + orgID, Enabled: true, Order: 4},
			},
		},
	}
}

// --- Legacy Blueprint Compatibility Wrapper ---

type AgentSlotSpec struct {
	SlotKey       string        `json:"slotKey"`
	Title         string        `json:"title"`
	RoleFocus     string        `json:"roleFocus"`
	Dimension     RuleDimension `json:"dimension"`
	IsSynthesizer bool          `json:"isSynthesizer"`
	Enabled       bool          `json:"enabled"`
	Order         int           `json:"order"`
}

type TeamBlueprint struct {
	ID        string          `json:"id"`
	OrgID     string          `json:"orgId"`
	Name      string          `json:"name"`
	MaxAgents int             `json:"maxAgents"`
	Slots     []AgentSlotSpec `json:"slots"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

func DefaultTeamBlueprint(orgID string) TeamBlueprint {
	return TeamBlueprint{
		ID:        "bp_default_" + orgID,
		OrgID:     orgID,
		Name:      "Standard 4-Agent Procurement Evaluation Team",
		MaxAgents: DefaultTeamAgents,
		UpdatedAt: time.Now().UTC(),
		Slots: []AgentSlotSpec{
			{
				SlotKey:       "compliance_security",
				Title:         "Security & Compliance Specialist",
				RoleFocus:     "Audits regulatory compliance certifications, security posture, data governance, and sector-mandated compliance thresholds.",
				Dimension:     DimensionComplianceSecurity,
				IsSynthesizer: false,
				Enabled:       true,
				Order:         1,
			},
			{
				SlotKey:       "financial_health",
				Title:         "Financial Health & Debt Analyst",
				RoleFocus:     "Evaluates balance-sheet resilience, debt-to-equity ratios, cash runway, burn profile, and vendor continuity risk.",
				Dimension:     DimensionFinancialHealth,
				IsSynthesizer: false,
				Enabled:       true,
				Order:         2,
			},
			{
				SlotKey:       "market_backing",
				Title:         "Market Position & Backing Analyst",
				RoleFocus:     "Assesses investor/institutional backing, years in market, ecosystem partnerships, customer traction, and strategic fit.",
				Dimension:     DimensionMarketBacking,
				IsSynthesizer: false,
				Enabled:       true,
				Order:         3,
			},
			{
				SlotKey:       "lead_synthesizer",
				Title:         "Lead Procurement Synthesizer",
				RoleFocus:     "Cross-examines specialist findings against client expectations and dealbreakers to issue final score, eligibility verdict, and executive dossier.",
				Dimension:     DimensionAll,
				IsSynthesizer: true,
				Enabled:       true,
				Order:         4,
			},
		},
	}
}

func (bp TeamBlueprint) Validate() error {
	return bp.ValidateWithCap(HardMaxTeamAgents)
}

func (bp TeamBlueprint) ValidateWithCap(hardCap int) error {
	if hardCap < MinTeamAgents {
		hardCap = HardMaxTeamAgents
	}
	if bp.MaxAgents < MinTeamAgents || bp.MaxAgents > hardCap {
		return fmt.Errorf("%w: maxAgents must be between %d and %d (got %d)", ErrValidation, MinTeamAgents, hardCap, bp.MaxAgents)
	}
	enabledCount := 0
	synthCount := 0
	for _, s := range bp.Slots {
		if !s.Enabled {
			continue
		}
		enabledCount++
		if s.IsSynthesizer {
			synthCount++
		}
	}
	if enabledCount > bp.MaxAgents || enabledCount > hardCap {
		return fmt.Errorf("%w: enabled agent slots (%d) exceed team max cap (%d)", ErrValidation, enabledCount, bp.MaxAgents)
	}
	if synthCount != 1 {
		return fmt.Errorf("%w: team blueprint must have exactly 1 enabled lead synthesizer slot (got %d)", ErrValidation, synthCount)
	}
	if enabledCount < MinTeamAgents {
		return fmt.Errorf("%w: team blueprint requires at least %d enabled slots", ErrValidation, MinTeamAgents)
	}
	return nil
}

// --- Compiled Team Plan & Execution Traces ---

type AppliedRuleTrace struct {
	Layer         string        `json:"layer"` // ORG_BASE, SECTOR, CLIENT, PROCUREMENT, AGENT_DIRECT (also supports legacy "BASE")
	GroupName     string        `json:"groupName,omitempty"`
	Dimension     RuleDimension `json:"dimension"`
	Severity      string        `json:"severity,omitempty"`
	Title         string        `json:"title"`
	Instruction   string        `json:"instruction"`
	IsDealbreaker bool          `json:"isDealbreaker,omitempty"`
	OverrodeLayer string        `json:"overrodeLayer,omitempty"`
}

type AppliedConcernTrace struct {
	Layer    string `json:"layer"` // ORG_BASE, SECTOR, CLIENT, PROCUREMENT
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Concern  string `json:"concern"`
}

// StandardizedStatItem represents a single dynamic metric chip on a company scorecard (e.g. {"label": "Runway", "stat": "36mo"}).
type StandardizedStatItem struct {
	Label string `json:"label"`
	Stat  string `json:"stat"`
}

// ScannedSource represents a verified website or regulatory source scanned by the AI research team.
type ScannedSource struct {
	Title      string `json:"title"`
	URL        string `json:"url"`
	Domain     string `json:"domain"`
	FaviconURL string `json:"faviconUrl,omitempty"`
	Summary    string `json:"summary,omitempty"`
}

// StandardizedEvaluationOutput standardizes the AI team's final company card output while keeping stats and labels dynamic.
type StandardizedEvaluationOutput struct {
	TotalScore int                    `json:"total_score"`
	Stats      []StandardizedStatItem `json:"stats"`
	Labels     []string               `json:"labels"`
	Synopsis   string                 `json:"synopsis"`
	Sources    []ScannedSource        `json:"sources,omitempty"`
}

type CompiledAgentTask struct {
	SlotKey                 string                `json:"slotKey"`
	AgentTemplateID         string                `json:"agentTemplateId,omitempty"`
	AgentTitle              string                `json:"agentTitle"`
	Archetype               AgentArchetype        `json:"archetype"`
	RoleFocus               string                `json:"roleFocus"`
	Dimension               RuleDimension         `json:"dimension"`
	SubscribedDomains       []RuleDimension       `json:"subscribedDomains,omitempty"`
	IsSynthesizer           bool                  `json:"isSynthesizer"`
	IsAuditor               bool                  `json:"isAuditor,omitempty"`
	IsDecisionGate          bool                  `json:"isDecisionGate,omitempty"`
	ResolvedModelID         string                `json:"resolvedModelId"`
	ResolvedModelName       string                `json:"resolvedModelName"`
	ModelResolutionSource   string                `json:"modelResolutionSource,omitempty"`
	ResolvedReasoningEffort string                `json:"resolvedReasoningEffort,omitempty"`
	ResolvedCostTier        string                `json:"resolvedCostTier,omitempty"`
	Provider                string                `json:"provider"`
	SystemPrompt            string                `json:"systemPrompt"`
	UserPrompt              string                `json:"userPrompt"`
	AppliedRules            []AppliedRuleTrace    `json:"appliedRules"`
	AppliedConcerns         []AppliedConcernTrace `json:"appliedConcerns,omitempty"`
}

type CompiledTeamPlan struct {
	TeamTemplateID         string              `json:"teamTemplateId,omitempty"`
	BlueprintName          string              `json:"blueprintName"`
	TeamSelectionReason    string              `json:"teamSelectionReason,omitempty"`
	WorkflowMode           TeamWorkflowMode    `json:"workflowMode"`
	MaxDebateRounds        int                 `json:"maxDebateRounds"`
	EnableGateShortCircuit bool                `json:"enableGateShortCircuit,omitempty"`
	TotalAgents            int                 `json:"totalAgents"`
	MaxAgentsCap           int                 `json:"maxAgentsCap"`
	CompanyName            string              `json:"companyName"`
	SectorName             string              `json:"sectorName"`
	Gates                  []CompiledAgentTask `json:"gates,omitempty"`
	Specialists            []CompiledAgentTask `json:"specialists"`
	Auditors               []CompiledAgentTask `json:"auditors,omitempty"`
	Synthesizer            CompiledAgentTask   `json:"synthesizer"`
}

type EvaluationAgentRun struct {
	ID               string                `json:"id"`
	EvaluationID     string                `json:"evaluationId"`
	SlotKey          string                `json:"slotKey"`
	AgentTitle       string                `json:"agentTitle"`
	Archetype        AgentArchetype        `json:"archetype,omitempty"`
	Dimension        RuleDimension         `json:"dimension"`
	IsSynthesizer    bool                  `json:"isSynthesizer"`
	RoundNumber      int                   `json:"roundNumber,omitempty"`
	ModelUsed        string                `json:"modelUsed"`
	ProviderUsed     string                `json:"providerUsed"`
	Status           string                `json:"status"` // PENDING, RUNNING, COMPLETED, FAILED
	Score            *int                  `json:"score,omitempty"`
	Verdict          string                `json:"verdict,omitempty"` // PASS, CAUTION, FAIL / VERIFIED, CHALLENGED / RECOMMENDED, CONDITIONAL, REJECTED
	FindingsMarkdown string                `json:"findingsMarkdown"`
	ReasoningText    string                `json:"reasoningText,omitempty"`
	RiskFlags        []string              `json:"riskFlags"`
	AppliedRules     []AppliedRuleTrace    `json:"appliedRules"`
	AppliedConcerns  []AppliedConcernTrace `json:"appliedConcerns,omitempty"`
	DurationMs       int64                 `json:"durationMs"`
	CreatedAt        time.Time             `json:"createdAt"`
}

type EvaluationRun struct {
	ID                      string               `json:"id"`
	OrgID                   string               `json:"orgId"`
	ProcurementID           string               `json:"procurementId"`
	CompanyID               string               `json:"companyId"`
	CompanyName             string               `json:"companyName,omitempty"`
	RequestedTeamTemplateID string               `json:"requestedTeamTemplateId,omitempty"`
	Status                  EvaluationStatus     `json:"status"`
	WorkerID                string               `json:"workerId,omitempty"`
	LeaseExpiresAt          *time.Time           `json:"leaseExpiresAt,omitempty"`
	AttemptCount            int                  `json:"attemptCount"`
	DebateRoundsExecuted    int                  `json:"debateRoundsExecuted,omitempty"`
	TeamPlan                *CompiledTeamPlan    `json:"teamPlan,omitempty"`
	OverallScore            *int                 `json:"overallScore,omitempty"`
	Verdict                 string               `json:"verdict,omitempty"` // RECOMMENDED, CONDITIONAL, REJECTED
	EligibilityRecommended  bool                 `json:"eligibilityRecommended"`
	ExecutiveSummary        string                        `json:"executiveSummary,omitempty"`
	StandardizedOutput      *StandardizedEvaluationOutput `json:"standardizedOutput,omitempty"`
	RiskFlags               []string                      `json:"riskFlags"`
	SteeringNotes           []string                      `json:"steeringNotes,omitempty"`
	ExtraPrompt             string                        `json:"extraPrompt,omitempty"`
	FullReportMarkdown      string                        `json:"fullReportMarkdown,omitempty"`
	ScannedSources          []ScannedSource               `json:"scannedSources,omitempty"`
	ReportFileID            string                        `json:"reportFileId,omitempty"`
	ErrorMessage            string                        `json:"errorMessage,omitempty"`
	CreatedBy               string               `json:"createdBy"`
	StartedAt               *time.Time           `json:"startedAt,omitempty"`
	CompletedAt             *time.Time           `json:"completedAt,omitempty"`
	CreatedAt               time.Time            `json:"createdAt"`
	UpdatedAt               time.Time            `json:"updatedAt"`
	AgentRuns               []EvaluationAgentRun `json:"agentRuns,omitempty"`
}

type EvaluationReportFile struct {
	FileName string `json:"fileName"`
	MimeType string `json:"mimeType"`
	Category string `json:"category"`
	Content  string `json:"content"`
}

type EvaluationIngestPayload struct {
	TotalScore             *int                   `json:"total_score"`
	Verdict                string                 `json:"verdict"`
	EligibilityRecommended *bool                  `json:"eligibility_recommended"`
	Stats                  map[string]string      `json:"stats"`
	Labels                 []string               `json:"labels"`
	Synopsis               string                 `json:"synopsis"`
	RiskFlags              []string               `json:"risk_flags"`
	ScannedSources         []ScannedSource        `json:"scanned_sources,omitempty"`
	FullReport             string                 `json:"full_report"`
	ReportFiles            []EvaluationReportFile `json:"report_files"`
}
