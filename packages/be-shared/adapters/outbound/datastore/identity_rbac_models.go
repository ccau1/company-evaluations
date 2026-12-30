package datastore

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"evals.local/shared/core/domain"
)

// --- IdentityRepository ---

func (s *SQLStore) CreateUser(ctx context.Context, u *domain.User) error {
	if u.ID == "" {
		u.ID = domain.NewID("usr")
	}
	if u.GlobalRole == "" {
		u.GlobalRole = domain.GlobalRoleUser
	}
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.HasPassword = u.PasswordHash != ""

	_, err := s.exec(ctx, `
		INSERT INTO users (id, email, username, name, password_hash, provider, provider_id, avatar, email_verified, global_role, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Email, u.Username, u.Name, u.PasswordHash, u.Provider, u.ProviderID, u.Avatar,
		boolToInt(u.EmailVerified), string(u.GlobalRole), fmtTime(u.CreatedAt),
	)
	if err != nil {
		return domain.ErrConflict
	}
	return nil
}

func scanUserRow(scanner interface{ Scan(...any) error }) (*domain.User, error) {
	var u domain.User
	var verified int
	var gRole, created string
	err := scanner.Scan(
		&u.ID, &u.Email, &u.Username, &u.Name, &u.PasswordHash,
		&u.Provider, &u.ProviderID, &u.Avatar, &verified, &gRole, &created,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	u.EmailVerified = intToBool(verified)
	u.GlobalRole = domain.GlobalRole(gRole)
	u.HasPassword = u.PasswordHash != ""
	u.CreatedAt = parseTime(created)
	return &u, nil
}

const userCols = `id, email, username, name, password_hash, provider, provider_id, avatar, email_verified, global_role, created_at`

func (s *SQLStore) UserByID(ctx context.Context, id string) (*domain.User, error) {
	return scanUserRow(s.queryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = ?`, id))
}

func (s *SQLStore) UserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return scanUserRow(s.queryRow(ctx, `SELECT `+userCols+` FROM users WHERE email = ?`, strings.ToLower(strings.TrimSpace(email))))
}

func (s *SQLStore) UserByUsername(ctx context.Context, username string) (*domain.User, error) {
	if username == "" {
		return nil, domain.ErrNotFound
	}
	return scanUserRow(s.queryRow(ctx, `SELECT `+userCols+` FROM users WHERE username = ?`, username))
}

func (s *SQLStore) UserByProvider(ctx context.Context, provider, providerID string) (*domain.User, error) {
	return scanUserRow(s.queryRow(ctx, `SELECT `+userCols+` FROM users WHERE provider = ? AND provider_id = ?`, provider, providerID))
}

func (s *SQLStore) LinkUserProvider(ctx context.Context, userID, provider, providerID, avatar string, verified bool) error {
	_, err := s.exec(ctx, `UPDATE users SET provider = ?, provider_id = ?, avatar = ?, email_verified = ? WHERE id = ?`,
		provider, providerID, avatar, boolToInt(verified), userID)
	return err
}

func (s *SQLStore) UpdateUserPassword(ctx context.Context, userID, passwordHash string) error {
	_, err := s.exec(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, userID)
	return err
}

func (s *SQLStore) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.queryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *SQLStore) CreateOrganization(ctx context.Context, org *domain.Organization, ownerRole domain.OrgRole) error {
	if org.ID == "" {
		org.ID = domain.NewID("org")
	}
	if org.CreatedAt.IsZero() {
		org.CreatedAt = time.Now().UTC()
	}
	if org.AllowedSSODomains == nil {
		org.AllowedSSODomains = []string{}
	}
	org.AISettings = org.AISettings.Normalized()
	_, err := s.exec(ctx, `INSERT INTO organizations (id, name, slug, owner_id, allowed_sso_domains_json, ai_settings_json, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		org.ID, org.Name, org.Slug, org.OwnerID, toJSON(org.AllowedSSODomains), toJSON(org.AISettings), fmtTime(org.CreatedAt))
	if err != nil {
		return err
	}
	if org.OwnerID != "" {
		if ownerRole == "" {
			ownerRole = domain.OrgRoleAdmin
		}
		return s.UpsertOrgMember(ctx, org.ID, org.OwnerID, ownerRole)
	}
	return nil
}

func (s *SQLStore) UpdateOrganization(ctx context.Context, org *domain.Organization) error {
	if org.AllowedSSODomains == nil {
		org.AllowedSSODomains = []string{}
	}
	org.AISettings = org.AISettings.Normalized()
	_, err := s.exec(ctx, `UPDATE organizations SET name = ?, slug = ?, allowed_sso_domains_json = ?, ai_settings_json = ? WHERE id = ?`,
		org.Name, org.Slug, toJSON(org.AllowedSSODomains), toJSON(org.AISettings), org.ID)
	return err
}

func (s *SQLStore) OrganizationByID(ctx context.Context, id string) (*domain.Organization, error) {
	var o domain.Organization
	var domainsJSON, aiJSON, created string
	err := s.queryRow(ctx, `SELECT id, name, slug, owner_id, allowed_sso_domains_json, ai_settings_json, created_at FROM organizations WHERE id = ?`, id).
		Scan(&o.ID, &o.Name, &o.Slug, &o.OwnerID, &domainsJSON, &aiJSON, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	o.AllowedSSODomains = []string{}
	fromJSON(domainsJSON, &o.AllowedSSODomains)
	fromJSON(aiJSON, &o.AISettings)
	o.AISettings = o.AISettings.Normalized()
	o.CreatedAt = parseTime(created)
	return &o, nil
}

func (s *SQLStore) OrganizationsForUser(ctx context.Context, userID string) ([]domain.Organization, error) {
	rows, err := s.query(ctx, `
		SELECT o.id, o.name, o.slug, o.owner_id, o.allowed_sso_domains_json, o.ai_settings_json, o.created_at
		FROM organizations o
		JOIN org_members m ON m.org_id = o.id
		WHERE m.user_id = ?
		ORDER BY o.created_at ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Organization{}
	for rows.Next() {
		var o domain.Organization
		var domainsJSON, aiJSON, created string
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.OwnerID, &domainsJSON, &aiJSON, &created); err != nil {
			return nil, err
		}
		o.AllowedSSODomains = []string{}
		fromJSON(domainsJSON, &o.AllowedSSODomains)
		fromJSON(aiJSON, &o.AISettings)
		o.AISettings = o.AISettings.Normalized()
		o.CreatedAt = parseTime(created)
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *SQLStore) FindOrganizationsBySSODomain(ctx context.Context, emailDomain string) ([]domain.Organization, error) {
	emailDomain = strings.ToLower(strings.TrimSpace(emailDomain))
	if emailDomain == "" {
		return nil, nil
	}
	rows, err := s.query(ctx, `SELECT id, name, slug, owner_id, allowed_sso_domains_json, ai_settings_json, created_at FROM organizations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Organization
	for rows.Next() {
		var o domain.Organization
		var domainsJSON, aiJSON, created string
		if err := rows.Scan(&o.ID, &o.Name, &o.Slug, &o.OwnerID, &domainsJSON, &aiJSON, &created); err != nil {
			return nil, err
		}
		o.AllowedSSODomains = []string{}
		fromJSON(domainsJSON, &o.AllowedSSODomains)
		fromJSON(aiJSON, &o.AISettings)
		o.AISettings = o.AISettings.Normalized()
		o.CreatedAt = parseTime(created)
		for _, d := range o.AllowedSSODomains {
			if strings.EqualFold(strings.TrimSpace(d), emailDomain) {
				out = append(out, o)
				break
			}
		}
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertOrgMember(ctx context.Context, orgID, userID string, role domain.OrgRole) error {
	_, err := s.exec(ctx, `
		INSERT INTO org_members (org_id, user_id, role, joined_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (org_id, user_id) DO UPDATE SET role = EXCLUDED.role`,
		orgID, userID, string(role), fmtTime(time.Now().UTC()))
	return err
}

func (s *SQLStore) RemoveOrgMember(ctx context.Context, orgID, userID string) error {
	_, err := s.exec(ctx, `DELETE FROM org_members WHERE org_id = ? AND user_id = ?`, orgID, userID)
	return err
}

func (s *SQLStore) OrgMemberRole(ctx context.Context, orgID, userID string) (domain.OrgRole, bool, error) {
	var r string
	err := s.queryRow(ctx, `SELECT role FROM org_members WHERE org_id = ? AND user_id = ?`, orgID, userID).Scan(&r)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return domain.OrgRole(r), true, nil
}

func (s *SQLStore) ListOrgMembers(ctx context.Context, orgID string) ([]domain.OrgMember, error) {
	rows, err := s.query(ctx, `
		SELECT m.org_id, m.user_id, m.role, m.joined_at, u.email, u.name, u.provider
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.org_id = ?
		ORDER BY m.joined_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.OrgMember{}
	for rows.Next() {
		var m domain.OrgMember
		var r, joined string
		if err := rows.Scan(&m.OrgID, &m.UserID, &r, &joined, &m.UserEmail, &m.UserName, &m.Provider); err != nil {
			return nil, err
		}
		m.Role = domain.OrgRole(r)
		m.JoinedAt = parseTime(joined)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateTeam(ctx context.Context, team *domain.Team) error {
	if team.ID == "" {
		team.ID = domain.NewID("team")
	}
	if team.CreatedAt.IsZero() {
		team.CreatedAt = time.Now().UTC()
	}
	_, err := s.exec(ctx, `INSERT INTO teams (id, org_id, name, description, created_at) VALUES (?, ?, ?, ?, ?)`,
		team.ID, team.OrgID, team.Name, team.Description, fmtTime(team.CreatedAt))
	if err != nil {
		return err
	}
	if len(team.MemberIDs) > 0 {
		return s.SetTeamMembers(ctx, team.ID, team.MemberIDs)
	}
	team.MemberIDs = []string{}
	return nil
}

func (s *SQLStore) UpdateTeam(ctx context.Context, team *domain.Team) error {
	_, err := s.exec(ctx, `UPDATE teams SET name = ?, description = ? WHERE id = ? AND org_id = ?`,
		team.Name, team.Description, team.ID, team.OrgID)
	if err != nil {
		return err
	}
	return s.SetTeamMembers(ctx, team.ID, team.MemberIDs)
}

func (s *SQLStore) DeleteTeam(ctx context.Context, orgID, teamID string) error {
	_, _ = s.exec(ctx, `DELETE FROM team_members WHERE team_id = ?`, teamID)
	_, err := s.exec(ctx, `DELETE FROM teams WHERE id = ? AND org_id = ?`, teamID, orgID)
	return err
}

func (s *SQLStore) SetTeamMembers(ctx context.Context, teamID string, userIDs []string) error {
	if _, err := s.exec(ctx, `DELETE FROM team_members WHERE team_id = ?`, teamID); err != nil {
		return err
	}
	for _, uid := range userIDs {
		if uid == "" {
			continue
		}
		if _, err := s.exec(ctx, `INSERT INTO team_members (team_id, user_id) VALUES (?, ?) ON CONFLICT DO NOTHING`, teamID, uid); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) ListTeams(ctx context.Context, orgID string) ([]domain.Team, error) {
	rows, err := s.query(ctx, `SELECT id, org_id, name, description, created_at FROM teams WHERE org_id = ? ORDER BY created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Team{}
	for rows.Next() {
		var t domain.Team
		var created string
		if err := rows.Scan(&t.ID, &t.OrgID, &t.Name, &t.Description, &created); err != nil {
			return nil, err
		}
		t.CreatedAt = parseTime(created)
		t.MemberIDs = []string{}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		mRows, err := s.query(ctx, `SELECT user_id FROM team_members WHERE team_id = ?`, out[i].ID)
		if err == nil {
			for mRows.Next() {
				var uid string
				if mRows.Scan(&uid) == nil {
					out[i].MemberIDs = append(out[i].MemberIDs, uid)
				}
			}
			mRows.Close()
		}
	}
	return out, nil
}

func (s *SQLStore) TeamIDsForUser(ctx context.Context, orgID, userID string) ([]string, error) {
	rows, err := s.query(ctx, `
		SELECT t.id FROM teams t
		JOIN team_members tm ON tm.team_id = t.id
		WHERE t.org_id = ? AND tm.user_id = ?`, orgID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *SQLStore) CreateInvitation(ctx context.Context, inv *domain.OrgInvitation) error {
	if inv.ID == "" {
		inv.ID = domain.NewID("inv")
	}
	if inv.Token == "" {
		inv.Token = domain.NewID("invtok")
	}
	if inv.Status == "" {
		inv.Status = domain.InvitationPending
	}
	if inv.CreatedAt.IsZero() {
		inv.CreatedAt = time.Now().UTC()
	}
	if inv.ExpiresAt.IsZero() {
		inv.ExpiresAt = inv.CreatedAt.Add(7 * 24 * time.Hour)
	}
	inv.Email = strings.ToLower(strings.TrimSpace(inv.Email))
	_, err := s.exec(ctx, `
		INSERT INTO org_invitations (id, org_id, team_id, email, role, token, status, invited_by, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		inv.ID, inv.OrgID, inv.TeamID, inv.Email, string(inv.Role), inv.Token, string(inv.Status),
		inv.InvitedBy, fmtTime(inv.ExpiresAt), fmtTime(inv.CreatedAt),
	)
	return err
}

func (s *SQLStore) InvitationByToken(ctx context.Context, token string) (*domain.OrgInvitation, error) {
	var inv domain.OrgInvitation
	var role, status, exp, created string
	err := s.queryRow(ctx, `
		SELECT i.id, i.org_id, COALESCE(o.name, ''), i.team_id, i.email, i.role, i.token, i.status, i.invited_by, i.expires_at, i.created_at
		FROM org_invitations i
		LEFT JOIN organizations o ON o.id = i.org_id
		WHERE i.token = ?`, token).
		Scan(&inv.ID, &inv.OrgID, &inv.OrgName, &inv.TeamID, &inv.Email, &role, &inv.Token, &status, &inv.InvitedBy, &exp, &created)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	inv.Role = domain.OrgRole(role)
	inv.Status = domain.InvitationStatus(status)
	inv.ExpiresAt = parseTime(exp)
	inv.CreatedAt = parseTime(created)
	return &inv, nil
}

func (s *SQLStore) ListInvitations(ctx context.Context, orgID string) ([]domain.OrgInvitation, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, team_id, email, role, token, status, invited_by, expires_at, created_at
		FROM org_invitations WHERE org_id = ? ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.OrgInvitation{}
	for rows.Next() {
		var inv domain.OrgInvitation
		var role, status, exp, created string
		if err := rows.Scan(&inv.ID, &inv.OrgID, &inv.TeamID, &inv.Email, &role, &inv.Token, &status, &inv.InvitedBy, &exp, &created); err != nil {
			return nil, err
		}
		inv.Role = domain.OrgRole(role)
		inv.Status = domain.InvitationStatus(status)
		inv.ExpiresAt = parseTime(exp)
		inv.CreatedAt = parseTime(created)
		out = append(out, inv)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpdateInvitationStatus(ctx context.Context, id string, status domain.InvitationStatus) error {
	_, err := s.exec(ctx, `UPDATE org_invitations SET status = ? WHERE id = ?`, string(status), id)
	return err
}

// --- RBACRepository ---

func (s *SQLStore) ListUserPermissionOverrides(ctx context.Context, userID, orgID string) ([]domain.UserPermissionOverride, error) {
	rows, err := s.query(ctx, `
		SELECT id, user_id, org_id, action, effect, created_at
		FROM user_permissions
		WHERE user_id = ? AND (org_id = '' OR org_id = ?)`, userID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.UserPermissionOverride{}
	for rows.Next() {
		var ov domain.UserPermissionOverride
		var eff, created string
		if err := rows.Scan(&ov.ID, &ov.UserID, &ov.OrgID, &ov.Action, &eff, &created); err != nil {
			return nil, err
		}
		ov.Effect = domain.Effect(eff)
		ov.CreatedAt = parseTime(created)
		out = append(out, ov)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListOrgPermissionOverrides(ctx context.Context, orgID string) ([]domain.UserPermissionOverride, error) {
	rows, err := s.query(ctx, `
		SELECT id, user_id, org_id, action, effect, created_at
		FROM user_permissions WHERE org_id = ? ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.UserPermissionOverride{}
	for rows.Next() {
		var ov domain.UserPermissionOverride
		var eff, created string
		if err := rows.Scan(&ov.ID, &ov.UserID, &ov.OrgID, &ov.Action, &eff, &created); err != nil {
			return nil, err
		}
		ov.Effect = domain.Effect(eff)
		ov.CreatedAt = parseTime(created)
		out = append(out, ov)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertUserPermissionOverride(ctx context.Context, ov *domain.UserPermissionOverride) error {
	if ov.ID == "" {
		ov.ID = domain.NewID("upm")
	}
	if ov.CreatedAt.IsZero() {
		ov.CreatedAt = time.Now().UTC()
	}
	_, err := s.exec(ctx, `
		INSERT INTO user_permissions (id, user_id, org_id, action, effect, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id, org_id, action) DO UPDATE SET effect = EXCLUDED.effect`,
		ov.ID, ov.UserID, ov.OrgID, ov.Action, string(ov.Effect), fmtTime(ov.CreatedAt))
	return err
}

func (s *SQLStore) DeleteUserPermissionOverride(ctx context.Context, orgID, overrideID string) error {
	_, err := s.exec(ctx, `DELETE FROM user_permissions WHERE id = ? AND org_id = ?`, overrideID, orgID)
	return err
}

// --- ModelRepository ---

func (s *SQLStore) ListModels(ctx context.Context, orgID string) ([]domain.ModelConfig, error) {
	rows, err := s.query(ctx, `
		SELECT id, org_id, name, provider, base_url, api_key, model_id, temperature, reasoning_effort, cost_tier, sort_order, enabled, created_at, updated_at
		FROM models WHERE org_id = ? ORDER BY sort_order ASC, created_at ASC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.ModelConfig{}
	for rows.Next() {
		var m domain.ModelConfig
		var temp sql.NullFloat64
		var enabled int
		var created, updated string
		if err := rows.Scan(&m.ID, &m.OrgID, &m.Name, &m.Provider, &m.BaseURL, &m.APIKey, &m.ModelID, &temp, &m.ReasoningEffort, &m.CostTier, &m.SortOrder, &enabled, &created, &updated); err != nil {
			return nil, err
		}
		if temp.Valid {
			v := temp.Float64
			m.Temperature = &v
		}
		m.Enabled = intToBool(enabled)
		m.HasAPIKey = m.APIKey != ""
		m.CreatedAt = parseTime(created)
		m.UpdatedAt = parseTime(updated)
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *SQLStore) ModelByID(ctx context.Context, orgID, modelID string) (*domain.ModelConfig, error) {
	var m domain.ModelConfig
	var temp sql.NullFloat64
	var enabled int
	var created, updated string
	err := s.queryRow(ctx, `
		SELECT id, org_id, name, provider, base_url, api_key, model_id, temperature, reasoning_effort, cost_tier, sort_order, enabled, created_at, updated_at
		FROM models WHERE org_id = ? AND id = ?`, orgID, modelID).
		Scan(&m.ID, &m.OrgID, &m.Name, &m.Provider, &m.BaseURL, &m.APIKey, &m.ModelID, &temp, &m.ReasoningEffort, &m.CostTier, &m.SortOrder, &enabled, &created, &updated)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if temp.Valid {
		v := temp.Float64
		m.Temperature = &v
	}
	m.Enabled = intToBool(enabled)
	m.HasAPIKey = m.APIKey != ""
	m.CreatedAt = parseTime(created)
	m.UpdatedAt = parseTime(updated)
	return &m, nil
}

func (s *SQLStore) UpsertModel(ctx context.Context, m *domain.ModelConfig) error {
	now := time.Now().UTC()
	if m.ID == "" {
		m.ID = domain.NewID("mdl")
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	m.UpdatedAt = now
	var temp any
	if m.Temperature != nil {
		temp = *m.Temperature
	}
	_, err := s.exec(ctx, `
		INSERT INTO models (id, org_id, name, provider, base_url, api_key, model_id, temperature, reasoning_effort, cost_tier, sort_order, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			provider = EXCLUDED.provider,
			base_url = EXCLUDED.base_url,
			api_key = CASE WHEN EXCLUDED.api_key = '' THEN models.api_key ELSE EXCLUDED.api_key END,
			model_id = EXCLUDED.model_id,
			temperature = EXCLUDED.temperature,
			reasoning_effort = EXCLUDED.reasoning_effort,
			cost_tier = EXCLUDED.cost_tier,
			sort_order = EXCLUDED.sort_order,
			enabled = EXCLUDED.enabled,
			updated_at = EXCLUDED.updated_at`,
		m.ID, m.OrgID, m.Name, m.Provider, m.BaseURL, m.APIKey, m.ModelID, temp, m.ReasoningEffort, m.CostTier, m.SortOrder, boolToInt(m.Enabled),
		fmtTime(m.CreatedAt), fmtTime(m.UpdatedAt))
	return err
}

func (s *SQLStore) DeleteModel(ctx context.Context, orgID, modelID string) error {
	_, err := s.exec(ctx, `DELETE FROM models WHERE org_id = ? AND id = ?`, orgID, modelID)
	return err
}

func (s *SQLStore) ReorderModels(ctx context.Context, orgID string, orderedIDs []string) error {
	for idx, id := range orderedIDs {
		if _, err := s.exec(ctx, `UPDATE models SET sort_order = ? WHERE org_id = ? AND id = ?`, idx, orgID, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLStore) ListSlotModelDefaults(ctx context.Context, orgID string) ([]domain.SlotModelDefault, error) {
	rows, err := s.query(ctx, `SELECT org_id, slot_key, model_id, updated_at FROM slot_model_defaults WHERE org_id = ?`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.SlotModelDefault{}
	for rows.Next() {
		var d domain.SlotModelDefault
		var updated string
		if err := rows.Scan(&d.OrgID, &d.SlotKey, &d.ModelID, &updated); err != nil {
			return nil, err
		}
		d.UpdatedAt = parseTime(updated)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *SQLStore) UpsertSlotModelDefault(ctx context.Context, d domain.SlotModelDefault) error {
	d.UpdatedAt = time.Now().UTC()
	_, err := s.exec(ctx, `
		INSERT INTO slot_model_defaults (org_id, slot_key, model_id, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (org_id, slot_key) DO UPDATE SET model_id = EXCLUDED.model_id, updated_at = EXCLUDED.updated_at`,
		d.OrgID, d.SlotKey, d.ModelID, fmtTime(d.UpdatedAt))
	return err
}
