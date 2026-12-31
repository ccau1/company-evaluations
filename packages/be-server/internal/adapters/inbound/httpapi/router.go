package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"evals.local/server/internal/core/services"
	"evals.local/shared/core/domain"
)

const (
	SessionCookieName      = "evals_session"
	SSOStateCookieName     = "__evals_sso_state"
	ShareSessionCookieName = "evals_share_session"
)

type Server struct {
	auth         *services.AuthUseCase
	mgmt         *services.ManagementUseCase
	portal       *services.SharePortalUseCase
	adminBaseURL string
}

func NewRouter(
	auth *services.AuthUseCase,
	mgmt *services.ManagementUseCase,
	portal *services.SharePortalUseCase,
	adminBaseURL string,
) http.Handler {
	if adminBaseURL == "" {
		adminBaseURL = "http://localhost:5173"
	}
	s := &Server{
		auth:         auth,
		mgmt:         mgmt,
		portal:       portal,
		adminBaseURL: strings.TrimRight(adminBaseURL, "/"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "service": "evals-server"})
	})

	// Auth & SSO
	mux.HandleFunc("GET /api/auth/config", s.handleAuthConfig)
	mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.handleMe)
	mux.HandleFunc("GET /api/auth/invitations/{token}", s.handleGetInvitation)
	mux.HandleFunc("POST /api/auth/invitations/{token}/accept", s.handleAcceptInvitation)
	mux.HandleFunc("GET /api/auth/sso/{provider}", s.handleBeginSSO)
	mux.HandleFunc("GET /api/auth/sso/{provider}/callback", s.handleCompleteSSO)

	// Organizations, Teams, Members, Invitations & RBAC
	mux.HandleFunc("POST /api/orgs", s.handleCreateOrg)
	mux.HandleFunc("GET /api/orgs/{orgId}", s.handleGetOrg)
	mux.HandleFunc("PATCH /api/orgs/{orgId}", s.handleUpdateOrg)
	mux.HandleFunc("GET /api/orgs/{orgId}/dashboard", s.handleDashboard)
	mux.HandleFunc("GET /api/orgs/{orgId}/sso/providers", s.handleListAllSSOProviders)
	mux.HandleFunc("GET /api/orgs/{orgId}/members", s.handleListMembers)
	mux.HandleFunc("PATCH /api/orgs/{orgId}/members/{userId}", s.handleUpdateMemberRole)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/members/{userId}", s.handleRemoveMember)
	mux.HandleFunc("GET /api/orgs/{orgId}/invitations", s.handleListInvitations)
	mux.HandleFunc("POST /api/orgs/{orgId}/invitations", s.handleInviteMember)
	mux.HandleFunc("GET /api/orgs/{orgId}/teams", s.handleListTeams)
	mux.HandleFunc("POST /api/orgs/{orgId}/teams", s.handleCreateTeam)
	mux.HandleFunc("PUT /api/orgs/{orgId}/teams/{teamId}", s.handleUpdateTeam)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/teams/{teamId}", s.handleDeleteTeam)
	mux.HandleFunc("GET /api/orgs/{orgId}/rbac", s.handleGetRBAC)
	mux.HandleFunc("POST /api/orgs/{orgId}/rbac/overrides", s.handleUpsertOverride)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/rbac/overrides/{overrideId}", s.handleDeleteOverride)

	// Models Manager
	mux.HandleFunc("GET /api/orgs/{orgId}/models", s.handleGetModels)
	mux.HandleFunc("POST /api/orgs/{orgId}/models", s.handleSaveModel)
	mux.HandleFunc("PUT /api/orgs/{orgId}/models/{modelId}", s.handleUpdateModel)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/models/{modelId}", s.handleDeleteModel)
	mux.HandleFunc("POST /api/orgs/{orgId}/models/{modelId}/test", s.handleTestModel)
	mux.HandleFunc("PATCH /api/orgs/{orgId}/models/reorder", s.handleReorderModels)
	mux.HandleFunc("PUT /api/orgs/{orgId}/models/slot-defaults", s.handleSetSlotDefault)

	// Sectors, Layered Rule Groups, Audit Concerns & Composable AI Teams
	mux.HandleFunc("GET /api/orgs/{orgId}/rules-bundle", s.handleGetRulesBundle)
	mux.HandleFunc("POST /api/orgs/{orgId}/base-rules", s.handleSaveBaseRule)
	mux.HandleFunc("PUT /api/orgs/{orgId}/base-rules/{ruleId}", s.handleUpdateBaseRule)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/base-rules/{ruleId}", s.handleDeleteBaseRule)
	mux.HandleFunc("POST /api/orgs/{orgId}/rule-groups", s.handleCreateRuleGroup)
	mux.HandleFunc("PUT /api/orgs/{orgId}/rule-groups/{groupId}", s.handleUpdateRuleGroup)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/rule-groups/{groupId}", s.handleDeleteRuleGroup)
	mux.HandleFunc("POST /api/orgs/{orgId}/audit-concerns", s.handleCreateOrgAuditConcern)
	mux.HandleFunc("PUT /api/orgs/{orgId}/audit-concerns/{concernId}", s.handleUpdateOrgAuditConcern)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/audit-concerns/{concernId}", s.handleDeleteOrgAuditConcern)
	mux.HandleFunc("POST /api/orgs/{orgId}/sectors", s.handleSaveSector)
	mux.HandleFunc("PUT /api/orgs/{orgId}/sectors/{sectorId}", s.handleUpdateSector)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/sectors/{sectorId}", s.handleDeleteSector)
	mux.HandleFunc("POST /api/orgs/{orgId}/agent-templates", s.handleCreateAgentTemplate)
	mux.HandleFunc("PUT /api/orgs/{orgId}/agent-templates/{agentId}", s.handleUpdateAgentTemplate)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/agent-templates/{agentId}", s.handleDeleteAgentTemplate)
	mux.HandleFunc("POST /api/orgs/{orgId}/team-templates", s.handleCreateTeamTemplate)
	mux.HandleFunc("PUT /api/orgs/{orgId}/team-templates/{teamId}", s.handleUpdateTeamTemplate)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/team-templates/{teamId}", s.handleDeleteTeamTemplate)
	mux.HandleFunc("POST /api/orgs/{orgId}/ai-teams/simulate", s.handleSimulateAITeam)
	mux.HandleFunc("PUT /api/orgs/{orgId}/team-blueprint", s.handleSaveTeamBlueprint)
	mux.HandleFunc("GET /api/orgs/{orgId}/team-blueprint/preview", s.handlePreviewTeamBlueprint)

	// Clients & Contracts
	mux.HandleFunc("GET /api/orgs/{orgId}/clients", s.handleListClients)
	mux.HandleFunc("POST /api/orgs/{orgId}/clients", s.handleCreateClient)
	mux.HandleFunc("PUT /api/orgs/{orgId}/clients/{clientId}", s.handleUpdateClient)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/clients/{clientId}", s.handleDeleteClient)
	mux.HandleFunc("GET /api/orgs/{orgId}/contracts", s.handleListContracts)
	mux.HandleFunc("POST /api/orgs/{orgId}/contracts", s.handleCreateContract)
	mux.HandleFunc("PUT /api/orgs/{orgId}/contracts/{contractId}", s.handleUpdateContract)
	mux.HandleFunc("PATCH /api/orgs/{orgId}/contracts/{contractId}/status", s.handleUpdateContractStatus)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/contracts/{contractId}", s.handleDeleteContract)

	// Procurements, Companies, Stages, AI Evaluations, Collaboration & Share Links
	mux.HandleFunc("GET /api/orgs/{orgId}/procurements", s.handleListProcurements)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements", s.handleCreateProcurement)
	mux.HandleFunc("GET /api/orgs/{orgId}/procurements/{procurementId}", s.handleGetProcurementWorkspace)
	mux.HandleFunc("PUT /api/orgs/{orgId}/procurements/{procurementId}", s.handleUpdateProcurement)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/procurements/{procurementId}", s.handleDeleteProcurement)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/companies", s.handleCreateCompany)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/generate-companies", s.handleGenerateCompanies)
	mux.HandleFunc("PUT /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}", s.handleUpdateCompany)
	mux.HandleFunc("PATCH /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/stage", s.handleUpdateCompanyStage)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/evaluate", s.handleQueueEvaluation)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/steer", s.handleSteerEvaluation)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/regenerate", s.handleRegenerateEvaluation)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/companies/{companyId}/chat", s.handleReportAIChat)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/evaluations/{evaluationId}/ingest", s.handleIngestEvaluation)

	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/files", s.handleUploadFile)
	mux.HandleFunc("GET /api/orgs/{orgId}/files/{fileId}/download", s.handleDownloadFile)

	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/notes", s.handleCreateNote)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/procurements/{procurementId}/notes/{noteId}", s.handleDeleteNote)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/meetings", s.handleCreateMeeting)
	mux.HandleFunc("PUT /api/orgs/{orgId}/procurements/{procurementId}/meetings/{meetingId}", s.handleUpdateMeeting)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/procurements/{procurementId}/meetings/{meetingId}", s.handleDeleteMeeting)
	mux.HandleFunc("POST /api/orgs/{orgId}/procurements/{procurementId}/shares", s.handleCreateShareLink)
	mux.HandleFunc("DELETE /api/orgs/{orgId}/procurements/{procurementId}/shares/{shareId}", s.handleRevokeShareLink)

	// Public Client Share Portal
	mux.HandleFunc("GET /api/public/shares/{token}", s.handlePublicShareStatus)
	mux.HandleFunc("POST /api/public/shares/{token}/unlock", s.handlePublicShareUnlock)
	mux.HandleFunc("GET /api/public/shares/{token}/files/{fileId}/download", s.handlePublicShareDownload)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Org-Id, X-Share-Session")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func extractUserToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if c, err := r.Cookie(SessionCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	return ""
}

func extractShareToken(r *http.Request) string {
	if h := strings.TrimSpace(r.Header.Get("X-Share-Session")); h != "" {
		return h
	}
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if c, err := r.Cookie(ShareSessionCookieName); err == nil && c.Value != "" {
		return c.Value
	}
	return ""
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
}

func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (*domain.User, *services.SessionEnvelope, bool) {
	tok := extractUserToken(r)
	if tok == "" {
		writeError(w, domain.ErrUnauthorized)
		return nil, nil, false
	}
	orgID := r.PathValue("orgId")
	if orgID == "" {
		orgID = r.URL.Query().Get("orgId")
	}
	if orgID == "" {
		orgID = r.Header.Get("X-Org-Id")
	}
	u, env, err := s.auth.VerifySession(r.Context(), tok, orgID)
	if err != nil {
		writeError(w, err)
		return nil, nil, false
	}
	return u, env, true
}

// --- Auth Handlers ---

func (s *Server) handleAuthConfig(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.auth.AuthConfig())
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Identifier  string `json:"identifier"`
		Email       string `json:"email"`
		Password    string `json:"password"`
		InviteToken string `json:"inviteToken"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	id := body.Identifier
	if id == "" {
		id = body.Email
	}
	env, err := s.auth.LoginPassword(r.Context(), id, body.Password, body.InviteToken)
	if err != nil {
		writeError(w, err)
		return
	}
	setSessionCookie(w, r, env.Token, int((7 * 24 * time.Hour).Seconds()))
	writeJSON(w, http.StatusOK, env)
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var body services.RegisterInput
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	env, err := s.auth.RegisterLocal(r.Context(), body)
	if err != nil {
		writeError(w, err)
		return
	}
	setSessionCookie(w, r, env.Token, int((7 * 24 * time.Hour).Seconds()))
	writeJSON(w, http.StatusCreated, env)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	setSessionCookie(w, r, "", -1)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	_, env, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, env)
}

func (s *Server) handleGetInvitation(w http.ResponseWriter, r *http.Request) {
	inv, err := s.auth.GetInvitationPreview(r.Context(), r.PathValue("token"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, inv)
}

func (s *Server) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orgID, err := s.auth.AcceptInvitationForUser(r.Context(), u, r.PathValue("token"))
	if err != nil {
		writeError(w, err)
		return
	}
	env, err := s.auth.BuildSessionEnvelope(r.Context(), u, "invite", orgID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, env)
}

func (s *Server) handleBeginSSO(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	inviteTok := r.URL.Query().Get("invite")
	res, err := s.auth.BeginSSO(r.Context(), provider, inviteTok)
	if err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SSOStateCookieName,
		Value:    res.StateCookieValue,
		Path:     "/api/auth",
		MaxAge:   600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
	http.Redirect(w, r, res.AuthURL, http.StatusFound)
}

func (s *Server) handleCompleteSSO(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	var stateCookie string
	if c, err := r.Cookie(SSOStateCookieName); err == nil {
		stateCookie = c.Value
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SSOStateCookieName,
		Value:    "",
		Path:     "/api/auth",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	env, err := s.auth.CompleteSSO(r.Context(), provider, r.URL.Query().Get("code"), r.URL.Query().Get("state"), stateCookie)
	if err != nil {
		q := url.Values{}
		q.Set("error", err.Error())
		http.Redirect(w, r, s.adminBaseURL+"/login?"+q.Encode(), http.StatusFound)
		return
	}
	setSessionCookie(w, r, env.Token, int((7 * 24 * time.Hour).Seconds()))
	http.Redirect(w, r, s.adminBaseURL+"/?orgId="+url.QueryEscape(env.ActiveOrgID), http.StatusFound)
}

// --- Org, Teams, Members & RBAC ---

func (s *Server) handleCreateOrg(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Name              string   `json:"name"`
		AllowedSSODomains []string `json:"allowedSsoDomains"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	org, err := s.mgmt.CreateOrganization(r.Context(), u, body.Name, body.AllowedSSODomains)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, org)
}

func (s *Server) handleGetOrg(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	org, err := s.mgmt.GetOrganization(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, org)
}

func (s *Server) handleUpdateOrg(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Name              string                `json:"name"`
		AllowedSSODomains []string              `json:"allowedSsoDomains"`
		AISettings        *domain.OrgAISettings `json:"aiSettings,omitempty"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	org, err := s.mgmt.UpdateOrganization(r.Context(), u, r.PathValue("orgId"), body.Name, body.AllowedSSODomains, body.AISettings)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, org)
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	clientID := strings.TrimSpace(r.URL.Query().Get("clientId"))
	ov, err := s.mgmt.GetDashboard(r.Context(), u, r.PathValue("orgId"), clientID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (s *Server) handleListAllSSOProviders(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.requireUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": s.auth.AllSSOProviders()})
}

func (s *Server) handleListMembers(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	members, err := s.mgmt.ListMembers(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, members)
}

func (s *Server) handleUpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Role domain.OrgRole `json:"role"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if err := s.mgmt.UpdateMemberRole(r.Context(), u, r.PathValue("orgId"), r.PathValue("userId"), body.Role); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.RemoveMember(r.Context(), u, r.PathValue("orgId"), r.PathValue("userId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListInvitations(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	invs, err := s.mgmt.ListInvitations(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, invs)
}

func (s *Server) handleInviteMember(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Email  string         `json:"email"`
		TeamID string         `json:"teamId"`
		Role   domain.OrgRole `json:"role"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	inv, err := s.mgmt.InviteMember(r.Context(), u, r.PathValue("orgId"), body.Email, body.TeamID, body.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, inv)
}

func (s *Server) handleListTeams(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	teams, err := s.mgmt.ListTeams(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, teams)
}

func (s *Server) handleCreateTeam(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var team domain.Team
	if err := readJSON(r, &team); err != nil {
		writeError(w, err)
		return
	}
	team.ID = ""
	saved, err := s.mgmt.SaveTeam(r.Context(), u, r.PathValue("orgId"), &team)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateTeam(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var team domain.Team
	if err := readJSON(r, &team); err != nil {
		writeError(w, err)
		return
	}
	team.ID = r.PathValue("teamId")
	saved, err := s.mgmt.SaveTeam(r.Context(), u, r.PathValue("orgId"), &team)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteTeam(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteTeam(r.Context(), u, r.PathValue("orgId"), r.PathValue("teamId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetRBAC(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	b, err := s.mgmt.GetRBACBundle(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleUpsertOverride(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var ov domain.UserPermissionOverride
	if err := readJSON(r, &ov); err != nil {
		writeError(w, err)
		return
	}
	if err := s.mgmt.UpsertPermissionOverride(r.Context(), u, r.PathValue("orgId"), &ov); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ov)
}

func (s *Server) handleDeleteOverride(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeletePermissionOverride(r.Context(), u, r.PathValue("orgId"), r.PathValue("overrideId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Models Manager ---

func (s *Server) handleGetModels(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	b, err := s.mgmt.GetModelsBundle(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleSaveModel(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var cfg domain.ModelConfig
	if err := readJSON(r, &cfg); err != nil {
		writeError(w, err)
		return
	}
	cfg.ID = ""
	if !cfg.Enabled {
		cfg.Enabled = true
	}
	saved, err := s.mgmt.SaveModel(r.Context(), u, r.PathValue("orgId"), &cfg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateModel(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var cfg domain.ModelConfig
	if err := readJSON(r, &cfg); err != nil {
		writeError(w, err)
		return
	}
	cfg.ID = r.PathValue("modelId")
	saved, err := s.mgmt.SaveModel(r.Context(), u, r.PathValue("orgId"), &cfg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteModel(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteModel(r.Context(), u, r.PathValue("orgId"), r.PathValue("modelId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleTestModel(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	res, err := s.mgmt.TestModel(r.Context(), u, r.PathValue("orgId"), r.PathValue("modelId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleReorderModels(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		IDs []string `json:"ids"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if err := s.mgmt.ReorderModels(r.Context(), u, r.PathValue("orgId"), body.IDs); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSetSlotDefault(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		SlotKey string `json:"slotKey"`
		ModelID string `json:"modelId"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	if err := s.mgmt.SetSlotModelDefault(r.Context(), u, r.PathValue("orgId"), body.SlotKey, body.ModelID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Sectors, Base Rules & Team Blueprint ---

func (s *Server) handleGetRulesBundle(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	b, err := s.mgmt.GetRulesAndSectorsBundle(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) handleSaveBaseRule(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var br domain.BaseRule
	if err := readJSON(r, &br); err != nil {
		writeError(w, err)
		return
	}
	br.ID = ""
	saved, err := s.mgmt.SaveBaseRule(r.Context(), u, r.PathValue("orgId"), &br)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateBaseRule(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var br domain.BaseRule
	if err := readJSON(r, &br); err != nil {
		writeError(w, err)
		return
	}
	br.ID = r.PathValue("ruleId")
	saved, err := s.mgmt.SaveBaseRule(r.Context(), u, r.PathValue("orgId"), &br)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteBaseRule(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteBaseRule(r.Context(), u, r.PathValue("orgId"), r.PathValue("ruleId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSaveSector(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var sec domain.Sector
	if err := readJSON(r, &sec); err != nil {
		writeError(w, err)
		return
	}
	sec.ID = ""
	saved, err := s.mgmt.SaveSector(r.Context(), u, r.PathValue("orgId"), &sec)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateSector(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var sec domain.Sector
	if err := readJSON(r, &sec); err != nil {
		writeError(w, err)
		return
	}
	sec.ID = r.PathValue("sectorId")
	saved, err := s.mgmt.SaveSector(r.Context(), u, r.PathValue("orgId"), &sec)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteSector(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteSector(r.Context(), u, r.PathValue("orgId"), r.PathValue("sectorId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSaveTeamBlueprint(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var bp domain.TeamBlueprint
	if err := readJSON(r, &bp); err != nil {
		writeError(w, err)
		return
	}
	saved, err := s.mgmt.SaveTeamBlueprint(r.Context(), u, r.PathValue("orgId"), &bp)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleCreateRuleGroup(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var rg domain.RuleGroup
	if err := readJSON(r, &rg); err != nil {
		writeError(w, err)
		return
	}
	rg.ID = ""
	saved, err := s.mgmt.SaveRuleGroup(r.Context(), u, r.PathValue("orgId"), &rg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateRuleGroup(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var rg domain.RuleGroup
	if err := readJSON(r, &rg); err != nil {
		writeError(w, err)
		return
	}
	rg.ID = r.PathValue("groupId")
	saved, err := s.mgmt.SaveRuleGroup(r.Context(), u, r.PathValue("orgId"), &rg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteRuleGroup(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteRuleGroup(r.Context(), u, r.PathValue("orgId"), r.PathValue("groupId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateOrgAuditConcern(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var c domain.AuditConcern
	if err := readJSON(r, &c); err != nil {
		writeError(w, err)
		return
	}
	c.ID = ""
	saved, err := s.mgmt.SaveOrgAuditConcern(r.Context(), u, r.PathValue("orgId"), &c)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateOrgAuditConcern(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var c domain.AuditConcern
	if err := readJSON(r, &c); err != nil {
		writeError(w, err)
		return
	}
	c.ID = r.PathValue("concernId")
	saved, err := s.mgmt.SaveOrgAuditConcern(r.Context(), u, r.PathValue("orgId"), &c)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteOrgAuditConcern(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteOrgAuditConcern(r.Context(), u, r.PathValue("orgId"), r.PathValue("concernId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateAgentTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var ag domain.AgentTemplate
	if err := readJSON(r, &ag); err != nil {
		writeError(w, err)
		return
	}
	ag.ID = ""
	saved, err := s.mgmt.SaveAgentTemplate(r.Context(), u, r.PathValue("orgId"), &ag)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateAgentTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var ag domain.AgentTemplate
	if err := readJSON(r, &ag); err != nil {
		writeError(w, err)
		return
	}
	ag.ID = r.PathValue("agentId")
	saved, err := s.mgmt.SaveAgentTemplate(r.Context(), u, r.PathValue("orgId"), &ag)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteAgentTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteAgentTemplate(r.Context(), u, r.PathValue("orgId"), r.PathValue("agentId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateTeamTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var tt domain.TeamTemplate
	if err := readJSON(r, &tt); err != nil {
		writeError(w, err)
		return
	}
	tt.ID = ""
	saved, err := s.mgmt.SaveTeamTemplate(r.Context(), u, r.PathValue("orgId"), &tt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateTeamTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var tt domain.TeamTemplate
	if err := readJSON(r, &tt); err != nil {
		writeError(w, err)
		return
	}
	tt.ID = r.PathValue("teamId")
	saved, err := s.mgmt.SaveTeamTemplate(r.Context(), u, r.PathValue("orgId"), &tt)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteTeamTemplate(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteTeamTemplate(r.Context(), u, r.PathValue("orgId"), r.PathValue("teamId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSimulateAITeam(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var req services.SimulateTeamRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	plan, err := s.mgmt.SimulateTeamCompilation(r.Context(), u, r.PathValue("orgId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (s *Server) handlePreviewTeamBlueprint(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	plan, err := s.mgmt.PreviewTeamCompilation(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.URL.Query().Get("sectorId"),
		r.URL.Query().Get("procurementId"),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

// --- Clients & Contracts ---

func (s *Server) handleListClients(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	clients, err := s.mgmt.ListClients(r.Context(), u, r.PathValue("orgId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, clients)
}

func (s *Server) handleCreateClient(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var c domain.Client
	if err := readJSON(r, &c); err != nil {
		writeError(w, err)
		return
	}
	c.ID = ""
	saved, err := s.mgmt.SaveClient(r.Context(), u, r.PathValue("orgId"), &c)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateClient(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var c domain.Client
	if err := readJSON(r, &c); err != nil {
		writeError(w, err)
		return
	}
	c.ID = r.PathValue("clientId")
	saved, err := s.mgmt.SaveClient(r.Context(), u, r.PathValue("orgId"), &c)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteClient(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteClient(r.Context(), u, r.PathValue("orgId"), r.PathValue("clientId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListContracts(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	list, err := s.mgmt.ListContracts(r.Context(), u, r.PathValue("orgId"), r.URL.Query().Get("clientId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateContract(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var cp domain.ContractPlan
	if err := readJSON(r, &cp); err != nil {
		writeError(w, err)
		return
	}
	cp.ID = ""
	saved, err := s.mgmt.SaveContract(r.Context(), u, r.PathValue("orgId"), &cp)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateContract(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var cp domain.ContractPlan
	if err := readJSON(r, &cp); err != nil {
		writeError(w, err)
		return
	}
	cp.ID = r.PathValue("contractId")
	saved, err := s.mgmt.SaveContract(r.Context(), u, r.PathValue("orgId"), &cp)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleUpdateContractStatus(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	saved, err := s.mgmt.UpdateContractStatus(r.Context(), u, r.PathValue("orgId"), r.PathValue("contractId"), body.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteContract(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteContract(r.Context(), u, r.PathValue("orgId"), r.PathValue("contractId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Procurements, Companies, Stages, Evaluations, Collaboration & Share Links ---

func (s *Server) handleListProcurements(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	list, err := s.mgmt.ListProcurements(r.Context(), u, r.PathValue("orgId"), r.URL.Query().Get("clientId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetProcurementWorkspace(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	ws, err := s.mgmt.GetProcurementWorkspace(r.Context(), u, r.PathValue("orgId"), r.PathValue("procurementId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ws)
}

func (s *Server) handleCreateProcurement(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var p domain.Procurement
	if err := readJSON(r, &p); err != nil {
		writeError(w, err)
		return
	}
	p.ID = ""
	saved, err := s.mgmt.SaveProcurement(r.Context(), u, r.PathValue("orgId"), &p)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateProcurement(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var p domain.Procurement
	if err := readJSON(r, &p); err != nil {
		writeError(w, err)
		return
	}
	p.ID = r.PathValue("procurementId")
	saved, err := s.mgmt.SaveProcurement(r.Context(), u, r.PathValue("orgId"), &p)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteProcurement(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteProcurement(r.Context(), u, r.PathValue("orgId"), r.PathValue("procurementId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateCompany(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var payload struct {
		domain.CandidateCompany
		AutoEvaluate bool `json:"autoEvaluate"`
	}
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	payload.CandidateCompany.ID = ""
	payload.CandidateCompany.ProcurementID = r.PathValue("procurementId")
	comp, run, err := s.mgmt.SaveCandidateCompany(r.Context(), u, r.PathValue("orgId"), &payload.CandidateCompany, payload.AutoEvaluate)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"company": comp, "queuedEvaluation": run})
}

func (s *Server) handleGenerateCompanies(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var payload struct {
		Count        int    `json:"count"`
		Prompt       string `json:"prompt"`
		AutoEvaluate bool   `json:"autoEvaluate"`
	}
	_ = readJSON(r, &payload)
	if payload.Count <= 0 {
		payload.Count = 3
	}
	if payload.Count > 8 {
		payload.Count = 8
	}
	companies, err := s.mgmt.GenerateCandidateCompanies(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		payload.Count,
		payload.Prompt,
		payload.AutoEvaluate,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"companies": companies,
		"count":     len(companies),
	})
}

func (s *Server) handleUpdateCompany(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var comp domain.CandidateCompany
	if err := readJSON(r, &comp); err != nil {
		writeError(w, err)
		return
	}
	comp.ID = r.PathValue("companyId")
	comp.ProcurementID = r.PathValue("procurementId")
	saved, _, err := s.mgmt.SaveCandidateCompany(r.Context(), u, r.PathValue("orgId"), &comp, false)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleUpdateCompanyStage(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Stage               domain.ProcurementStage `json:"stage"`
		EligibleForNextStep bool                    `json:"eligibleForNextStep"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	comp, err := s.mgmt.UpdateCompanyStage(r.Context(), u, r.PathValue("orgId"), r.PathValue("companyId"), body.Stage, body.EligibleForNextStep)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, comp)
}

func (s *Server) handleQueueEvaluation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		TeamTemplateID string `json:"teamTemplateId"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body)
	}
	run, err := s.mgmt.QueueCompanyEvaluationWithTeam(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		r.PathValue("companyId"),
		body.TeamTemplateID,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, run)
}

func (s *Server) handleSteerEvaluation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	run, err := s.mgmt.SteerCompanyEvaluation(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		r.PathValue("companyId"),
		body.Message,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "evaluation": run})
}

func (s *Server) handleRegenerateEvaluation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		ExtraPrompt    string `json:"extraPrompt"`
		TeamTemplateID string `json:"teamTemplateId"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&body)
	}
	run, err := s.mgmt.RegenerateCompanyEvaluation(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		r.PathValue("companyId"),
		body.ExtraPrompt,
		body.TeamTemplateID,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "evaluation": run})
}

func (s *Server) handleReportAIChat(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var body struct {
		Message string `json:"message"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	reply, reasoning, refs, sources, err := s.mgmt.ChatWithReportAI(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		r.PathValue("companyId"),
		body.Message,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"reply":       reply,
		"reasoning":   reasoning,
		"references":  refs,
		"web_sources": sources,
	})
}

func (s *Server) handleIngestEvaluation(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var payload domain.EvaluationIngestPayload
	if err := readJSON(r, &payload); err != nil {
		writeError(w, err)
		return
	}
	run, err := s.mgmt.IngestEvaluationResult(
		r.Context(),
		u,
		r.PathValue("orgId"),
		r.PathValue("procurementId"),
		r.PathValue("evaluationId"),
		payload,
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "evaluation": run})
}

func (s *Server) handleUploadFile(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	orgID := r.PathValue("orgId")
	procID := r.PathValue("procurementId")

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			writeError(w, fmt.Errorf("%w: %v", domain.ErrValidation, err))
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeError(w, fmt.Errorf("%w: file field is required", domain.ErrValidation))
			return
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, 32<<20))
		if err != nil {
			writeError(w, err)
			return
		}
		rec, err := s.mgmt.UploadProcurementFile(
			r.Context(),
			u,
			orgID,
			procID,
			r.FormValue("companyId"),
			r.FormValue("category"),
			hdr.Filename,
			hdr.Header.Get("Content-Type"),
			raw,
		)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, rec)
		return
	}

	var body struct {
		FileName      string `json:"fileName"`
		MimeType      string `json:"mimeType"`
		Category      string `json:"category"`
		CompanyID     string `json:"companyId"`
		ContentBase64 string `json:"contentBase64"`
		ContentText   string `json:"contentText"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	var raw []byte
	if body.ContentBase64 != "" {
		decoded, err := base64.StdEncoding.DecodeString(body.ContentBase64)
		if err != nil {
			writeError(w, fmt.Errorf("%w: invalid base64 file content", domain.ErrValidation))
			return
		}
		raw = decoded
	} else {
		raw = []byte(body.ContentText)
	}
	rec, err := s.mgmt.UploadProcurementFile(r.Context(), u, orgID, procID, body.CompanyID, body.Category, body.FileName, body.MimeType, raw)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rec)
}

func (s *Server) handleDownloadFile(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	rec, rc, err := s.mgmt.OpenProcurementFile(r.Context(), u, r.PathValue("orgId"), r.PathValue("fileId"))
	if err != nil {
		writeError(w, err)
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", rec.MimeType)
	disp := "attachment"
	if r.URL.Query().Get("inline") == "1" {
		disp = "inline"
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename=%q`, disp, rec.FileName))
	_, _ = io.Copy(w, rc)
}

func (s *Server) handleCreateNote(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var note domain.CompanyNote
	if err := readJSON(r, &note); err != nil {
		writeError(w, err)
		return
	}
	note.ProcurementID = r.PathValue("procurementId")
	saved, err := s.mgmt.AddCompanyNote(r.Context(), u, r.PathValue("orgId"), &note)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleDeleteNote(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteCompanyNote(r.Context(), u, r.PathValue("orgId"), r.PathValue("procurementId"), r.PathValue("noteId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateMeeting(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var mtg domain.ScheduledMeeting
	if err := readJSON(r, &mtg); err != nil {
		writeError(w, err)
		return
	}
	mtg.ID = ""
	mtg.ProcurementID = r.PathValue("procurementId")
	saved, err := s.mgmt.SaveMeeting(r.Context(), u, r.PathValue("orgId"), &mtg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (s *Server) handleUpdateMeeting(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var mtg domain.ScheduledMeeting
	if err := readJSON(r, &mtg); err != nil {
		writeError(w, err)
		return
	}
	mtg.ID = r.PathValue("meetingId")
	mtg.ProcurementID = r.PathValue("procurementId")
	saved, err := s.mgmt.SaveMeeting(r.Context(), u, r.PathValue("orgId"), &mtg)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleDeleteMeeting(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.DeleteMeeting(r.Context(), u, r.PathValue("orgId"), r.PathValue("procurementId"), r.PathValue("meetingId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateShareLink(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	var in services.CreateShareLinkInput
	if err := readJSON(r, &in); err != nil {
		writeError(w, err)
		return
	}
	in.ProcurementID = r.PathValue("procurementId")
	sl, err := s.mgmt.CreateShareLink(r.Context(), u, r.PathValue("orgId"), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, sl)
}

func (s *Server) handleRevokeShareLink(w http.ResponseWriter, r *http.Request) {
	u, _, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if err := s.mgmt.RevokeShareLink(r.Context(), u, r.PathValue("orgId"), r.PathValue("procurementId"), r.PathValue("shareId")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// --- Public Client Share Portal Handlers ---

func (s *Server) handlePublicShareStatus(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	meta, err := s.portal.GetPublicMetadata(r.Context(), token)
	if err != nil {
		writeError(w, err)
		return
	}
	shareSessionTok := extractShareToken(r)
	if shareSessionTok != "" && !meta.Revoked && !meta.Expired {
		if claims, err := s.portal.VerifyShareToken(shareSessionTok, token); err == nil {
			if room, err := s.portal.GetUnlockedRoom(r.Context(), token, claims); err == nil {
				writeJSON(w, http.StatusOK, map[string]any{
					"metadata": meta,
					"unlocked": true,
					"room":     room,
				})
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"metadata": meta,
		"unlocked": false,
	})
}

func (s *Server) handlePublicShareUnlock(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var body struct {
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, err)
		return
	}
	jwt, room, err := s.portal.Unlock(r.Context(), token, body.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     ShareSessionCookieName,
		Value:    jwt,
		Path:     "/",
		MaxAge:   int((6 * time.Hour).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   r.TLS != nil,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"unlocked":     true,
		"shareSession": jwt,
		"room":         room,
	})
}

func (s *Server) handlePublicShareDownload(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	fileID := r.PathValue("fileId")
	shareSessionTok := extractShareToken(r)
	if shareSessionTok == "" {
		shareSessionTok = r.URL.Query().Get("session")
	}
	claims, err := s.portal.VerifyShareToken(shareSessionTok, token)
	if err != nil {
		writeError(w, err)
		return
	}
	rec, rc, err := s.portal.OpenSharedFile(r.Context(), token, fileID, claims)
	if err != nil {
		writeError(w, err)
		return
	}
	defer rc.Close()
	w.Header().Set("Content-Type", rec.MimeType)
	disp := "attachment"
	if r.URL.Query().Get("inline") == "1" {
		disp = "inline"
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`%s; filename=%q`, disp, rec.FileName))
	_, _ = io.Copy(w, rc)
}

// --- JSON Helpers ---

func readJSON(r *http.Request, dest any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 4<<20))
	if err := dec.Decode(dest); err != nil {
		return fmt.Errorf("%w: invalid JSON payload: %v", domain.ErrValidation, err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
