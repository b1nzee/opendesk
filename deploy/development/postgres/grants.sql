-- Application role
GRANT USAGE ON SCHEMA public TO opendesk_app;

GRANT SELECT ON TABLE
    users,
    roles,
    permissions,
    role_permissions,
    instance_state
TO opendesk_app;

GRANT INSERT ON TABLE users TO opendesk_app;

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
