package instance

import (
	"context"
	"fmt"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Status struct {
	Installed           bool `json:"installed"`
	RegistrationEnabled bool `json:"registration_enabled"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool: pool,
	}
}

func (s *Service) GetStatus(ctx context.Context) (Status, error) {
	queries := db.New(s.pool)

	installation, err := queries.GetInstallationState(ctx)

	if err != nil {
		return Status{}, fmt.Errorf("failed to get installation state: %w", err)
	}

	installed := installation.CompletedAt.Valid

	return Status{
		Installed:           installed,
		RegistrationEnabled: installed && installation.RegistrationEnabled,
	}, nil
}
