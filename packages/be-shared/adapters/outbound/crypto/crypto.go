package crypto

import (
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"evals.local/shared/core/domain"
)

const (
	pbkdf2Iterations = 210_000
	pbkdf2SaltLen    = 16
	pbkdf2KeyLen     = 32
)

// PBKDF2Hasher reuses cns-proxy/drawdiagrams stdlib PBKDF2-HMAC-SHA256 password hashing.
type PBKDF2Hasher struct{}

func NewPBKDF2Hasher() *PBKDF2Hasher { return &PBKDF2Hasher{} }

func (h *PBKDF2Hasher) Hash(password string) (string, error) {
	if len(password) < 6 {
		return "", fmt.Errorf("%w: password must be at least 6 characters", domain.ErrValidation)
	}
	salt := make([]byte, pbkdf2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	dk, err := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, pbkdf2KeyLen)
	if err != nil {
		return "", fmt.Errorf("derive key: %w", err)
	}
	return fmt.Sprintf("pbkdf2$sha256$%d$%s$%s",
		pbkdf2Iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(dk),
	), nil
}

func (h *PBKDF2Hasher) Verify(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "pbkdf2" || parts[1] != "sha256" {
		return false
	}
	iters, err := strconv.Atoi(parts[2])
	if err != nil || iters < 10_000 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil || len(salt) < 8 {
		return false
	}
	expected, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(expected) < 16 {
		return false
	}
	actual, err := pbkdf2.Key(sha256.New, password, salt, iters, len(expected))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

// HMACSigner signs user session tokens and scoped client-portal share tokens.
type HMACSigner struct {
	secret []byte
	ttl    time.Duration
}

func NewHMACSigner(secret string, ttl time.Duration) *HMACSigner {
	if secret == "" {
		secret = "dev-evals-hmac-secret-change-in-prod"
	}
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &HMACSigner{secret: []byte(secret), ttl: ttl}
}

func (s *HMACSigner) TTL() time.Duration { return s.ttl }

func (s *HMACSigner) SignUserSession(claims domain.SessionClaims) (string, error) {
	return s.signPrefixed("usr", claims)
}

func (s *HMACSigner) VerifyUserSession(token string, now time.Time) (*domain.SessionClaims, error) {
	var claims domain.SessionClaims
	if err := s.verifyPrefixed("usr", token, &claims); err != nil {
		return nil, err
	}
	if !now.Before(claims.ExpiresAt) {
		return nil, errors.New("session expired")
	}
	if claims.UserID == "" {
		return nil, errors.New("missing session subject")
	}
	return &claims, nil
}

func (s *HMACSigner) SignShareSession(claims domain.ShareSessionClaims) (string, error) {
	return s.signPrefixed("shr", claims)
}

func (s *HMACSigner) VerifyShareSession(token string, now time.Time) (*domain.ShareSessionClaims, error) {
	var claims domain.ShareSessionClaims
	if err := s.verifyPrefixed("shr", token, &claims); err != nil {
		return nil, err
	}
	if !now.Before(claims.ExpiresAt) {
		return nil, errors.New("share session expired")
	}
	if claims.ShareLinkID == "" || claims.ProcurementID == "" {
		return nil, errors.New("invalid share session claims")
	}
	return &claims, nil
}

func (s *HMACSigner) signPrefixed(ns string, v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding.EncodeToString(raw)
	mac := s.mac(ns + ":" + enc)
	return enc + "." + base64.RawURLEncoding.EncodeToString(mac), nil
}

func (s *HMACSigner) verifyPrefixed(ns, token string, dest any) error {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return errors.New("malformed token")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errors.New("malformed signature")
	}
	if !hmac.Equal(sig, s.mac(ns+":"+parts[0])) {
		return errors.New("signature mismatch")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return errors.New("malformed payload")
	}
	return json.Unmarshal(raw, dest)
}

func (s *HMACSigner) mac(input string) []byte {
	h := hmac.New(sha256.New, s.secret)
	_, _ = h.Write([]byte(input))
	return h.Sum(nil)
}
