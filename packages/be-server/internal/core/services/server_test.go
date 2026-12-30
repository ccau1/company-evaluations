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
