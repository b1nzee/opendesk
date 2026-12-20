-- name: GetInstallationState :one
SELECT id, owner_id, completed_at, registration_enabled
FROM instance_state
WHERE id = 1;

-- name: SetRegistrationEnabled :one
UPDATE instance_state
SET registration_enabled = $1
WHERE id = 1
RETURNING id, registration_enabled;

-- name: StoreSetupToken :one
UPDATE instance_state
SET setup_hash = $1, setup_expires_at = $2
WHERE id = 1 AND completed_at IS NULL
RETURNING id, setup_expires_at;

-- name: GetSetupCredentials :one
SELECT setup_hash, setup_expires_at
FROM instance_state
WHERE id = 1;

-- name: GetInstallationPreflight :one
SELECT completed_at, setup_hash, setup_expires_at
FROM instance_state
WHERE id = 1;
