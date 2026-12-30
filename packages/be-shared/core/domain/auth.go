package domain

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound     = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden by policy")
	ErrValidation   = errors.New("validation failed")
	ErrConflict     = errors.New("resource conflict")
)

// NewID generates a collision-resistant prefixed identifier (e.g. "org_a1b2c3d4e5f6").
func NewID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}

type GlobalRole string

const (
	GlobalRoleSuperAdmin GlobalRole = "SUPER_ADMIN"
	GlobalRoleUser       GlobalRole = "USER"
)

type OrgRole string

const (
	OrgRoleAdmin         OrgRole = "ORG_ADMIN"
	OrgRoleClientManager OrgRole = "CLIENT_MANAGER"
	OrgRoleAnalyst       OrgRole = "ANALYST"
	OrgRoleViewer        OrgRole = "VIEWER"
)

func ValidOrgRole(r OrgRole) bool {
	switch r {
	case OrgRoleAdmin, OrgRoleClientManager, OrgRoleAnalyst, OrgRoleViewer:
		return true
	default:
		return false
	}
}

type User struct {
	ID            string     `json:"id"`
	Email         string     `json:"email"`
	Username      string     `json:"username"`
	Name          string     `json:"name"`
	PasswordHash  string     `json:"-"`
	HasPassword   bool       `json:"hasPassword"`
	Provider      string     `json:"provider,omitempty"`
	ProviderID    string     `json:"providerId,omitempty"`
	Avatar        string     `json:"avatar,omitempty"`
	EmailVerified bool       `json:"emailVerified"`
	GlobalRole    GlobalRole `json:"globalRole"`
	CreatedAt     time.Time  `json:"createdAt"`
}

type OrgAISettings struct {
	MaxAgentsPerTeam      int    `json:"maxAgentsPerTeam"`
	MaxDebateRounds       int    `json:"maxDebateRounds"`
	DefaultTeamTemplateID string `json:"defaultTeamTemplateId,omitempty"`
}

func (s OrgAISettings) Normalized() OrgAISettings {
	out := s
	if out.MaxAgentsPerTeam <= 0 {
		out.MaxAgentsPerTeam = 5
	}
	if out.MaxAgentsPerTeam < 2 {
		out.MaxAgentsPerTeam = 2
	}
	if out.MaxAgentsPerTeam > 12 {
		out.MaxAgentsPerTeam = 12
	}
	if out.MaxDebateRounds <= 0 {
		out.MaxDebateRounds = 5
	}
	if out.MaxDebateRounds > 10 {
		out.MaxDebateRounds = 10
	}
	return out
}

type Organization struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Slug              string        `json:"slug"`
	OwnerID           string        `json:"ownerId"`
	AllowedSSODomains []string      `json:"allowedSsoDomains"`
	AISettings        OrgAISettings `json:"aiSettings"`
	CreatedAt         time.Time     `json:"createdAt"`
}

type OrgMember struct {
	OrgID     string    `json:"orgId"`
	UserID    string    `json:"userId"`
	Role      OrgRole   `json:"role"`
	JoinedAt  time.Time `json:"joinedAt"`
	UserEmail string    `json:"userEmail,omitempty"`
	UserName  string    `json:"userName,omitempty"`
	Provider  string    `json:"provider,omitempty"`
}

type Team struct {
	ID          string    `json:"id"`
	OrgID       string    `json:"orgId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	MemberIDs   []string  `json:"memberIds"`
	CreatedAt   time.Time `json:"createdAt"`
}

type InvitationStatus string

const (
	InvitationPending   InvitationStatus = "PENDING"
	InvitationAccepted  InvitationStatus = "ACCEPTED"
	InvitationCancelled InvitationStatus = "CANCELLED"
	InvitationExpired   InvitationStatus = "EXPIRED"
)

type OrgInvitation struct {
	ID        string           `json:"id"`
	OrgID     string           `json:"orgId"`
	OrgName   string           `json:"orgName,omitempty"`
	TeamID    string           `json:"teamId,omitempty"`
	Email     string           `json:"email"`
	Role      OrgRole          `json:"role"`
	Token     string           `json:"token"`
	Status    InvitationStatus `json:"status"`
	InvitedBy string           `json:"invitedBy"`
	ExpiresAt time.Time        `json:"expiresAt"`
	CreatedAt time.Time        `json:"createdAt"`
}

// --- Session & SSO types (adapted from drawdiagrams & cns-proxy) ---

type SessionClaims struct {
	UserID     string     `json:"sub"`
	Email      string     `json:"email"`
	Name       string     `json:"name"`
	GlobalRole GlobalRole `json:"grole"`
	AuthMethod string     `json:"amr"`
	ExpiresAt  time.Time  `json:"exp"`
}

type ShareSessionClaims struct {
	ShareLinkID   string    `json:"sid"`
	ShareToken    string    `json:"tok"`
	ProcurementID string    `json:"pid"`
	OrgID         string    `json:"oid"`
	ExpiresAt     time.Time `json:"exp"`
}

type SSOProviderConfig struct {
	ID           string   `json:"id"`
	DisplayName  string   `json:"displayName"`
	Type         string   `json:"type"` // google, github, okta, microsoft, oidc
	Enabled      bool     `json:"enabled"`
	ClientID     string   `json:"clientId"`
	ClientSecret string   `json:"-"`
	IssuerURL    string   `json:"issuerUrl,omitempty"`
	AuthURL      string   `json:"authUrl,omitempty"`
	TokenURL     string   `json:"tokenUrl,omitempty"`
	UserInfoURL  string   `json:"userInfoUrl,omitempty"`
	Scopes       []string `json:"scopes,omitempty"`
}

func (c SSOProviderConfig) IsConfigured() bool {
	return c.ClientID != "" && c.ClientSecret != ""
}

type SSOProviderSummary struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Type        string `json:"type"`
	Enabled     bool   `json:"enabled"`
	Configured  bool   `json:"configured"`
	CallbackURL string `json:"callbackUrl"`
}

type SSOStartResult struct {
	AuthURL          string `json:"authUrl"`
	StateCookieValue string `json:"stateCookieValue"`
}

type SSOIdentity struct {
	Provider      string `json:"provider"`
	Subject       string `json:"subject"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"emailVerified"`
	Name          string `json:"name"`
	Avatar        string `json:"avatar,omitempty"`
	InviteToken   string `json:"inviteToken,omitempty"`
}
