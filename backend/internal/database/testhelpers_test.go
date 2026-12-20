//go:build integration

package database

import (
	"testing"

	"github.com/b1nzee/opendesk/backend/internal/testutil"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()

	return testutil.SetupTestDatabase(t, Connect)
}
