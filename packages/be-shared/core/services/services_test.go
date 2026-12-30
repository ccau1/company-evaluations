package services_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"evals.local/shared/adapters/outbound/datastore"
	"evals.local/shared/adapters/outbound/llm"
	"evals.local/shared/adapters/outbound/policyyaml"
	"evals.local/shared/core/domain"
	"evals.local/shared/core/services"
)

func TestRBACClientManagerScopingAndDenyOverride(t *testing.T) {
	ctx := context.Background()
	st, err := datastore.Open(ctx, ":memory:", "")
	if err != nil {
		t.Fatalf("open sqlite memory: %v", err)
	}
	defer st.Close()

	loader, err := policyyaml.NewDefaultLoader()
	if err != nil {
		t.Fatalf("load role-policies.yml: %v", err)
	}
	eval := services.NewRBACEvaluator(loader, st, st)

	admin := &domain.User{Email: "admin@acme.io", Name: "Admin", GlobalRole: domain.GlobalRoleUser}
	mgr := &domain.User{Email: "mgr@acme.io", Name: "Client Mgr", GlobalRole: domain.GlobalRoleUser}
	if err := st.CreateUser(ctx, admin); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateUser(ctx, mgr); err != nil {
		t.Fatal(err)
	}

	org := &domain.Organization{Name: "Acme Advisory", Slug: "acme", OwnerID: admin.ID}
	if err := st.CreateOrganization(ctx, org, domain.OrgRoleAdmin); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertOrgMember(ctx, org.ID, mgr.ID, domain.OrgRoleClientManager); err != nil {
		t.Fatal(err)
	}

	teamAlpha := &domain.Team{OrgID: org.ID, Name: "FinTech Deal Desk", MemberIDs: []string{mgr.ID}}
	if err := st.CreateTeam(ctx, teamAlpha); err != nil {
		t.Fatal(err)
	}

	assignedClient := &domain.Client{OrgID: org.ID, Name: "Assigned via Team", AssignedTeamIDs: []string{teamAlpha.ID}}
	unassignedClient := &domain.Client{OrgID: org.ID, Name: "Other Team Client"}
	_ = st.CreateClient(ctx, assignedClient)
	_ = st.CreateClient(ctx, unassignedClient)

	dec, err := eval.Evaluate(ctx, mgr, org.ID, domain.ActionClientRead)
	if err != nil || !dec.Allowed || !dec.ScopedToAssignment {
		t.Fatalf("expected scoped allow for CLIENT_MANAGER, got %+v (err=%v)", dec, err)
	}

	if ok, _ := eval.CanAccessClient(ctx, mgr, dec, assignedClient); !ok {
		t.Fatalf("expected CLIENT_MANAGER to access team-assigned client")
	}
	if ok, _ := eval.CanAccessClient(ctx, mgr, dec, unassignedClient); ok {
		t.Fatalf("expected CLIENT_MANAGER NOT to access unassigned client")
	}

	// Explicit Deny in YAML policy: CLIENT_MANAGER cannot manage models
	modelDec, _ := eval.Evaluate(ctx, mgr, org.ID, domain.ActionModelManage)
	if modelDec.Allowed {
		t.Fatalf("expected CLIENT_MANAGER to be denied eval:model:manage")
	}

	// Per-user Deny override beats ORG_ADMIN Allow
	_ = st.UpsertUserPermissionOverride(ctx, &domain.UserPermissionOverride{
		UserID: admin.ID,
		OrgID:  org.ID,
		Action: domain.ActionClientDelete,
		Effect: domain.EffectDeny,
	})
	delDec, _ := eval.Evaluate(ctx, admin, org.ID, domain.ActionClientDelete)
	if delDec.Allowed {
		t.Fatalf("expected explicit user Deny override to block ORG_ADMIN client delete")
	}
}

func TestTeamCompilerGuardrailAndMultiPodClaim(t *testing.T) {
	ctx := context.Background()
	st, err := datastore.Open(ctx, ":memory:", "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Anti-sprawl guardrail: blueprint with >5 agents must fail validation
	tooLarge := domain.DefaultTeamBlueprint("org_1")
	tooLarge.MaxAgents = 10
	if err := tooLarge.Validate(); err == nil {
		t.Fatalf("expected blueprint validation to reject 10-agent team")
	}

	mm := services.NewModelManager(st, llm.NewMultiProviderLLMClient())
	tc := services.NewTeamCompiler(mm)

	dte := 0.85
	runway := 24
	plan, err := tc.Compile(ctx, services.CompileTeamInput{
		OrgID:     "org_1",
		Blueprint: domain.DefaultTeamBlueprint("org_1"),
		BaseRules: []domain.BaseRule{
			{ID: "b1", OrgID: "org_1", Title: "Cite Evidence", Instruction: "Cite concrete metrics.", Dimension: domain.DimensionAll, Enabled: true},
		},
		Sector: &domain.Sector{
			ID:   "sec_fin",
			Name: "FinTech Infrastructure",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + PCI-DSS",
				AllowedCertifications:   []string{"SOC2 Type II", "PCI-DSS", "ISO 27001"},
				MaxDebtToEquity:         1.2,
				MinRunwayMonths:         18,
			},
			Rules: []domain.SectorRule{
				{ID: "sr1", Dimension: domain.DimensionComplianceSecurity, Title: "Zero Unencrypted PII", Instruction: "Require KMS encryption.", IsDealbreaker: true},
			},
		},
		Procurement: domain.Procurement{
			ID:                 "prc_1",
			Title:              "Core Ledger Vendor Selection",
			Code:               "PRC-2026-01",
			ClientExpectations: "Must deploy in EU-Central within 90 days.",
			Rules: []domain.ProcurementRule{
				{ID: "pr1", Dimension: domain.DimensionMarketBacking, Title: "EU Banking References", Instruction: "At least 2 Tier-1 EU references.", Priority: "MUST_HAVE"},
			},
		},
		Company: domain.CandidateCompany{
			ID:                       "cmp_1",
			Name:                     "VaultCore Systems",
			EstimatedDebtToEquity:    &dte,
			EstimatedRunwayMonths:    &runway,
			ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001"},
		},
	})
	if err != nil {
		t.Fatalf("compile team failed: %v", err)
	}
	if plan.TotalAgents != 4 || len(plan.Specialists) != 3 {
		t.Fatalf("expected 4 total agents (3 specialists + 1 synthesizer), got %d", plan.TotalAgents)
	}

	// Verify queue batch claiming (~3) marks IN_PROGRESS and prevents double-claim by pod-2
	for i := 0; i < 4; i++ {
		_ = st.CreateEvaluationRun(ctx, &domain.EvaluationRun{
			OrgID:         "org_1",
			ProcurementID: "prc_1",
			CompanyID:     "cmp_1",
		})
	}
	pod1Batch, err := st.ClaimPendingEvaluations(ctx, "worker-pod-1", 3, 2*time.Minute, 3)
	if err != nil || len(pod1Batch) != 3 {
		t.Fatalf("expected pod 1 to claim 3 evaluations, got %d (err=%v)", len(pod1Batch), err)
	}
	pod2Batch, err := st.ClaimPendingEvaluations(ctx, "worker-pod-2", 3, 2*time.Minute, 3)
	if err != nil || len(pod2Batch) != 1 {
		t.Fatalf("expected pod 2 to claim remaining 1 evaluation, got %d (err=%v)", len(pod2Batch), err)
	}
}

func TestComposableAutoGenTeamConditionalRuleGroupsAndStackedAuditConcerns(t *testing.T) {
	ctx := context.Background()
	st, err := datastore.Open(ctx, ":memory:", "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	mm := services.NewModelManager(st, llm.NewMultiProviderLLMClient())
	tc := services.NewTeamCompiler(mm)

	orgID := "org_comp"
	agents := domain.DefaultAgentTemplates(orgID)
	teams := domain.DefaultTeamTemplates(orgID)

	// Rule Group with Group condition (country != US) and Rule condition (contractTier == ENTERPRISE_EXECUTION)
	rg := domain.RuleGroup{
		ID:           "rg_sov",
		OrgID:        orgID,
		Name:         "Sovereign Data Group",
		LayerScope:   "REUSABLE",
		DefaultTopic: domain.DimensionComplianceSecurity,
		Enabled:      true,
		Conditions: []domain.ConditionClause{
			{Field: "company.country", Operator: "NOT_IN", Values: []string{"US"}},
		},
		Rules: []domain.RuleStatement{
			{ID: "r1", Title: "Regional Residency", Instruction: "Pin data in EU.", Dimension: domain.DimensionComplianceSecurity, Severity: "MUST_HAVE", Enabled: true},
			{
				ID: "r2", Title: "Enterprise BYOK", Instruction: "Provide BYOK KMS.", Dimension: domain.DimensionComplianceSecurity, Severity: "DEALBREAKER", Enabled: true,
				Conditions: []domain.ConditionClause{{Field: "contractTier", Operator: "IN", Values: []string{"ENTERPRISE_EXECUTION"}}},
			},
		},
	}

	sec := &domain.Sector{
		ID:                    "sec_fin",
		OrgID:                 orgID,
		Name:                  "FinTech",
		Slug:                  "fintech",
		AttachedRuleGroupIDs:  []string{"rg_sov"},
		DefaultTeamTemplateID: "tt_standard_audit_" + orgID,
		TeamBindings: []domain.SectorTeamBinding{
			{
				ID:             "bind_ent",
				Label:          "Enterprise Deep Debate",
				TeamTemplateID: "tt_regulated_debate_" + orgID,
				Priority:       1,
				Conditions:     []domain.ConditionClause{{Field: "contractTier", Operator: "IN", Values: []string{"ENTERPRISE_EXECUTION"}}},
			},
		},
		AuditConcerns: []domain.AuditConcern{
			{ID: "sac1", Title: "Sector BaaS Concern", Concern: "Check fourth-party bank risk.", Severity: "CRITICAL", Enabled: true},
		},
	}

	cli := &domain.Client{
		ID:    "cli_1",
		OrgID: orgID,
		Name:  "Northstar",
		Rules: []domain.ClientRule{
			{ID: "cr1", Dimension: "custom_esg_domain", Severity: "MUST_HAVE", Title: "Client ESG Rule", Instruction: "Must report Scope 2 emissions."},
		},
		AuditConcerns: []domain.AuditConcern{
			{ID: "cac1", Title: "Client Lock-In Concern", Concern: "Verify open ledger export API.", Severity: "HIGH", Enabled: true},
		},
	}

	plan, err := tc.Compile(ctx, services.CompileTeamInput{
		OrgID:          orgID,
		OrgAISettings:  domain.OrgAISettings{MaxAgentsPerTeam: 5, MaxDebateRounds: 5},
		AgentTemplates: agents,
		TeamTemplates:  teams,
		RuleGroups:     []domain.RuleGroup{rg},
		OrgAuditConcerns: []domain.AuditConcern{
			{ID: "oac1", Title: "Org Self-Attest Concern", Concern: "Reject unverified marketing claims.", Severity: "CRITICAL", Enabled: true},
		},
		Sector:   sec,
		Client:   cli,
		Contract: &domain.ContractPlan{Tier: domain.ContractTierEnterpriseExecution, Status: "ACTIVE"},
		Procurement: domain.Procurement{
			ID:     "prc_1",
			Code:   "PRC-01",
			Title:  "Core Banking RFP",
			AuditConcerns: []domain.AuditConcern{
				{ID: "pac1", Title: "Procurement Support SLA Concern", Concern: "Verify in-house L3 support.", Severity: "HIGH", Enabled: true},
			},
		},
		Company: domain.CandidateCompany{
			Name:    "EuroVault GmbH",
			Country: "DE",
		},
	})
	if err != nil {
		t.Fatalf("compile composable team failed: %v", err)
	}
	if plan.WorkflowMode != domain.WorkflowBoundedDebate {
		t.Fatalf("expected conditional Enterprise binding to select BOUNDED_DEBATE team, got %s", plan.WorkflowMode)
	}
	if len(plan.Auditors) != 1 || len(plan.Auditors[0].AppliedConcerns) != 4 {
		t.Fatalf("expected 1 Auditor receiving all 4 stacked layers of Audit Concerns (ORG, SECTOR, CLIENT, PROCUREMENT), got %+v", plan.Auditors)
	}
	// Verify zero-orphan fallback routed custom_esg_domain Client rule + conditional Sovereign Data Group rules to Security fallback researcher
	foundBYOK, foundOrphanESG := false, false
	for _, sp := range plan.Specialists {
		for _, ar := range sp.AppliedRules {
			if ar.Title == "Enterprise BYOK" {
				foundBYOK = true
			}
			if ar.Title == "Client ESG Rule" {
				foundOrphanESG = true
			}
		}
	}
	if !foundBYOK || !foundOrphanESG {
		t.Fatalf("expected conditional group/rule (foundBYOK=%v) and zero-orphan client rule (foundOrphanESG=%v) to be routed", foundBYOK, foundOrphanESG)
	}
}

func TestJevSystemOneDecisionGateAndThinkingEffortOptimization(t *testing.T) {
	ctx := context.Background()
	st, err := datastore.Open(ctx, ":memory:", "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	llmClient := llm.NewMultiProviderLLMClient()
	mm := services.NewModelManager(st, llmClient)
	tc := services.NewTeamCompiler(mm)

	orgID := "org_jev"
	runway := 4 // Fails sector minimum 18 months dealbreaker
	dte := 2.9  // Fails sector max 1.2x debt-to-equity

	plan, err := tc.Compile(ctx, services.CompileTeamInput{
		OrgID:                   orgID,
		OrgAISettings:           domain.OrgAISettings{MaxAgentsPerTeam: 5, MaxDebateRounds: 5},
		RequestedTeamTemplateID: "tt_jev_hybrid_" + orgID,
		AgentTemplates:          domain.DefaultAgentTemplates(orgID),
		TeamTemplates:           domain.DefaultTeamTemplates(orgID),
		Sector: &domain.Sector{
			ID:   "sec_bank",
			Name: "Core Banking",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "PCI-DSS",
				AllowedCertifications:   []string{"PCI-DSS", "SOC2 Type II"},
				MaxDebtToEquity:         1.2,
				MinRunwayMonths:         18,
			},
			Rules: []domain.SectorRule{
				{
					ID:            "sr_pci",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Mandatory PCI-DSS Attestation",
					Instruction:   "Vendor must hold PCI-DSS certification.",
					IsDealbreaker: true,
				},
			},
		},
		Procurement: domain.Procurement{
			ID:    "prc_jev",
			Code:  "PRC-JEV-01",
			Title: "Payment Gateway Evaluation",
		},
		Company: domain.CandidateCompany{
			ID:                       "cmp_risky",
			Name:                     "ThinRunway Pay",
			EstimatedRunwayMonths:    &runway,
			EstimatedDebtToEquity:    &dte,
			ComplianceCertifications: []string{"ISO 27001"}, // Missing PCI-DSS
		},
	})
	if err != nil {
		t.Fatalf("compile jev hybrid team failed: %v", err)
	}

	if !plan.EnableGateShortCircuit || len(plan.Gates) != 1 {
		t.Fatalf("expected 1 Stage-0 DECISION_GATE with EnableGateShortCircuit=true, got gates=%d shortCircuit=%v",
			len(plan.Gates), plan.EnableGateShortCircuit)
	}
	gate := plan.Gates[0]
	if gate.ResolvedModelID != "__builtin_jev_system1__" || gate.ResolvedReasoningEffort != "none" || gate.ResolvedCostTier != "system1_probability" {
		t.Fatalf("unexpected gate model/thinking/cost resolution: %+v", gate)
	}
	if len(plan.Auditors) != 1 || plan.Auditors[0].ResolvedReasoningEffort != "high" {
		t.Fatalf("expected Red-Team Auditor to resolve high reasoning effort, got %+v", plan.Auditors)
	}
	if len(plan.Specialists) < 1 || plan.Specialists[0].ResolvedReasoningEffort != "low" {
		t.Fatalf("expected Researchers to resolve low reasoning effort, got %+v", plan.Specialists)
	}

	// Execute Built-in Jev System-1 Probability Engine on the risky vendor and verify calibrated FAIL verdict
	jevModel := services.BuiltinJevProbabilityModel()
	resp, err := llmClient.Chat(ctx, jevModel, []domain.ChatMessage{
		{Role: "system", Content: gate.SystemPrompt},
		{Role: "user", Content: gate.UserPrompt},
	})
	if err != nil {
		t.Fatalf("builtin jev system-1 execution failed: %v", err)
	}
	if !strings.Contains(resp.Content, `"verdict":"FAIL"`) && !strings.Contains(resp.Content, `"verdict": "FAIL"`) {
		t.Fatalf("expected Jev System-1 probability gate to flag dealbreaker FAIL on risky vendor, got: %s", resp.Content)
	}
}

func TestStandardizedOutputAndPDFReportGeneration(t *testing.T) {
	dte := 0.42
	runway := 36
	years := 7
	comp := &domain.CandidateCompany{
		ID:                       "cmp_vc",
		Name:                     "VaultCore Ledger Systems",
		Country:                  "Germany",
		EstimatedDebtToEquity:    &dte,
		EstimatedRunwayMonths:    &runway,
		YearsInMarket:            &years,
		ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001", "PCI-DSS"},
		BackingSummary:           "Series C cash-flow positive European payment ledger.",
	}
	std := services.NormalizeStandardizedOutput(nil, comp, nil, 87, "RECOMMENDED", "Strong institutional fit for EU banking.")
	if std.TotalScore != 87 || len(std.Stats) < 3 || len(std.Labels) < 3 || std.Synopsis == "" {
		t.Fatalf("expected populated dynamic standardized output, got: %+v", std)
	}

	sc := 87
	pdf := services.BuildEvaluationReportPDF(services.EvaluationReportPDFInput{
		OrgName:            "Apex Procurement Advisory",
		WorkerID:           "worker-pod-1",
		Procurement:        &domain.Procurement{Title: "Core Ledger RFP", Code: "PRC-2026-NS01"},
		Company:            comp,
		OverallScore:       sc,
		Verdict:            "RECOMMENDED",
		Eligible:           true,
		ExecutiveSummary:   "Strong institutional fit for EU banking.",
		StandardizedOutput: std,
		RiskFlags:          []string{"Verify multi-region failover SLA"},
		SynthesizerRun: domain.EvaluationAgentRun{
			AgentTitle:       "Lead Procurement Coordinator",
			Archetype:        domain.ArchetypeCoordinator,
			IsSynthesizer:    true,
			Score:            &sc,
			Verdict:          "RECOMMENDED",
			FindingsMarkdown: "### Assessment\n- Meets all mandatory thresholds.",
		},
	})
	if len(pdf) < 512 || !strings.HasPrefix(string(pdf), "%PDF-1.4") || !strings.Contains(string(pdf), "xref") || !strings.Contains(string(pdf), "%%EOF") {
		t.Fatalf("expected valid PDF 1.4 binary with xref and EOF trailer, got %d bytes", len(pdf))
	}
	if !strings.Contains(string(pdf), "VaultCore Ledger Systems") || !strings.Contains(string(pdf), "87 / 100") {
		t.Fatalf("expected PDF stream to contain company name and standardized score")
	}
}
