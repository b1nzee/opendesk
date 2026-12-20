package setup

import (
	"context"
	"errors"
	"fmt"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/auth"
	"github.com/b1nzee/opendesk/backend/internal/validation"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type InstallationRequest struct {
	SetupToken  string
	Username    string
	Email       string
	DisplayName string
	Password    string
}

var ErrAlreadyInstalled = errors.New("installation already completed")
var ErrInvalidSetupToken = errors.New("setup token is missing, incorrect or expired")
var ErrInvalidInstallationRequest = errors.New("account information failed validation")

type Service struct {
	pool *pgxpool.Pool
}

const SetupTokenLifetime = time.Hour

type IssuedSetupToken struct {
	Token     string
	ExpiresAt time.Time
}

func (s *Service) IssueSetupToken(
	ctx context.Context,
) (IssuedSetupToken, error) {
	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return IssuedSetupToken{}, fmt.Errorf("failed to begin database transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	queries := db.New(s.pool).WithTx(tx)

	installationState, err := queries.LockInstallationState(ctx)

	if err != nil {
		return IssuedSetupToken{}, fmt.Errorf("failed to lock installation state: %w", err)
	}

	if installationState.CompletedAt.Valid {
		return IssuedSetupToken{}, ErrAlreadyInstalled
	}

	token, err := GenerateSetupToken()

	if err != nil {
		return IssuedSetupToken{}, fmt.Errorf("failed to generate setup token: %w", err)
	}

	hashedToken := HashSetupToken(token)

	expiry := time.Now().UTC().Add(SetupTokenLifetime).Truncate(time.Microsecond)

	stored, err := queries.StoreSetupToken(ctx, db.StoreSetupTokenParams{
		SetupHash: hashedToken[:],
		SetupExpiresAt: pgtype.Timestamptz{
			Time:  expiry,
			Valid: true,
		},
	})

	if err != nil {
		return IssuedSetupToken{}, fmt.Errorf("failed to store setup token: %w", err)
	}

	err = tx.Commit(ctx)

	if err != nil {
		return IssuedSetupToken{}, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return IssuedSetupToken{
		Token:     token,
		ExpiresAt: stored.SetupExpiresAt.Time,
	}, nil
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool: pool,
	}
}

func ValidateInstallationRequest(request InstallationRequest) error {
	if !validation.IsValidUsername(request.Username) {
		return ErrInvalidInstallationRequest
	}

	if !validation.IsValidEmail(request.Email) {
		return ErrInvalidInstallationRequest
	}

	if !validation.IsValidDisplayName(request.DisplayName) {
		return ErrInvalidInstallationRequest
	}

	if !validation.IsValidPassword(request.Password) {
		return ErrInvalidInstallationRequest
	}

	return nil
}

func (s *Service) Install(
	ctx context.Context,
	request InstallationRequest,
) error {
	if err := ValidateInstallationRequest(request); err != nil {
		return err
	}

	preflightQueries := db.New(s.pool)

	preflight, err := preflightQueries.GetInstallationPreflight(ctx)

	if err != nil {
		return fmt.Errorf("failed to get initial installation state: %w", err)
	}

	if preflight.CompletedAt.Valid {
		return ErrAlreadyInstalled
	}

	if !preflight.SetupExpiresAt.Valid {
		return ErrInvalidSetupToken
	}

	if !ValidateSetupToken(
		request.SetupToken,
		preflight.SetupHash,
		preflight.SetupExpiresAt.Time,
		time.Now(),
	) {
		return ErrInvalidSetupToken
	}

	passwordHash, err := auth.HashPassword(request.Password)

	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	ownerID, err := uuid.NewRandom()

	if err != nil {
		return fmt.Errorf("failed to generate UUID: %w", err)
	}

	administratorID := pgtype.UUID{
		Bytes: ownerID,
		Valid: true,
	}

	tx, err := s.pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("failed to start a database transaction: %w", err)
	}

	defer func() {
		rollbackCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		_ = tx.Rollback(rollbackCtx)
	}()

	queries := db.New(s.pool).WithTx(tx)

	state, err := queries.LockInstallationState(ctx)

	if err != nil {
		return fmt.Errorf("failed to lock installation state: %w", err)
	}

	if state.CompletedAt.Valid {
		return ErrAlreadyInstalled
	}

	credentials, err := queries.GetSetupCredentials(ctx)

	if err != nil {
		return fmt.Errorf("failed to get setup credentials: %w", err)
	}

	if !credentials.SetupExpiresAt.Valid {
		return ErrInvalidSetupToken
	}

	if !ValidateSetupToken(
		request.SetupToken,
		credentials.SetupHash,
		credentials.SetupExpiresAt.Time,
		time.Now(),
	) {
		return ErrInvalidSetupToken
	}

	administrator, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           administratorID,
		Username:     request.Username,
		Email:        request.Email,
		DisplayName:  request.DisplayName,
		PasswordHash: passwordHash,
	})

	if err != nil {
		return fmt.Errorf("failed to create super administrator: %w", err)
	}

	_, err = queries.CompleteInstallation(ctx, administrator.ID)

	if err != nil {
		return fmt.Errorf("failed to complete installation: %w", err)
	}

	err = tx.Commit(ctx)

	if err != nil {
		return fmt.Errorf("failed to commit installation queries: %w", err)
	}

	return nil
}
