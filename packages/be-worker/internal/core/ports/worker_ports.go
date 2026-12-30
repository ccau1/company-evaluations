package ports

import "context"

// BatchProcessorPort is the inbound hexagonal port driven by the worker poller adapter.
type BatchProcessorPort interface {
	ProcessNextBatch(ctx context.Context, workerID string, batchSize int) (int, error)
}
