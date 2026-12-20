-- Application role
GRANT USAGE ON SCHEMA public TO opendesk_app;

GRANT SELECT ON TABLE
    users,
    roles,
    permissions,
    role_permissions
TO opendesk_app;

-- Restrict application access to installation state information.
REVOKE SELECT ON TABLE instance_state FROM opendesk_app;

GRANT SELECT (
    id,
    owner_id,
    completed_at,
    registration_enabled
)
ON TABLE instance_state TO opendesk_app;

-- Restrict customer creation to permitted columns.
REVOKE INSERT ON TABLE users FROM opendesk_app;

GRANT INSERT (
    id,
    username,
    email,
    display_name,
    password_hash
)
ON TABLE users TO opendesk_app;

-- Installation role
GRANT USAGE ON SCHEMA public TO opendesk_setup;

GRANT SELECT, UPDATE
ON TABLE instance_state
TO opendesk_setup;

GRANT SELECT, INSERT
ON TABLE users
TO opendesk_setup;

GRANT SELECT
ON TABLE roles
TO opendesk_setup;
