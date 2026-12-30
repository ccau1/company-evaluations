package sso

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"evals.local/shared/core/domain"
)

// Reused & adapted from drawdiagrams (internal/oauth) + cns-proxy (adapters/outbound/sso/oauth_oidc.go).
// Supports Google, GitHub, Okta, Microsoft, and generic OIDC with PKCE and org-invitation binding.

type ssoStatePayload struct {
	Provider     string    `json:"p"`
	State        string    `json:"s"`
	CodeVerifier string    `json:"v"`
	InviteToken  string    `json:"inv,omitempty"`
	Expires      time.Time `json:"exp"`
}

type oidcDiscovery struct {
	AuthURL     string `json:"authorization_endpoint"`
	TokenURL    string `json:"token_endpoint"`
	UserInfoURL string `json:"userinfo_endpoint"`
}

type OAuthOIDCClient struct {
	publicURL  string
	secret     []byte
	providers  map[string]domain.SSOProviderConfig
	httpClient *http.Client

	discMu    sync.RWMutex
	discCache map[string]oidcDiscovery
}

func ProvidersFromEnv() map[string]domain.SSOProviderConfig {
	boolEnv := func(k string) bool {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(k)))
		return v == "true" || v == "1" || v == "yes"
	}
	providers := map[string]domain.SSOProviderConfig{
		"google": {
			ID:           "google",
			DisplayName:  "Google Workspace",
			Type:         "google",
			Enabled:      boolEnv("OAUTH_GOOGLE_ENABLED"),
			ClientID:     strings.TrimSpace(os.Getenv("OAUTH_GOOGLE_CLIENT_ID")),
			ClientSecret: strings.TrimSpace(os.Getenv("OAUTH_GOOGLE_CLIENT_SECRET")),
			IssuerURL:    "https://accounts.google.com",
			Scopes:       []string{"openid", "email", "profile"},
		},
		"github": {
			ID:           "github",
			DisplayName:  "GitHub",
			Type:         "github",
			Enabled:      boolEnv("OAUTH_GITHUB_ENABLED"),
			ClientID:     strings.TrimSpace(os.Getenv("OAUTH_GITHUB_CLIENT_ID")),
			ClientSecret: strings.TrimSpace(os.Getenv("OAUTH_GITHUB_CLIENT_SECRET")),
			AuthURL:      "https://github.com/login/oauth/authorize",
			TokenURL:     "https://github.com/login/oauth/access_token",
			UserInfoURL:  "https://api.github.com/user",
			Scopes:       []string{"read:user", "user:email"},
		},
		"okta": {
			ID:           "okta",
			DisplayName:  "Okta Enterprise SSO",
			Type:         "okta",
			Enabled:      boolEnv("OAUTH_OKTA_ENABLED"),
			ClientID:     strings.TrimSpace(os.Getenv("OAUTH_OKTA_CLIENT_ID")),
			ClientSecret: strings.TrimSpace(os.Getenv("OAUTH_OKTA_CLIENT_SECRET")),
			IssuerURL:    strings.TrimSpace(os.Getenv("OAUTH_OKTA_ISSUER")),
			Scopes:       []string{"openid", "email", "profile"},
		},
		"microsoft": {
			ID:           "microsoft",
			DisplayName:  "Microsoft Entra ID",
			Type:         "microsoft",
			Enabled:      boolEnv("OAUTH_MICROSOFT_ENABLED"),
			ClientID:     strings.TrimSpace(os.Getenv("OAUTH_MICROSOFT_CLIENT_ID")),
			ClientSecret: strings.TrimSpace(os.Getenv("OAUTH_MICROSOFT_CLIENT_SECRET")),
			IssuerURL:    "https://login.microsoftonline.com/common/v2.0",
			Scopes:       []string{"openid", "email", "profile"},
		},
	}
	return providers
}

func NewOAuthOIDCClient(publicURL, signingSecret string, providers map[string]domain.SSOProviderConfig) *OAuthOIDCClient {
	if publicURL == "" {
		publicURL = "http://localhost:8080"
	}
	if signingSecret == "" {
		signingSecret = "dev-evals-sso-secret"
	}
	cp := make(map[string]domain.SSOProviderConfig, len(providers))
	for k, v := range providers {
		cp[strings.ToLower(k)] = v
	}
	return &OAuthOIDCClient{
		publicURL:  strings.TrimRight(publicURL, "/"),
		secret:     []byte(signingSecret),
		providers:  cp,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		discCache:  make(map[string]oidcDiscovery),
	}
}

func (m *OAuthOIDCClient) PublicURL() string { return m.publicURL }

func (m *OAuthOIDCClient) CallbackURL(providerID string) string {
	return fmt.Sprintf("%s/api/auth/sso/%s/callback", m.publicURL, url.PathEscape(strings.ToLower(providerID)))
}

func (m *OAuthOIDCClient) EnabledProviders() []domain.SSOProviderSummary {
	all := m.AllProviders()
	out := make([]domain.SSOProviderSummary, 0, len(all))
	for _, p := range all {
		if p.Enabled && p.Configured {
			out = append(out, p)
		}
	}
	return out
}

func (m *OAuthOIDCClient) AllProviders() []domain.SSOProviderSummary {
	order := []string{"google", "okta", "microsoft", "github"}
	seen := make(map[string]struct{}, len(m.providers))
	var ids []string
	for _, id := range order {
		if _, ok := m.providers[id]; ok {
			ids = append(ids, id)
			seen[id] = struct{}{}
		}
	}
	var extra []string
	for id := range m.providers {
		if _, ok := seen[id]; !ok {
			extra = append(extra, id)
		}
	}
	sort.Strings(extra)
	ids = append(ids, extra...)

	out := make([]domain.SSOProviderSummary, 0, len(ids))
	for _, id := range ids {
		p := m.providers[id]
		out = append(out, domain.SSOProviderSummary{
			ID:          id,
			DisplayName: p.DisplayName,
			Type:        p.Type,
			Enabled:     p.Enabled,
			Configured:  p.IsConfigured(),
			CallbackURL: m.CallbackURL(id),
		})
	}
	return out
}

func (m *OAuthOIDCClient) BeginAuth(ctx context.Context, providerID, inviteToken string) (*domain.SSOStartResult, error) {
	id := strings.ToLower(strings.TrimSpace(providerID))
	p, ok := m.providers[id]
	if !ok || !p.Enabled || !p.IsConfigured() {
		return nil, fmt.Errorf("%w: SSO provider %q is not enabled or configured", domain.ErrValidation, providerID)
	}
	resolved, err := m.resolveEndpoints(ctx, id, p)
	if err != nil {
		return nil, err
	}
	state, err := randomToken(24)
	if err != nil {
		return nil, err
	}
	verifier, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	stateCookie, err := m.signState(ssoStatePayload{
		Provider:     id,
		State:        state,
		CodeVerifier: verifier,
		InviteToken:  inviteToken,
		Expires:      time.Now().UTC().Add(10 * time.Minute),
	})
	if err != nil {
		return nil, err
	}

	q := url.Values{}
	q.Set("client_id", p.ClientID)
	q.Set("redirect_uri", m.CallbackURL(id))
	q.Set("response_type", "code")
	q.Set("state", state)
	if len(p.Scopes) > 0 {
		q.Set("scope", strings.Join(p.Scopes, " "))
	}
	if p.Type != "github" {
		q.Set("code_challenge", pkceS256(verifier))
		q.Set("code_challenge_method", "S256")
	}
	return &domain.SSOStartResult{
		AuthURL:          resolved.AuthURL + "?" + q.Encode(),
		StateCookieValue: stateCookie,
	}, nil
}

func (m *OAuthOIDCClient) CompleteAuth(ctx context.Context, providerID, code, stateParam, stateCookie string) (*domain.SSOIdentity, error) {
	id := strings.ToLower(strings.TrimSpace(providerID))
	p, ok := m.providers[id]
	if !ok || !p.Enabled || !p.IsConfigured() {
		return nil, fmt.Errorf("SSO provider %q is not enabled", providerID)
	}
	if code == "" || stateParam == "" || stateCookie == "" {
		return nil, errors.New("missing authorization code or CSRF state")
	}
	st, err := m.verifyState(stateCookie, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if st.Provider != id || st.State != stateParam {
		return nil, errors.New("SSO state mismatch")
	}
	resolved, err := m.resolveEndpoints(ctx, id, p)
	if err != nil {
		return nil, err
	}
	tok, err := m.exchangeCode(ctx, id, p, resolved.TokenURL, code, st.CodeVerifier)
	if err != nil {
		return nil, err
	}
	ident, err := m.fetchIdentity(ctx, id, p, resolved.UserInfoURL, tok)
	if err != nil {
		return nil, err
	}
	ident.InviteToken = st.InviteToken
	return ident, nil
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
}

func (m *OAuthOIDCClient) exchangeCode(ctx context.Context, id string, p domain.SSOProviderConfig, tokenURL, code, verifier string) (*tokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", m.CallbackURL(id))
	form.Set("client_id", p.ClientID)
	form.Set("client_secret", p.ClientSecret)
	if p.Type != "github" && verifier != "" {
		form.Set("code_verifier", verifier)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("token endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var tok tokenResponse
	if err := json.Unmarshal(body, &tok); err != nil {
		return nil, err
	}
	if tok.AccessToken == "" && tok.IDToken == "" {
		return nil, errors.New("token response missing access_token and id_token")
	}
	return &tok, nil
}

func (m *OAuthOIDCClient) fetchIdentity(ctx context.Context, id string, p domain.SSOProviderConfig, userInfoURL string, tok *tokenResponse) (*domain.SSOIdentity, error) {
	if p.Type == "github" {
		return m.fetchGitHub(ctx, id, userInfoURL, tok.AccessToken)
	}
	if userInfoURL != "" && tok.AccessToken != "" {
		if ident, err := m.fetchOIDCUserInfo(ctx, id, userInfoURL, tok.AccessToken); err == nil && ident.Subject != "" {
			return ident, nil
		}
	}
	if tok.IDToken != "" {
		return parseIDToken(id, tok.IDToken)
	}
	return nil, errors.New("unable to resolve identity from SSO provider")
}

func (m *OAuthOIDCClient) fetchOIDCUserInfo(ctx context.Context, id, endpoint, accessToken string) (*domain.SSOIdentity, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("userinfo returned %d", resp.StatusCode)
	}
	var c struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified any    `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
		PreferredUser string `json:"preferred_username"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		return nil, err
	}
	email := c.Email
	if email == "" && strings.Contains(c.PreferredUser, "@") {
		email = c.PreferredUser
	}
	return &domain.SSOIdentity{
		Provider:      id,
		Subject:       c.Sub,
		Email:         strings.ToLower(strings.TrimSpace(email)),
		EmailVerified: parseBoolClaim(c.EmailVerified, id == "microsoft"),
		Name:          c.Name,
		Avatar:        c.Picture,
	}, nil
}

func (m *OAuthOIDCClient) fetchGitHub(ctx context.Context, id, endpoint, accessToken string) (*domain.SSOIdentity, error) {
	if endpoint == "" {
		endpoint = "https://api.github.com/user"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "company-evaluations-sso")
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github /user returned %d", resp.StatusCode)
	}
	var u struct {
		ID     int64  `json:"id"`
		Login  string `json:"login"`
		Name   string `json:"name"`
		Email  string `json:"email"`
		Avatar string `json:"avatar_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	email := strings.ToLower(strings.TrimSpace(u.Email))
	verified := false

	emailsURL := strings.TrimSuffix(endpoint, "/user") + "/user/emails"
	if eReq, err := http.NewRequestWithContext(ctx, http.MethodGet, emailsURL, nil); err == nil {
		eReq.Header.Set("Authorization", "Bearer "+accessToken)
		eReq.Header.Set("Accept", "application/vnd.github+json")
		eReq.Header.Set("User-Agent", "company-evaluations-sso")
		if eResp, err := m.httpClient.Do(eReq); err == nil {
			defer eResp.Body.Close()
			if eResp.StatusCode == http.StatusOK {
				var emails []struct {
					Email    string `json:"email"`
					Primary  bool   `json:"primary"`
					Verified bool   `json:"verified"`
				}
				if json.NewDecoder(eResp.Body).Decode(&emails) == nil {
					for _, e := range emails {
						if e.Primary && e.Verified {
							email = strings.ToLower(strings.TrimSpace(e.Email))
							verified = true
							break
						}
					}
					if !verified {
						for _, e := range emails {
							if e.Verified {
								email = strings.ToLower(strings.TrimSpace(e.Email))
								verified = true
								break
							}
						}
					}
				}
			}
		}
	}
	name := u.Name
	if name == "" {
		name = u.Login
	}
	return &domain.SSOIdentity{
		Provider:      id,
		Subject:       fmt.Sprintf("%d", u.ID),
		Email:         email,
		EmailVerified: verified,
		Name:          name,
		Avatar:        u.Avatar,
	}, nil
}

func parseIDToken(providerID, idToken string) (*domain.SSOIdentity, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) < 2 {
		return nil, errors.New("malformed id_token")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var c struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified any    `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	if c.Sub == "" {
		return nil, errors.New("id_token missing sub")
	}
	return &domain.SSOIdentity{
		Provider:      providerID,
		Subject:       c.Sub,
		Email:         strings.ToLower(strings.TrimSpace(c.Email)),
		EmailVerified: parseBoolClaim(c.EmailVerified, false),
		Name:          c.Name,
		Avatar:        c.Picture,
	}, nil
}

func (m *OAuthOIDCClient) resolveEndpoints(ctx context.Context, id string, p domain.SSOProviderConfig) (oidcDiscovery, error) {
	if p.AuthURL != "" && p.TokenURL != "" {
		return oidcDiscovery{AuthURL: p.AuthURL, TokenURL: p.TokenURL, UserInfoURL: p.UserInfoURL}, nil
	}
	if p.IssuerURL == "" {
		return oidcDiscovery{}, fmt.Errorf("provider %q requires issuerUrl", id)
	}
	m.discMu.RLock()
	cached, ok := m.discCache[id]
	m.discMu.RUnlock()
	if ok {
		return cached, nil
	}
	discURL := strings.TrimRight(p.IssuerURL, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discURL, nil)
	if err != nil {
		return oidcDiscovery{}, err
	}
	resp, err := m.httpClient.Do(req)
	if err != nil {
		return oidcDiscovery{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return oidcDiscovery{}, fmt.Errorf("OIDC discovery returned %d", resp.StatusCode)
	}
	var doc oidcDiscovery
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return oidcDiscovery{}, err
	}
	m.discMu.Lock()
	m.discCache[id] = doc
	m.discMu.Unlock()
	return doc, nil
}

func (m *OAuthOIDCClient) signState(p ssoStatePayload) (string, error) {
	raw, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(raw)
	h := hmac.New(sha256.New, m.secret)
	_, _ = h.Write([]byte("sso:" + enc))
	return enc + "." + base64.RawURLEncoding.EncodeToString(h.Sum(nil)), nil
}

func (m *OAuthOIDCClient) verifyState(val string, now time.Time) (*ssoStatePayload, error) {
	parts := strings.Split(val, ".")
	if len(parts) != 2 {
		return nil, errors.New("malformed SSO state")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, errors.New("invalid SSO state signature")
	}
	h := hmac.New(sha256.New, m.secret)
	_, _ = h.Write([]byte("sso:" + parts[0]))
	if !hmac.Equal(sig, h.Sum(nil)) {
		return nil, errors.New("SSO state signature mismatch")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, errors.New("invalid SSO state payload")
	}
	var st ssoStatePayload
	if err := json.Unmarshal(raw, &st); err != nil {
		return nil, err
	}
	if !now.Before(st.Expires) {
		return nil, errors.New("SSO state expired")
	}
	return &st, nil
}

func pkceS256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func parseBoolClaim(v any, fallback bool) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return strings.EqualFold(t, "true")
	default:
		return fallback
	}
}
