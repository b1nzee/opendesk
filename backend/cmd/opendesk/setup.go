package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/b1nzee/opendesk/backend/internal/config"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/setup"
)

func runSetupToken(
	ctx context.Context,
	cfg *config.Config,
	output io.Writer,
) error {
	if cfg.SetupDatabaseURL == "" {
		return fmt.Errorf("SETUP_DATABASE_URL environment variable is required")
	}

	pool, err := database.Connect(cfg.SetupDatabaseURL)

	if err != nil {
		return fmt.Errorf("failed to connect to setup database: %w", err)
	}

	defer pool.Close()

	var currentUser string

	err = pool.QueryRow(ctx, "SELECT current_user").Scan(&currentUser)

	if err != nil {
		return fmt.Errorf("failed to get current database user: %w", err)
	}

	if currentUser != "opendesk_setup" {
		return fmt.Errorf("expected database user to be 'opendesk_setup', got: %v", currentUser)
	}

	service := setup.NewService(pool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		return fmt.Errorf("failed to issue a setup token: %w", err)
	}

	_, err = fmt.Fprintf(
		output,
		"Setup token generated successfully.\n\n"+
			"Setup token: %s\n"+
			"Expires at: %s\n\n"+
			"Keep this token private.\n"+
			"Generating another token will invalidate this one.\n",
		issued.Token,
		issued.ExpiresAt.UTC().Format(time.RFC3339),
	)

	if err != nil {
		return fmt.Errorf("failed to display setup token: %w", err)
	}

	return nil
}
