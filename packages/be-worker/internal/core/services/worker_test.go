package services_test

import (
	"context"
	"testing"
	"time"

	"evals.local/shared/adapters/outbound/datastore"
	"evals.local/shared/adapters/outbound/filestore"
	"evals.local/shared/adapters/outbound/llm"
	"evals.local/shared/core/domain"
	sharedsvc "evals.local/shared/core/services"
	"evals.local/worker/internal/core/services"
)

func TestWorkerOrchestratorClaimsBatchCompiles4AgentPodAndWritesDossier(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	store, err := datastore.Open(ctx, ":memory:", tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	files, err := filestore.NewLocalFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	llmClient := llm.NewMultiProviderLLMClient()
	models := sharedsvc.NewModelManager(store, llmClient)
	compiler := sharedsvc.NewTeamCompiler(models)
	orch := services.NewEvaluationOrchestrator(store, models, compiler, llmClient, files)

	org := &domain.Organization{ID: "org_test", Name: "Test Org", Slug: "test-org", OwnerID: "usr_1"}
	_ = store.CreateUser(ctx, &domain.User{ID: "usr_1", Email: "u@test.io", Name: "Tester"})
	_ = store.CreateOrganization(ctx, org, domain.OrgRoleAdmin)

	sec := &domain.Sector{
		ID:    "sec_1",
		OrgID: org.ID,
		Name:  "FinTech",
		Slug:  "fintech",
		Parameters: domain.SectorParameters{
			RequiredComplianceLevel: "SOC2 Type II",
			AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001"},
			MaxDebtToEquity:         1.2,
			MinRunwayMonths:         18,
		},
	}
	_ = store.UpsertSector(ctx, sec)

	cli := &domain.Client{ID: "cli_1", OrgID: org.ID, Name: "Bank Alpha"}
	_ = store.CreateClient(ctx, cli)

	proc := &domain.Procurement{
		ID:                 "prc_1",
		OrgID:              org.ID,
		ClientID:           cli.ID,
		Title:              "Core Custody RFP",
		Code:               "PRC-01",
		DefaultSectorID:    sec.ID,
		ClientExpectations: "Zero downtime SLA and SOC2 Type II.",
	}
	_ = store.CreateProcurement(ctx, proc)

	dte := 0.5
	rw := 30
	yr := 6
	comp := &domain.CandidateCompany{
		ID:                       "cmp_1",
		OrgID:                    org.ID,
		ProcurementID:            proc.ID,
		SectorID:                 sec.ID,
		Name:                     "Aegis Custody",
		EstimatedDebtToEquity:    &dte,
		EstimatedRunwayMonths:    &rw,
		YearsInMarket:            &yr,
		ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001"},
		BackingSummary:           "Series C ($90M)",
	}
	_ = store.CreateCandidateCompany(ctx, comp)

	ev := &domain.EvaluationRun{
		ID:            "evl_1",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		CompanyID:     comp.ID,
		Status:        domain.EvalStatusPending,
	}
	_ = store.CreateEvaluationRun(ctx, ev)

	processed, err := orch.ProcessNextBatch(ctx, "worker-pod-alpha", 3)
	if err != nil || processed != 1 {
		t.Fatalf("expected 1 processed evaluation, got %d (err=%v)", processed, err)
	}

	completed, err := store.EvaluationRunByID(ctx, org.ID, ev.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != domain.EvalStatusCompleted || completed.OverallScore == nil {
		t.Fatalf("expected COMPLETED evaluation with score, got %+v", completed)
	}
	if len(completed.AgentRuns) != 5 {
		t.Fatalf("expected default 5-agent AutoGen team runs (3 researchers + 1 auditor + 1 coordinator), got %d", len(completed.AgentRuns))
	}
	if completed.ReportFileID == "" {
		t.Fatalf("expected worker to generate and attach Markdown evaluation dossier file")
	}

	// Test 2: BOUNDED_DEBATE multi-round AutoGen loop (Runway < 18 triggers Round 1 Auditor challenge -> Round 2 rebuttal & convergence)
	shortRw := 12
	comp2 := &domain.CandidateCompany{
		ID:                       "cmp_2",
		OrgID:                    org.ID,
		ProcurementID:            proc.ID,
		SectorID:                 sec.ID,
		Name:                     "EarlyLedger Labs",
		EstimatedDebtToEquity:    &dte,
		EstimatedRunwayMonths:    &shortRw,
		YearsInMarket:            &yr,
		ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001"},
	}
	_ = store.CreateCandidateCompany(ctx, comp2)

	evDebate := &domain.EvaluationRun{
		ID:                      "evl_debate",
		OrgID:                   org.ID,
		ProcurementID:           proc.ID,
		CompanyID:               comp2.ID,
		RequestedTeamTemplateID: "tt_regulated_debate_" + org.ID,
		Status:                  domain.EvalStatusPending,
	}
	_ = store.CreateEvaluationRun(ctx, evDebate)

	if processed, err := orch.ProcessNextBatch(ctx, "worker-pod-beta", 3); err != nil || processed != 1 {
		t.Fatalf("expected 1 debate evaluation processed, got %d (err=%v)", processed, err)
	}
	debateDone, err := store.EvaluationRunByID(ctx, org.ID, evDebate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if debateDone.Status != domain.EvalStatusCompleted || debateDone.DebateRoundsExecuted != 2 {
		t.Fatalf("expected COMPLETED bounded debate in 2 rounds, got status=%s rounds=%d", debateDone.Status, debateDone.DebateRoundsExecuted)
	}

	// Test 3: Autonomous AI Company Research & Stat Discovery (Intake with only Name, Website, Country)
	compBare := &domain.CandidateCompany{
		ID:            "cmp_bare_1",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		SectorID:      sec.ID,
		Name:          "CloudScale Cryptography",
		Website:       "https://cloudscale.io",
		Country:       "US",
	}
	if err := store.CreateCandidateCompany(ctx, compBare); err != nil {
		t.Fatal(err)
	}
	evBare := &domain.EvaluationRun{
		ID:            "evl_bare_1",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		CompanyID:     compBare.ID,
		Status:        domain.EvalStatusPending,
	}
	_ = store.CreateEvaluationRun(ctx, evBare)

	if processed, err := orch.ProcessNextBatch(ctx, "worker-pod-gamma", 3); err != nil || processed != 1 {
		t.Fatalf("expected 1 bare company evaluation processed, got %d (err=%v)", processed, err)
	}

	enrichedComp, err := store.CandidateCompanyByID(ctx, org.ID, compBare.ID)
	if err != nil {
		t.Fatal(err)
	}
	if enrichedComp.EstimatedDebtToEquity == nil {
		t.Errorf("expected AI to discover and populate EstimatedDebtToEquity")
	}
	if enrichedComp.EstimatedRunwayMonths == nil {
		t.Errorf("expected AI to discover and populate EstimatedRunwayMonths")
	}
	if enrichedComp.YearsInMarket == nil {
		t.Errorf("expected AI to discover and populate YearsInMarket")
	}
	if len(enrichedComp.ComplianceCertifications) == 0 {
		t.Errorf("expected AI to discover and populate ComplianceCertifications")
	}
	if enrichedComp.BackingSummary == "" {
		t.Errorf("expected AI to discover and populate BackingSummary")
	}
	if enrichedComp.LatestScore == nil || *enrichedComp.LatestScore <= 0 {
		t.Errorf("expected populated latest_score on company record")
	}

	// Test 4: Autonomous Sector Classification from User's Multiline Product Description
	paymentsSec := &domain.Sector{
		ID:          "sec_payments_" + org.ID,
		OrgID:       org.ID,
		Name:        "Payments & Real-Time Settlement Rails",
		Slug:        "payments-settlement",
		Description: "Payment gateways, card issuing, ISO 20022 messaging, and real-time settlement networks.",
	}
	_ = store.UpsertSector(ctx, paymentsSec)

	compUnclassified := &domain.CandidateCompany{
		ID:                "cmp_unclass_1",
		OrgID:             org.ID,
		ProcurementID:     proc.ID,
		Name:              "Stripe Global Gateway",
		Country:           "US",
		Website:           "https://stripe.com",
		AdditionalContext: "We are procuring their real-time card checkout payment gateway and SEPA instant settlement API for our EU marketplace.",
	}
	if err := store.CreateCandidateCompany(ctx, compUnclassified); err != nil {
		t.Fatal(err)
	}

	evUnclass := &domain.EvaluationRun{
		ID:            "evl_unclass_1",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		CompanyID:     compUnclassified.ID,
		Status:        domain.EvalStatusPending,
	}
	_ = store.CreateEvaluationRun(ctx, evUnclass)

	if processed, err := orch.ProcessNextBatch(ctx, "worker-pod-delta", 3); err != nil || processed != 1 {
		t.Fatalf("expected 1 unclassified evaluation processed, got %d (err=%v)", processed, err)
	}

	classifiedComp, err := store.CandidateCompanyByID(ctx, org.ID, compUnclassified.ID)
	if err != nil {
		t.Fatal(err)
	}
	if classifiedComp.SectorID != paymentsSec.ID || classifiedComp.SectorName != paymentsSec.Name {
		t.Fatalf("expected AI to classify into payments sector %s, got sectorID=%s sectorName=%s", paymentsSec.Name, classifiedComp.SectorID, classifiedComp.SectorName)
	}
	_ = time.Second
}
