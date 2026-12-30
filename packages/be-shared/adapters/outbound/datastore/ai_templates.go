package datastore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"evals.local/shared/core/domain"
)

// --- Rule Groups, Org Audit Concerns, Agent Templates, and AI Team Templates ---

func scanRuleGroupRow(scanner interface{ Scan(...any) error }) (*domain.RuleGroup, error) {
	var rg domain.RuleGroup
	var topic, condJSON, rulesJSON, created, updated string
	var enabled int
	if err := scanner.Scan(
		&rg.ID, &rg.OrgID, &rg.Name, &rg.Description, &rg.LayerScope, &topic,
		&condJSON, &rulesJSON, &enabled, &created, &updated,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	rg.DefaultTopic = domain.RuleDimension(topic)
	rg.Conditions = []domain.ConditionClause{}
	rg.Rules = []domain.RuleStatement{}
	fromJSON(condJSON, &rg.Conditions)
	fromJSON(rulesJSON, &rg.Rules)
	rg.Enabled = intToBool(enabled)
	rg.CreatedAt = parseTime(created)
	rg.UpdatedAt = parseTime(updated)
	return &rg, nil
}

func (s *SQLStore) ListRuleGroups(ctx context.Context, orgID string) ([]domain.RuleGroup, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, name, description, layer_scope, default_topic, conditions_json, rules_json, enabled, created_at, updated_at
		FROM rule_groups WHERE org_id = ? ORDER BY created_at ASC, name ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.RuleGroup{}
	for rows.Next() {
		rg, err := scanRuleGroupRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rg)
	}
	return out, rows.Err()
}

func (s *SQLStore) RuleGroupByID(ctx context.Context, orgID, groupID string) (*domain.RuleGroup, error) {
	return scanRuleGroupRow(s.queryRow(ctx, `
		SELECT id, org_id, name, description, layer_scope, default_topic, conditions_json, rules_json, enabled, created_at, updated_at
		FROM rule_groups WHERE org_id = ? AND id = ?`, orgID, groupID))
}

func (s *SQLStore) UpsertRuleGroup(ctx context.Context, rg *domain.RuleGroup) error {
	now := time.Now().UTC()
	if rg.ID == "" {
		rg.ID = domain.NewID("rgrp")
	}
	if rg.LayerScope == "" {
		rg.LayerScope = "REUSABLE"
	}
	if rg.DefaultTopic == "" {
		rg.DefaultTopic = domain.DimensionAll
	}
	if rg.Conditions == nil {
		rg.Conditions = []domain.ConditionClause{}
	}
	if rg.Rules == nil {
		rg.Rules = []domain.RuleStatement{}
	}
	for i := range rg.Rules {
		if rg.Rules[i].ID == "" {
			rg.Rules[i].ID = domain.NewID("rst")
		}
		if rg.Rules[i].Dimension == "" {
			rg.Rules[i].Dimension = rg.DefaultTopic
		}
	}
	if rg.CreatedAt.IsZero() {
		rg.CreatedAt = now
	}
	rg.UpdatedAt = now
	_, err := s.exec(ctx, `
		INSERT INTO rule_groups (id, org_id, name, description, layer_scope, default_topic, conditions_json, rules_json, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			layer_scope = EXCLUDED.layer_scope,
			default_topic = EXCLUDED.default_topic,
			conditions_json = EXCLUDED.conditions_json,
			rules_json = EXCLUDED.rules_json,
			enabled = EXCLUDED.enabled,
			updated_at = EXCLUDED.updated_at`,
		rg.ID, rg.OrgID, rg.Name, rg.Description, rg.LayerScope, string(rg.DefaultTopic),
		toJSON(rg.Conditions), toJSON(rg.Rules), boolToInt(rg.Enabled), fmtTime(rg.CreatedAt), fmtTime(rg.UpdatedAt))
	return err
}

func (s *SQLStore) DeleteRuleGroup(ctx context.Context, orgID, groupID string) error {
	_, err := s.exec(ctx, `DELETE FROM rule_groups WHERE org_id = ? AND id = ?`, orgID, groupID)
	return err
}

// --- Organization Layer-1 Audit Concerns ---

func (s *SQLStore) ListOrgAuditConcerns(ctx context.Context, orgID string) ([]domain.AuditConcern, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, title, concern, severity, enabled
		FROM org_audit_concerns WHERE org_id = ? ORDER BY created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AuditConcern{}
	for rows.Next() {
		var c domain.AuditConcern
		var en int
		if err := rows.Scan(&c.ID, &c.OrgID, &c.Title, &c.Concern, &c.Severity, &en); err != nil {
			return nil, err
		}
		c.Layer = "ORG_BASE"
		c.Enabled = intToBool(en)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertOrgAuditConcern(ctx context.Context, c *domain.AuditConcern) error {
	if c.ID == "" {
		c.ID = domain.NewID("oac")
	}
	if c.Severity == "" {
		c.Severity = "HIGH"
	}
	c.Layer = "ORG_BASE"
	_, err := s.exec(ctx, `
		INSERT INTO org_audit_concerns (id, org_id, title, concern, severity, enabled, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			concern = EXCLUDED.concern,
			severity = EXCLUDED.severity,
			enabled = EXCLUDED.enabled`,
		c.ID, c.OrgID, c.Title, c.Concern, c.Severity, boolToInt(c.Enabled), fmtTime(time.Now().UTC()))
	return err
}

func (s *SQLStore) DeleteOrgAuditConcern(ctx context.Context, orgID, concernID string) error {
	_, err := s.exec(ctx, `DELETE FROM org_audit_concerns WHERE org_id = ? AND id = ?`, orgID, concernID)
	return err
}

// --- Agent Templates ---

func scanAgentTemplateRow(scanner interface{ Scan(...any) error }) (*domain.AgentTemplate, error) {
	var ag domain.AgentTemplate
	var arch, domsJSON, groupsJSON, updated string
	if err := scanner.Scan(
		&ag.ID, &ag.OrgID, &ag.Slug, &ag.Name, &arch, &ag.RoleFocus, &ag.SystemPromptAddon,
		&domsJSON, &groupsJSON, &ag.DefaultModelID, &ag.DefaultReasoningEffort, &updated,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	ag.Archetype = domain.AgentArchetype(arch)
	ag.SubscribedDomains = []domain.RuleDimension{}
	ag.AttachedRuleGroupIDs = []string{}
	fromJSON(domsJSON, &ag.SubscribedDomains)
	fromJSON(groupsJSON, &ag.AttachedRuleGroupIDs)
	ag.UpdatedAt = parseTime(updated)
	return &ag, nil
}

func (s *SQLStore) ListAgentTemplates(ctx context.Context, orgID string) ([]domain.AgentTemplate, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, slug, name, archetype, role_focus, system_prompt_addon,
		       subscribed_domains_json, attached_rule_group_ids_json, default_model_id, default_reasoning_effort, updated_at
		FROM agent_templates WHERE org_id = ? ORDER BY archetype DESC, name ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.AgentTemplate{}
	for rows.Next() {
		ag, err := scanAgentTemplateRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ag)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Auto-seed default Agent Templates on first read for existing organizations
	if len(out) == 0 && orgID != "" {
		defaults := domain.DefaultAgentTemplates(orgID)
		for i := range defaults {
			_ = s.UpsertAgentTemplate(ctx, &defaults[i])
		}
		return defaults, nil
	}
	return out, nil
}

func (s *SQLStore) AgentTemplateByID(ctx context.Context, orgID, agentID string) (*domain.AgentTemplate, error) {
	// Ensure defaults exist
	_, _ = s.ListAgentTemplates(ctx, orgID)
	return scanAgentTemplateRow(s.queryRow(ctx, `
		SELECT id, org_id, slug, name, archetype, role_focus, system_prompt_addon,
		       subscribed_domains_json, attached_rule_group_ids_json, default_model_id, default_reasoning_effort, updated_at
		FROM agent_templates WHERE org_id = ? AND id = ?`, orgID, agentID))
}

func (s *SQLStore) UpsertAgentTemplate(ctx context.Context, ag *domain.AgentTemplate) error {
	if ag.ID == "" {
		ag.ID = domain.NewID("agt")
	}
	if ag.Slug == "" {
		ag.Slug = ag.ID
	}
	if ag.Archetype == "" {
		ag.Archetype = domain.ArchetypeResearcher
	}
	if ag.SubscribedDomains == nil {
		ag.SubscribedDomains = []domain.RuleDimension{}
	}
	if ag.AttachedRuleGroupIDs == nil {
		ag.AttachedRuleGroupIDs = []string{}
	}
	ag.UpdatedAt = time.Now().UTC()
	_, err := s.exec(ctx, `
		INSERT INTO agent_templates (
			id, org_id, slug, name, archetype, role_focus, system_prompt_addon,
			subscribed_domains_json, attached_rule_group_ids_json, default_model_id, default_reasoning_effort, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			slug = EXCLUDED.slug,
			name = EXCLUDED.name,
			archetype = EXCLUDED.archetype,
			role_focus = EXCLUDED.role_focus,
			system_prompt_addon = EXCLUDED.system_prompt_addon,
			subscribed_domains_json = EXCLUDED.subscribed_domains_json,
			attached_rule_group_ids_json = EXCLUDED.attached_rule_group_ids_json,
			default_model_id = EXCLUDED.default_model_id,
			default_reasoning_effort = EXCLUDED.default_reasoning_effort,
			updated_at = EXCLUDED.updated_at`,
		ag.ID, ag.OrgID, ag.Slug, ag.Name, string(ag.Archetype), ag.RoleFocus, ag.SystemPromptAddon,
		toJSON(ag.SubscribedDomains), toJSON(ag.AttachedRuleGroupIDs), ag.DefaultModelID, ag.DefaultReasoningEffort, fmtTime(ag.UpdatedAt))
	return err
}

func (s *SQLStore) DeleteAgentTemplate(ctx context.Context, orgID, agentID string) error {
	_, err := s.exec(ctx, `DELETE FROM agent_templates WHERE org_id = ? AND id = ?`, orgID, agentID)
	return err
}

// --- AI Team Templates ---

func scanTeamTemplateRow(scanner interface{ Scan(...any) error }) (*domain.TeamTemplate, error) {
	var tt domain.TeamTemplate
	var mode, slotsJSON, updated string
	var sc, isDef int
	if err := scanner.Scan(
		&tt.ID, &tt.OrgID, &tt.Name, &tt.Description, &mode, &tt.DebateRounds, &sc, &isDef, &slotsJSON, &updated,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	tt.WorkflowMode = domain.TeamWorkflowMode(mode)
	tt.EnableGateShortCircuit = intToBool(sc)
	tt.IsDefault = intToBool(isDef)
	tt.Slots = []domain.TeamTemplateSlot{}
	fromJSON(slotsJSON, &tt.Slots)
	tt.UpdatedAt = parseTime(updated)
	return &tt, nil
}

func (s *SQLStore) ListTeamTemplates(ctx context.Context, orgID string) ([]domain.TeamTemplate, error) {
	// Ensure default agent templates exist first
	_, _ = s.ListAgentTemplates(ctx, orgID)

	rows, err := s.query(ctx, `
		SELECT id, org_id, name, description, workflow_mode, debate_rounds, enable_gate_short_circuit, is_default, slots_json, updated_at
		FROM team_templates WHERE org_id = ? ORDER BY is_default DESC, name ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.TeamTemplate{}
	for rows.Next() {
		tt, err := scanTeamTemplateRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *tt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Auto-seed default Team Templates on first read for existing organizations
	if len(out) == 0 && orgID != "" {
		defaults := domain.DefaultTeamTemplates(orgID)
		for i := range defaults {
			_ = s.UpsertTeamTemplate(ctx, &defaults[i])
		}
		return defaults, nil
	}
	return out, nil
}

func (s *SQLStore) TeamTemplateByID(ctx context.Context, orgID, teamID string) (*domain.TeamTemplate, error) {
	_, _ = s.ListTeamTemplates(ctx, orgID)
	return scanTeamTemplateRow(s.queryRow(ctx, `
		SELECT id, org_id, name, description, workflow_mode, debate_rounds, enable_gate_short_circuit, is_default, slots_json, updated_at
		FROM team_templates WHERE org_id = ? AND id = ?`, orgID, teamID))
}

func (s *SQLStore) UpsertTeamTemplate(ctx context.Context, tt *domain.TeamTemplate) error {
	if tt.ID == "" {
		tt.ID = domain.NewID("tt")
	}
	if tt.WorkflowMode == "" {
		tt.WorkflowMode = domain.WorkflowResearchAuditSynthesis
	}
	if tt.DebateRounds <= 0 {
		tt.DebateRounds = 1
	}
	if tt.Slots == nil {
		tt.Slots = []domain.TeamTemplateSlot{}
	}
	tt.UpdatedAt = time.Now().UTC()
	if tt.IsDefault {
		_, _ = s.exec(ctx, `UPDATE team_templates SET is_default = 0 WHERE org_id = ? AND id <> ?`, tt.OrgID, tt.ID)
	}
	_, err := s.exec(ctx, `
		INSERT INTO team_templates (id, org_id, name, description, workflow_mode, debate_rounds, enable_gate_short_circuit, is_default, slots_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			description = EXCLUDED.description,
			workflow_mode = EXCLUDED.workflow_mode,
			debate_rounds = EXCLUDED.debate_rounds,
			enable_gate_short_circuit = EXCLUDED.enable_gate_short_circuit,
			is_default = EXCLUDED.is_default,
			slots_json = EXCLUDED.slots_json,
			updated_at = EXCLUDED.updated_at`,
		tt.ID, tt.OrgID, tt.Name, tt.Description, string(tt.WorkflowMode), tt.DebateRounds, boolToInt(tt.EnableGateShortCircuit), boolToInt(tt.IsDefault),
		toJSON(tt.Slots), fmtTime(tt.UpdatedAt))
	return err
}

func (s *SQLStore) DeleteTeamTemplate(ctx context.Context, orgID, teamID string) error {
	_, err := s.exec(ctx, `DELETE FROM team_templates WHERE org_id = ? AND id = ?`, orgID, teamID)
	return err
}
