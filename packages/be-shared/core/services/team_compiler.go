package services

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"evals.local/shared/core/domain"
)

// TeamCompiler deterministically compiles:
//   - 4-Layer Stacked Evaluation Rules (ORG_BASE -> SECTOR -> CLIENT -> PROCUREMENT) + Reusable RuleGroups (with Group & Rule conditions)
//   - 4-Layer Stacked Audit Concerns (ORG_BASE -> SECTOR -> CLIENT -> PROCUREMENT)
//   - Sector-Attached AI Team Templates (Default Team + Conditional/Alternate Team Bindings + Procurement/On-Demand Override)
//   - AutoGen Role Archetypes (RESEARCHER auto-picking domain rules with zero-orphan fallback, AUDITOR checking layered concerns, COORDINATOR synthesizing)
//   - 6-Step Per-Agent Model Cascade
type TeamCompiler struct {
	models *ModelManager
}

func NewTeamCompiler(models *ModelManager) *TeamCompiler {
	return &TeamCompiler{models: models}
}

type CompileTeamInput struct {
	OrgID                   string
	OrgAISettings           domain.OrgAISettings
	RequestedTeamTemplateID string

	// Composable Templates & Rule Groups
	AgentTemplates   []domain.AgentTemplate
	TeamTemplates    []domain.TeamTemplate
	RuleGroups       []domain.RuleGroup
	OrgAuditConcerns []domain.AuditConcern

	// Legacy fallback blueprint (used if TeamTemplates is empty)
	Blueprint domain.TeamBlueprint

	// 4-Layer Context
	BaseRules   []domain.BaseRule
	Sector      *domain.Sector
	Client      *domain.Client
	Contract    *domain.ContractPlan
	Procurement domain.Procurement
	Company     domain.CandidateCompany
}

func (tc *TeamCompiler) Compile(ctx context.Context, in CompileTeamInput) (*domain.CompiledTeamPlan, error) {
	aiCfg := in.OrgAISettings.Normalized()

	// Legacy path when caller explicitly supplies a legacy TeamBlueprint without TeamTemplates
	if len(in.TeamTemplates) == 0 && len(in.Blueprint.Slots) > 0 {
		return tc.compileLegacyBlueprint(ctx, in, aiCfg)
	}

	agentList := in.AgentTemplates
	if len(agentList) == 0 {
		agentList = domain.DefaultAgentTemplates(in.OrgID)
	}
	agentMap := make(map[string]domain.AgentTemplate, len(agentList))
	for _, ag := range agentList {
		agentMap[ag.ID] = ag
	}

	teamList := in.TeamTemplates
	if len(teamList) == 0 {
		teamList = domain.DefaultTeamTemplates(in.OrgID)
	}

	condCtx := buildConditionContext(in)
	chosenTeam, selectionReason := selectTeamTemplate(in, teamList, aiCfg, condCtx)
	if err := chosenTeam.Validate(aiCfg.MaxAgentsPerTeam, aiCfg.MaxDebateRounds, agentMap); err != nil {
		return nil, err
	}

	enabledSlots := make([]domain.TeamTemplateSlot, 0, len(chosenTeam.Slots))
	for _, s := range chosenTeam.Slots {
		if s.Enabled {
			enabledSlots = append(enabledSlots, s)
		}
	}
	sort.Slice(enabledSlots, func(i, j int) bool { return enabledSlots[i].Order < enabledSlots[j].Order })
	if len(enabledSlots) > aiCfg.MaxAgentsPerTeam {
		return nil, fmt.Errorf("%w: compiled team (%d) exceeds organization max cap of %d agents", domain.ErrValidation, len(enabledSlots), aiCfg.MaxAgentsPerTeam)
	}

	sectorName := "General Commercial"
	if in.Sector != nil && in.Sector.Name != "" {
		sectorName = in.Sector.Name
	}

	// 1. Collect all active 4-layer rules (with Group + Rule condition evaluation & overrideKey deduplication)
	activeRules := collectActiveLayeredRules(in, condCtx)

	// 2. Collect 4-layer stacked Audit Concerns (ORG_BASE -> SECTOR -> CLIENT -> PROCUREMENT)
	stackedConcerns := collectStackedAuditConcerns(in)

	// 3. Determine Researcher domain claims & zero-orphan fallback Researcher
	claimedDomains := make(map[domain.RuleDimension]bool)
	fallbackSlotKey := ""
	for _, slot := range enabledSlots {
		ag := agentMap[slot.AgentTemplateID]
		if ag.Archetype != domain.ArchetypeResearcher {
			continue
		}
		if fallbackSlotKey == "" || slot.IsFallbackResearcher {
			if fallbackSlotKey == "" || slot.IsFallbackResearcher {
				fallbackSlotKey = slot.SlotKey
			}
		}
		doms := slot.DomainsOverride
		if len(doms) == 0 {
			doms = ag.SubscribedDomains
		}
		for _, d := range doms {
			if d != "" && d != domain.DimensionAll {
				claimedDomains[d] = true
			}
		}
	}

	ruleGroupMap := make(map[string]domain.RuleGroup, len(in.RuleGroups))
	for _, rg := range in.RuleGroups {
		ruleGroupMap[rg.ID] = rg
	}

	companyJSON := marshalCompanyProfile(in.Company, sectorName)

	var gates []domain.CompiledAgentTask
	var specialists []domain.CompiledAgentTask
	var auditors []domain.CompiledAgentTask
	var synthesizer domain.CompiledAgentTask

	for _, slot := range enabledSlots {
		ag := agentMap[slot.AgentTemplateID]
		title := ag.Name
		if strings.TrimSpace(slot.TitleOverride) != "" {
			title = strings.TrimSpace(slot.TitleOverride)
		}

		resolvedModel, resSource, _ := tc.models.ResolveForSlotWithHierarchy(
			ctx,
			in.OrgID,
			slot.SlotKey,
			in.Procurement.SlotModelOverrides,
			slot.ModelOverrideID,
			ag.DefaultModelID,
		)

		resolvedEffort := resolvedModel.ReasoningEffort
		if ag.DefaultReasoningEffort != "" {
			resolvedEffort = ag.DefaultReasoningEffort
		}
		if slot.ReasoningEffortOverride != "" {
			resolvedEffort = slot.ReasoningEffortOverride
		}
		if domain.IsDecisionProvider(resolvedModel.Provider) {
			resolvedEffort = "none"
		}
		if resolvedEffort == "" {
			resolvedEffort = "medium"
		}

		costTier := resolvedModel.CostTier
		if costTier == "" {
			switch {
			case domain.IsDecisionProvider(resolvedModel.Provider):
				costTier = "system1_probability"
			case resolvedEffort == "high":
				costTier = "deep_thinking"
			case resolvedEffort == "low":
				costTier = "fast_economy"
			default:
				costTier = "balanced"
			}
		}

		doms := slot.DomainsOverride
		if len(doms) == 0 {
			doms = ag.SubscribedDomains
		}
		primaryDim := domain.DimensionAll
		if len(doms) > 0 {
			primaryDim = doms[0]
		}

		var agentRules []domain.AppliedRuleTrace
		var agentConcerns []domain.AppliedConcernTrace

		switch ag.Archetype {
		case domain.ArchetypeDecisionGate:
			// System-1 Probability Gatekeeper evaluates all Dealbreakers & Must-Haves (or subscribed domain rules)
			for _, r := range activeRules {
				if r.IsDealbreaker || r.Severity == "MUST_HAVE" || len(doms) == 0 || doms[0] == domain.DimensionAll {
					agentRules = append(agentRules, r)
				}
			}
			directGroupIDs := append([]string{}, ag.AttachedRuleGroupIDs...)
			directGroupIDs = append(directGroupIDs, slot.ExtraRuleGroupIDs...)
			agentRules = append(agentRules, expandAttachedGroups("AGENT_DIRECT", directGroupIDs, ruleGroupMap, condCtx)...)

		case domain.ArchetypeResearcher:
			isFallback := slot.SlotKey == fallbackSlotKey
			agentRules = routeRulesToResearcher(activeRules, doms, claimedDomains, isFallback)
			// Append direct Agent/Slot attached RuleGroups
			directGroupIDs := append([]string{}, ag.AttachedRuleGroupIDs...)
			directGroupIDs = append(directGroupIDs, slot.ExtraRuleGroupIDs...)
			agentRules = append(agentRules, expandAttachedGroups("AGENT_DIRECT", directGroupIDs, ruleGroupMap, condCtx)...)

		case domain.ArchetypeAuditor:
			agentConcerns = stackedConcerns
			// Auditor also receives active DEALBREAKER rule titles strictly to verify no researcher waived a hard dealbreaker
			for _, r := range activeRules {
				if r.IsDealbreaker {
					agentRules = append(agentRules, r)
				}
			}

		case domain.ArchetypeCoordinator:
			// Coordinator receives dealbreakers + procurement mandate summary
			for _, r := range activeRules {
				if r.IsDealbreaker || r.Layer == "PROCUREMENT" || r.Layer == "CLIENT" {
					agentRules = append(agentRules, r)
				}
			}
			agentConcerns = stackedConcerns
		}

		if agentRules == nil {
			agentRules = []domain.AppliedRuleTrace{}
		}
		if agentConcerns == nil {
			agentConcerns = []domain.AppliedConcernTrace{}
		}

		sysPrompt := buildArchetypeSystemPrompt(slot.SlotKey, title, ag, sectorName, agentRules, agentConcerns, chosenTeam.WorkflowMode)
		usrPrompt := buildArchetypeUserPrompt(ag.Archetype, in, companyJSON)

		task := domain.CompiledAgentTask{
			SlotKey:                 slot.SlotKey,
			AgentTemplateID:         ag.ID,
			AgentTitle:              title,
			Archetype:               ag.Archetype,
			RoleFocus:               ag.RoleFocus,
			Dimension:               primaryDim,
			SubscribedDomains:       doms,
			IsSynthesizer:           ag.Archetype == domain.ArchetypeCoordinator,
			IsAuditor:               ag.Archetype == domain.ArchetypeAuditor,
			IsDecisionGate:          ag.Archetype == domain.ArchetypeDecisionGate,
			ResolvedModelID:         resolvedModel.ID,
			ResolvedModelName:       resolvedModel.Name,
			ModelResolutionSource:   resSource,
			ResolvedReasoningEffort: resolvedEffort,
			ResolvedCostTier:        costTier,
			Provider:                resolvedModel.Provider,
			SystemPrompt:            sysPrompt,
			UserPrompt:              usrPrompt,
			AppliedRules:            agentRules,
			AppliedConcerns:         agentConcerns,
		}

		switch ag.Archetype {
		case domain.ArchetypeCoordinator:
			synthesizer = task
		case domain.ArchetypeAuditor:
			auditors = append(auditors, task)
		case domain.ArchetypeDecisionGate:
			gates = append(gates, task)
		default:
			specialists = append(specialists, task)
		}
	}

	debateRounds := 1
	if chosenTeam.WorkflowMode == domain.WorkflowBoundedDebate {
		debateRounds = chosenTeam.DebateRounds
		if debateRounds <= 0 {
			debateRounds = 2
		}
		if debateRounds > aiCfg.MaxDebateRounds {
			debateRounds = aiCfg.MaxDebateRounds
		}
	}

	return &domain.CompiledTeamPlan{
		TeamTemplateID:         chosenTeam.ID,
		BlueprintName:          chosenTeam.Name,
		TeamSelectionReason:    selectionReason,
		WorkflowMode:           chosenTeam.WorkflowMode,
		MaxDebateRounds:        debateRounds,
		EnableGateShortCircuit: chosenTeam.EnableGateShortCircuit,
		TotalAgents:            len(gates) + len(specialists) + len(auditors) + 1,
		MaxAgentsCap:           aiCfg.MaxAgentsPerTeam,
		CompanyName:            in.Company.Name,
		SectorName:             sectorName,
		Gates:                  gates,
		Specialists:            specialists,
		Auditors:               auditors,
		Synthesizer:            synthesizer,
	}, nil
}

func buildConditionContext(in CompileTeamInput) domain.EvalConditionContext {
	secID, secSlug := "", ""
	if in.Sector != nil {
		secID = in.Sector.ID
		secSlug = in.Sector.Slug
	}
	clientID := in.Procurement.ClientID
	if in.Client != nil && in.Client.ID != "" {
		clientID = in.Client.ID
	}
	tier := ""
	if in.Contract != nil {
		tier = string(in.Contract.Tier)
	}
	return domain.EvalConditionContext{
		SectorID:     secID,
		SectorSlug:   secSlug,
		ClientID:     clientID,
		ContractTier: tier,
		Company:      in.Company,
	}
}

func selectTeamTemplate(
	in CompileTeamInput,
	teams []domain.TeamTemplate,
	aiCfg domain.OrgAISettings,
	condCtx domain.EvalConditionContext,
) (domain.TeamTemplate, string) {
	findByID := func(id string) (domain.TeamTemplate, bool) {
		if id == "" {
			return domain.TeamTemplate{}, false
		}
		for _, t := range teams {
			if t.ID == id {
				return t, true
			}
		}
		return domain.TeamTemplate{}, false
	}

	// 1. Explicit on-demand run selection
	if t, ok := findByID(in.RequestedTeamTemplateID); ok {
		return t, fmt.Sprintf("Selected on-demand for evaluation run (%s)", t.Name)
	}
	// 2. Explicit Procurement pinned team
	if t, ok := findByID(in.Procurement.TeamTemplateID); ok {
		return t, fmt.Sprintf("Pinned on Procurement (%s)", t.Name)
	}
	// 3. Sector Conditional Team Bindings (ordered by Priority ASC)
	if in.Sector != nil && len(in.Sector.TeamBindings) > 0 {
		bindings := append([]domain.SectorTeamBinding{}, in.Sector.TeamBindings...)
		sort.Slice(bindings, func(i, j int) bool { return bindings[i].Priority < bindings[j].Priority })
		for _, b := range bindings {
			if len(b.Conditions) > 0 && domain.EvaluateConditions(b.Conditions, condCtx) {
				if t, ok := findByID(b.TeamTemplateID); ok {
					lbl := b.Label
					if lbl == "" {
						lbl = t.Name
					}
					return t, fmt.Sprintf("Matched Sector Conditional Team (%s)", lbl)
				}
			}
		}
	}
	// 4. Sector Default AI Team
	if in.Sector != nil && in.Sector.DefaultTeamTemplateID != "" {
		if t, ok := findByID(in.Sector.DefaultTeamTemplateID); ok {
			return t, fmt.Sprintf("Sector Default AI Team (%s)", in.Sector.Name)
		}
	}
	// 5. Organization Default AI Team
	if t, ok := findByID(aiCfg.DefaultTeamTemplateID); ok {
		return t, "Organization Default AI Team"
	}
	for _, t := range teams {
		if t.IsDefault {
			return t, "Organization Default AI Team"
		}
	}
	return teams[0], "Organization Primary AI Team"
}

func collectActiveLayeredRules(in CompileTeamInput, condCtx domain.EvalConditionContext) []domain.AppliedRuleTrace {
	var raw []domain.AppliedRuleTrace

	groupMap := make(map[string]domain.RuleGroup, len(in.RuleGroups))
	for _, rg := range in.RuleGroups {
		groupMap[rg.ID] = rg
	}

	// LAYER 1: ORG_BASE (BaseRules + ORG_BASE RuleGroups)
	for _, br := range in.BaseRules {
		if !br.Enabled || !domain.EvaluateConditions(br.Conditions, condCtx) {
			continue
		}
		sev := strings.ToUpper(strings.TrimSpace(br.Severity))
		if sev == "" {
			sev = "MUST_HAVE"
		}
		raw = append(raw, makeTrace("ORG_BASE", "", br.Dimension, sev, br.Title, br.Instruction, sev == "DEALBREAKER", br.OverrideKey))
	}
	for _, rg := range in.RuleGroups {
		if rg.Enabled && strings.EqualFold(rg.LayerScope, "ORG_BASE") {
			raw = append(raw, expandSingleGroup("ORG_BASE", rg, condCtx)...)
		}
	}

	// LAYER 2: SECTOR (Structured Thresholds + Attached RuleGroups + Inline SectorRules)
	if in.Sector != nil {
		p := in.Sector.Parameters
		if p.RequiredComplianceLevel != "" {
			raw = append(raw, makeTrace(
				"SECTOR",
				in.Sector.Name+" Thresholds",
				domain.DimensionComplianceSecurity,
				"DEALBREAKER",
				"Sector Compliance Baseline",
				fmt.Sprintf("Required compliance level: %s. Accepted certifications: %s.", p.RequiredComplianceLevel, strings.Join(p.AllowedCertifications, ", ")),
				true,
				"sector_compliance_baseline",
			))
		}
		if p.MaxDebtToEquity > 0 || p.MinRunwayMonths > 0 {
			raw = append(raw, makeTrace(
				"SECTOR",
				in.Sector.Name+" Thresholds",
				domain.DimensionFinancialHealth,
				"MUST_HAVE",
				"Sector Financial Health Thresholds",
				fmt.Sprintf("Maximum Debt-to-Equity ratio: %.2f. Minimum cash runway: %d months.", p.MaxDebtToEquity, p.MinRunwayMonths),
				false,
				"sector_financial_thresholds",
			))
		}
		if p.MinMarketPresenceYears > 0 || p.RequiredBackingTier != "" {
			raw = append(raw, makeTrace(
				"SECTOR",
				in.Sector.Name+" Thresholds",
				domain.DimensionMarketBacking,
				"SCORED",
				"Sector Backing & Market Maturity",
				fmt.Sprintf("Minimum years in market: %d. Expected backing tier: %s.", p.MinMarketPresenceYears, p.RequiredBackingTier),
				false,
				"sector_market_thresholds",
			))
		}
		raw = append(raw, expandAttachedGroups("SECTOR", in.Sector.AttachedRuleGroupIDs, groupMap, condCtx)...)
		for _, sr := range in.Sector.Rules {
			if !domain.EvaluateConditions(sr.Conditions, condCtx) {
				continue
			}
			sev := strings.ToUpper(strings.TrimSpace(sr.Severity))
			if sr.IsDealbreaker {
				sev = "DEALBREAKER"
			} else if sev == "" {
				sev = "SCORED"
			}
			raw = append(raw, makeTrace("SECTOR", "", sr.Dimension, sev, sr.Title, sr.Instruction, sr.IsDealbreaker || sev == "DEALBREAKER", sr.OverrideKey))
		}
	}

	// LAYER 3: CLIENT STANDING RULES (Already scoped to Client — unconditional inline rules + optional attached RuleGroups)
	if in.Client != nil {
		raw = append(raw, expandAttachedGroups("CLIENT", in.Client.AttachedRuleGroupIDs, groupMap, condCtx)...)
		for _, cr := range in.Client.Rules {
			sev := strings.ToUpper(strings.TrimSpace(cr.Severity))
			if sev == "" {
				sev = "MUST_HAVE"
			}
			raw = append(raw, makeTrace("CLIENT", in.Client.Name, cr.Dimension, sev, cr.Title, cr.Instruction, sev == "DEALBREAKER", cr.OverrideKey))
		}
	}

	// LAYER 4: PROCUREMENT ENGAGEMENT RULES (Already scoped to Procurement — unconditional inline rules + optional attached RuleGroups)
	raw = append(raw, expandAttachedGroups("PROCUREMENT", in.Procurement.AttachedRuleGroupIDs, groupMap, condCtx)...)
	for _, pr := range in.Procurement.Rules {
		sev := strings.ToUpper(strings.TrimSpace(pr.Priority))
		if sev == "" {
			sev = "MUST_HAVE"
		}
		raw = append(raw, makeTrace(
			"PROCUREMENT",
			in.Procurement.Code,
			pr.Dimension,
			sev,
			fmt.Sprintf("[%s] %s", sev, pr.Title),
			pr.Instruction,
			sev == "DEALBREAKER",
			"",
		))
	}

	return deduplicateOverrides(raw)
}

type ruleWithKey struct {
	trace       domain.AppliedRuleTrace
	overrideKey string
}

func makeTrace(layer, groupName string, dim domain.RuleDimension, sev, title, instruction string, dealbreaker bool, overrideKey string) domain.AppliedRuleTrace {
	if dim == "" {
		dim = domain.DimensionAll
	}
	t := domain.AppliedRuleTrace{
		Layer:         layer,
		GroupName:     groupName,
		Dimension:     dim,
		Severity:      sev,
		Title:         title,
		Instruction:   instruction,
		IsDealbreaker: dealbreaker,
	}
	if overrideKey != "" {
		t.OverrodeLayer = "__key__:" + strings.ToLower(strings.TrimSpace(overrideKey))
	}
	return t
}

func deduplicateOverrides(in []domain.AppliedRuleTrace) []domain.AppliedRuleTrace {
	// Later layers (PROCUREMENT > CLIENT > SECTOR > ORG_BASE) win on matching overrideKey,
	// except an earlier DEALBREAKER cannot be downgraded to non-dealbreaker.
	keyIndex := make(map[string]int)
	out := make([]domain.AppliedRuleTrace, 0, len(in))
	for _, item := range in {
		key := ""
		if strings.HasPrefix(item.OverrodeLayer, "__key__:") {
			key = strings.TrimPrefix(item.OverrodeLayer, "__key__:")
			item.OverrodeLayer = ""
		}
		if key == "" {
			out = append(out, item)
			continue
		}
		if prevIdx, exists := keyIndex[key]; exists {
			prev := out[prevIdx]
			if prev.IsDealbreaker {
				item.IsDealbreaker = true
				item.Severity = "DEALBREAKER"
			}
			item.OverrodeLayer = prev.Layer
			out[prevIdx] = item
		} else {
			keyIndex[key] = len(out)
			out = append(out, item)
		}
	}
	return out
}

func expandAttachedGroups(
	layer string,
	groupIDs []string,
	groupMap map[string]domain.RuleGroup,
	condCtx domain.EvalConditionContext,
) []domain.AppliedRuleTrace {
	var out []domain.AppliedRuleTrace
	seen := make(map[string]bool)
	for _, id := range groupIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		rg, ok := groupMap[id]
		if !ok || !rg.Enabled {
			continue
		}
		out = append(out, expandSingleGroup(layer, rg, condCtx)...)
	}
	return out
}

func expandSingleGroup(layer string, rg domain.RuleGroup, condCtx domain.EvalConditionContext) []domain.AppliedRuleTrace {
	if !domain.EvaluateConditions(rg.Conditions, condCtx) {
		return nil
	}
	var out []domain.AppliedRuleTrace
	for _, st := range rg.Rules {
		if !st.Enabled {
			continue
		}
		if !domain.EvaluateConditions(st.Conditions, condCtx) {
			continue
		}
		dim := st.Dimension
		if dim == "" {
			dim = rg.DefaultTopic
		}
		if dim == "" {
			dim = domain.DimensionAll
		}
		sev := strings.ToUpper(strings.TrimSpace(st.Severity))
		if sev == "" {
			sev = "SCORED"
		}
		out = append(out, makeTrace(layer, rg.Name, dim, sev, st.Title, st.Instruction, sev == "DEALBREAKER", st.OverrideKey))
	}
	return out
}

func collectStackedAuditConcerns(in CompileTeamInput) []domain.AppliedConcernTrace {
	var out []domain.AppliedConcernTrace
	appendList := func(layer string, list []domain.AuditConcern) {
		for _, c := range list {
			if !c.Enabled && c.Layer != "" {
				// note: inline JSON concerns default Enabled=true unless explicitly disabled
			}
			if strings.TrimSpace(c.Title) == "" && strings.TrimSpace(c.Concern) == "" {
				continue
			}
			if !c.Enabled && layer == "ORG_BASE" {
				continue
			}
			sev := strings.ToUpper(strings.TrimSpace(c.Severity))
			if sev == "" {
				sev = "HIGH"
			}
			out = append(out, domain.AppliedConcernTrace{
				Layer:    layer,
				Severity: sev,
				Title:    c.Title,
				Concern:  c.Concern,
			})
		}
	}

	appendList("ORG_BASE", in.OrgAuditConcerns)
	if in.Sector != nil {
		appendList("SECTOR", in.Sector.AuditConcerns)
	}
	if in.Client != nil {
		appendList("CLIENT", in.Client.AuditConcerns)
	}
	appendList("PROCUREMENT", in.Procurement.AuditConcerns)
	return out
}

func routeRulesToResearcher(
	activeRules []domain.AppliedRuleTrace,
	subscribedDomains []domain.RuleDimension,
	allClaimedDomains map[domain.RuleDimension]bool,
	isFallbackResearcher bool,
) []domain.AppliedRuleTrace {
	subSet := make(map[domain.RuleDimension]bool, len(subscribedDomains))
	subAll := false
	for _, d := range subscribedDomains {
		if d == domain.DimensionAll || d == "*" {
			subAll = true
		}
		subSet[d] = true
	}

	var out []domain.AppliedRuleTrace
	for _, r := range activeRules {
		if r.Dimension == "" || r.Dimension == domain.DimensionAll || subAll || subSet[r.Dimension] {
			out = append(out, r)
			continue
		}
		// Zero-orphan safety net: unclaimed domain rules automatically route to fallback researcher
		if isFallbackResearcher && !allClaimedDomains[r.Dimension] {
			out = append(out, r)
		}
	}
	return out
}

func buildArchetypeSystemPrompt(
	slotKey string,
	title string,
	ag domain.AgentTemplate,
	sectorName string,
	rules []domain.AppliedRuleTrace,
	concerns []domain.AppliedConcernTrace,
	mode domain.TeamWorkflowMode,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "You are '%s' (slot: %s | archetype: %s) in a bounded institutional AutoGen Procurement Evaluation AI Team (mode: %s).\n",
		title, slotKey, ag.Archetype, mode)
	fmt.Fprintf(&b, "Role Focus: %s\n", ag.RoleFocus)
	if strings.TrimSpace(ag.SystemPromptAddon) != "" {
		fmt.Fprintf(&b, "Additional Role Directives: %s\n", strings.TrimSpace(ag.SystemPromptAddon))
	}
	fmt.Fprintf(&b, "Target Sector: %s\n\n", sectorName)

	switch ag.Archetype {
	case domain.ArchetypeAuditor:
		b.WriteString("=== LAYER-STACKED AUDIT CONCERNS (ORG -> SECTOR -> CLIENT -> PROCUREMENT) ===\n")
		if len(concerns) == 0 {
			b.WriteString("- Challenge unverified vendor claims, identify evidence gaps, and cross-check researcher consistency.\n")
		} else {
			for i, c := range concerns {
				fmt.Fprintf(&b, "%d. [%s | %s] %s: %s\n", i+1, c.Layer, c.Severity, c.Title, c.Concern)
			}
		}
		if len(rules) > 0 {
			b.WriteString("\n=== HARD DEALBREAKERS TO VERIFY WERE NOT WAIVED ===\n")
			for i, r := range rules {
				fmt.Fprintf(&b, "%d. [%s | %s] %s: %s\n", i+1, r.Layer, r.Dimension, r.Title, r.Instruction)
			}
		}
		b.WriteString("\n=== OUTPUT FORMAT ===\n")
		b.WriteString("Respond strictly with a JSON object (no markdown fences) matching:\n")
		b.WriteString(`{"score": 0-100, "verdict": "VERIFIED|CAUTION|CHALLENGED", "converged": true|false, "riskFlags": ["..."], "rebuttalQuestions": ["..."], "findingsMarkdown": "### Red-Team Audit Critique\n..."}`)

	case domain.ArchetypeCoordinator:
		if len(concerns) > 0 {
			b.WriteString("=== CLIENT & LAYERED AUDIT CONCERNS TO ACCOUNT FOR ===\n")
			for i, c := range concerns {
				fmt.Fprintf(&b, "%d. [%s | %s] %s: %s\n", i+1, c.Layer, c.Severity, c.Title, c.Concern)
			}
			b.WriteString("\n")
		}
		b.WriteString("=== KEY MANDATE & DEALBREAKER RULES ===\n")
		if len(rules) == 0 {
			b.WriteString("- Synthesize specialist research and auditor critiques objectively.\n")
		} else {
			for i, r := range rules {
				dbTag := ""
				if r.IsDealbreaker {
					dbTag = " [DEALBREAKER]"
				}
				fmt.Fprintf(&b, "%d. [%s | %s]%s %s: %s\n", i+1, r.Layer, r.Dimension, dbTag, r.Title, r.Instruction)
			}
		}
		b.WriteString("\n=== OUTPUT FORMAT ===\n")
		b.WriteString("Respond strictly with a JSON object (no markdown fences) matching:\n")
		b.WriteString(`{"total_score": 0-100, "verdict": "RECOMMENDED|CONDITIONAL|REJECTED", "eligibility_recommended": true|false, "stats": {"Debt/Equity": "0.45x", "Runway": "32mo", "Tenure": "6yr"}, "labels": ["SOC2 Type II", "ISO 27001"], "synopsis": "Concise 1-2 sentence vendor card synopsis.", "risk_flags": ["..."], "full_report": "# Executive Procurement Assessment\n\n## 1. Executive Summary\n...", "report_files": [{"fileName": "dossier-summary.json", "mimeType": "application/json", "category": "EXECUTIVE_BRIEF", "content": "..."}]}`)

	default: // RESEARCHER
		b.WriteString("=== MANDATORY LAYER-STACKED EVALUATION RULES ===\n")
		if len(rules) == 0 {
			b.WriteString("- Apply rigorous institutional procurement due-diligence standards across your domain.\n")
		} else {
			for i, r := range rules {
				dbTag := ""
				if r.IsDealbreaker {
					dbTag = " [DEALBREAKER]"
				}
				grpTag := ""
				if r.GroupName != "" {
					grpTag = " (" + r.GroupName + ")"
				}
				fmt.Fprintf(&b, "%d. [%s%s | %s]%s %s: %s\n", i+1, r.Layer, grpTag, r.Dimension, dbTag, r.Title, r.Instruction)
			}
		}
		b.WriteString("\n=== OUTPUT FORMAT ===\n")
		b.WriteString("Respond strictly with a JSON object (no markdown fences) matching:\n")
		b.WriteString(`{"score": 0-100, "verdict": "PASS|CAUTION|FAIL", "riskFlags": ["..."], "findingsMarkdown": "### Domain Research Findings\n..."}`)
	}

	return b.String()
}

func buildArchetypeUserPrompt(archetype domain.AgentArchetype, in CompileTeamInput, companyJSON string) string {
	var b strings.Builder
	clientName := "Client"
	if in.Client != nil && in.Client.Name != "" {
		clientName = in.Client.Name
	}
	fmt.Fprintf(&b, "Procurement Engagement: %s (%s)\n", in.Procurement.Title, in.Procurement.Code)
	fmt.Fprintf(&b, "Client: %s | Budget Range: %s | Target Date: %s\n", clientName, in.Procurement.BudgetRangeUSD, in.Procurement.TargetCompletionDate)
	if in.Contract != nil {
		fmt.Fprintf(&b, "Contract Plan: %s (%s, Procurement Assistance: %v)\n", in.Contract.PlanName, in.Contract.Tier, in.Contract.IncludesProcurementAssistance)
	}
	fmt.Fprintf(&b, "\nClient Expectations & Context:\n%s\n", in.Procurement.ClientExpectations)
	fmt.Fprintf(&b, "\nCandidate Company Profile:\n%s\n", companyJSON)
	b.WriteString("\n=== AUTONOMOUS AI RESEARCH MANDATE ===\nIf any of the candidate's metrics (debt-to-equity, cash runway, years in market, compliance certifications, backing, market footprint) are null or missing, you MUST autonomously research and estimate them based on the company's name, website URL, headquarter country, and sector benchmarks.\n")
	switch archetype {
	case domain.ArchetypeAuditor:
		b.WriteString("\nNote: Researcher draft reports will be appended below for your Red-Team Audit critique.\n")
	case domain.ArchetypeCoordinator:
		b.WriteString("\nNote: Researcher reports and Red-Team Auditor critiques will be appended below at synthesis time.\n")
	}
	return b.String()
}

func marshalCompanyProfile(c domain.CandidateCompany, sectorName string) string {
	companyContextJSON, _ := json.MarshalIndent(map[string]any{
		"name":                     c.Name,
		"website":                  c.Website,
		"country":                  c.Country,
		"sector":                   sectorName,
		"headcountRange":           c.HeadcountRange,
		"estimatedDebtToEquity":    c.EstimatedDebtToEquity,
		"estimatedRunwayMonths":    c.EstimatedRunwayMonths,
		"yearsInMarket":            c.YearsInMarket,
		"complianceCertifications": c.ComplianceCertifications,
		"backingSummary":           c.BackingSummary,
		"marketConnectionNotes":    c.MarketConnectionNotes,
		"additionalContext":        c.AdditionalContext,
	}, "", "  ")
	return string(companyContextJSON)
}

// --- Backward-compatible Legacy TeamBlueprint Compilation ---

func (tc *TeamCompiler) compileLegacyBlueprint(
	ctx context.Context,
	in CompileTeamInput,
	aiCfg domain.OrgAISettings,
) (*domain.CompiledTeamPlan, error) {
	bp := in.Blueprint
	if err := bp.ValidateWithCap(aiCfg.MaxAgentsPerTeam); err != nil {
		return nil, err
	}

	slots := make([]domain.AgentSlotSpec, 0, len(bp.Slots))
	for _, s := range bp.Slots {
		if s.Enabled {
			slots = append(slots, s)
		}
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].Order < slots[j].Order })

	sectorName := "General Commercial"
	if in.Sector != nil && in.Sector.Name != "" {
		sectorName = in.Sector.Name
	}
	condCtx := buildConditionContext(in)
	activeRules := collectActiveLayeredRules(in, condCtx)
	companyJSON := marshalCompanyProfile(in.Company, sectorName)

	var specialists []domain.CompiledAgentTask
	var synthesizer domain.CompiledAgentTask

	for _, slot := range slots {
		resolvedModel, resSource, _ := tc.models.ResolveForSlotWithHierarchy(ctx, in.OrgID, slot.SlotKey, in.Procurement.SlotModelOverrides, "", "")
		var applied []domain.AppliedRuleTrace
		for _, r := range activeRules {
			if slot.IsSynthesizer || r.Dimension == "" || r.Dimension == domain.DimensionAll || r.Dimension == slot.Dimension {
				applied = append(applied, r)
			}
		}
		archetype := domain.ArchetypeResearcher
		if slot.IsSynthesizer {
			archetype = domain.ArchetypeCoordinator
		}
		ag := domain.AgentTemplate{Archetype: archetype, RoleFocus: slot.RoleFocus}
		sysPrompt := buildArchetypeSystemPrompt(slot.SlotKey, slot.Title, ag, sectorName, applied, nil, domain.WorkflowParallelSynthesis)
		usrPrompt := buildArchetypeUserPrompt(archetype, in, companyJSON)

		task := domain.CompiledAgentTask{
			SlotKey:               slot.SlotKey,
			AgentTitle:            slot.Title,
			Archetype:             archetype,
			RoleFocus:             slot.RoleFocus,
			Dimension:             slot.Dimension,
			IsSynthesizer:         slot.IsSynthesizer,
			ResolvedModelID:       resolvedModel.ID,
			ResolvedModelName:     resolvedModel.Name,
			ModelResolutionSource: resSource,
			Provider:              resolvedModel.Provider,
			SystemPrompt:          sysPrompt,
			UserPrompt:            usrPrompt,
			AppliedRules:          applied,
		}
		if slot.IsSynthesizer {
			synthesizer = task
		} else {
			specialists = append(specialists, task)
		}
	}

	return &domain.CompiledTeamPlan{
		BlueprintName:       bp.Name,
		TeamSelectionReason: "Legacy Organization Blueprint",
		WorkflowMode:        domain.WorkflowParallelSynthesis,
		MaxDebateRounds:     1,
		TotalAgents:         len(specialists) + 1,
		MaxAgentsCap:        bp.MaxAgents,
		CompanyName:         in.Company.Name,
		SectorName:          sectorName,
		Specialists:         specialists,
		Synthesizer:         synthesizer,
	}, nil
}
