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
