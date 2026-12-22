package auth

import (
	"context"
	"errors"
	"fmt"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/validation"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RegistrationRequest struct {
	Username    string
	Email       string
	DisplayName string
	Password    string
}

type RegistrationService struct {
	pool *pgxpool.Pool
}

var ErrInvalidRegistrationRequest = errors.New("account information failed validation")
var ErrRegistrationDisabled = errors.New("public registration is disabled")
var ErrInstallationIncomplete = errors.New("OpenDesk has not been installed")
var ErrUsernameTaken = errors.New("username already exists")
var ErrEmailTaken = errors.New("email address already exists")

func NewRegistrationService(pool *pgxpool.Pool) *RegistrationService {
	return &RegistrationService{
		pool: pool,
	}
}

func (s *RegistrationService) Register(
	ctx context.Context,
	request RegistrationRequest,
) error {
	if err := ValidateRegistrationRequest(request); err != nil {
		return err
	}

	queries := db.New(s.pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		return fmt.Errorf("failed to get installation state: %w", err)
	}

	if !installation.CompletedAt.Valid {
		return ErrInstallationIncomplete
	}

	if !installation.RegistrationEnabled {
		return ErrRegistrationDisabled
	}

	passwordHash, err := HashPassword(request.Password)

	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	customerID, err := uuid.NewRandom()

	if err != nil {
		return fmt.Errorf("failed to generate UUID: %w", err)
	}

	customerUUID := pgtype.UUID{
		Bytes: customerID,
		Valid: true,
	}

	_, err = queries.RegisterCustomer(ctx, db.RegisterCustomerParams{
		ID:           customerUUID,
		Username:     request.Username,
		Email:        request.Email,
		DisplayName:  request.DisplayName,
		PasswordHash: passwordHash,
	})

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRegistrationDisabled
		}

		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "users_username_unique":
				return ErrUsernameTaken

			case "users_email_unique":
				return ErrEmailTaken
			}
		}

		return fmt.Errorf("failed to create customer: %w", err)
	}

	return nil
}

func ValidateRegistrationRequest(request RegistrationRequest) error {
	if !validation.IsValidUsername(request.Username) {
		return ErrInvalidRegistrationRequest
	}

	if !validation.IsValidEmail(request.Email) {
		return ErrInvalidRegistrationRequest
	}

	if !validation.IsValidDisplayName(request.DisplayName) {
		return ErrInvalidRegistrationRequest
	}

	if !validation.IsValidPassword(request.Password) {
		return ErrInvalidRegistrationRequest
	}

	return nil
}
