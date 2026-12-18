-- name: GetInstallationState :one
SELECT id, owner_id, completed_at, registration_enabled
FROM instance_state
WHERE id = 1;

-- name: SetRegistrationEnabled :one
UPDATE instance_state
SET registration_enabled = $1
WHERE id = 1
RETURNING id, registration_enabled;
