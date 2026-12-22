-- name: CreateCustomer :one
INSERT INTO users (id, username, email, display_name, password_hash)
VALUES (
  $1,
  $2,
  $3,
  $4,
  $5
)
RETURNING id, username, email, role_id;

-- name: CreateSuperAdministrator :one
INSERT INTO users (id, role_id, username, email, display_name, password_hash)
VALUES (
  $1,
  '11111111-1111-4111-8111-111111111111',
  $2,
  $3,
  $4,
  $5
)
RETURNING id, username, email, role_id;

-- name: CompleteInstallation :one
UPDATE instance_state
SET
  owner_id = $1,
  completed_at = NOW(),
  setup_hash = NULL,
  setup_expires_at = NULL
WHERE id = 1 AND completed_at IS NULL
RETURNING owner_id, completed_at;

-- name: LockInstallationState :one
SELECT id, completed_at
FROM instance_state
WHERE id = 1
FOR UPDATE;

-- name: GetUserByID :one
SELECT id, role_id, username, email, display_name, state, verified_at
FROM users
WHERE id = $1;

-- name: GetUserByUsername :one
SELECT id, role_id, username, email, display_name, state, verified_at
FROM users
WHERE LOWER(username) = LOWER($1);

-- name: GetUserByEmail :one
SELECT id, role_id, username, email, display_name, state, verified_at
FROM users
WHERE LOWER(email) = LOWER($1);

-- name: RegisterCustomer :one
INSERT INTO users (id, username, email, display_name, password_hash)
SELECT
  sqlc.arg(id)::uuid,
  sqlc.arg(username)::text,
  sqlc.arg(email)::text,
  sqlc.arg(display_name)::text,
  sqlc.arg(password_hash)::text
FROM instance_state
WHERE instance_state.id = 1
  AND completed_at IS NOT NULL
  AND registration_enabled = TRUE
RETURNING id, username, email, role_id;
