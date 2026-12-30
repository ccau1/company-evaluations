package datastore

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"evals.local/shared/core/domain"
)

// --- ClientContractRepository ---

func (s *SQLStore) CreateClient(ctx context.Context, c *domain.Client) error {
	now := time.Now().UTC()
	if c.ID == "" {
		c.ID = domain.NewID("cli")
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.AssignedUserIDs == nil {
		c.AssignedUserIDs = []string{}
	}
	if c.AssignedTeamIDs == nil {
		c.AssignedTeamIDs = []string{}
	}
	if c.AttachedRuleGroupIDs == nil {
		c.AttachedRuleGroupIDs = []string{}
	}
	if c.Rules == nil {
		c.Rules = []domain.ClientRule{}
	}
	for i := range c.Rules {
		if c.Rules[i].ID == "" {
			c.Rules[i].ID = domain.NewID("crl")
		}
	}
	if c.AuditConcerns == nil {
		c.AuditConcerns = []domain.AuditConcern{}
	}
	for i := range c.AuditConcerns {
		if c.AuditConcerns[i].ID == "" {
			c.AuditConcerns[i].ID = domain.NewID("cac")
		}
		c.AuditConcerns[i].Layer = "CLIENT"
		c.AuditConcerns[i].Enabled = true
	}
	_, err := s.exec(ctx, `
		INSERT INTO clients (id, org_id, name, industry, website, primary_contact_name, primary_contact_email, notes, assigned_user_ids_json, assigned_team_ids_json, attached_rule_group_ids_json, rules_json, audit_concerns_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.OrgID, c.Name, c.Industry, c.Website, c.PrimaryContactName, c.PrimaryContactEmail, c.Notes,
		toJSON(c.AssignedUserIDs), toJSON(c.AssignedTeamIDs), toJSON(c.AttachedRuleGroupIDs), toJSON(c.Rules), toJSON(c.AuditConcerns),
		fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt))
	return err
}

func (s *SQLStore) UpdateClient(ctx context.Context, c *domain.Client) error {
	c.UpdatedAt = time.Now().UTC()
	if c.AssignedUserIDs == nil {
		c.AssignedUserIDs = []string{}
	}
	if c.AssignedTeamIDs == nil {
		c.AssignedTeamIDs = []string{}
	}
	if c.AttachedRuleGroupIDs == nil {
		c.AttachedRuleGroupIDs = []string{}
	}
	if c.Rules == nil {
		c.Rules = []domain.ClientRule{}
	}
	for i := range c.Rules {
		if c.Rules[i].ID == "" {
			c.Rules[i].ID = domain.NewID("crl")
		}
	}
	if c.AuditConcerns == nil {
		c.AuditConcerns = []domain.AuditConcern{}
	}
	for i := range c.AuditConcerns {
		if c.AuditConcerns[i].ID == "" {
			c.AuditConcerns[i].ID = domain.NewID("cac")
		}
		c.AuditConcerns[i].Layer = "CLIENT"
		c.AuditConcerns[i].Enabled = true
	}
	_, err := s.exec(ctx, `
		UPDATE clients SET name = ?, industry = ?, website = ?, primary_contact_name = ?, primary_contact_email = ?, notes = ?,
		assigned_user_ids_json = ?, assigned_team_ids_json = ?, attached_rule_group_ids_json = ?, rules_json = ?, audit_concerns_json = ?, updated_at = ?
		WHERE id = ? AND org_id = ?`,
		c.Name, c.Industry, c.Website, c.PrimaryContactName, c.PrimaryContactEmail, c.Notes,
		toJSON(c.AssignedUserIDs), toJSON(c.AssignedTeamIDs), toJSON(c.AttachedRuleGroupIDs), toJSON(c.Rules), toJSON(c.AuditConcerns),
		fmtTime(c.UpdatedAt), c.ID, c.OrgID)
	return err
}

func (s *SQLStore) DeleteClient(ctx context.Context, orgID, clientID string) error {
	_, err := s.exec(ctx, `DELETE FROM clients WHERE id = ? AND org_id = ?`, clientID, orgID)
	return err
}

func scanClientRow(scanner interface{ Scan(...any) error }) (*domain.Client, error) {
	var c domain.Client
	var usersJSON, teamsJSON, groupsJSON, rulesJSON, concernsJSON, created, updated string
	err := scanner.Scan(&c.ID, &c.OrgID, &c.Name, &c.Industry, &c.Website, &c.PrimaryContactName, &c.PrimaryContactEmail, &c.Notes,
		&usersJSON, &teamsJSON, &groupsJSON, &rulesJSON, &concernsJSON, &created, &updated)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	c.AssignedUserIDs = []string{}
	c.AssignedTeamIDs = []string{}
	c.AttachedRuleGroupIDs = []string{}
	c.Rules = []domain.ClientRule{}
	c.AuditConcerns = []domain.AuditConcern{}
	fromJSON(usersJSON, &c.AssignedUserIDs)
	fromJSON(teamsJSON, &c.AssignedTeamIDs)
	fromJSON(groupsJSON, &c.AttachedRuleGroupIDs)
	fromJSON(rulesJSON, &c.Rules)
	fromJSON(concernsJSON, &c.AuditConcerns)
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

func (s *SQLStore) ClientByID(ctx context.Context, orgID, clientID string) (*domain.Client, error) {
	return scanClientRow(s.queryRow(ctx, `
		SELECT id, org_id, name, industry, website, primary_contact_name, primary_contact_email, notes,
		       assigned_user_ids_json, assigned_team_ids_json, attached_rule_group_ids_json, rules_json, audit_concerns_json, created_at, updated_at
		FROM clients WHERE org_id = ? AND id = ?`, orgID, clientID))
}

func (s *SQLStore) ListClients(ctx context.Context, orgID string) ([]domain.Client, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, name, industry, website, primary_contact_name, primary_contact_email, notes,
		       assigned_user_ids_json, assigned_team_ids_json, attached_rule_group_ids_json, rules_json, audit_concerns_json, created_at, updated_at
		FROM clients WHERE org_id = ? ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Client{}
	for rows.Next() {
		c, err := scanClientRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateContract(ctx context.Context, cp *domain.ContractPlan) error {
	if cp.ID == "" {
		cp.ID = domain.NewID("ctr")
	}
	if cp.CreatedAt.IsZero() {
		cp.CreatedAt = time.Now().UTC()
	}
	if cp.Status == "" {
		cp.Status = "ACTIVE"
	}
	_, err := s.exec(ctx, `
		INSERT INTO contract_plans (id, org_id, client_id, plan_name, tier, status, annual_value_usd, max_procurements, max_evaluations_per_procurement, includes_procurement_assistance, start_date, end_date, scope_notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cp.ID, cp.OrgID, cp.ClientID, cp.PlanName, string(cp.Tier), cp.Status, cp.AnnualValueUSD,
		cp.MaxProcurements, cp.MaxEvaluationsPerProcurement, boolToInt(cp.IncludesProcurementAssistance),
		cp.StartDate, cp.EndDate, cp.ScopeNotes, fmtTime(cp.CreatedAt))
	return err
}

func (s *SQLStore) UpdateContract(ctx context.Context, cp *domain.ContractPlan) error {
	_, err := s.exec(ctx, `
		UPDATE contract_plans SET client_id = ?, plan_name = ?, tier = ?, status = ?, annual_value_usd = ?, max_procurements = ?,
		max_evaluations_per_procurement = ?, includes_procurement_assistance = ?, start_date = ?, end_date = ?, scope_notes = ?
		WHERE id = ? AND org_id = ?`,
		cp.ClientID, cp.PlanName, string(cp.Tier), cp.Status, cp.AnnualValueUSD, cp.MaxProcurements,
		cp.MaxEvaluationsPerProcurement, boolToInt(cp.IncludesProcurementAssistance),
		cp.StartDate, cp.EndDate, cp.ScopeNotes, cp.ID, cp.OrgID)
	return err
}

func (s *SQLStore) DeleteContract(ctx context.Context, orgID, contractID string) error {
	_, err := s.exec(ctx, `DELETE FROM contract_plans WHERE org_id = ? AND id = ?`, orgID, contractID)
	return err
}

func scanContractRow(scanner interface{ Scan(...any) error }) (*domain.ContractPlan, error) {
	var cp domain.ContractPlan
	var tier, created string
	var assist int
	err := scanner.Scan(
		&cp.ID, &cp.OrgID, &cp.ClientID, &cp.ClientName, &cp.PlanName, &tier, &cp.Status, &cp.AnnualValueUSD,
		&cp.MaxProcurements, &cp.MaxEvaluationsPerProcurement, &assist, &cp.StartDate, &cp.EndDate, &cp.ScopeNotes, &created,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	cp.Tier = domain.ContractTier(tier)
	cp.IncludesProcurementAssistance = intToBool(assist)
	cp.CreatedAt = parseTime(created)
	return &cp, nil
}

const contractSelectBase = `
	SELECT cp.id, cp.org_id, cp.client_id, COALESCE(c.name, ''), cp.plan_name, cp.tier, cp.status, cp.annual_value_usd,
	       cp.max_procurements, cp.max_evaluations_per_procurement, cp.includes_procurement_assistance,
	       cp.start_date, cp.end_date, cp.scope_notes, cp.created_at
	FROM contract_plans cp
	LEFT JOIN clients c ON c.id = cp.client_id`

func (s *SQLStore) ContractByID(ctx context.Context, orgID, contractID string) (*domain.ContractPlan, error) {
	return scanContractRow(s.queryRow(ctx, contractSelectBase+` WHERE cp.org_id = ? AND cp.id = ?`, orgID, contractID))
}

func (s *SQLStore) ListContracts(ctx context.Context, orgID, clientID string) ([]domain.ContractPlan, error) {
	query := contractSelectBase + ` WHERE cp.org_id = ?`
	args := []any{orgID}
	if clientID != "" {
		query += ` AND cp.client_id = ?`
		args = append(args, clientID)
	}
	query += ` ORDER BY cp.start_date DESC, cp.created_at DESC`
	rows, err := s.query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ContractPlan{}
	for rows.Next() {
		cp, err := scanContractRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *cp)
	}
	return out, rows.Err()
}

// --- SectorRuleRepository ---

func (s *SQLStore) ListBaseRules(ctx context.Context, orgID string) ([]domain.BaseRule, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, title, instruction, dimension, severity, override_key, conditions_json, priority, enabled, created_at
		FROM base_rules WHERE org_id = ? ORDER BY priority ASC, created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.BaseRule{}
	for rows.Next() {
		var r domain.BaseRule
		var dim, condJSON, created string
		var enabled int
		if err := rows.Scan(&r.ID, &r.OrgID, &r.Title, &r.Instruction, &dim, &r.Severity, &r.OverrideKey, &condJSON, &r.Priority, &enabled, &created); err != nil {
			return nil, err
		}
		r.Dimension = domain.RuleDimension(dim)
		r.Conditions = []domain.ConditionClause{}
		fromJSON(condJSON, &r.Conditions)
		r.Enabled = intToBool(enabled)
		r.CreatedAt = parseTime(created)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertBaseRule(ctx context.Context, r *domain.BaseRule) error {
	if r.ID == "" {
		r.ID = domain.NewID("brl")
	}
	if r.Dimension == "" {
		r.Dimension = domain.DimensionAll
	}
	if r.Severity == "" {
		r.Severity = "MUST_HAVE"
	}
	if r.Conditions == nil {
		r.Conditions = []domain.ConditionClause{}
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	}
	_, err := s.exec(ctx, `
		INSERT INTO base_rules (id, org_id, title, instruction, dimension, severity, override_key, conditions_json, priority, enabled, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			instruction = EXCLUDED.instruction,
			dimension = EXCLUDED.dimension,
			severity = EXCLUDED.severity,
			override_key = EXCLUDED.override_key,
			conditions_json = EXCLUDED.conditions_json,
			priority = EXCLUDED.priority,
			enabled = EXCLUDED.enabled`,
		r.ID, r.OrgID, r.Title, r.Instruction, string(r.Dimension), r.Severity, r.OverrideKey, toJSON(r.Conditions),
		r.Priority, boolToInt(r.Enabled), fmtTime(r.CreatedAt))
	return err
}

func (s *SQLStore) DeleteBaseRule(ctx context.Context, orgID, ruleID string) error {
	_, err := s.exec(ctx, `DELETE FROM base_rules WHERE org_id = ? AND id = ?`, orgID, ruleID)
	return err
}

func scanSectorRow(scanner interface{ Scan(...any) error }) (*domain.Sector, error) {
	var sec domain.Sector
	var paramsJSON, groupsJSON, rulesJSON, concernsJSON, bindingsJSON, created, updated string
	if err := scanner.Scan(
		&sec.ID, &sec.OrgID, &sec.Name, &sec.Slug, &sec.Description,
		&paramsJSON, &groupsJSON, &rulesJSON, &concernsJSON, &sec.DefaultTeamTemplateID, &bindingsJSON,
		&created, &updated,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	sec.AttachedRuleGroupIDs = []string{}
	sec.Rules = []domain.SectorRule{}
	sec.AuditConcerns = []domain.AuditConcern{}
	sec.TeamBindings = []domain.SectorTeamBinding{}
	fromJSON(paramsJSON, &sec.Parameters)
	fromJSON(groupsJSON, &sec.AttachedRuleGroupIDs)
	fromJSON(rulesJSON, &sec.Rules)
	fromJSON(concernsJSON, &sec.AuditConcerns)
	fromJSON(bindingsJSON, &sec.TeamBindings)
	if sec.Parameters.AllowedCertifications == nil {
		sec.Parameters.AllowedCertifications = []string{}
	}
	sec.CreatedAt = parseTime(created)
	sec.UpdatedAt = parseTime(updated)
	return &sec, nil
}

func (s *SQLStore) ListSectors(ctx context.Context, orgID string) ([]domain.Sector, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, name, slug, description, parameters_json, attached_rule_group_ids_json, rules_json,
		       audit_concerns_json, default_team_template_id, team_bindings_json, created_at, updated_at
		FROM sectors WHERE org_id = ? ORDER BY name ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Sector{}
	for rows.Next() {
		sec, err := scanSectorRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sec)
	}
	return out, rows.Err()
}

func (s *SQLStore) SectorByID(ctx context.Context, orgID, sectorID string) (*domain.Sector, error) {
	return scanSectorRow(s.queryRow(ctx, `
		SELECT id, org_id, name, slug, description, parameters_json, attached_rule_group_ids_json, rules_json,
		       audit_concerns_json, default_team_template_id, team_bindings_json, created_at, updated_at
		FROM sectors WHERE org_id = ? AND id = ?`, orgID, sectorID))
}

func (s *SQLStore) UpsertSector(ctx context.Context, sec *domain.Sector) error {
	now := time.Now().UTC()
	if sec.ID == "" {
		sec.ID = domain.NewID("sec")
	}
	if sec.CreatedAt.IsZero() {
		sec.CreatedAt = now
	}
	sec.UpdatedAt = now
	if sec.AttachedRuleGroupIDs == nil {
		sec.AttachedRuleGroupIDs = []string{}
	}
	if sec.Rules == nil {
		sec.Rules = []domain.SectorRule{}
	}
	for i := range sec.Rules {
		if sec.Rules[i].ID == "" {
			sec.Rules[i].ID = domain.NewID("srl")
		}
		sec.Rules[i].SectorID = sec.ID
	}
	if sec.AuditConcerns == nil {
		sec.AuditConcerns = []domain.AuditConcern{}
	}
	for i := range sec.AuditConcerns {
		if sec.AuditConcerns[i].ID == "" {
			sec.AuditConcerns[i].ID = domain.NewID("sac")
		}
		sec.AuditConcerns[i].Layer = "SECTOR"
		sec.AuditConcerns[i].Enabled = true
	}
	if sec.TeamBindings == nil {
		sec.TeamBindings = []domain.SectorTeamBinding{}
	}
	for i := range sec.TeamBindings {
		if sec.TeamBindings[i].ID == "" {
			sec.TeamBindings[i].ID = domain.NewID("stb")
		}
	}
	_, err := s.exec(ctx, `
		INSERT INTO sectors (
			id, org_id, name, slug, description, parameters_json, attached_rule_group_ids_json, rules_json,
			audit_concerns_json, default_team_template_id, team_bindings_json, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			slug = EXCLUDED.slug,
			description = EXCLUDED.description,
			parameters_json = EXCLUDED.parameters_json,
			attached_rule_group_ids_json = EXCLUDED.attached_rule_group_ids_json,
			rules_json = EXCLUDED.rules_json,
			audit_concerns_json = EXCLUDED.audit_concerns_json,
			default_team_template_id = EXCLUDED.default_team_template_id,
			team_bindings_json = EXCLUDED.team_bindings_json,
			updated_at = EXCLUDED.updated_at`,
		sec.ID, sec.OrgID, sec.Name, sec.Slug, sec.Description, toJSON(sec.Parameters), toJSON(sec.AttachedRuleGroupIDs),
		toJSON(sec.Rules), toJSON(sec.AuditConcerns), sec.DefaultTeamTemplateID, toJSON(sec.TeamBindings),
		fmtTime(sec.CreatedAt), fmtTime(sec.UpdatedAt))
	return err
}

func (s *SQLStore) DeleteSector(ctx context.Context, orgID, sectorID string) error {
	_, err := s.exec(ctx, `DELETE FROM sectors WHERE org_id = ? AND id = ?`, orgID, sectorID)
	return err
}

func (s *SQLStore) GetTeamBlueprint(ctx context.Context, orgID string) (*domain.TeamBlueprint, error) {
	var bp domain.TeamBlueprint
	var slotsJSON, updated string
	err := s.queryRow(ctx, `SELECT org_id, id, name, max_agents, slots_json, updated_at FROM team_blueprints WHERE org_id = ?`, orgID).
		Scan(&bp.OrgID, &bp.ID, &bp.Name, &bp.MaxAgents, &slotsJSON, &updated)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			def := domain.DefaultTeamBlueprint(orgID)
			return &def, nil
		}
		return nil, err
	}
	fromJSON(slotsJSON, &bp.Slots)
	bp.UpdatedAt = parseTime(updated)
	return &bp, nil
}

func (s *SQLStore) SaveTeamBlueprint(ctx context.Context, bp *domain.TeamBlueprint) error {
	if err := bp.Validate(); err != nil {
		return err
	}
	if bp.ID == "" {
		bp.ID = domain.NewID("bp")
	}
	bp.UpdatedAt = time.Now().UTC()
	_, err := s.exec(ctx, `
		INSERT INTO team_blueprints (org_id, id, name, max_agents, slots_json, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (org_id) DO UPDATE SET
			name = EXCLUDED.name,
			max_agents = EXCLUDED.max_agents,
			slots_json = EXCLUDED.slots_json,
			updated_at = EXCLUDED.updated_at`,
		bp.OrgID, bp.ID, bp.Name, bp.MaxAgents, toJSON(bp.Slots), fmtTime(bp.UpdatedAt))
	return err
}

// --- ProcurementRepository ---

func (s *SQLStore) CreateProcurement(ctx context.Context, p *domain.Procurement) error {
	now := time.Now().UTC()
	if p.ID == "" {
		p.ID = domain.NewID("prc")
	}
	if p.Status == "" {
		p.Status = domain.ProcurementActive
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	if p.Rules == nil {
		p.Rules = []domain.ProcurementRule{}
	}
	for i := range p.Rules {
		if p.Rules[i].ID == "" {
			p.Rules[i].ID = domain.NewID("prl")
		}
		p.Rules[i].ProcurementID = p.ID
	}
	if p.SlotModelOverrides == nil {
		p.SlotModelOverrides = map[string]string{}
	}
	if p.AttachedRuleGroupIDs == nil {
		p.AttachedRuleGroupIDs = []string{}
	}
	if p.AuditConcerns == nil {
		p.AuditConcerns = []domain.AuditConcern{}
	}
	for i := range p.AuditConcerns {
		if p.AuditConcerns[i].ID == "" {
			p.AuditConcerns[i].ID = domain.NewID("pac")
		}
		p.AuditConcerns[i].Layer = "PROCUREMENT"
		p.AuditConcerns[i].Enabled = true
	}
	_, err := s.exec(ctx, `
		INSERT INTO procurements (
			id, org_id, client_id, contract_id, title, code, status, default_sector_id, team_template_id,
			budget_range_usd, target_completion_date, client_expectations, attached_rule_group_ids_json,
			rules_json, audit_concerns_json, slot_model_overrides_json, created_by, created_at, updated_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.OrgID, p.ClientID, p.ContractID, p.Title, p.Code, string(p.Status), p.DefaultSectorID, p.TeamTemplateID,
		p.BudgetRangeUSD, p.TargetCompletionDate, p.ClientExpectations, toJSON(p.AttachedRuleGroupIDs),
		toJSON(p.Rules), toJSON(p.AuditConcerns), toJSON(p.SlotModelOverrides),
		p.CreatedBy, fmtTime(p.CreatedAt), fmtTime(p.UpdatedAt))
	return err
}

func (s *SQLStore) UpdateProcurement(ctx context.Context, p *domain.Procurement) error {
	p.UpdatedAt = time.Now().UTC()
	if p.Rules == nil {
		p.Rules = []domain.ProcurementRule{}
	}
	for i := range p.Rules {
		if p.Rules[i].ID == "" {
			p.Rules[i].ID = domain.NewID("prl")
		}
		p.Rules[i].ProcurementID = p.ID
	}
	if p.SlotModelOverrides == nil {
		p.SlotModelOverrides = map[string]string{}
	}
	if p.AttachedRuleGroupIDs == nil {
		p.AttachedRuleGroupIDs = []string{}
	}
	if p.AuditConcerns == nil {
		p.AuditConcerns = []domain.AuditConcern{}
	}
	for i := range p.AuditConcerns {
		if p.AuditConcerns[i].ID == "" {
			p.AuditConcerns[i].ID = domain.NewID("pac")
		}
		p.AuditConcerns[i].Layer = "PROCUREMENT"
		p.AuditConcerns[i].Enabled = true
	}
	_, err := s.exec(ctx, `
		UPDATE procurements SET client_id = ?, contract_id = ?, title = ?, code = ?, status = ?, default_sector_id = ?, team_template_id = ?,
		budget_range_usd = ?, target_completion_date = ?, client_expectations = ?, attached_rule_group_ids_json = ?,
		rules_json = ?, audit_concerns_json = ?, slot_model_overrides_json = ?, updated_at = ?
		WHERE id = ? AND org_id = ?`,
		p.ClientID, p.ContractID, p.Title, p.Code, string(p.Status), p.DefaultSectorID, p.TeamTemplateID,
		p.BudgetRangeUSD, p.TargetCompletionDate, p.ClientExpectations, toJSON(p.AttachedRuleGroupIDs),
		toJSON(p.Rules), toJSON(p.AuditConcerns), toJSON(p.SlotModelOverrides),
		fmtTime(p.UpdatedAt), p.ID, p.OrgID)
	return err
}

func (s *SQLStore) DeleteProcurement(ctx context.Context, orgID, procurementID string) error {
	_, err := s.exec(ctx, `DELETE FROM procurements WHERE org_id = ? AND id = ?`, orgID, procurementID)
	return err
}

func scanProcurementRow(scanner interface{ Scan(...any) error }) (*domain.Procurement, error) {
	var p domain.Procurement
	var status, groupsJSON, rulesJSON, concernsJSON, overridesJSON, created, updated string
	err := scanner.Scan(
		&p.ID, &p.OrgID, &p.ClientID, &p.ClientName, &p.ContractID, &p.Title, &p.Code, &status,
		&p.DefaultSectorID, &p.DefaultSectorName, &p.TeamTemplateID, &p.BudgetRangeUSD, &p.TargetCompletionDate,
		&p.ClientExpectations, &groupsJSON, &rulesJSON, &concernsJSON, &overridesJSON, &p.CreatedBy, &created, &updated,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	p.Status = domain.ProcurementStatus(status)
	p.AttachedRuleGroupIDs = []string{}
	p.Rules = []domain.ProcurementRule{}
	p.AuditConcerns = []domain.AuditConcern{}
	p.SlotModelOverrides = map[string]string{}
	fromJSON(groupsJSON, &p.AttachedRuleGroupIDs)
	fromJSON(rulesJSON, &p.Rules)
	fromJSON(concernsJSON, &p.AuditConcerns)
	fromJSON(overridesJSON, &p.SlotModelOverrides)
	p.CreatedAt = parseTime(created)
	p.UpdatedAt = parseTime(updated)
	return &p, nil
}

const procSelectBase = `
	SELECT p.id, p.org_id, p.client_id, COALESCE(c.name, ''), p.contract_id, p.title, p.code, p.status,
	       p.default_sector_id, COALESCE(sec.name, ''), p.team_template_id, p.budget_range_usd, p.target_completion_date,
	       p.client_expectations, p.attached_rule_group_ids_json, p.rules_json, p.audit_concerns_json, p.slot_model_overrides_json,
	       p.created_by, p.created_at, p.updated_at
	FROM procurements p
	LEFT JOIN clients c ON c.id = p.client_id
	LEFT JOIN sectors sec ON sec.id = p.default_sector_id`

func (s *SQLStore) ProcurementByID(ctx context.Context, orgID, procurementID string) (*domain.Procurement, error) {
	return scanProcurementRow(s.queryRow(ctx, procSelectBase+` WHERE p.org_id = ? AND p.id = ?`, orgID, procurementID))
}

func (s *SQLStore) ListProcurements(ctx context.Context, orgID, clientID string) ([]domain.Procurement, error) {
	q := procSelectBase + ` WHERE p.org_id = ?`
	args := []any{orgID}
	if clientID != "" {
		q += ` AND p.client_id = ?`
		args = append(args, clientID)
	}
	q += ` ORDER BY p.updated_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Procurement{}
	for rows.Next() {
		p, err := scanProcurementRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateCandidateCompany(ctx context.Context, c *domain.CandidateCompany) error {
	now := time.Now().UTC()
	if c.ID == "" {
		c.ID = domain.NewID("cmp")
	}
	if c.Stage == "" {
		c.Stage = domain.StageIdentified
	}
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.ComplianceCertifications == nil {
		c.ComplianceCertifications = []string{}
	}
	var dte, runway, years, latestScore any
	if c.EstimatedDebtToEquity != nil {
		dte = *c.EstimatedDebtToEquity
	}
	if c.EstimatedRunwayMonths != nil {
		runway = *c.EstimatedRunwayMonths
	}
	if c.YearsInMarket != nil {
		years = *c.YearsInMarket
	}
	if c.LatestScore != nil {
		latestScore = *c.LatestScore
	}
	latestOutJSON := ""
	if c.LatestOutput != nil {
		latestOutJSON = toJSON(c.LatestOutput)
	}
	_, err := s.exec(ctx, `
		INSERT INTO candidate_companies (
			id, org_id, procurement_id, sector_id, name, website, country, headcount_range,
			estimated_debt_to_equity, estimated_runway_months, years_in_market, compliance_certs_json,
			backing_summary, market_connection_notes, additional_context, stage, eligible_for_next_step,
			latest_evaluation_id, latest_evaluation_status, latest_score, latest_verdict, latest_output_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.OrgID, c.ProcurementID, c.SectorID, c.Name, c.Website, c.Country, c.HeadcountRange,
		dte, runway, years, toJSON(c.ComplianceCertifications),
		c.BackingSummary, c.MarketConnectionNotes, c.AdditionalContext, string(c.Stage), boolToInt(c.EligibleForNextStep),
		c.LatestEvaluationID, c.LatestEvaluationStatus, latestScore, c.LatestVerdict, latestOutJSON, fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt))
	return err
}

func (s *SQLStore) UpdateCandidateCompany(ctx context.Context, c *domain.CandidateCompany) error {
	c.UpdatedAt = time.Now().UTC()
	if c.ComplianceCertifications == nil {
		c.ComplianceCertifications = []string{}
	}
	var dte, runway, years, latestScore any
	if c.EstimatedDebtToEquity != nil {
		dte = *c.EstimatedDebtToEquity
	}
	if c.EstimatedRunwayMonths != nil {
		runway = *c.EstimatedRunwayMonths
	}
	if c.YearsInMarket != nil {
		years = *c.YearsInMarket
	}
	if c.LatestScore != nil {
		latestScore = *c.LatestScore
	}
	latestOutJSON := ""
	if c.LatestOutput != nil {
		latestOutJSON = toJSON(c.LatestOutput)
	}
	_, err := s.exec(ctx, `
		UPDATE candidate_companies SET
			sector_id = ?, name = ?, website = ?, country = ?, headcount_range = ?,
			estimated_debt_to_equity = ?, estimated_runway_months = ?, years_in_market = ?,
			compliance_certs_json = ?, backing_summary = ?, market_connection_notes = ?, additional_context = ?,
			stage = ?, eligible_for_next_step = ?, latest_evaluation_id = ?, latest_evaluation_status = ?,
			latest_score = ?, latest_verdict = ?, latest_output_json = ?, updated_at = ?
		WHERE id = ? AND org_id = ?`,
		c.SectorID, c.Name, c.Website, c.Country, c.HeadcountRange,
		dte, runway, years, toJSON(c.ComplianceCertifications),
		c.BackingSummary, c.MarketConnectionNotes, c.AdditionalContext,
		string(c.Stage), boolToInt(c.EligibleForNextStep), c.LatestEvaluationID, c.LatestEvaluationStatus,
		latestScore, c.LatestVerdict, latestOutJSON, fmtTime(c.UpdatedAt), c.ID, c.OrgID)
	return err
}

func scanCandidateRow(scanner interface{ Scan(...any) error }) (*domain.CandidateCompany, error) {
	var c domain.CandidateCompany
	var dte sql.NullFloat64
	var runway, years, score sql.NullInt64
	var certsJSON, stage, latestOutJSON, created, updated string
	var eligible int
	err := scanner.Scan(
		&c.ID, &c.OrgID, &c.ProcurementID, &c.SectorID, &c.SectorName, &c.Name, &c.Website, &c.Country, &c.HeadcountRange,
		&dte, &runway, &years, &certsJSON, &c.BackingSummary, &c.MarketConnectionNotes, &c.AdditionalContext,
		&stage, &eligible, &c.LatestEvaluationID, &c.LatestEvaluationStatus, &score, &c.LatestVerdict, &latestOutJSON, &created, &updated,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if dte.Valid {
		v := dte.Float64
		c.EstimatedDebtToEquity = &v
	}
	if runway.Valid {
		v := int(runway.Int64)
		c.EstimatedRunwayMonths = &v
	}
	if years.Valid {
		v := int(years.Int64)
		c.YearsInMarket = &v
	}
	if score.Valid {
		v := int(score.Int64)
		c.LatestScore = &v
	}
	if latestOutJSON != "" {
		var lo domain.StandardizedEvaluationOutput
		fromJSON(latestOutJSON, &lo)
		if lo.TotalScore > 0 || len(lo.Stats) > 0 || len(lo.Labels) > 0 || lo.Synopsis != "" {
			c.LatestOutput = &lo
		}
	}
	c.ComplianceCertifications = []string{}
	fromJSON(certsJSON, &c.ComplianceCertifications)
	c.Stage = domain.ProcurementStage(stage)
	c.EligibleForNextStep = intToBool(eligible)
	c.CreatedAt = parseTime(created)
	c.UpdatedAt = parseTime(updated)
	return &c, nil
}

const candidateSelectBase = `
	SELECT cc.id, cc.org_id, cc.procurement_id, cc.sector_id, COALESCE(sec.name, ''), cc.name, cc.website, cc.country, cc.headcount_range,
	       cc.estimated_debt_to_equity, cc.estimated_runway_months, cc.years_in_market, cc.compliance_certs_json,
	       cc.backing_summary, cc.market_connection_notes, cc.additional_context, cc.stage, cc.eligible_for_next_step,
	       cc.latest_evaluation_id, cc.latest_evaluation_status, cc.latest_score, cc.latest_verdict, cc.latest_output_json, cc.created_at, cc.updated_at
	FROM candidate_companies cc
	LEFT JOIN sectors sec ON sec.id = cc.sector_id`

func (s *SQLStore) CandidateCompanyByID(ctx context.Context, orgID, companyID string) (*domain.CandidateCompany, error) {
	return scanCandidateRow(s.queryRow(ctx, candidateSelectBase+` WHERE cc.org_id = ? AND cc.id = ?`, orgID, companyID))
}

func (s *SQLStore) ListCandidateCompanies(ctx context.Context, orgID, procurementID string) ([]domain.CandidateCompany, error) {
	rows, err := s.query(ctx, candidateSelectBase+` WHERE cc.org_id = ? AND cc.procurement_id = ? ORDER BY cc.created_at ASC`, orgID, procurementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CandidateCompany{}
	for rows.Next() {
		c, err := scanCandidateRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

// --- CollaborationRepository ---

func (s *SQLStore) CreateFileRecord(ctx context.Context, f *domain.ProcurementFile) error {
	if f.ID == "" {
		f.ID = domain.NewID("fil")
	}
	if f.CreatedAt.IsZero() {
		f.CreatedAt = time.Now().UTC()
	}
	_, err := s.exec(ctx, `
		INSERT INTO procurement_files (id, org_id, procurement_id, company_id, note_id, evaluation_id, file_name, mime_type, size_bytes, storage_key, category, uploaded_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ID, f.OrgID, f.ProcurementID, f.CompanyID, f.NoteID, f.EvaluationID, f.FileName, f.MimeType,
		f.SizeBytes, f.StorageKey, f.Category, f.UploadedBy, fmtTime(f.CreatedAt))
	return err
}

func (s *SQLStore) FileRecordByID(ctx context.Context, orgID, fileID string) (*domain.ProcurementFile, error) {
	var f domain.ProcurementFile
	var created string
	err := s.queryRow(ctx, `
		SELECT id, org_id, procurement_id, company_id, note_id, evaluation_id, file_name, mime_type, size_bytes, storage_key, category, uploaded_by, created_at
		FROM procurement_files WHERE org_id = ? AND id = ?`, orgID, fileID).
		Scan(&f.ID, &f.OrgID, &f.ProcurementID, &f.CompanyID, &f.NoteID, &f.EvaluationID, &f.FileName, &f.MimeType, &f.SizeBytes, &f.StorageKey, &f.Category, &f.UploadedBy, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	f.CreatedAt = parseTime(created)
	return &f, nil
}

func (s *SQLStore) ListProcurementFiles(ctx context.Context, orgID, procurementID, companyID string) ([]domain.ProcurementFile, error) {
	q := `SELECT id, org_id, procurement_id, company_id, note_id, evaluation_id, file_name, mime_type, size_bytes, storage_key, category, uploaded_by, created_at
	      FROM procurement_files WHERE org_id = ? AND procurement_id = ?`
	args := []any{orgID, procurementID}
	if companyID != "" {
		q += ` AND company_id = ?`
		args = append(args, companyID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ProcurementFile{}
	for rows.Next() {
		var f domain.ProcurementFile
		var created string
		if err := rows.Scan(&f.ID, &f.OrgID, &f.ProcurementID, &f.CompanyID, &f.NoteID, &f.EvaluationID, &f.FileName, &f.MimeType, &f.SizeBytes, &f.StorageKey, &f.Category, &f.UploadedBy, &created); err != nil {
			return nil, err
		}
		f.CreatedAt = parseTime(created)
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteFileRecord(ctx context.Context, orgID, fileID string) error {
	_, err := s.exec(ctx, `DELETE FROM procurement_files WHERE org_id = ? AND id = ?`, orgID, fileID)
	return err
}

func (s *SQLStore) CreateCompanyNote(ctx context.Context, n *domain.CompanyNote) error {
	now := time.Now().UTC()
	if n.ID == "" {
		n.ID = domain.NewID("not")
	}
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	if n.AttachmentFileIDs == nil {
		n.AttachmentFileIDs = []string{}
	}
	_, err := s.exec(ctx, `
		INSERT INTO company_notes (id, org_id, procurement_id, company_id, author_id, author_name, content, stage_at_note, attachment_file_ids_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.ID, n.OrgID, n.ProcurementID, n.CompanyID, n.AuthorID, n.AuthorName, n.Content, string(n.StageAtNote),
		toJSON(n.AttachmentFileIDs), fmtTime(n.CreatedAt), fmtTime(n.UpdatedAt))
	return err
}

func (s *SQLStore) ListCompanyNotes(ctx context.Context, orgID, procurementID, companyID string) ([]domain.CompanyNote, error) {
	q := `SELECT id, org_id, procurement_id, company_id, author_id, author_name, content, stage_at_note, attachment_file_ids_json, created_at, updated_at
	      FROM company_notes WHERE org_id = ? AND procurement_id = ?`
	args := []any{orgID, procurementID}
	if companyID != "" {
		q += ` AND company_id = ?`
		args = append(args, companyID)
	}
	q += ` ORDER BY created_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.CompanyNote{}
	for rows.Next() {
		var n domain.CompanyNote
		var stage, attJSON, created, updated string
		if err := rows.Scan(&n.ID, &n.OrgID, &n.ProcurementID, &n.CompanyID, &n.AuthorID, &n.AuthorName, &n.Content, &stage, &attJSON, &created, &updated); err != nil {
			return nil, err
		}
		n.StageAtNote = domain.ProcurementStage(stage)
		n.AttachmentFileIDs = []string{}
		fromJSON(attJSON, &n.AttachmentFileIDs)
		n.CreatedAt = parseTime(created)
		n.UpdatedAt = parseTime(updated)
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Hydrate attached files metadata
	files, _ := s.ListProcurementFiles(ctx, orgID, procurementID, "")
	fileMap := make(map[string]domain.ProcurementFile, len(files))
	for _, f := range files {
		fileMap[f.ID] = f
	}
	for i := range out {
		out[i].Attachments = []domain.ProcurementFile{}
		for _, fid := range out[i].AttachmentFileIDs {
			if f, ok := fileMap[fid]; ok {
				out[i].Attachments = append(out[i].Attachments, f)
			}
		}
	}
	return out, nil
}

func (s *SQLStore) DeleteCompanyNote(ctx context.Context, orgID, noteID string) error {
	_, err := s.exec(ctx, `DELETE FROM company_notes WHERE org_id = ? AND id = ?`, orgID, noteID)
	return err
}

func (s *SQLStore) CreateMeeting(ctx context.Context, m *domain.ScheduledMeeting) error {
	if m.ID == "" {
		m.ID = domain.NewID("mtg")
	}
	if m.Status == "" {
		m.Status = "SCHEDULED"
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	if m.Attendees == nil {
		m.Attendees = []string{}
	}
	_, err := s.exec(ctx, `
		INSERT INTO scheduled_meetings (id, org_id, procurement_id, company_id, title, agenda, meeting_link, location, start_time, end_time, attendees_json, status, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.OrgID, m.ProcurementID, m.CompanyID, m.Title, m.Agenda, m.MeetingLink, m.Location,
		fmtTime(m.StartTime), fmtTime(m.EndTime), toJSON(m.Attendees), m.Status, m.CreatedBy, fmtTime(m.CreatedAt))
	return err
}

func (s *SQLStore) UpdateMeeting(ctx context.Context, m *domain.ScheduledMeeting) error {
	if m.Attendees == nil {
		m.Attendees = []string{}
	}
	_, err := s.exec(ctx, `
		UPDATE scheduled_meetings SET title = ?, agenda = ?, meeting_link = ?, location = ?, start_time = ?, end_time = ?, attendees_json = ?, status = ?
		WHERE id = ? AND org_id = ?`,
		m.Title, m.Agenda, m.MeetingLink, m.Location, fmtTime(m.StartTime), fmtTime(m.EndTime), toJSON(m.Attendees), m.Status, m.ID, m.OrgID)
	return err
}

func (s *SQLStore) ListMeetings(ctx context.Context, orgID, procurementID, companyID string) ([]domain.ScheduledMeeting, error) {
	q := `SELECT m.id, m.org_id, m.procurement_id, m.company_id, COALESCE(cc.name, ''), m.title, m.agenda, m.meeting_link, m.location, m.start_time, m.end_time, m.attendees_json, m.status, m.created_by, m.created_at
	      FROM scheduled_meetings m
	      LEFT JOIN candidate_companies cc ON cc.id = m.company_id
	      WHERE m.org_id = ?`
	args := []any{orgID}
	if procurementID != "" {
		q += ` AND m.procurement_id = ?`
		args = append(args, procurementID)
	}
	if companyID != "" {
		q += ` AND m.company_id = ?`
		args = append(args, companyID)
	}
	q += ` ORDER BY m.start_time ASC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ScheduledMeeting{}
	for rows.Next() {
		var m domain.ScheduledMeeting
		var st, et, attJSON, created string
		if err := rows.Scan(&m.ID, &m.OrgID, &m.ProcurementID, &m.CompanyID, &m.CompanyName, &m.Title, &m.Agenda, &m.MeetingLink, &m.Location, &st, &et, &attJSON, &m.Status, &m.CreatedBy, &created); err != nil {
			return nil, err
		}
		m.StartTime = parseTime(st)
		m.EndTime = parseTime(et)
		m.Attendees = []string{}
		fromJSON(attJSON, &m.Attendees)
		m.CreatedAt = parseTime(created)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteMeeting(ctx context.Context, orgID, meetingID string) error {
	_, err := s.exec(ctx, `DELETE FROM scheduled_meetings WHERE org_id = ? AND id = ?`, orgID, meetingID)
	return err
}

// --- ShareLinkRepository ---

func (s *SQLStore) CreateShareLink(ctx context.Context, sl *domain.ShareLink) error {
	if sl.ID == "" {
		sl.ID = domain.NewID("shr")
	}
	if sl.Token == "" {
		sl.Token = domain.NewID("shrtok")
	}
	if sl.CreatedAt.IsZero() {
		sl.CreatedAt = time.Now().UTC()
	}
	if sl.ExposedFileIDs == nil {
		sl.ExposedFileIDs = []string{}
	}
	_, err := s.exec(ctx, `
		INSERT INTO share_links (id, org_id, procurement_id, token, label, password_hash, expires_at, allow_download, include_company_scores, exposed_file_ids_json, access_count, last_accessed_at, revoked, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, '', 0, ?, ?)`,
		sl.ID, sl.OrgID, sl.ProcurementID, sl.Token, sl.Label, sl.PasswordHash, fmtOptTime(sl.ExpiresAt),
		boolToInt(sl.AllowDownload), boolToInt(sl.IncludeCompanyScores), toJSON(sl.ExposedFileIDs),
		sl.CreatedBy, fmtTime(sl.CreatedAt))
	return err
}

func scanShareLink(scanner interface{ Scan(...any) error }) (*domain.ShareLink, error) {
	var sl domain.ShareLink
	var exp, lastAcc, filesJSON, created string
	var allowDL, inclScores, revoked int
	err := scanner.Scan(&sl.ID, &sl.OrgID, &sl.ProcurementID, &sl.Token, &sl.Label, &sl.PasswordHash,
		&exp, &allowDL, &inclScores, &filesJSON, &sl.AccessCount, &lastAcc, &revoked, &sl.CreatedBy, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	sl.ExpiresAt = parseOptTime(exp)
	sl.LastAccessedAt = parseOptTime(lastAcc)
	sl.AllowDownload = intToBool(allowDL)
	sl.IncludeCompanyScores = intToBool(inclScores)
	sl.Revoked = intToBool(revoked)
	sl.ExposedFileIDs = []string{}
	fromJSON(filesJSON, &sl.ExposedFileIDs)
	sl.CreatedAt = parseTime(created)
	return &sl, nil
}

func (s *SQLStore) ShareLinkByToken(ctx context.Context, token string) (*domain.ShareLink, error) {
	return scanShareLink(s.queryRow(ctx, `
		SELECT id, org_id, procurement_id, token, label, password_hash, expires_at, allow_download, include_company_scores, exposed_file_ids_json, access_count, last_accessed_at, revoked, created_by, created_at
		FROM share_links WHERE token = ?`, token))
}

func (s *SQLStore) ListShareLinks(ctx context.Context, orgID, procurementID string) ([]domain.ShareLink, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, procurement_id, token, label, password_hash, expires_at, allow_download, include_company_scores, exposed_file_ids_json, access_count, last_accessed_at, revoked, created_by, created_at
		FROM share_links WHERE org_id = ? AND procurement_id = ? ORDER BY created_at DESC`, orgID, procurementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ShareLink{}
	for rows.Next() {
		sl, err := scanShareLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *sl)
	}
	return out, rows.Err()
}

func (s *SQLStore) RevokeShareLink(ctx context.Context, orgID, shareID string) error {
	_, err := s.exec(ctx, `UPDATE share_links SET revoked = 1 WHERE org_id = ? AND id = ?`, orgID, shareID)
	return err
}

func (s *SQLStore) IncrementShareLinkAccess(ctx context.Context, shareID string, at time.Time) error {
	_, err := s.exec(ctx, `UPDATE share_links SET access_count = access_count + 1, last_accessed_at = ? WHERE id = ?`, fmtTime(at), shareID)
	return err
}
