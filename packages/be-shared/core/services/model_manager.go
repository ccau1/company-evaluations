package services

import (
	"context"
	"time"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
)

const (
	BuiltinModelID    = "__builtin_structured_eval__"
	BuiltinJevModelID = "__builtin_jev_system1__"
)

func BuiltinEvaluatorModel() domain.ModelConfig {
	return domain.ModelConfig{
		ID:              BuiltinModelID,
		OrgID:           "",
		Name:            "builtin-structured-evaluator",
		Provider:        "builtin",
		ModelID:         "structured-rubric-v1",
		ReasoningEffort: "medium",
		CostTier:        "balanced",
		Enabled:         true,
		IsBuiltin:       true,
		SortOrder:       9999,
		CreatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

func BuiltinJevProbabilityModel() domain.ModelConfig {
	return domain.ModelConfig{
		ID:              BuiltinJevModelID,
		OrgID:           "",
		Name:            "builtin-jev-system1",
		Provider:        "builtin-jev",
		ModelID:         "jev-calibrated-gate-v1",
		ReasoningEffort: "none",
		CostTier:        "system1_probability",
		Enabled:         true,
		IsBuiltin:       true,
		SortOrder:       9998,
		CreatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

// ModelManager ports lemon's ModelRegistry and LlmService model-resolution hierarchy into Go.
type ModelManager struct {
	repo ports.ModelRepository
	llm  ports.LLMClientPort
}

func NewModelManager(repo ports.ModelRepository, llm ports.LLMClientPort) *ModelManager {
	return &ModelManager{repo: repo, llm: llm}
}

func (m *ModelManager) LLM() ports.LLMClientPort {
	return m.llm
}

// ListWithBuiltins returns org models merged with the built-in deterministic fallback model.
func (m *ModelManager) ListWithBuiltins(ctx context.Context, orgID string) ([]domain.ModelConfig, error) {
	persisted, err := m.repo.ListModels(ctx, orgID)
	if err != nil {
		return nil, err
	}
	hasBuiltin := false
	hasJev := false
	for _, item := range persisted {
		if item.ID == BuiltinModelID {
			hasBuiltin = true
		}
		if item.ID == BuiltinJevModelID {
			hasJev = true
		}
	}
	if !hasJev {
		persisted = append(persisted, BuiltinJevProbabilityModel())
	}
	if !hasBuiltin {
		persisted = append(persisted, BuiltinEvaluatorModel())
	}
	return persisted, nil
}

func (m *ModelManager) GetModel(ctx context.Context, orgID, idOrName string) (*domain.ModelConfig, error) {
	if idOrName == BuiltinModelID || idOrName == "builtin-structured-evaluator" {
		bm := BuiltinEvaluatorModel()
		return &bm, nil
	}
	if idOrName == BuiltinJevModelID || idOrName == "builtin-jev-system1" {
		jm := BuiltinJevProbabilityModel()
		return &jm, nil
	}
	all, err := m.ListWithBuiltins(ctx, orgID)
	if err != nil {
		return nil, err
	}
	for _, item := range all {
		if item.ID == idOrName || item.Name == idOrName {
			cp := item
			return &cp, nil
		}
	}
	return nil, domain.ErrNotFound
}

// ResolveForSlotWithHierarchy resolves which model an AI agent slot should execute with,
// returning both the resolved ModelConfig and a human-readable resolution source label:
//  1. Procurement-level slot override (procurement.SlotModelOverrides[slotKey])
//  2. Team Template slot model override (teamSlotModelID)
//  3. Agent Template default model (agentDefaultModelID)
//  4. Organization slot default (slot_model_defaults[slotKey])
//  5. Organization global default (slot_model_defaults["default"] or first enabled model)
//  6. Built-in deterministic evaluator fallback
func (m *ModelManager) ResolveForSlotWithHierarchy(
	ctx context.Context,
	orgID string,
	slotKey string,
	procurementOverrides map[string]string,
	teamSlotModelID string,
	agentDefaultModelID string,
) (domain.ModelConfig, string, error) {
	all, err := m.ListWithBuiltins(ctx, orgID)
	if err != nil {
		return BuiltinEvaluatorModel(), "BUILTIN_FALLBACK", err
	}
	findEnabled := func(ref string) (domain.ModelConfig, bool) {
		if ref == "" {
			return domain.ModelConfig{}, false
		}
		for _, item := range all {
			if (item.ID == ref || item.Name == ref) && item.Enabled {
				return item, true
			}
		}
		return domain.ModelConfig{}, false
	}

	if procurementOverrides != nil {
		if ref, ok := procurementOverrides[slotKey]; ok {
			if found, ok := findEnabled(ref); ok {
				return found, "PROCUREMENT_OVERRIDE", nil
			}
		}
	}
	if found, ok := findEnabled(teamSlotModelID); ok {
		return found, "TEAM_TEMPLATE_SLOT", nil
	}
	if found, ok := findEnabled(agentDefaultModelID); ok {
		return found, "AGENT_TEMPLATE_DEFAULT", nil
	}

	defaults, err := m.repo.ListSlotModelDefaults(ctx, orgID)
	if err == nil {
		defaultMap := make(map[string]string, len(defaults))
		for _, d := range defaults {
			defaultMap[d.SlotKey] = d.ModelID
		}
		if found, ok := findEnabled(defaultMap[slotKey]); ok {
			return found, "ORG_SLOT_DEFAULT", nil
		}
		if found, ok := findEnabled(defaultMap["default"]); ok {
			return found, "ORG_GLOBAL_DEFAULT", nil
		}
	}

	for _, item := range all {
		if item.Enabled && (item.Provider == "gemini-cli" || item.ID == "mdl_gemini_cli_"+orgID) {
			return item, "GEMINI_CLI_DEFAULT", nil
		}
	}
	for _, item := range all {
		if item.Enabled && !item.IsBuiltin {
			return item, "ORG_FIRST_ENABLED", nil
		}
	}
	return BuiltinEvaluatorModel(), "BUILTIN_FALLBACK", nil
}

func (m *ModelManager) ResolveForSlot(
	ctx context.Context,
	orgID string,
	slotKey string,
	procurementOverrides map[string]string,
) (domain.ModelConfig, error) {
	cfg, _, err := m.ResolveForSlotWithHierarchy(ctx, orgID, slotKey, procurementOverrides, "", "")
	return cfg, err
}

func (m *ModelManager) TestModel(ctx context.Context, orgID, modelID string) (domain.ConnectionTestResult, error) {
	cfg, err := m.GetModel(ctx, orgID, modelID)
	if err != nil {
		return domain.ConnectionTestResult{}, err
	}
	return m.llm.TestConnection(ctx, *cfg), nil
}
