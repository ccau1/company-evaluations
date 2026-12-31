package domain

import (
	"strings"
	"time"
)

// Ported from lemon's ModelRegistry & Provider catalog into Go Hexagonal Domain.

type ProviderCategory string

const (
	ProviderCategoryBuiltin  ProviderCategory = "builtin"
	ProviderCategoryDecision ProviderCategory = "decision"
	ProviderCategoryAPI      ProviderCategory = "api"
	ProviderCategoryCLI      ProviderCategory = "cli"
)

type ProviderDefinition struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Category        ProviderCategory `json:"category"`
	DefaultBaseURL  string           `json:"defaultBaseUrl,omitempty"`
	DefaultCommand  string           `json:"defaultCommand,omitempty"`
	SupportedModels []string         `json:"supportedModels,omitempty"`
}

func SupportedProviders() []ProviderDefinition {
	return []ProviderDefinition{
		{
			ID:              "builtin",
			Name:            "Built-in Deterministic Evaluator",
			Category:        ProviderCategoryBuiltin,
			SupportedModels: []string{"structured-rubric-v1"},
		},
		{
			ID:              "builtin-jev",
			Name:            "Built-in Jev System-1 Probability Engine",
			Category:        ProviderCategoryDecision,
			SupportedModels: []string{"jev-calibrated-gate-v1"},
		},
		{
			ID:              "typesafe-jev",
			Name:            "TypeSafe AI — Jev (System-1 Probability Decision Model)",
			Category:        ProviderCategoryDecision,
			DefaultBaseURL:  "https://api.typesafe.ai/v1",
			SupportedModels: []string{"jev-latest", "jev-1.14.0", "jev-mini"},
		},
		{
			ID:              "jev-compatible",
			Name:            "Jev-Compatible System-1 Decision Gateway",
			Category:        ProviderCategoryDecision,
			DefaultBaseURL:  "http://localhost:8090/v1",
			SupportedModels: []string{"jev-local", "systemone-classifier"},
		},
		{
			ID:              "openai",
			Name:            "OpenAI",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "https://api.openai.com/v1",
			SupportedModels: []string{"gpt-4o", "gpt-4o-mini", "o3-mini"},
		},
		{
			ID:              "anthropic",
			Name:            "Anthropic",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "https://api.anthropic.com/v1",
			SupportedModels: []string{"claude-3-7-sonnet-latest", "claude-3-5-haiku-latest"},
		},
		{
			ID:              "gemini",
			Name:            "Google Gemini (OpenAI-compatible)",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "https://generativelanguage.googleapis.com/v1beta/openai",
			SupportedModels: []string{"gemini-2.5-flash", "gemini-2.5-pro", "gemini-2.0-flash", "gemini-1.5-pro"},
		},
		{
			ID:              "grok",
			Name:            "xAI Grok (OpenAI-compatible)",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "https://api.x.ai/v1",
			SupportedModels: []string{"grok-2-latest", "grok-2-vision-latest", "grok-beta", "grok-3"},
		},
		{
			ID:              "copilot-api",
			Name:            "GitHub Copilot / Azure AI (OpenAI-compatible)",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "https://models.inference.ai.azure.com",
			SupportedModels: []string{"gpt-4o", "gpt-4o-mini", "o3-mini", "claude-3.5-sonnet"},
		},
		{
			ID:              "ollama",
			Name:            "Ollama (Local)",
			Category:        ProviderCategoryAPI,
			DefaultBaseURL:  "http://localhost:11434/v1",
			SupportedModels: []string{"llama3.3", "qwen2.5", "deepseek-r1"},
		},
		{
			ID:              "openai-compatible",
			Name:            "OpenAI-Compatible Gateway",
			Category:        ProviderCategoryAPI,
			SupportedModels: []string{"custom-model"},
		},
		{
			ID:              "claude-code-cli",
			Name:            "Claude Code CLI",
			Category:        ProviderCategoryCLI,
			DefaultCommand:  "claude",
			SupportedModels: []string{"claude", "sonnet", "opus"},
		},
		{
			ID:              "gemini-cli",
			Name:            "Gemini CLI",
			Category:        ProviderCategoryCLI,
			DefaultCommand:  "gemini",
			SupportedModels: []string{"gemini-2.5-flash", "gemini-2.5-pro", "auto"},
		},
		{
			ID:              "grok-cli",
			Name:            "Grok CLI",
			Category:        ProviderCategoryCLI,
			DefaultCommand:  "grok",
			SupportedModels: []string{"grok-2-latest", "grok-beta", "grok-3"},
		},
		{
			ID:              "copilot-cli",
			Name:            "GitHub Copilot CLI",
			Category:        ProviderCategoryCLI,
			DefaultCommand:  "copilot",
			SupportedModels: []string{"auto", "gpt-4o", "claude-3.5-sonnet", "o3-mini"},
		},
	}
}

func IsCLIProvider(provider string) bool {
	switch provider {
	case "copilot", "copilot-cli", "gemini-cli", "grok-cli", "claude-code-cli":
		return true
	}
	for _, p := range SupportedProviders() {
		if p.ID == provider {
			return p.Category == ProviderCategoryCLI
		}
	}
	return strings.HasSuffix(provider, "-cli")
}

func IsDecisionProvider(provider string) bool {
	switch provider {
	case "typesafe-jev", "jev-compatible", "builtin-jev":
		return true
	}
	for _, p := range SupportedProviders() {
		if p.ID == provider {
			return p.Category == ProviderCategoryDecision
		}
	}
	return false
}

type ModelConfig struct {
	ID              string    `json:"id"`
	OrgID           string    `json:"orgId"` // empty = global/builtin
	Name            string    `json:"name"`
	Provider        string    `json:"provider"`
	BaseURL         string    `json:"baseUrl,omitempty"`
	APIKey          string    `json:"apiKey,omitempty"`
	HasAPIKey       bool      `json:"hasApiKey"`
	ModelID         string    `json:"modelId"`
	Temperature     *float64  `json:"temperature,omitempty"`
	ReasoningEffort string    `json:"reasoningEffort,omitempty"` // none, low, medium, high
	CostTier        string    `json:"costTier,omitempty"`        // system1_probability, fast_economy, balanced, deep_thinking
	SortOrder       int       `json:"sortOrder"`
	Enabled         bool      `json:"enabled"`
	IsBuiltin       bool      `json:"isBuiltin"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// Redacted returns a copy safe for API serialization without exposing raw API keys.
func (m ModelConfig) Redacted() ModelConfig {
	cp := m
	cp.HasAPIKey = cp.APIKey != ""
	if len(cp.APIKey) > 7 {
		cp.APIKey = cp.APIKey[:4] + "••••" + cp.APIKey[len(cp.APIKey)-3:]
	} else if cp.APIKey != "" {
		cp.APIKey = "••••••••"
	}
	return cp
}

// SlotModelDefault maps an AI evaluation agent slot (e.g. "compliance_security")
// to a default ModelConfig ID within an organization.
type SlotModelDefault struct {
	OrgID     string    `json:"orgId"`
	SlotKey   string    `json:"slotKey"`
	ModelID   string    `json:"modelId"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ChatMessage struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

type LLMResponse struct {
	Content    string `json:"content"`
	Reasoning  string `json:"reasoning,omitempty"`
	ModelUsed  string `json:"modelUsed"`
	DurationMs int64  `json:"durationMs"`
}

type ConnectionTestResult struct {
	Success    bool   `json:"success"`
	DurationMs int64  `json:"durationMs"`
	Reply      string `json:"reply,omitempty"`
	Error      string `json:"error,omitempty"`
}
