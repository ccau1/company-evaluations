package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"evals.local/shared/adapters/outbound/datastore"
	"evals.local/shared/adapters/outbound/filestore"
	"evals.local/shared/adapters/outbound/llm"
	sharedsvc "evals.local/shared/core/services"
	"evals.local/worker/internal/adapters/inbound/poller"
	"evals.local/worker/internal/core/services"
)

func envOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// In AWS EKS / Kubernetes, os.Hostname() (or POD_NAME via Downward API) is the application pod name.
	host := envOr("POD_NAME", "")
	if host == "" {
		host, _ = os.Hostname()
	}
	if host == "" {
		host = "worker"
	}
	workerID := envOr("WORKER_ID", host)
	dataDir := envOr("DATA_DIR", "./data")
	dbURL := os.Getenv("DATABASE_URL")
	healthAddr := envOr("WORKER_HEALTH_ADDR", ":8081")

	batchSize, err := strconv.Atoi(envOr("WORKER_BATCH_SIZE", "3"))
	if err != nil || batchSize <= 0 {
		batchSize = 3
	}
	pollSec, err := strconv.Atoi(envOr("WORKER_POLL_SECONDS", "3"))
	if err != nil || pollSec <= 0 {
		pollSec = 3
	}

	store, err := datastore.Open(ctx, dbURL, dataDir)
	if err != nil {
		log.Fatalf("worker failed to open datastore: %v", err)
	}
	defer store.Close()

	files, err := filestore.NewLocalFileStore(filepath.Join(dataDir, "uploads"))
	if err != nil {
		log.Fatalf("worker failed to init file storage: %v", err)
	}

	llmClient := llm.NewMultiProviderLLMClient()
	modelMgr := sharedsvc.NewModelManager(store, llmClient)
	teamCompiler := sharedsvc.NewTeamCompiler(modelMgr)

	orchestrator := services.NewEvaluationOrchestrator(store, modelMgr, teamCompiler, llmClient, files)
	workerPoller := poller.NewWorkerPoller(workerID, batchSize, time.Duration(pollSec)*time.Second, orchestrator)

	healthSrv := &http.Server{
		Addr:              healthAddr,
		Handler:           workerPoller.HealthHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Printf("worker health probe listening on %s", healthAddr)
		if err := healthSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("worker health probe stopped: %v", err)
		}
	}()

	workerPoller.Run(ctx)

	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = healthSrv.Shutdown(shutCtx)
}
