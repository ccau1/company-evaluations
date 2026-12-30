package services

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
)

// PublicShareMetadata is safe to render during SSR before password verification.
type PublicShareMetadata struct {
	Token                string     `json:"token"`
	Label                string     `json:"label"`
	OrganizationName     string     `json:"organizationName"`
	ProcurementTitle     string     `json:"procurementTitle"`
	ProcurementCode      string     `json:"procurementCode"`
	AllowDownload        bool       `json:"allowDownload"`
	IncludeCompanyScores bool       `json:"includeCompanyScores"`
	ExpiresAt            *time.Time `json:"expiresAt,omitempty"`
	Expired              bool       `json:"expired"`
	Revoked              bool       `json:"revoked"`
	PasswordRequired     bool       `json:"passwordRequired"`
}

type SharedCompanySummary struct {
	ID                  string                               `json:"id"`
	Name                string                               `json:"name"`
	Website             string                               `json:"website"`
	SectorName          string                               `json:"sectorName"`
	Stage               domain.ProcurementStage              `json:"stage"`
	EligibleForNextStep bool                                 `json:"eligibleForNextStep"`
	Score               *int                                 `json:"score,omitempty"`
	Verdict             string                               `json:"verdict,omitempty"`
	StandardizedOutput  *domain.StandardizedEvaluationOutput `json:"standardizedOutput,omitempty"`
}

type UnlockedShareRoom struct {
	Metadata           PublicShareMetadata       `json:"metadata"`
	ClientName         string                    `json:"clientName"`
	Status             domain.ProcurementStatus  `json:"status"`
	BudgetRangeUSD     string                    `json:"budgetRangeUsd"`
	TargetDate         string                    `json:"targetCompletionDate"`
	ClientExpectations string                    `json:"clientExpectations"`
	Files              []domain.ProcurementFile  `json:"files"`
	Companies          []SharedCompanySummary    `json:"companies,omitempty"`
}

type SharePortalUseCase struct {
	store   ports.DatastorePort
	hasher  ports.PasswordHasher
	signer  ports.SessionSigner
	storage ports.FileStoragePort
}

func NewSharePortalUseCase(
	store ports.DatastorePort,
	hasher ports.PasswordHasher,
	signer ports.SessionSigner,
	storage ports.FileStoragePort,
) *SharePortalUseCase {
	return &SharePortalUseCase{
		store:   store,
		hasher:  hasher,
		signer:  signer,
		storage: storage,
	}
}

func (uc *SharePortalUseCase) GetPublicMetadata(ctx context.Context, token string) (*PublicShareMetadata, error) {
	sl, err := uc.store.ShareLinkByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, err
	}
	org, _ := uc.store.OrganizationByID(ctx, sl.OrgID)
	proc, err := uc.store.ProcurementByID(ctx, sl.OrgID, sl.ProcurementID)
	if err != nil {
		return nil, err
	}
	expired := sl.ExpiresAt != nil && time.Now().UTC().After(*sl.ExpiresAt)
	orgName := "Advisory Organization"
	if org != nil {
		orgName = org.Name
	}
	return &PublicShareMetadata{
		Token:                sl.Token,
		Label:                sl.Label,
		OrganizationName:     orgName,
		ProcurementTitle:     proc.Title,
		ProcurementCode:      proc.Code,
		AllowDownload:        sl.AllowDownload,
		IncludeCompanyScores: sl.IncludeCompanyScores,
		ExpiresAt:            sl.ExpiresAt,
		Expired:              expired,
		Revoked:              sl.Revoked,
		PasswordRequired:     true,
	}, nil
}

func (uc *SharePortalUseCase) Unlock(ctx context.Context, token, password string) (string, *UnlockedShareRoom, error) {
	sl, err := uc.store.ShareLinkByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return "", nil, err
	}
	if sl.Revoked {
		return "", nil, fmt.Errorf("%w: this share link has been revoked", domain.ErrForbidden)
	}
	if sl.ExpiresAt != nil && time.Now().UTC().After(*sl.ExpiresAt) {
		return "", nil, fmt.Errorf("%w: this share link has expired", domain.ErrForbidden)
	}
	if !uc.hasher.Verify(password, sl.PasswordHash) {
		return "", nil, fmt.Errorf("%w: incorrect password", domain.ErrUnauthorized)
	}
	now := time.Now().UTC()
	_ = uc.store.IncrementShareLinkAccess(ctx, sl.ID, now)

	claims := domain.ShareSessionClaims{
		ShareLinkID:   sl.ID,
		ShareToken:    sl.Token,
		ProcurementID: sl.ProcurementID,
		OrgID:         sl.OrgID,
		ExpiresAt:     now.Add(6 * time.Hour),
	}
	shareJWT, err := uc.signer.SignShareSession(claims)
	if err != nil {
		return "", nil, err
	}
	room, err := uc.GetUnlockedRoom(ctx, token, &claims)
	if err != nil {
		return "", nil, err
	}
	return shareJWT, room, nil
}

func (uc *SharePortalUseCase) VerifyShareToken(shareSessionToken, urlToken string) (*domain.ShareSessionClaims, error) {
	claims, err := uc.signer.VerifyShareSession(shareSessionToken, time.Now().UTC())
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
	}
	if claims.ShareToken != strings.TrimSpace(urlToken) {
		return nil, fmt.Errorf("%w: token scope mismatch", domain.ErrForbidden)
	}
	return claims, nil
}

func (uc *SharePortalUseCase) GetUnlockedRoom(ctx context.Context, token string, claims *domain.ShareSessionClaims) (*UnlockedShareRoom, error) {
	sl, err := uc.store.ShareLinkByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, err
	}
	if sl.Revoked || (sl.ExpiresAt != nil && time.Now().UTC().After(*sl.ExpiresAt)) {
		return nil, fmt.Errorf("%w: share link inactive", domain.ErrForbidden)
	}
	if claims == nil || claims.ShareLinkID != sl.ID {
		return nil, domain.ErrUnauthorized
	}

	meta, err := uc.GetPublicMetadata(ctx, token)
	if err != nil {
		return nil, err
	}
	proc, err := uc.store.ProcurementByID(ctx, sl.OrgID, sl.ProcurementID)
	if err != nil {
		return nil, err
	}
	allFiles, err := uc.store.ListProcurementFiles(ctx, sl.OrgID, sl.ProcurementID, "")
	if err != nil {
		return nil, err
	}
	exposedFiles := filterExposedFiles(allFiles, sl.ExposedFileIDs)

	room := &UnlockedShareRoom{
		Metadata:           *meta,
		ClientName:         proc.ClientName,
		Status:             proc.Status,
		BudgetRangeUSD:     proc.BudgetRangeUSD,
		TargetDate:         proc.TargetCompletionDate,
		ClientExpectations: proc.ClientExpectations,
		Files:              exposedFiles,
	}

	if sl.IncludeCompanyScores {
		companies, _ := uc.store.ListCandidateCompanies(ctx, sl.OrgID, sl.ProcurementID)
		summaries := make([]SharedCompanySummary, 0, len(companies))
		for _, c := range companies {
			summaries = append(summaries, SharedCompanySummary{
				ID:                  c.ID,
				Name:                c.Name,
				Website:             c.Website,
				SectorName:          c.SectorName,
				Stage:               c.Stage,
				EligibleForNextStep: c.EligibleForNextStep,
				Score:               c.LatestScore,
				Verdict:             c.LatestVerdict,
				StandardizedOutput:  c.LatestOutput,
			})
		}
		room.Companies = summaries
	}
	return room, nil
}

func (uc *SharePortalUseCase) OpenSharedFile(ctx context.Context, token, fileID string, claims *domain.ShareSessionClaims) (*domain.ProcurementFile, io.ReadCloser, error) {
	sl, err := uc.store.ShareLinkByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, nil, err
	}
	if sl.Revoked || (sl.ExpiresAt != nil && time.Now().UTC().After(*sl.ExpiresAt)) {
		return nil, nil, domain.ErrForbidden
	}
	if !sl.AllowDownload {
		return nil, nil, fmt.Errorf("%w: file downloads are disabled for this share link", domain.ErrForbidden)
	}
	if claims == nil || claims.ShareLinkID != sl.ID {
		return nil, nil, domain.ErrUnauthorized
	}
	allFiles, err := uc.store.ListProcurementFiles(ctx, sl.OrgID, sl.ProcurementID, "")
	if err != nil {
		return nil, nil, err
	}
	exposed := filterExposedFiles(allFiles, sl.ExposedFileIDs)
	var target *domain.ProcurementFile
	for i := range exposed {
		if exposed[i].ID == fileID {
			target = &exposed[i]
			break
		}
	}
	if target == nil {
		return nil, nil, domain.ErrForbidden
	}
	rc, err := uc.storage.Open(ctx, target.StorageKey)
	if err != nil {
		return nil, nil, err
	}
	return target, rc, nil
}

func filterExposedFiles(all []domain.ProcurementFile, allowedIDs []string) []domain.ProcurementFile {
	if len(allowedIDs) == 0 {
		out := make([]domain.ProcurementFile, 0, len(all))
		for _, f := range all {
			if f.Category != "NOTE_ATTACHMENT" {
				out = append(out, f)
			}
		}
		return out
	}
	set := make(map[string]struct{}, len(allowedIDs))
	for _, id := range allowedIDs {
		set[id] = struct{}{}
	}
	out := make([]domain.ProcurementFile, 0, len(allowedIDs))
	for _, f := range all {
		if _, ok := set[f.ID]; ok {
			out = append(out, f)
		}
	}
	return out
}
