package datastore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"evals.local/shared/core/domain"
)

// --- EvaluationWorkerQueuePort (Multi-pod safe batch claiming & heartbeat leasing) ---

func (s *SQLStore) CreateEvaluationRun(ctx context.Context, run *domain.EvaluationRun) error {
	now := time.Now().UTC()
	if run.ID == "" {
		run.ID = domain.NewID("evl")
	}
	if run.Status == "" {
		run.Status = domain.EvalStatusPending
	}
	if run.CreatedAt.IsZero() {
		run.CreatedAt = now
	}
	run.UpdatedAt = now
	if run.RiskFlags == nil {
		run.RiskFlags = []string{}
	}
	planJSON := ""
	if run.TeamPlan != nil {
		planJSON = toJSON(run.TeamPlan)
	}
	stdJSON := ""
	if run.StandardizedOutput != nil {
		stdJSON = toJSON(run.StandardizedOutput)
	}
	steeringJSON := "[]"
	if len(run.SteeringNotes) > 0 {
		steeringJSON = toJSON(run.SteeringNotes)
	}
	_, err := s.exec(ctx, `
		INSERT INTO evaluation_runs (
			id, org_id, procurement_id, company_id, requested_team_template_id, status, worker_id, lease_expires_at,
			attempt_count, debate_rounds_executed, team_plan_json, overall_score, verdict, eligibility_recommended,
			executive_summary, standardized_output_json, risk_flags_json, full_report_markdown, report_file_id, error_message, created_by,
			started_at, completed_at, created_at, updated_at, steering_notes_json, extra_prompt
		) VALUES (?, ?, ?, ?, ?, ?, '', '', 0, 0, ?, NULL, '', 0, '', ?, '[]', ?, '', '', ?, '', '', ?, ?, ?, ?)`,
		run.ID, run.OrgID, run.ProcurementID, run.CompanyID, run.RequestedTeamTemplateID, string(run.Status), planJSON,
		stdJSON, run.FullReportMarkdown, run.CreatedBy, fmtTime(run.CreatedAt), fmtTime(run.UpdatedAt), steeringJSON, run.ExtraPrompt)
	return err
}

func scanEvaluationRow(scanner interface{ Scan(...any) error }) (*domain.EvaluationRun, error) {
	var r domain.EvaluationRun
	var status, leaseExp, planJSON, stdJSON, flagsJSON, fullReport, started, completed, created, updated, steeringJSON, extraPrompt string
	var score sql.NullInt64
	var elig int
	err := scanner.Scan(
		&r.ID, &r.OrgID, &r.ProcurementID, &r.CompanyID, &r.CompanyName, &r.RequestedTeamTemplateID, &status, &r.WorkerID, &leaseExp,
		&r.AttemptCount, &r.DebateRoundsExecuted, &planJSON, &score, &r.Verdict, &elig, &r.ExecutiveSummary, &stdJSON, &flagsJSON,
		&fullReport, &r.ReportFileID, &r.ErrorMessage, &r.CreatedBy, &started, &completed, &created, &updated, &steeringJSON, &extraPrompt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	r.Status = domain.EvaluationStatus(status)
	r.LeaseExpiresAt = parseOptTime(leaseExp)
	if planJSON != "" {
		var plan domain.CompiledTeamPlan
		if json.Unmarshal([]byte(planJSON), &plan) == nil {
			r.TeamPlan = &plan
		}
	}
	if stdJSON != "" {
		var std domain.StandardizedEvaluationOutput
		if json.Unmarshal([]byte(stdJSON), &std) == nil {
			r.StandardizedOutput = &std
		}
	}
	if score.Valid {
		v := int(score.Int64)
		r.OverallScore = &v
	}
	r.EligibilityRecommended = intToBool(elig)
	r.RiskFlags = []string{}
	fromJSON(flagsJSON, &r.RiskFlags)
	r.FullReportMarkdown = fullReport
	r.SteeringNotes = []string{}
	if steeringJSON != "" && steeringJSON != "[]" {
		fromJSON(steeringJSON, &r.SteeringNotes)
	}
	r.ExtraPrompt = extraPrompt
	r.StartedAt = parseOptTime(started)
	r.CompletedAt = parseOptTime(completed)
	r.CreatedAt = parseTime(created)
	r.UpdatedAt = parseTime(updated)
	return &r, nil
}

const evalSelectBase = `
	SELECT e.id, e.org_id, e.procurement_id, e.company_id, COALESCE(cc.name, ''), e.requested_team_template_id, e.status, e.worker_id, e.lease_expires_at,
	       e.attempt_count, e.debate_rounds_executed, e.team_plan_json, e.overall_score, e.verdict, e.eligibility_recommended,
	       e.executive_summary, e.standardized_output_json, e.risk_flags_json, COALESCE(e.full_report_markdown, ''), e.report_file_id, e.error_message, e.created_by,
	       e.started_at, e.completed_at, e.created_at, e.updated_at,
	       COALESCE(e.steering_notes_json, '[]'), COALESCE(e.extra_prompt, '')
	FROM evaluation_runs e
	LEFT JOIN candidate_companies cc ON cc.id = e.company_id`

func (s *SQLStore) AppendEvaluationSteeringNote(ctx context.Context, orgID, evalID, note string) error {
	note = strings.TrimSpace(note)
	if note == "" {
		return nil
	}
	var existingJSON string
	err := s.queryRow(ctx, `SELECT COALESCE(steering_notes_json, '[]') FROM evaluation_runs WHERE id = ? AND org_id = ?`, evalID, orgID).Scan(&existingJSON)
	if err != nil {
		return err
	}
	var notes []string
	_ = json.Unmarshal([]byte(existingJSON), &notes)
	notes = append(notes, note)
	newJSON := toJSON(notes)
	nowStr := fmtTime(time.Now().UTC())
	_, err = s.exec(ctx, `UPDATE evaluation_runs SET steering_notes_json = ?, updated_at = ? WHERE id = ? AND org_id = ?`, newJSON, nowStr, evalID, orgID)
	return err
}

func (s *SQLStore) EvaluationRunByID(ctx context.Context, orgID, evalID string) (*domain.EvaluationRun, error) {
	q := evalSelectBase + ` WHERE e.id = ?`
	args := []any{evalID}
	if orgID != "" {
		q += ` AND e.org_id = ?`
		args = append(args, orgID)
	}
	run, err := scanEvaluationRow(s.queryRow(ctx, q, args...))
	if err != nil {
		return nil, err
	}
	agentRuns, err := s.listAgentRuns(ctx, run.ID)
	if err != nil {
		return nil, err
	}
	run.AgentRuns = agentRuns
	return run, nil
}

func (s *SQLStore) ListEvaluationRuns(ctx context.Context, orgID, procurementID, companyID string) ([]domain.EvaluationRun, error) {
	q := evalSelectBase + ` WHERE e.org_id = ?`
	args := []any{orgID}
	if procurementID != "" {
		q += ` AND e.procurement_id = ?`
		args = append(args, procurementID)
	}
	if companyID != "" {
		q += ` AND e.company_id = ?`
		args = append(args, companyID)
	}
	q += ` ORDER BY e.created_at DESC`
	rows, err := s.query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.EvaluationRun{}
	for rows.Next() {
		r, err := scanEvaluationRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].AgentRuns, _ = s.listAgentRuns(ctx, out[i].ID)
	}
	return out, nil
}

func (s *SQLStore) listAgentRuns(ctx context.Context, evalID string) ([]domain.EvaluationAgentRun, error) {
	rows, err := s.query(ctx, `
		SELECT id, evaluation_id, slot_key, agent_title, archetype, dimension, is_synthesizer, round_number, model_used, provider_used,
		       status, score, verdict, findings_markdown, reasoning_text, risk_flags_json, applied_rules_json, applied_concerns_json, duration_ms, created_at
		FROM evaluation_agent_runs
		WHERE evaluation_id = ?
		ORDER BY is_synthesizer ASC, round_number ASC, created_at ASC`, evalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.EvaluationAgentRun{}
	for rows.Next() {
		var ar domain.EvaluationAgentRun
		var arch, dim, flagsJSON, rulesJSON, concernsJSON, created string
		var isSynth int
		var score sql.NullInt64
		if err := rows.Scan(&ar.ID, &ar.EvaluationID, &ar.SlotKey, &ar.AgentTitle, &arch, &dim, &isSynth, &ar.RoundNumber, &ar.ModelUsed, &ar.ProviderUsed,
			&ar.Status, &score, &ar.Verdict, &ar.FindingsMarkdown, &ar.ReasoningText, &flagsJSON, &rulesJSON, &concernsJSON, &ar.DurationMs, &created); err != nil {
			return nil, err
		}
		ar.Archetype = domain.AgentArchetype(arch)
		ar.Dimension = domain.RuleDimension(dim)
		ar.IsSynthesizer = intToBool(isSynth)
		if ar.Archetype == "" {
			if ar.IsSynthesizer {
				ar.Archetype = domain.ArchetypeCoordinator
			} else {
				ar.Archetype = domain.ArchetypeResearcher
			}
		}
		if score.Valid {
			v := int(score.Int64)
			ar.Score = &v
		}
		ar.RiskFlags = []string{}
		ar.AppliedRules = []domain.AppliedRuleTrace{}
		ar.AppliedConcerns = []domain.AppliedConcernTrace{}
		fromJSON(flagsJSON, &ar.RiskFlags)
		fromJSON(rulesJSON, &ar.AppliedRules)
		fromJSON(concernsJSON, &ar.AppliedConcerns)
		ar.CreatedAt = parseTime(created)
		out = append(out, ar)
	}
	return out, rows.Err()
}

// ClaimPendingEvaluations atomically claims up to `limit` (~3) evaluations across multiple worker pods.
// On PostgreSQL it uses `FOR UPDATE SKIP LOCKED`; on SQLite it executes inside a serialized write transaction.
func (s *SQLStore) ClaimPendingEvaluations(
	ctx context.Context,
	workerID string,
	limit int,
	leaseDuration time.Duration,
	maxAttempts int,
) ([]domain.EvaluationRun, error) {
	if limit <= 0 {
		limit = 3
	}
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	now := time.Now().UTC()
	nowStr := fmtTime(now)
	leaseStr := fmtTime(now.Add(leaseDuration))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	selectQuery := `
		SELECT id FROM evaluation_runs
		WHERE (status = 'PENDING' OR (status = 'IN_PROGRESS' AND lease_expires_at <> '' AND lease_expires_at < ?))
		  AND attempt_count < ?
		ORDER BY created_at ASC
		LIMIT ?`
	if s.dialect == "postgres" {
		selectQuery += ` FOR UPDATE SKIP LOCKED`
	}

	rows, err := tx.QueryContext(ctx, s.rebind(selectQuery), nowStr, maxAttempts, limit)
	if err != nil {
		return nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if len(ids) == 0 {
		return nil, nil
	}

	for _, id := range ids {
		_, err := tx.ExecContext(ctx, s.rebind(`
			UPDATE evaluation_runs
			SET status = 'IN_PROGRESS',
			    worker_id = ?,
			    lease_expires_at = ?,
			    attempt_count = attempt_count + 1,
			    started_at = CASE WHEN started_at = '' THEN ? ELSE started_at END,
			    updated_at = ?
			WHERE id = ?`),
			workerID, leaseStr, nowStr, nowStr, id)
		if err != nil {
			return nil, err
		}
		_, _ = tx.ExecContext(ctx, s.rebind(`
			UPDATE candidate_companies
			SET latest_evaluation_id = ?,
			    latest_evaluation_status = 'IN_PROGRESS',
			    stage = CASE WHEN stage = 'IDENTIFIED' THEN 'EVALUATING' ELSE stage END,
			    updated_at = ?
			WHERE id = (SELECT company_id FROM evaluation_runs WHERE id = ?)`),
			id, nowStr, id)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	claimed := make([]domain.EvaluationRun, 0, len(ids))
	for _, id := range ids {
		r, err := s.EvaluationRunByID(ctx, "", id)
		if err == nil {
			claimed = append(claimed, *r)
		}
	}
	return claimed, nil
}

func (s *SQLStore) RenewEvaluationLease(ctx context.Context, evalID, workerID string, leaseDuration time.Duration) error {
	now := time.Now().UTC()
	_, err := s.exec(ctx, `
		UPDATE evaluation_runs SET lease_expires_at = ?, updated_at = ?
		WHERE id = ? AND worker_id = ? AND status = 'IN_PROGRESS'`,
		fmtTime(now.Add(leaseDuration)), fmtTime(now), evalID, workerID)
	return err
}

func (s *SQLStore) SaveEvaluationTeamPlan(ctx context.Context, evalID string, plan domain.CompiledTeamPlan) error {
	_, err := s.exec(ctx, `UPDATE evaluation_runs SET team_plan_json = ?, updated_at = ? WHERE id = ?`,
		toJSON(plan), fmtTime(time.Now().UTC()), evalID)
	return err
}

func (s *SQLStore) UpsertEvaluationAgentRun(ctx context.Context, ar *domain.EvaluationAgentRun) error {
	if ar.ID == "" {
		ar.ID = domain.NewID("agr")
	}
	if ar.CreatedAt.IsZero() {
		ar.CreatedAt = time.Now().UTC()
	}
	if ar.RiskFlags == nil {
		ar.RiskFlags = []string{}
	}
	if ar.AppliedRules == nil {
		ar.AppliedRules = []domain.AppliedRuleTrace{}
	}
	if ar.AppliedConcerns == nil {
		ar.AppliedConcerns = []domain.AppliedConcernTrace{}
	}
	if ar.RoundNumber <= 0 {
		ar.RoundNumber = 1
	}
	var score any
	if ar.Score != nil {
		score = *ar.Score
	}
	_, err := s.exec(ctx, `
		INSERT INTO evaluation_agent_runs (
			id, evaluation_id, slot_key, agent_title, archetype, dimension, is_synthesizer, round_number, model_used, provider_used,
			status, score, verdict, findings_markdown, reasoning_text, risk_flags_json, applied_rules_json, applied_concerns_json, duration_ms, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (evaluation_id, slot_key) DO UPDATE SET
			agent_title = EXCLUDED.agent_title,
			archetype = EXCLUDED.archetype,
			round_number = EXCLUDED.round_number,
			model_used = EXCLUDED.model_used,
			provider_used = EXCLUDED.provider_used,
			status = EXCLUDED.status,
			score = EXCLUDED.score,
			verdict = EXCLUDED.verdict,
			findings_markdown = EXCLUDED.findings_markdown,
			reasoning_text = EXCLUDED.reasoning_text,
			risk_flags_json = EXCLUDED.risk_flags_json,
			applied_rules_json = EXCLUDED.applied_rules_json,
			applied_concerns_json = EXCLUDED.applied_concerns_json,
			duration_ms = EXCLUDED.duration_ms`,
		ar.ID, ar.EvaluationID, ar.SlotKey, ar.AgentTitle, string(ar.Archetype), string(ar.Dimension), boolToInt(ar.IsSynthesizer),
		ar.RoundNumber, ar.ModelUsed, ar.ProviderUsed, ar.Status, score, ar.Verdict, ar.FindingsMarkdown, ar.ReasoningText,
		toJSON(ar.RiskFlags), toJSON(ar.AppliedRules), toJSON(ar.AppliedConcerns), ar.DurationMs, fmtTime(ar.CreatedAt))
	return err
}

func (s *SQLStore) CompleteEvaluationRun(ctx context.Context, run *domain.EvaluationRun) error {
	now := time.Now().UTC()
	run.Status = domain.EvalStatusCompleted
	run.CompletedAt = &now
	run.UpdatedAt = now
	if run.RiskFlags == nil {
		run.RiskFlags = []string{}
	}
	var score any
	if run.OverallScore != nil {
		score = *run.OverallScore
	}
	stdJSON := ""
	if run.StandardizedOutput != nil {
		stdJSON = toJSON(run.StandardizedOutput)
	}
	_, err := s.exec(ctx, `
		UPDATE evaluation_runs SET
			status = 'COMPLETED',
			lease_expires_at = '',
			debate_rounds_executed = ?,
			overall_score = ?,
			verdict = ?,
			eligibility_recommended = ?,
			executive_summary = ?,
			standardized_output_json = ?,
			risk_flags_json = ?,
			full_report_markdown = ?,
			report_file_id = ?,
			error_message = '',
			completed_at = ?,
			updated_at = ?
		WHERE id = ?`,
		run.DebateRoundsExecuted, score, run.Verdict, boolToInt(run.EligibilityRecommended), run.ExecutiveSummary,
		stdJSON, toJSON(run.RiskFlags), run.FullReportMarkdown, run.ReportFileID, fmtTime(now), fmtTime(now), run.ID)
	if err != nil {
		return err
	}

	nextStage := domain.StageEligible
	if !run.EligibilityRecommended || run.Verdict == "REJECTED" || run.Verdict == "FAIL" {
		nextStage = domain.StageRejected
	}
	_, _ = s.exec(ctx, `
		UPDATE candidate_companies SET
			latest_evaluation_id = ?,
			latest_evaluation_status = 'COMPLETED',
			latest_score = ?,
			latest_verdict = ?,
			latest_output_json = ?,
			eligible_for_next_step = ?,
			stage = CASE WHEN stage IN ('IDENTIFIED', 'EVALUATING') THEN ? ELSE stage END,
			updated_at = ?
		WHERE id = ?`,
		run.ID, score, run.Verdict, stdJSON, boolToInt(run.EligibilityRecommended), string(nextStage), fmtTime(now), run.CompanyID)
	return nil
}

func (s *SQLStore) FailEvaluationRun(ctx context.Context, evalID, errMsg string) error {
	nowStr := fmtTime(time.Now().UTC())
	_, err := s.exec(ctx, `
		UPDATE evaluation_runs SET status = 'FAILED', lease_expires_at = '', error_message = ?, completed_at = ?, updated_at = ?
		WHERE id = ?`, errMsg, nowStr, nowStr, evalID)
	if err == nil {
		_, _ = s.exec(ctx, `
			UPDATE candidate_companies SET
				latest_evaluation_status = 'FAILED',
				stage = CASE WHEN stage = 'EVALUATING' THEN 'IDENTIFIED' ELSE stage END,
				updated_at = ?
			WHERE id = (SELECT company_id FROM evaluation_runs WHERE id = ?)`, nowStr, evalID)
	}
	return err
}
