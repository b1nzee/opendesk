-- name: GetRoleByID :one
SELECT id, key, name, hierarchy
FROM roles
WHERE id = $1;

-- name: GetRoleByKey :one
SELECT id, key, name, hierarchy
FROM roles
WHERE key = $1;
