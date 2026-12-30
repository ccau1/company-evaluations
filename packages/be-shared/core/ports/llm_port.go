package ports

import (
	"context"

	"evals.local/shared/core/domain"
)

type LLMClientPort interface {
	Chat(ctx context.Context, model domain.ModelConfig, messages []domain.ChatMessage) (*domain.LLMResponse, error)
	TestConnection(ctx context.Context, model domain.ModelConfig) domain.ConnectionTestResult
}
