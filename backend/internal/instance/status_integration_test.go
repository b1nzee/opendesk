//go:build integration

package instance_test

import (
	"context"
	"testing"
	"time"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/b1nzee/opendesk/backend/internal/database"
	"github.com/b1nzee/opendesk/backend/internal/instance"
	"github.com/b1nzee/opendesk/backend/internal/setup"
	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGetInstanceStatus(t *testing.T) {
	testCases := []struct {
		name                string
		installed           bool
		registrationEnabled bool
		expected            instance.Status
	}{
		{
			name: "Installation incomplete",
			expected: instance.Status{
				Installed:           false,
				RegistrationEnabled: false,
			},
		},
		{
			name:                "Registration enabled before installation",
			registrationEnabled: true,
			expected: instance.Status{
				Installed:           false,
				RegistrationEnabled: false,
			},
		},
		{
			name:      "Installed with registration disabled",
			installed: true,
			expected: instance.Status{
				Installed:           true,
				RegistrationEnabled: false,
			},
		},
		{
			name:                "Installed with registration enabled",
			installed:           true,
			registrationEnabled: true,
			expected: instance.Status{
				Installed:           true,
				RegistrationEnabled: true,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			pool := testutil.SetupIsolatedTestDatabase(
				t,
				database.Connect,
			)

			ctx, cancel := context.WithTimeout(
				context.Background(),
				30*time.Second,
			)
			defer cancel()

			if tc.installed {
				completeTestInstallation(t, ctx, pool)
			}

			queries := db.New(pool)

			_, err := queries.SetRegistrationEnabled(
				ctx,
				tc.registrationEnabled,
			)

			if err != nil {
				t.Fatalf("Failed to configure registration: %v", err)
			}

			appPool := createAppPool(t, ctx, pool)
			service := instance.NewService(appPool)

			status, err := service.GetStatus(ctx)

			if err != nil {
				t.Fatalf("Failed to get instance status: %v", err)
			}

			if status != tc.expected {
				t.Fatalf(
					"Expected instance status %+v, got %+v",
					tc.expected,
					status,
				)
			}
		})
	}
}

func TestGetInstanceStatusReflectsStateChanges(t *testing.T) {
	pool := testutil.SetupIsolatedTestDatabase(
		t,
		database.Connect,
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	appPool := createAppPool(t, ctx, pool)
	service := instance.NewService(appPool)
	queries := db.New(pool)

	assertInstanceStatus(
		t,
		ctx,
		service,
		instance.Status{
			Installed:           false,
			RegistrationEnabled: false,
		},
	)

	completeTestInstallation(t, ctx, pool)

	assertInstanceStatus(
		t,
		ctx,
		service,
		instance.Status{
			Installed:           true,
			RegistrationEnabled: false,
		},
	)

	_, err := queries.SetRegistrationEnabled(ctx, true)

	if err != nil {
		t.Fatalf("Failed to enable registration: %v", err)
	}

	assertInstanceStatus(
		t,
		ctx,
		service,
		instance.Status{
			Installed:           true,
			RegistrationEnabled: true,
		},
	)

	_, err = queries.SetRegistrationEnabled(ctx, false)

	if err != nil {
		t.Fatalf("Failed to disable registration: %v", err)
	}

	assertInstanceStatus(
		t,
		ctx,
		service,
		instance.Status{
			Installed:           true,
			RegistrationEnabled: false,
		},
	)
}

func assertInstanceStatus(
	t *testing.T,
	ctx context.Context,
	service *instance.Service,
	expected instance.Status,
) {
	t.Helper()

	status, err := service.GetStatus(ctx)

	if err != nil {
		t.Fatalf("Failed to get instance status: %v", err)
	}

	if status != expected {
		t.Fatalf(
			"Expected instance status %+v, got %+v",
			expected,
			status,
		)
	}
}

func completeTestInstallation(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) {
	t.Helper()

	service := setup.NewService(pool)

	issued, err := service.IssueSetupToken(ctx)

	if err != nil {
		t.Fatalf("Failed to issue setup token: %v", err)
	}

	err = service.Install(ctx, setup.InstallationRequest{
		SetupToken:  issued.Token,
		Username:    "testowner",
		Email:       "owner@example.com",
		DisplayName: "Test Owner",
		Password:    "SecurePassword123",
	})

	if err != nil {
		t.Fatalf("Failed to complete installation: %v", err)
	}
}

func createAppPool(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
) *pgxpool.Pool {
	t.Helper()

	config := pool.Config()

	config.AfterConnect = func(
		ctx context.Context,
		conn *pgx.Conn,
	) error {
		_, err := conn.Exec(ctx, "SET ROLE opendesk_app")

		return err
	}

	appPool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		t.Fatalf("Failed to create application pool: %v", err)
	}

	t.Cleanup(appPool.Close)

	err = appPool.Ping(ctx)

	if err != nil {
		t.Fatalf("Failed to ping application pool: %v", err)
	}

	var currentUser string

	err = appPool.QueryRow(
		ctx,
		"SELECT current_user",
	).Scan(&currentUser)

	if err != nil {
		t.Fatalf("Failed to verify application database role: %v", err)
	}

	if currentUser != "opendesk_app" {
		t.Fatalf(
			"Expected database role opendesk_app, got %v",
			currentUser,
		)
	}

	return appPool
}
