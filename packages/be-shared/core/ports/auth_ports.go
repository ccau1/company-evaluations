package ports

import (
	"context"
	"time"

	"evals.local/shared/core/domain"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) bool
}

type SessionSigner interface {
	TTL() time.Duration
	SignUserSession(claims domain.SessionClaims) (string, error)
	VerifyUserSession(token string, now time.Time) (*domain.SessionClaims, error)
	SignShareSession(claims domain.ShareSessionClaims) (string, error)
	VerifyShareSession(token string, now time.Time) (*domain.ShareSessionClaims, error)
}

type SSOClientPort interface {
	PublicURL() string
	EnabledProviders() []domain.SSOProviderSummary
	AllProviders() []domain.SSOProviderSummary
	BeginAuth(ctx context.Context, providerID, inviteToken string) (*domain.SSOStartResult, error)
	CompleteAuth(ctx context.Context, providerID, code, stateParam, stateCookie string) (*domain.SSOIdentity, error)
}

type RolePolicySourcePort interface {
	StatementsForOrgRole(role domain.OrgRole) []domain.PolicyStatement
	StatementsForGlobalRole(role domain.GlobalRole) []domain.PolicyStatement
	AllPolicies() []domain.RolePolicy
}
