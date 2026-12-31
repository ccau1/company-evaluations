package services_test

import (
	"context"
	"testing"
	"time"

	"evals.local/server/internal/core/services"
	"evals.local/shared/adapters/outbound/crypto"
	"evals.local/shared/adapters/outbound/datastore"
	"evals.local/shared/adapters/outbound/filestore"
	"evals.local/shared/adapters/outbound/llm"
	"evals.local/shared/adapters/outbound/policyyaml"
	"evals.local/shared/adapters/outbound/sso"
	"evals.local/shared/core/domain"
	sharedsvc "evals.local/shared/core/services"
)

func TestEndToEndSeedRBACScopingAndClientSharePortal(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	store, err := datastore.Open(ctx, ":memory:", tmpDir)
	if err != nil {
		t.Fatalf("open datastore: %v", err)
	}
	defer store.Close()

	files, err := filestore.NewLocalFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	policies, err := policyyaml.NewDefaultLoader()
	if err != nil {
		t.Fatal(err)
	}
	hasher := crypto.NewPBKDF2Hasher()
	signer := crypto.NewHMACSigner("test-secret", 24*time.Hour)
	ssoClient := sso.NewOAuthOIDCClient("http://localhost:8080", "test-secret", nil)
	llmClient := llm.NewMultiProviderLLMClient()

	rbac := sharedsvc.NewRBACEvaluator(policies, store, store)
	models := sharedsvc.NewModelManager(store, llmClient)
	compiler := sharedsvc.NewTeamCompiler(models)

	if err := services.SeedDemoData(ctx, store, hasher, files); err != nil {
		t.Fatalf("seed demo data: %v", err)
	}

	authUC := services.NewAuthUseCase(store, hasher, signer, ssoClient, rbac, true)
	mgmtUC := services.NewManagementUseCase(store, rbac, policies, models, compiler, hasher, files)
	portalUC := services.NewSharePortalUseCase(store, hasher, signer, files)

	// 1.ORG_ADMIN sees both seeded clients (Northstar & BioGenix)
	adminEnv, err := authUC.LoginPassword(ctx, "admin@apex.io", "admin123", "")
	if err != nil {
		t.Fatalf("admin login failed: %v", err)
	}
	adminClients, err := mgmtUC.ListClients(ctx, adminEnv.User, adminEnv.ActiveOrgID)
	if err != nil || len(adminClients) != 2 {
		t.Fatalf("expected ORG_ADMIN to see 2 clients, got %d (err=%v)", len(adminClients), err)
	}

	// 2. CLIENT_MANAGER sees ONLY team/user-assigned client (Northstar), NOT BioGenix
	mgrEnv, err := authUC.LoginPassword(ctx, "manager@apex.io", "manager123", "")
	if err != nil {
		t.Fatalf("manager login failed: %v", err)
	}
	if !mgrEnv.ScopedToClient {
		t.Fatalf("expected CLIENT_MANAGER session to report scopedToClient=true")
	}
	mgrClients, err := mgmtUC.ListClients(ctx, mgrEnv.User, mgrEnv.ActiveOrgID)
	if err != nil || len(mgrClients) != 1 || mgrClients[0].ID != "cli_northstar" {
		t.Fatalf("expected CLIENT_MANAGER to see only cli_northstar, got %+v (err=%v)", mgrClients, err)
	}

	// 3. Password-protected Client Share Portal rejects bad password and unlocks with correct password
	meta, err := portalUC.GetPublicMetadata(ctx, "demo-northstar-2026")
	if err != nil || meta.ProcurementCode != "PRC-2026-NS01" {
		t.Fatalf("unexpected public metadata: %+v (err=%v)", meta, err)
	}
	if _, _, err := portalUC.Unlock(ctx, "demo-northstar-2026", "wrong-pw"); err == nil {
		t.Fatalf("expected wrong share password to fail")
	}
	jwt, room, err := portalUC.Unlock(ctx, "demo-northstar-2026", "northstar")
	if err != nil || jwt == "" || len(room.Files) == 0 {
		t.Fatalf("expected share room unlock with files, got err=%v files=%d", err, len(room.Files))
	}
	if len(room.Companies) != 3 {
		t.Fatalf("expected 3 candidate company summaries in unlocked room, got %d", len(room.Companies))
	}
	_ = domain.ActionClientRead
}

func TestAIGenerateCandidateCompaniesAndModelPresets(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	store, err := datastore.Open(ctx, ":memory:", tmpDir)
	if err != nil {
		t.Fatalf("open datastore: %v", err)
	}
	defer store.Close()

	files, err := filestore.NewLocalFileStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	policies, err := policyyaml.NewDefaultLoader()
	if err != nil {
		t.Fatal(err)
	}
	hasher := crypto.NewPBKDF2Hasher()
	signer := crypto.NewHMACSigner("test-secret", 24*time.Hour)
	ssoClient := sso.NewOAuthOIDCClient("http://localhost:8080", "test-secret", nil)
	llmClient := llm.NewMultiProviderLLMClient()

	rbac := sharedsvc.NewRBACEvaluator(policies, store, store)
	models := sharedsvc.NewModelManager(store, llmClient)
	compiler := sharedsvc.NewTeamCompiler(models)

	if err := services.SeedDemoData(ctx, store, hasher, files); err != nil {
		t.Fatalf("seed demo data: %v", err)
	}

	authUC := services.NewAuthUseCase(store, hasher, signer, ssoClient, rbac, true)
	mgmtUC := services.NewManagementUseCase(store, rbac, policies, models, compiler, hasher, files)

	adminEnv, err := authUC.LoginPassword(ctx, "admin@apex.io", "admin123", "")
	if err != nil {
		t.Fatalf("admin login failed: %v", err)
	}

	// 1. Verify seeded models include Gemini, Grok, and Copilot
	bundle, err := mgmtUC.GetModelsBundle(ctx, adminEnv.User, adminEnv.ActiveOrgID)
	if err != nil {
		t.Fatalf("get models bundle failed: %v", err)
	}
	modelList, ok := bundle["models"].([]domain.ModelConfig)
	if !ok || len(modelList) == 0 {
		t.Fatalf("expected non-empty models list in bundle, got %+v", bundle)
	}
	providersFound := make(map[string]bool)
	for _, m := range modelList {
		providersFound[m.Provider] = true
	}
	for _, expected := range []string{"gemini", "grok", "gemini-cli", "grok-cli", "copilot-cli", "builtin"} {
		if !providersFound[expected] {
			t.Errorf("expected provider %q to be registered in model bundle", expected)
		}
	}

	// 2. Generate Candidate Companies with AI and Auto-Queue Evaluations
	procs, err := store.ListProcurements(ctx, adminEnv.ActiveOrgID, "")
	if err != nil || len(procs) == 0 {
		t.Fatalf("expected seeded procurements, got %v", err)
	}
	targetProc := procs[0]

	generated, err := mgmtUC.GenerateCandidateCompanies(
		ctx,
		adminEnv.User,
		adminEnv.ActiveOrgID,
		targetProc.ID,
		3,
		"Focus on regulated infrastructure with high availability",
		true,
	)
	if err != nil {
		t.Fatalf("generate candidate companies failed: %v", err)
	}
	if len(generated) != 3 {
		t.Fatalf("expected 3 generated companies, got %d", len(generated))
	}
	for _, c := range generated {
		if c.Name == "" || c.ProcurementID != targetProc.ID {
			t.Errorf("invalid candidate company generated: %+v", c)
		}
	}

	// 3. Verify evaluations were queued for processing
	pending, err := store.ClaimPendingEvaluations(ctx, "worker-test", 10, time.Minute, 3)
	if err != nil {
		t.Fatalf("claim pending evaluations failed: %v", err)
	}
	if len(pending) < 3 {
		t.Fatalf("expected at least 3 queued evaluations from generator, got %d", len(pending))
	}

	// 4. Test In-Flight Steer and Regeneration with Extra Requests (Lemon Flow)
	compToSteer := generated[0]
	steeredRun, err := mgmtUC.SteerCompanyEvaluation(ctx, adminEnv.User, adminEnv.ActiveOrgID, targetProc.ID, compToSteer.ID, "Emphasize zero-trust cryptography and multi-region failover")
	if err != nil {
		t.Fatalf("steer company evaluation failed: %v", err)
	}
	if len(steeredRun.SteeringNotes) == 0 || steeredRun.SteeringNotes[0] != "Emphasize zero-trust cryptography and multi-region failover" {
		t.Fatalf("expected steering notes to contain directive, got %+v", steeredRun.SteeringNotes)
	}

	regenRun, err := mgmtUC.RegenerateCompanyEvaluation(ctx, adminEnv.User, adminEnv.ActiveOrgID, targetProc.ID, compToSteer.ID, "Re-evaluate with strict BaFin compliance standards", "")
	if err != nil {
		t.Fatalf("regenerate company evaluation failed: %v", err)
	}
	if regenRun.Status != domain.EvalStatusPending || regenRun.ExtraPrompt != "Re-evaluate with strict BaFin compliance standards" {
		t.Fatalf("expected pending regenerated run with extraPrompt, got %+v", regenRun)
	}

	// 5. Test ChatWithReportAI and Evaluation Ingestion Route with Unified Schema & Files
	reply, _, refs, webSrcs, err := mgmtUC.ChatWithReportAI(ctx, adminEnv.User, adminEnv.ActiveOrgID, targetProc.ID, compToSteer.ID, "Why was this vendor evaluated with these risk metrics?")
	if err != nil || reply == "" || len(refs) == 0 || len(webSrcs) == 0 {
		t.Fatalf("chat with report ai failed: %v, reply=%q, refs=%v, webSrcs=%v", err, reply, refs, webSrcs)
	}

	targetScore := 88
	ingestedRun, err := mgmtUC.IngestEvaluationResult(ctx, adminEnv.User, adminEnv.ActiveOrgID, targetProc.ID, regenRun.ID, domain.EvaluationIngestPayload{
		TotalScore: &targetScore,
		Verdict:    "RECOMMENDED",
		Stats: map[string]string{
			"Debt/Equity": "0.48x",
			"Runway":      "30mo",
			"Tenure":      "6yr",
		},
		Labels:     []string{"SOC2 Type II", "ISO 27001", "PCI-DSS Level 1"},
		Synopsis:   "Autonomous evaluation verified capital adequacy and multi-region SLA.",
		RiskFlags:  []string{"Requires annual SOC2 bridge letter"},
		FullReport: "# Ingested Executive Report\n\nFull evaluation dossier content verified.",
		ReportFiles: []domain.EvaluationReportFile{
			{
				FileName: "evaluation-brief.json",
				MimeType: "application/json",
				Category: "EXECUTIVE_BRIEF",
				Content:  `{"vendor": "VaultCore", "score": 88}`,
			},
		},
	})
	if err != nil {
		t.Fatalf("ingest evaluation result failed: %v", err)
	}
	if ingestedRun.Status != domain.EvalStatusCompleted || *ingestedRun.OverallScore != 88 || ingestedRun.FullReportMarkdown == "" {
		t.Fatalf("expected completed evaluation with 88 score and full report markdown, got %+v", ingestedRun)
	}
}
