package poller

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync/atomic"
	"time"

	"evals.local/worker/internal/core/ports"
)

type WorkerPoller struct {
	workerID     string
	batchSize    int
	pollInterval time.Duration
	processor    ports.BatchProcessorPort
	processedCnt atomic.Int64
}

func NewWorkerPoller(
	workerID string,
	batchSize int,
	pollInterval time.Duration,
	processor ports.BatchProcessorPort,
) *WorkerPoller {
	if batchSize <= 0 {
		batchSize = 3
	}
	if pollInterval <= 0 {
		pollInterval = 3 * time.Second
	}
	return &WorkerPoller{
		workerID:     workerID,
		batchSize:    batchSize,
		pollInterval: pollInterval,
		processor:    processor,
	}
}

func (p *WorkerPoller) HealthHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":                   true,
			"service":              "evals-worker",
			"workerId":             p.workerID,
			"batchSize":            p.batchSize,
			"processedEvaluations": p.processedCnt.Load(),
		})
	})
	return mux
}

func (p *WorkerPoller) Run(ctx context.Context) {
	log.Printf("evals-worker pod %q started (batch_size=%d, poll_interval=%s)", p.workerID, p.batchSize, p.pollInterval)

	// Drain immediately on startup before waiting for first tick
	p.drainAvailable(ctx)

	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Printf("evals-worker pod %q shutting down gracefully", p.workerID)
			return
		case <-ticker.C:
			p.drainAvailable(ctx)
		}
	}
}

func (p *WorkerPoller) drainAvailable(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}
		n, err := p.processor.ProcessNextBatch(ctx, p.workerID, p.batchSize)
		if err != nil {
			log.Printf("[%s] batch poll error: %v", p.workerID, err)
			return
		}
		if n == 0 {
			return
		}
		p.processedCnt.Add(int64(n))
	}
}
