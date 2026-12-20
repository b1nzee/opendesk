//go:build integration

package database

import (
	"context"
	"errors"
	"testing"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestGetRoleNotFound(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	queries := db.New(pool).WithTx(tx)

	testCases := []struct {
		name  string
		query func() error
	}{
		{
			name: "GetRoleByID",
			query: func() error {
				_, err := queries.GetRoleByID(
					ctx,
					mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
				)

				return err
			},
		},
		{
			name: "GetRoleByKey",
			query: func() error {
				_, err := queries.GetRoleByKey(
					ctx,
					"nonexistent-role",
				)

				return err
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.query()

			if !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("Expected pgx.ErrNoRows, got: %v", err)
			}
		})
	}
}

func TestGetRoleByID(t *testing.T) {
	testCases := []struct {
		roleName          string
		roleId            pgtype.UUID
		expectedKey       string
		expectedHierarchy int32
	}{
		{
			roleName:          "Super Administrator",
			roleId:            mustUUID(t, "11111111-1111-4111-8111-111111111111"),
			expectedKey:       "super-administrator",
			expectedHierarchy: 100,
		},
		{
			roleName:          "Administrator",
			roleId:            mustUUID(t, "22222222-2222-4222-8222-222222222222"),
			expectedKey:       "administrator",
			expectedHierarchy: 75,
		},
		{
			roleName:          "Support Agent",
			roleId:            mustUUID(t, "33333333-3333-4333-8333-333333333333"),
			expectedKey:       "support-agent",
			expectedHierarchy: 50,
		},
		{
			roleName:          "Customer",
			roleId:            mustUUID(t, "44444444-4444-4444-8444-444444444444"),
			expectedKey:       "customer",
			expectedHierarchy: 0,
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	queries := db.New(pool).WithTx(tx)

	for _, tc := range testCases {
		t.Run(tc.roleName, func(t *testing.T) {
			role, err := queries.GetRoleByID(ctx, tc.roleId)

			if err != nil {
				t.Fatalf("Failed to get role by ID for %v: %v", tc.roleName, err)
			}

			if role.ID != tc.roleId {
				t.Fatalf("ID doesn't match expected value. Got: %v, expected: %v", role.ID, tc.roleId)
			}

			if role.Name != tc.roleName {
				t.Fatalf("Name doesn't match expected value. Got: %v, expected: %v", role.Name, tc.roleName)
			}

			if role.Key != tc.expectedKey {
				t.Fatalf("Key doesn't match expected value. Got: %v, expected: %v", role.Key, tc.expectedKey)
			}

			if role.Hierarchy != tc.expectedHierarchy {
				t.Fatalf("Hierarchy doesn't match expected value. Got: %d, expected: %d", role.Hierarchy, tc.expectedHierarchy)
			}
		})
	}
}

func TestGetRoleByKey(t *testing.T) {
	testCases := []struct {
		key               string
		expectedHierarchy int32
	}{
		{
			key:               "super-administrator",
			expectedHierarchy: 100,
		},
		{
			key:               "administrator",
			expectedHierarchy: 75,
		},
		{
			key:               "support-agent",
			expectedHierarchy: 50,
		},
		{
			key:               "customer",
			expectedHierarchy: 0,
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	queries := db.New(pool).WithTx(tx)

	for _, tc := range testCases {
		t.Run(tc.key, func(t *testing.T) {
			role, err := queries.GetRoleByKey(ctx, tc.key)

			if err != nil {
				t.Fatalf("Failed to get role by key for %v: %v", tc.key, err)
			}

			if !role.ID.Valid {
				t.Fatalf("Role ID isn't valid for %v", role.Key)
			}

			if role.Key != tc.key {
				t.Fatalf("Key doesn't match expected value. Got: %v, expected: %v", role.Key, tc.key)
			}

			if role.Hierarchy != tc.expectedHierarchy {
				t.Fatalf("Hierarchy doesn't match expected value. Got: %d, expected: %d", role.Hierarchy, tc.expectedHierarchy)
			}
		})
	}
}
