//go:build integration

package database

import (
	"context"
	"errors"
	"testing"

	db "github.com/b1nzee/opendesk/backend/db/generated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestCannotCreateSuperAdministratorAsAppRole(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, "SET LOCAL ROLE opendesk_app")

	if err != nil {
		t.Fatalf("Failed to set local role: %v", err)
	}

	queries := db.New(pool).WithTx(tx)

	_, err = queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		DisplayName:  "Test Owner",
		PasswordHash: "not-a-valid-hash",
		Email:        "owner@example.com",
	})

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != "42501" {
		t.Errorf(
			"Expected insufficient privilege violation (42501), got: %s",
			pgErr.Code,
		)
	}
}

func TestCreateCustomerAsAppRole(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, "SET LOCAL ROLE opendesk_app")

	if err != nil {
		t.Fatalf("Failed to set local role: %v", err)
	}

	queries := db.New(pool).WithTx(tx)

	customer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testuser",
		DisplayName:  "Test User",
		PasswordHash: "not-a-valid-hash",
		Email:        "test@example.com",
	})

	if err != nil {
		t.Fatalf("Failed to create a customer: %v", err)
	}

	if customer.RoleID != mustUUID(t, "44444444-4444-4444-8444-444444444444") {
		t.Fatalf("Expected customer to have Customer role, got %v", customer.RoleID)
	}

	storedCustomer, err := queries.GetUserByID(ctx, customer.ID)

	if err != nil {
		t.Fatalf("Failed to get stored customer: %v", err)
	}

	if storedCustomer.State != "active" {
		t.Fatalf("Expected customer state to be active, got %v", storedCustomer.State)
	}

	if storedCustomer.VerifiedAt.Valid {
		t.Fatal("Expected newly created customer to be unverified")
	}

	if storedCustomer.RoleID != customer.RoleID {
		t.Fatalf("Expected stored customer role to match original role, got: %v", storedCustomer.RoleID)
	}
}

func TestGetUserNotFound(t *testing.T) {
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
			name: "GetUserByID",
			query: func() error {
				_, err := queries.GetUserByID(
					ctx,
					mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
				)

				return err
			},
		},
		{
			name: "GetUserByUsername",
			query: func() error {
				_, err := queries.GetUserByUsername(
					ctx,
					"nonexistentuser",
				)

				return err
			},
		},
		{
			name: "GetUserByEmail",
			query: func() error {
				_, err := queries.GetUserByEmail(
					ctx,
					"nonexistent@example.com",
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

func TestGetUserByEmail(t *testing.T) {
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

	expectedUsername := "TestCustomer"
	expectedEmail := "TestCustomer@Example.com"

	newCustomer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     expectedUsername,
		Email:        expectedEmail,
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer: %v", err)
	}

	t.Logf("Created customer: %s (%s)", newCustomer.Username, newCustomer.Email)

	customer, err := queries.GetUserByEmail(ctx, "testcustomer@example.com")

	if err != nil {
		t.Fatalf("Error getting the customer by their email: %v", err)
	}

	if newCustomer.ID != customer.ID {
		t.Fatalf("Customer IDs don't match. Got %v, expected %v", customer.ID, newCustomer.ID)
	}

	if expectedUsername != customer.Username {
		t.Fatalf("Customer usernames don't match. Got %v, expected %v", customer.Username, expectedUsername)
	}

	if expectedEmail != customer.Email {
		t.Fatalf("Customer emails don't match. Got %v, expected %v", customer.Email, expectedEmail)
	}
}

func TestGetUserByUsername(t *testing.T) {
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

	expectedUsername := "TestCustomer"
	expectedEmail := "customer@example.com"

	newCustomer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     expectedUsername,
		Email:        expectedEmail,
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer: %v", err)
	}

	t.Logf("Created customer: %s (%s)", newCustomer.Username, newCustomer.Email)

	customer, err := queries.GetUserByUsername(ctx, "testcustomer")

	if err != nil {
		t.Fatalf("Error getting the customer by their username: %v", err)
	}

	if newCustomer.ID != customer.ID {
		t.Fatalf("Customer IDs don't match. Got %v, expected %v", customer.ID, newCustomer.ID)
	}

	if expectedUsername != customer.Username {
		t.Fatalf("Customer usernames don't match. Got %v, expected %v", customer.Username, expectedUsername)
	}

	if expectedEmail != customer.Email {
		t.Fatalf("Customer emails don't match. Got %v, expected %v", customer.Email, expectedEmail)
	}
}

func TestGetUserByID(t *testing.T) {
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

	expectedUsername := "testcustomer"
	expectedEmail := "customer@example.com"

	newCustomer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     expectedUsername,
		Email:        expectedEmail,
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer: %v", err)
	}

	t.Logf("Created customer: %s (%s)", newCustomer.Username, newCustomer.Email)

	customer, err := queries.GetUserByID(ctx, newCustomer.ID)

	if err != nil {
		t.Fatalf("Error getting the customer by their ID: %v", err)
	}

	if newCustomer.ID != customer.ID {
		t.Fatalf("Customer IDs don't match. Got %v, expected %v", customer.ID, newCustomer.ID)
	}

	if expectedUsername != customer.Username {
		t.Fatalf("Customer usernames don't match. Got %v, expected %v", customer.Username, expectedUsername)
	}

	if expectedEmail != customer.Email {
		t.Fatalf("Customer emails don't match. Got %v, expected %v", customer.Email, expectedEmail)
	}
}

func TestCompleteInstallationAsSetupRole(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, "SET LOCAL ROLE opendesk_setup")
	if err != nil {
		t.Fatalf("Failed to switch to setup role: %v", err)
	}

	queries := db.New(pool).WithTx(tx)

	lock, err := queries.LockInstallationState(ctx)
	if err != nil {
		t.Fatalf("Failed to query installation state: %v", err)
	}

	if lock.CompletedAt.Valid {
		t.Fatal("Installation has already been completed")
	}

	superAdmin, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		Email:        "owner@example.com",
		DisplayName:  "Test Owner",
		PasswordHash: "test-hash-placeholder",
	})

	if err != nil {
		t.Fatalf("Error creating the Super Administrator: %v", err)
	}

	installation, err := queries.CompleteInstallation(ctx, superAdmin.ID)
	if err != nil {
		t.Fatalf("Failed to complete installation: %v", err)
	}

	if installation.OwnerID != superAdmin.ID {
		t.Fatalf("Expected owner ID %v, received %v", superAdmin.ID, installation.OwnerID)
	}

	if !installation.CompletedAt.Valid {
		t.Fatalf("No timestamp from installation completion")
	}

	_, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE")

	if err != nil {
		t.Fatalf("Error setting constraints: %v", err)
	}
}

func TestInstallationStateLockRelease(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	txA, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction A: %v", err)
	}

	t.Cleanup(func() {
		_ = txA.Rollback(ctx)
	})

	txB, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction B: %v", err)
	}

	t.Cleanup(func() {
		_ = txB.Rollback(ctx)
	})

	queriesA := db.New(pool).WithTx(txA)

	_, err = queriesA.LockInstallationState(ctx)

	if err != nil {
		t.Fatalf("Transaction A failed to acquire lock: %v", err)
	}

	if err := txA.Rollback(ctx); err != nil {
		t.Fatalf("Failed to roll back transaction A: %v", err)
	}

	_, err = txB.Exec(ctx, "SET LOCAL lock_timeout = '200ms'")

	if err != nil {
		t.Fatalf("Failed to configure transaction B lock timeout: %v", err)
	}

	queriesB := db.New(pool).WithTx(txB)

	lock, err := queriesB.LockInstallationState(ctx)

	if err != nil {
		t.Fatalf("Transaction B failed to acquire lock: %v", err)
	}

	if lock.ID != 1 {
		t.Fatalf("Expected installation state ID 1, got %d", lock.ID)
	}
}

func TestInstallationStateLockConcurrency(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	txA, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction A: %v", err)
	}

	t.Cleanup(func() {
		_ = txA.Rollback(ctx)
	})

	txB, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction B: %v", err)
	}

	t.Cleanup(func() {
		_ = txB.Rollback(ctx)
	})

	queriesA := db.New(pool).WithTx(txA)

	_, err = queriesA.LockInstallationState(ctx)

	if err != nil {
		t.Fatalf("Transaction A failed to acquire lock: %v", err)
	}

	_, err = txB.Exec(ctx, "SET LOCAL lock_timeout = '200ms'")

	if err != nil {
		t.Fatalf("Failed to configure transaction B lock timeout: %v", err)
	}

	queriesB := db.New(pool).WithTx(txB)

	_, err = queriesB.LockInstallationState(ctx)

	assertPostgresError(
		t,
		err,
		"55P03",
		"canceling statement due to lock timeout",
	)
}

func TestCanUpdateNormalRolePermission(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	roleA := mustUUID(t, "55555555-5555-4555-8555-555555555555")
	roleB := mustUUID(t, "66666666-6666-4666-8666-666666666666")

	_, err = tx.Exec(ctx, `
		INSERT INTO roles (id, key, name, hierarchy)
		VALUES
			($1, 'test-role-a', 'Test Role A', 10),
			($2, 'test-role-b', 'Test Role B', 20)
	`, roleA, roleB)

	if err != nil {
		t.Fatalf("Failed to create test roles: %v", err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_key)
		VALUES ($1, 'tickets.create')
	`, roleA)

	if err != nil {
		t.Fatalf("Failed to assign permission to Test Role A: %v", err)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE role_permissions
		SET role_id = $1
		WHERE role_id = $2
		  AND permission_key = 'tickets.create'
	`, roleB, roleA)

	if err != nil {
		t.Fatalf("Failed to move permission between normal roles: %v", err)
	}

	if tag.RowsAffected() != 1 {
		t.Fatalf(
			"Expected one updated permission, got: %d",
			tag.RowsAffected(),
		)
	}

	var storedRoleID pgtype.UUID

	err = tx.QueryRow(ctx, `
		SELECT role_id
		FROM role_permissions
		WHERE role_id = $1
		  AND permission_key = 'tickets.create'
	`, roleB).Scan(&storedRoleID)

	if err != nil {
		t.Fatalf("Failed to retrieve updated permission: %v", err)
	}

	if storedRoleID != roleB {
		t.Errorf(
			"Permission assigned to incorrect role. Got: %v, want: %v",
			storedRoleID,
			roleB,
		)
	}
}

func TestCannotUpdateReservedRolePermission(t *testing.T) {
	testCases := []struct {
		name          string
		originalRole  string
		newRole       string
		permissionKey string
	}{
		{
			name:          "Move away from Customer",
			originalRole:  "44444444-4444-4444-8444-444444444444",
			newRole:       "33333333-3333-4333-8333-333333333333",
			permissionKey: "tickets.create",
		},
		{
			name:          "Move onto Customer",
			originalRole:  "22222222-2222-4222-8222-222222222222",
			newRole:       "44444444-4444-4444-8444-444444444444",
			permissionKey: "users.manage",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(
				ctx,
				`UPDATE role_permissions
				 SET role_id = $1
				 WHERE role_id = $2
				 AND permission_key = $3`,
				mustUUID(t, tc.newRole),
				mustUUID(t, tc.originalRole),
				tc.permissionKey,
			)

			assertPostgresError(
				t,
				err,
				"P0001",
				"Reserved role permissions cannot be modified",
			)
		})
	}
}

func TestCannotDeleteReservedRolePermission(t *testing.T) {
	testCases := []struct {
		name       string
		roleID     string
		permission string
	}{
		{
			name:       "Customer",
			roleID:     "44444444-4444-4444-8444-444444444444",
			permission: "tickets.create",
		},
		{
			name:       "Super Administrator",
			roleID:     "11111111-1111-4111-8111-111111111111",
			permission: "users.manage",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(
				ctx,
				`DELETE FROM role_permissions
				 WHERE role_id = $1 AND permission_key = $2`,
				mustUUID(t, tc.roleID),
				tc.permission,
			)

			assertPostgresError(
				t,
				err,
				"P0001",
				"Reserved role permissions cannot be modified",
			)
		})
	}
}

func TestCannotAddReservedRolePermission(t *testing.T) {
	testCases := []struct {
		name   string
		roleID string
	}{
		{
			name:   "Customer",
			roleID: "44444444-4444-4444-8444-444444444444",
		},
		{
			name:   "Super Administrator",
			roleID: "11111111-1111-4111-8111-111111111111",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(
				ctx,
				`INSERT INTO role_permissions (role_id, permission_key)
				 VALUES ($1, $2)`,
				mustUUID(t, tc.roleID),
				"users.manage",
			)

			assertPostgresError(
				t,
				err,
				"P0001",
				"Reserved role permissions cannot be modified",
			)
		})
	}
}

func TestCanRenameReservedRole(t *testing.T) {
	testCases := []struct {
		name           string
		roleKey        string
		newDisplayName string
	}{
		{
			name:           "Rename Super Administrator",
			roleKey:        "super-administrator",
			newDisplayName: "System Owner",
		},
		{
			name:           "Rename Customer",
			roleKey:        "customer",
			newDisplayName: "End User",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			tag, err := tx.Exec(
				ctx,
				"UPDATE roles SET name = $1 WHERE key = $2",
				tc.newDisplayName,
				tc.roleKey,
			)

			if err != nil {
				t.Fatalf("Failed to rename role: %v", err)
			}

			if tag.RowsAffected() != 1 {
				t.Errorf("expected one updated role, got %d", tag.RowsAffected())
			}

			var setRoleName string

			err = tx.QueryRow(
				ctx,
				"SELECT name FROM roles WHERE key = $1",
				tc.roleKey,
			).Scan(&setRoleName)

			if err != nil {
				t.Fatalf("Failed to retrieve updated role name: %v", err)
			}

			if setRoleName != tc.newDisplayName {
				t.Fatalf("The retrieved role name doesn't match the desired one. Got: %v, expected: %v", setRoleName, tc.newDisplayName)
			}
		})
	}
}

func TestCannotModifyReservedRole(t *testing.T) {
	testCases := []struct {
		name            string
		query           string
		expectedMessage string
	}{
		{
			name:            "Super Administrator hierarchy",
			query:           "UPDATE roles SET hierarchy = 50 WHERE key = 'super-administrator'",
			expectedMessage: "Role hierarchy cannot be modified",
		},
		{
			name:            "Customer key",
			query:           "UPDATE roles SET key = 'regular-customer' WHERE key = 'customer'",
			expectedMessage: "Role key cannot be modified",
		},
		{
			name:            "Customer id",
			query:           "UPDATE roles SET id = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' WHERE key = 'customer'",
			expectedMessage: "Reserved role ID cannot be modified",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(ctx, tc.query)

			assertPostgresError(
				t,
				err,
				"P0001",
				tc.expectedMessage,
			)
		})
	}
}

func TestCannotDeleteReservedRole(t *testing.T) {
	testCases := []struct {
		roleKey string
	}{
		{
			roleKey: "customer",
		},
		{
			roleKey: "super-administrator",
		},
	}

	pool := setupTestDatabase(t)
	ctx := context.Background()

	for _, tc := range testCases {
		t.Run(tc.roleKey, func(t *testing.T) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatalf("Failed to begin transaction: %v", err)
			}

			t.Cleanup(func() {
				_ = tx.Rollback(ctx)
			})

			_, err = tx.Exec(
				ctx,
				"DELETE FROM roles WHERE key = $1",
				tc.roleKey,
			)

			assertPostgresError(
				t,
				err,
				"P0001",
				"Reserved roles cannot be deleted",
			)
		})
	}
}

func TestCannotDeleteInstallationState(t *testing.T) {
	pool := setupTestDatabase(t)
	ctx := context.Background()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
	})

	_, err = tx.Exec(ctx, `
    DELETE FROM instance_state
    WHERE id = 1
	`)

	if err == nil {
		t.Fatalf("Expected the instance_state delete to be rejected, but it succeeded")
	}

	assertPostgresError(
		t,
		err,
		"P0001",
		"Installation state cannot be deleted",
	)
}

func TestCannotResetInstallation(t *testing.T) {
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

	superAdmin, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		Email:        "owner@example.com",
		DisplayName:  "Test Owner",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Super Administrator: %v", err)
	}

	_, err = queries.CompleteInstallation(ctx, superAdmin.ID)

	if err != nil {
		t.Fatalf("Installation attempt failed: %v", err)
	}

	_, err = tx.Exec(ctx, `
			UPDATE instance_state
			SET completed_at = NULL
			WHERE id = 1
		`)

	if err == nil {
		t.Fatalf("Expected the instance_state query to be rejected, but it succeeded")
	}

	assertPostgresError(
		t,
		err,
		"P0001",
		"Cannot reopen a completed installation",
	)
}

func TestCompleteInstallationTwice(t *testing.T) {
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

	superAdmin, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		Email:        "owner@example.com",
		DisplayName:  "Test Owner",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Super Administrator: %v", err)
	}

	_, err = queries.CompleteInstallation(ctx, superAdmin.ID)

	if err != nil {
		t.Fatalf("First installation attempt failed: %v", err)
	}

	_, err = queries.CompleteInstallation(ctx, superAdmin.ID)

	if !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("Expected pgx.ErrorNoRows, got: %v", err)
	}
}

func TestCompleteInstallationInvalidOwner(t *testing.T) {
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

	customer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "cccccccc-cccc-4ccc-8ccc-cccccccccccc"),
		Username:     "invalidowner",
		Email:        "invalidowner@example.com",
		DisplayName:  "Invalid Owner",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer: %v", err)
	}

	_, err = queries.CompleteInstallation(ctx, customer.ID)

	if err != nil {
		t.Fatalf("Installation failed: %v", err)
	}

	_, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE")

	if err == nil {
		t.Fatalf("Expected invalid installation owner to be rejected, but validation succeeded")
	}

	assertPostgresError(
		t,
		err,
		"P0001",
		"Installation owner must be an active Super Administrator",
	)
}

func TestCompleteInstallation(t *testing.T) {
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

	state, err := queries.LockInstallationState(ctx)

	if err != nil {
		t.Fatalf("Failed to lock installation state: %v", err)
	}

	if state.CompletedAt.Valid {
		t.Fatalf("The database is already installed")
	}

	superAdmin, err := queries.CreateSuperAdministrator(ctx, db.CreateSuperAdministratorParams{
		ID:           mustUUID(t, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"),
		Username:     "testowner",
		Email:        "owner@example.com",
		DisplayName:  "Test Owner",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Super Administrator: %v", err)
	}

	expectedRoleID := mustUUID(t, "11111111-1111-4111-8111-111111111111")

	if superAdmin.RoleID != expectedRoleID {
		t.Errorf(
			"expected Super Administrator role %v, got %v",
			expectedRoleID,
			superAdmin.RoleID,
		)
	}

	installation, err := queries.CompleteInstallation(ctx, superAdmin.ID)

	if err != nil {
		t.Fatalf("Failed to complete installation: %v", err)
	}

	if installation.OwnerID != superAdmin.ID {
		t.Errorf("installation owner ID doesn't match super admin ID. Got: %v, expected: %v", installation.OwnerID, superAdmin.ID)
	}

	if !installation.CompletedAt.Valid {
		t.Errorf("installation is not marked completed")
	}

	_, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE")

	if err != nil {
		t.Fatalf("Installation failed deferred constraint validation: %v", err)
	}
}

func TestCreateCustomerDuplicateEmail(t *testing.T) {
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

	_, err = queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     "EmailTestA",
		Email:        "Connor@example.com",
		DisplayName:  "Test Customer A",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer A: %v", err)
	}

	_, err = queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-3bbb-8bbb-bbbbbbbbbbbb"),
		Username:     "EmailTestB",
		Email:        "connor@example.com",
		DisplayName:  "Test Customer B",
		PasswordHash: "test-placeholder-hash",
	})

	if err == nil {
		t.Fatal("Expected duplicate email to be rejected, but insertion succeeded")
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != "23505" {
		t.Errorf(
			"Expected unique violation (23505), got: %s",
			pgErr.Code,
		)
	}

	if pgErr.ConstraintName != "users_email_unique" {
		t.Errorf("constraint name doesn't match 'users_email_unique', received: %v", pgErr.ConstraintName)
	}
}

func TestCreateCustomerDuplicateUsername(t *testing.T) {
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

	_, err = queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     "TestUser",
		Email:        "customer-a@example.com",
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer A: %v", err)
	}

	_, err = queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-3bbb-8bbb-bbbbbbbbbbbb"),
		Username:     "testuser",
		Email:        "customer-b@example.com",
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err == nil {
		t.Fatal("Expected duplicate username to be rejected, but insertion succeeded")
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != "23505" {
		t.Errorf(
			"Expected unique violation (23505), got: %s",
			pgErr.Code,
		)
	}

	if pgErr.ConstraintName != "users_username_unique" {
		t.Errorf("constraint name doesn't match 'users_username_unique', received: %v", pgErr.ConstraintName)
	}
}

func TestCreateCustomer(t *testing.T) {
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

	customer, err := queries.CreateCustomer(ctx, db.CreateCustomerParams{
		ID:           mustUUID(t, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"),
		Username:     "testcustomer",
		Email:        "customer@example.com",
		DisplayName:  "Test Customer",
		PasswordHash: "test-placeholder-hash",
	})

	if err != nil {
		t.Fatalf("Failed to create Customer: %v", err)
	}

	t.Logf("Created customer: %s (%s)", customer.Username, customer.Email)

	expectedRoleID := mustUUID(t, "44444444-4444-4444-8444-444444444444")

	if customer.RoleID != expectedRoleID {
		t.Errorf(
			"Customer has incorrect role ID. Got: %v, want: %v",
			customer.RoleID,
			expectedRoleID,
		)
	}

	var storedRoleID pgtype.UUID

	err = tx.QueryRow(
		ctx,
		"SELECT role_id FROM users WHERE id = $1",
		customer.ID,
	).Scan(&storedRoleID)

	if err != nil {
		t.Fatalf("Failed to retrieve stored Customer role: %v", err)
	}

	if storedRoleID != expectedRoleID {
		t.Errorf(
			"Customer has incorrect role ID. Got: %v, want: %v",
			storedRoleID,
			expectedRoleID,
		)
	}
}

func mustUUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()

	var id pgtype.UUID

	if err := id.Scan(value); err != nil {
		t.Fatalf("Invalid UUID %q: %v", value, err)
	}

	return id
}

func assertPostgresError(t *testing.T, err error, expectedCode, expectedMessage string) {
	t.Helper()

	if err == nil {
		t.Fatalf("Expected an error, but received none")
	}

	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		t.Fatalf("Expected a PostgreSQL error, got: %v", err)
	}

	if pgErr.Code != expectedCode {
		t.Fatalf("Expected error code: %v, received: %v", expectedCode, pgErr.Code)
	}

	if pgErr.Message != expectedMessage {
		t.Fatalf("Expected error message: %v, received: %v", expectedMessage, pgErr.Message)
	}
}
