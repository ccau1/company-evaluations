package datastore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

const tsLayout = "2006-01-02T15:04:05.000000Z"

func fmtTime(t time.Time) string {
	if t.IsZero() {
		t = time.Now().UTC()
	}
	return t.UTC().Format(tsLayout)
}

func fmtOptTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(tsLayout)
}

func parseTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	if t, err := time.Parse(tsLayout, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t
	}
	return time.Time{}
}

func parseOptTime(s string) *time.Time {
	if s == "" {
		return nil
	}
	t := parseTime(s)
	if t.IsZero() {
		return nil
	}
	return &t
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func intToBool(v int) bool {
	return v != 0
}

func toJSON(v any) string {
	if v == nil {
		return "[]"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func fromJSON(raw string, dest any) {
	if raw == "" {
		return
	}
	_ = json.Unmarshal([]byte(raw), dest)
}

type SQLStore struct {
	db      *sql.DB
	dialect string // "postgres" or "sqlite"
}

// Open connects to PostgreSQL when databaseURL starts with postgres:// or postgresql://,
// and otherwise opens a WAL-enabled SQLite database (zero-setup local fallback, matching drawdiagrams).
func Open(ctx context.Context, databaseURL, dataDir string) (*SQLStore, error) {
	raw := strings.TrimSpace(databaseURL)
	lower := strings.ToLower(raw)

	var db *sql.DB
	var dialect string
	var err error

	switch {
	case strings.HasPrefix(lower, "postgres://"), strings.HasPrefix(lower, "postgresql://"):
		dialect = "postgres"
		db, err = sql.Open("pgx", raw)
		if err != nil {
			return nil, fmt.Errorf("open postgres: %w", err)
		}
		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(5)
		db.SetConnMaxLifetime(30 * time.Minute)

	default:
		dialect = "sqlite"
		path := raw
		if path == "" {
			if dataDir == "" {
				dataDir = "./data"
			}
			path = filepath.Join(dataDir, "evals.sqlite")
		}
		path = strings.TrimPrefix(path, "sqlite3://")
		path = strings.TrimPrefix(path, "sqlite://")
		path = strings.TrimPrefix(path, "file:")
		if path != ":memory:" {
			if dir := filepath.Dir(path); dir != "" && dir != "." {
				if mkErr := os.MkdirAll(dir, 0o755); mkErr != nil {
					return nil, mkErr
				}
			}
		}
		dsn := path
		if !strings.Contains(dsn, "?") {
			dsn += "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)"
		}
		db, err = sql.Open("sqlite", dsn)
		if err != nil {
			return nil, fmt.Errorf("open sqlite: %w", err)
		}
		db.SetMaxOpenConns(1)
	}

	st := &SQLStore{db: db, dialect: dialect}
	var lastErr error
	for attempt := 0; attempt < 15; attempt++ {
		if lastErr = st.migrate(ctx); lastErr == nil {
			return st, nil
		}
		if dialect != "postgres" {
			break
		}
		time.Sleep(1500 * time.Millisecond)
	}
	_ = db.Close()
	return nil, fmt.Errorf("migrate %s schema: %w", dialect, lastErr)
}

func (s *SQLStore) BackendName() string { return s.dialect }
func (s *SQLStore) Close() error        { return s.db.Close() }

// rebind converts '?' placeholders into '$1, $2, ...' for PostgreSQL.
func (s *SQLStore) rebind(query string) string {
	if s.dialect != "postgres" {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func (s *SQLStore) exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return s.db.ExecContext(ctx, s.rebind(query), args...)
}

func (s *SQLStore) query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return s.db.QueryContext(ctx, s.rebind(query), args...)
}

func (s *SQLStore) queryRow(ctx context.Context, query string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, s.rebind(query), args...)
}

var schemaDDL = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		username TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL,
		password_hash TEXT NOT NULL DEFAULT '',
		provider TEXT NOT NULL DEFAULT '',
		provider_id TEXT NOT NULL DEFAULT '',
		avatar TEXT NOT NULL DEFAULT '',
		email_verified INTEGER NOT NULL DEFAULT 0,
		global_role TEXT NOT NULL DEFAULT 'USER',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS organizations (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		slug TEXT UNIQUE NOT NULL,
		owner_id TEXT NOT NULL,
		allowed_sso_domains_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS org_members (
		org_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		role TEXT NOT NULL,
		joined_at TEXT NOT NULL,
		PRIMARY KEY (org_id, user_id)
	)`,
	`CREATE TABLE IF NOT EXISTS teams (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS team_members (
		team_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		PRIMARY KEY (team_id, user_id)
	)`,
	`CREATE TABLE IF NOT EXISTS org_invitations (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		team_id TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL,
		role TEXT NOT NULL,
		token TEXT UNIQUE NOT NULL,
		status TEXT NOT NULL,
		invited_by TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS user_permissions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		org_id TEXT NOT NULL DEFAULT '',
		action TEXT NOT NULL,
		effect TEXT NOT NULL,
		created_at TEXT NOT NULL,
		UNIQUE (user_id, org_id, action)
	)`,
	`CREATE TABLE IF NOT EXISTS models (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		provider TEXT NOT NULL,
		base_url TEXT NOT NULL DEFAULT '',
		api_key TEXT NOT NULL DEFAULT '',
		model_id TEXT NOT NULL,
		temperature DOUBLE PRECISION,
		sort_order INTEGER NOT NULL DEFAULT 0,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS slot_model_defaults (
		org_id TEXT NOT NULL,
		slot_key TEXT NOT NULL,
		model_id TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		PRIMARY KEY (org_id, slot_key)
	)`,
	`CREATE TABLE IF NOT EXISTS clients (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		industry TEXT NOT NULL DEFAULT '',
		website TEXT NOT NULL DEFAULT '',
		primary_contact_name TEXT NOT NULL DEFAULT '',
		primary_contact_email TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		assigned_user_ids_json TEXT NOT NULL DEFAULT '[]',
		assigned_team_ids_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS contract_plans (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		client_id TEXT NOT NULL,
		plan_name TEXT NOT NULL,
		tier TEXT NOT NULL,
		status TEXT NOT NULL,
		annual_value_usd DOUBLE PRECISION NOT NULL DEFAULT 0,
		max_procurements INTEGER NOT NULL DEFAULT 10,
		max_evaluations_per_procurement INTEGER NOT NULL DEFAULT 20,
		includes_procurement_assistance INTEGER NOT NULL DEFAULT 1,
		start_date TEXT NOT NULL DEFAULT '',
		end_date TEXT NOT NULL DEFAULT '',
		scope_notes TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS base_rules (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		title TEXT NOT NULL,
		instruction TEXT NOT NULL,
		dimension TEXT NOT NULL DEFAULT 'all',
		priority INTEGER NOT NULL DEFAULT 1,
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS sectors (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		slug TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		parameters_json TEXT NOT NULL DEFAULT '{}',
		rules_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS team_blueprints (
		org_id TEXT PRIMARY KEY,
		id TEXT NOT NULL,
		name TEXT NOT NULL,
		max_agents INTEGER NOT NULL DEFAULT 4,
		slots_json TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS procurements (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		client_id TEXT NOT NULL,
		contract_id TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL,
		code TEXT NOT NULL,
		status TEXT NOT NULL,
		default_sector_id TEXT NOT NULL DEFAULT '',
		budget_range_usd TEXT NOT NULL DEFAULT '',
		target_completion_date TEXT NOT NULL DEFAULT '',
		client_expectations TEXT NOT NULL DEFAULT '',
		rules_json TEXT NOT NULL DEFAULT '[]',
		slot_model_overrides_json TEXT NOT NULL DEFAULT '{}',
		created_by TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS candidate_companies (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		sector_id TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL,
		website TEXT NOT NULL DEFAULT '',
		country TEXT NOT NULL DEFAULT '',
		headcount_range TEXT NOT NULL DEFAULT '',
		estimated_debt_to_equity DOUBLE PRECISION,
		estimated_runway_months INTEGER,
		years_in_market INTEGER,
		compliance_certs_json TEXT NOT NULL DEFAULT '[]',
		backing_summary TEXT NOT NULL DEFAULT '',
		market_connection_notes TEXT NOT NULL DEFAULT '',
		additional_context TEXT NOT NULL DEFAULT '',
		stage TEXT NOT NULL DEFAULT 'IDENTIFIED',
		eligible_for_next_step INTEGER NOT NULL DEFAULT 0,
		latest_evaluation_id TEXT NOT NULL DEFAULT '',
		latest_evaluation_status TEXT NOT NULL DEFAULT '',
		latest_score INTEGER,
		latest_verdict TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS procurement_files (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		company_id TEXT NOT NULL DEFAULT '',
		note_id TEXT NOT NULL DEFAULT '',
		evaluation_id TEXT NOT NULL DEFAULT '',
		file_name TEXT NOT NULL,
		mime_type TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		storage_key TEXT NOT NULL,
		category TEXT NOT NULL,
		uploaded_by TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS company_notes (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		company_id TEXT NOT NULL,
		author_id TEXT NOT NULL,
		author_name TEXT NOT NULL,
		content TEXT NOT NULL,
		stage_at_note TEXT NOT NULL DEFAULT '',
		attachment_file_ids_json TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS scheduled_meetings (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		company_id TEXT NOT NULL DEFAULT '',
		title TEXT NOT NULL,
		agenda TEXT NOT NULL DEFAULT '',
		meeting_link TEXT NOT NULL DEFAULT '',
		location TEXT NOT NULL DEFAULT '',
		start_time TEXT NOT NULL,
		end_time TEXT NOT NULL,
		attendees_json TEXT NOT NULL DEFAULT '[]',
		status TEXT NOT NULL DEFAULT 'SCHEDULED',
		created_by TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS share_links (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		token TEXT UNIQUE NOT NULL,
		label TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		expires_at TEXT NOT NULL DEFAULT '',
		allow_download INTEGER NOT NULL DEFAULT 1,
		include_company_scores INTEGER NOT NULL DEFAULT 1,
		exposed_file_ids_json TEXT NOT NULL DEFAULT '[]',
		access_count INTEGER NOT NULL DEFAULT 0,
		last_accessed_at TEXT NOT NULL DEFAULT '',
		revoked INTEGER NOT NULL DEFAULT 0,
		created_by TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS evaluation_runs (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		procurement_id TEXT NOT NULL,
		company_id TEXT NOT NULL,
		status TEXT NOT NULL,
		worker_id TEXT NOT NULL DEFAULT '',
		lease_expires_at TEXT NOT NULL DEFAULT '',
		attempt_count INTEGER NOT NULL DEFAULT 0,
		team_plan_json TEXT NOT NULL DEFAULT '',
		overall_score INTEGER,
		verdict TEXT NOT NULL DEFAULT '',
		eligibility_recommended INTEGER NOT NULL DEFAULT 0,
		executive_summary TEXT NOT NULL DEFAULT '',
		risk_flags_json TEXT NOT NULL DEFAULT '[]',
		report_file_id TEXT NOT NULL DEFAULT '',
		error_message TEXT NOT NULL DEFAULT '',
		created_by TEXT NOT NULL DEFAULT '',
		started_at TEXT NOT NULL DEFAULT '',
		completed_at TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE INDEX IF NOT EXISTS idx_eval_runs_queue ON evaluation_runs(status, lease_expires_at, created_at)`,
	`CREATE TABLE IF NOT EXISTS evaluation_agent_runs (
		id TEXT PRIMARY KEY,
		evaluation_id TEXT NOT NULL,
		slot_key TEXT NOT NULL,
		agent_title TEXT NOT NULL,
		dimension TEXT NOT NULL,
		is_synthesizer INTEGER NOT NULL DEFAULT 0,
		model_used TEXT NOT NULL DEFAULT '',
		provider_used TEXT NOT NULL DEFAULT '',
		status TEXT NOT NULL,
		score INTEGER,
		verdict TEXT NOT NULL DEFAULT '',
		findings_markdown TEXT NOT NULL DEFAULT '',
		reasoning_text TEXT NOT NULL DEFAULT '',
		risk_flags_json TEXT NOT NULL DEFAULT '[]',
		applied_rules_json TEXT NOT NULL DEFAULT '[]',
		duration_ms INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		UNIQUE (evaluation_id, slot_key)
	)`,
	`CREATE TABLE IF NOT EXISTS rule_groups (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		layer_scope TEXT NOT NULL DEFAULT 'REUSABLE',
		default_topic TEXT NOT NULL DEFAULT 'all',
		conditions_json TEXT NOT NULL DEFAULT '[]',
		rules_json TEXT NOT NULL DEFAULT '[]',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS org_audit_concerns (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		title TEXT NOT NULL,
		concern TEXT NOT NULL,
		severity TEXT NOT NULL DEFAULT 'HIGH',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS agent_templates (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		slug TEXT NOT NULL,
		name TEXT NOT NULL,
		archetype TEXT NOT NULL,
		role_focus TEXT NOT NULL DEFAULT '',
		system_prompt_addon TEXT NOT NULL DEFAULT '',
		subscribed_domains_json TEXT NOT NULL DEFAULT '[]',
		attached_rule_group_ids_json TEXT NOT NULL DEFAULT '[]',
		default_model_id TEXT NOT NULL DEFAULT '',
		updated_at TEXT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS team_templates (
		id TEXT PRIMARY KEY,
		org_id TEXT NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		workflow_mode TEXT NOT NULL DEFAULT 'RESEARCH_AUDIT_SYNTHESIS',
		debate_rounds INTEGER NOT NULL DEFAULT 1,
		is_default INTEGER NOT NULL DEFAULT 0,
		slots_json TEXT NOT NULL DEFAULT '[]',
		updated_at TEXT NOT NULL
	)`,
}

var additiveColumns = []struct {
	table  string
	colDef string
}{
	{"organizations", "ai_settings_json TEXT NOT NULL DEFAULT '{}'"},
	{"models", "reasoning_effort TEXT NOT NULL DEFAULT ''"},
	{"models", "cost_tier TEXT NOT NULL DEFAULT ''"},
	{"base_rules", "severity TEXT NOT NULL DEFAULT 'MUST_HAVE'"},
	{"base_rules", "override_key TEXT NOT NULL DEFAULT ''"},
	{"base_rules", "conditions_json TEXT NOT NULL DEFAULT '[]'"},
	{"sectors", "attached_rule_group_ids_json TEXT NOT NULL DEFAULT '[]'"},
	{"sectors", "audit_concerns_json TEXT NOT NULL DEFAULT '[]'"},
	{"sectors", "default_team_template_id TEXT NOT NULL DEFAULT ''"},
	{"sectors", "team_bindings_json TEXT NOT NULL DEFAULT '[]'"},
	{"clients", "attached_rule_group_ids_json TEXT NOT NULL DEFAULT '[]'"},
	{"clients", "rules_json TEXT NOT NULL DEFAULT '[]'"},
	{"clients", "audit_concerns_json TEXT NOT NULL DEFAULT '[]'"},
	{"procurements", "team_template_id TEXT NOT NULL DEFAULT ''"},
	{"procurements", "attached_rule_group_ids_json TEXT NOT NULL DEFAULT '[]'"},
	{"procurements", "audit_concerns_json TEXT NOT NULL DEFAULT '[]'"},
	{"evaluation_runs", "requested_team_template_id TEXT NOT NULL DEFAULT ''"},
	{"evaluation_runs", "debate_rounds_executed INTEGER NOT NULL DEFAULT 0"},
	{"evaluation_runs", "standardized_output_json TEXT NOT NULL DEFAULT ''"},
	{"evaluation_runs", "steering_notes_json TEXT NOT NULL DEFAULT '[]'"},
	{"evaluation_runs", "extra_prompt TEXT NOT NULL DEFAULT ''"},
	{"evaluation_runs", "full_report_markdown TEXT NOT NULL DEFAULT ''"},
	{"candidate_companies", "latest_output_json TEXT NOT NULL DEFAULT ''"},
	{"agent_templates", "default_reasoning_effort TEXT NOT NULL DEFAULT ''"},
	{"team_templates", "enable_gate_short_circuit INTEGER NOT NULL DEFAULT 0"},
	{"evaluation_agent_runs", "archetype TEXT NOT NULL DEFAULT ''"},
	{"evaluation_agent_runs", "round_number INTEGER NOT NULL DEFAULT 1"},
	{"evaluation_agent_runs", "applied_concerns_json TEXT NOT NULL DEFAULT '[]'"},
}

func (s *SQLStore) migrate(ctx context.Context) error {
	for _, stmt := range schemaDDL {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("ddl failed (%s): %w", stmt[:40], err)
		}
	}
	for _, ac := range additiveColumns {
		var alter string
		if s.dialect == "postgres" {
			alter = fmt.Sprintf("ALTER TABLE %s ADD COLUMN IF NOT EXISTS %s", ac.table, ac.colDef)
		} else {
			alter = fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s", ac.table, ac.colDef)
		}
		if _, err := s.db.ExecContext(ctx, alter); err != nil {
			msg := strings.ToLower(err.Error())
			if strings.Contains(msg, "duplicate column") || strings.Contains(msg, "already exists") {
				continue
			}
			return fmt.Errorf("alter %s failed: %w", ac.table, err)
		}
	}
	return nil
}
