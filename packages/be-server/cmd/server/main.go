package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"evals.local/server/internal/adapters/inbound/httpapi"
	"evals.local/server/internal/core/services"
	"evals.local/shared/adapters/outbound/crypto"
	"evals.local/shared/adapters/outbound/datastore"
	"evals.local/shared/adapters/outbound/filestore"
	"evals.local/shared/adapters/outbound/llm"
	"evals.local/shared/adapters/outbound/policyyaml"
	"evals.local/shared/adapters/outbound/sso"
	sharedsvc "evals.local/shared/core/services"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := envOr("ADDR", ":8080")
	dataDir := envOr("DATA_DIR", "./data")
	dbURL := os.Getenv("DATABASE_URL")
	jwtSecret := envOr("JWT_SECRET", "evals-dev-jwt-secret-change-in-production")
	publicServerURL := envOr("PUBLIC_SERVER_URL", "http://localhost:8080")
	adminBaseURL := envOr("ADMIN_BASE_URL", "http://localhost:5173")
	localAuthEnabled := !strings.EqualFold(os.Getenv("OAUTH_LOCAL_ENABLED"), "false")

	store, err := datastore.Open(ctx, dbURL, dataDir)
	if err != nil {
		log.Fatalf("failed to open datastore: %v", err)
	}
	defer store.Close()
	log.Printf("datastore ready (backend=%s)", store.BackendName())

	files, err := filestore.NewLocalFileStore(filepath.Join(dataDir, "uploads"))
	if err != nil {
		log.Fatalf("failed to init file storage: %v", err)
	}

	policyLoader, err := policyyaml.NewDefaultLoader()
	if err != nil {
		log.Fatalf("failed to load RBAC policies: %v", err)
	}

	hasher := crypto.NewPBKDF2Hasher()
	signer := crypto.NewHMACSigner(jwtSecret, 7*24*time.Hour)
	ssoClient := sso.NewOAuthOIDCClient(publicServerURL, jwtSecret, sso.ProvidersFromEnv())
	llmClient := llm.NewMultiProviderLLMClient()

	rbacEval := sharedsvc.NewRBACEvaluator(policyLoader, store, store)
	modelMgr := sharedsvc.NewModelManager(store, llmClient)
	teamCompiler := sharedsvc.NewTeamCompiler(modelMgr)

	if err := services.SeedDemoData(ctx, store, hasher, files); err != nil {
		log.Printf("warning: demo seed skipped or failed: %v", err)
	}

	authUC := services.NewAuthUseCase(store, hasher, signer, ssoClient, rbacEval, localAuthEnabled)
	mgmtUC := services.NewManagementUseCase(store, rbacEval, policyLoader, modelMgr, teamCompiler, hasher, files)
	portalUC := services.NewSharePortalUseCase(store, hasher, signer, files)

	handler := httpapi.NewRouter(authUC, mgmtUC, portalUC, adminBaseURL)
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("evals-server listening on %s (admin=%s)", addr, adminBaseURL)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}
