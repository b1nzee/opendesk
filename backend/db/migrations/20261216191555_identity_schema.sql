-- +goose Up
CREATE TABLE roles (
  id UUID PRIMARY KEY,
  key TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  hierarchy INTEGER NOT NULL CHECK (hierarchy BETWEEN 0 AND 100)
);

CREATE TABLE permissions (
  key TEXT PRIMARY KEY,
  description TEXT NOT NULL
);

CREATE TABLE role_permissions (
  role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_key TEXT NOT NULL REFERENCES permissions(key) ON DELETE CASCADE,

  PRIMARY KEY (role_id, permission_key)
);

CREATE TABLE users (
  id UUID PRIMARY KEY,
  role_id UUID NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
  username TEXT NOT NULL,
  email TEXT NOT NULL,
  display_name TEXT NOT NULL,
  password_hash TEXT NOT NULL,
  state TEXT NOT NULL DEFAULT 'active' CHECK (state IN ('active', 'suspended')),
  verified_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX users_username_unique
ON users (LOWER(username));
CREATE UNIQUE INDEX users_email_unique
ON users (LOWER(email));
CREATE UNIQUE INDEX users_single_super_administrator
ON users (role_id)
WHERE role_id = '11111111-1111-4111-8111-111111111111';

CREATE TABLE instance_state (
  id SMALLINT PRIMARY KEY CHECK (id = 1),
  owner_id UUID UNIQUE REFERENCES users(id) ON DELETE RESTRICT,
  completed_at TIMESTAMPTZ,
  setup_hash BYTEA,
  setup_expires_at TIMESTAMPTZ,
  registration_enabled BOOLEAN NOT NULL DEFAULT FALSE,

  CONSTRAINT instance_state_completed_check CHECK (
    completed_at IS NULL OR (
      owner_id IS NOT NULL AND
      setup_hash IS NULL AND
      setup_expires_at IS NULL
    )
  )
);

INSERT INTO instance_state (id)
VALUES (1)
ON CONFLICT (id) DO NOTHING;

INSERT INTO roles (id, key, name, hierarchy) VALUES
('11111111-1111-4111-8111-111111111111', 'super-administrator', 'Super Administrator', 100),
('22222222-2222-4222-8222-222222222222', 'administrator', 'Administrator', 75),
('33333333-3333-4333-8333-333333333333', 'support-agent', 'Support Agent', 50),
('44444444-4444-4444-8444-444444444444', 'customer', 'Customer', 0)
ON CONFLICT (id) DO NOTHING;

INSERT INTO permissions (key, description) VALUES
('tickets.create', 'Create support tickets'),
('tickets.view_own', 'View tickets belonging to the current user'),
('tickets.view_all', 'View all tickets belonging to anyone'),
('tickets.view_department', 'View all tickets in assigned departments'),
('tickets.reply', 'Reply to tickets'),
('tickets.close_open', 'Close and re-open tickets'),
('tickets.change_priority', 'Change the priority of tickets'),
('tickets.change_status', 'Change the status of tickets'),
('tickets.transfer', 'Transfer and unassign tickets'),
('tickets.change_department', 'Change the department of tickets'),
('tickets.assign', 'Assign tickets to a user'),
('users.manage', 'Manage users'),
('users.view', 'View users'),
('users.export', 'Export user data'),
('departments.manage', 'Manage departments'),
('departments.view', 'View departments'),
('roles.manage', 'Manage roles'),
('roles.assign', 'Assign roles to users'),
('roles.view', 'View roles'),
('analytics.view', 'View analytics'),
('branding.manage', 'Manage branding settings'),
('smtp.manage', 'Manage SMTP settings'),
('spam.manage', 'Manage spam protection settings'),
('backups.manage', 'Manage backup and restore settings'),
('captcha.manage', 'Manage CAPTCHA settings'),
('email.manage_templates', 'Manage email templates'),
('blocks.manage', 'Manage blocked IPs and domains')
ON CONFLICT (key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_key) VALUES
('44444444-4444-4444-8444-444444444444', 'tickets.create'),
('44444444-4444-4444-8444-444444444444', 'tickets.view_own'),
('44444444-4444-4444-8444-444444444444', 'tickets.reply'),
('44444444-4444-4444-8444-444444444444', 'tickets.close_open')
ON CONFLICT (role_id, permission_key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_key) VALUES
('33333333-3333-4333-8333-333333333333', 'tickets.create'),
('33333333-3333-4333-8333-333333333333', 'tickets.view_own'),
('33333333-3333-4333-8333-333333333333', 'tickets.view_department'),
('33333333-3333-4333-8333-333333333333', 'tickets.reply'),
('33333333-3333-4333-8333-333333333333', 'tickets.close_open'),
('33333333-3333-4333-8333-333333333333', 'tickets.change_priority'),
('33333333-3333-4333-8333-333333333333', 'tickets.change_status'),
('33333333-3333-4333-8333-333333333333', 'tickets.transfer'),
('33333333-3333-4333-8333-333333333333', 'tickets.change_department'),
('33333333-3333-4333-8333-333333333333', 'tickets.assign'),
('33333333-3333-4333-8333-333333333333', 'departments.view')
ON CONFLICT (role_id, permission_key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_key)
SELECT
  '22222222-2222-4222-8222-222222222222',
  key
FROM permissions
WHERE key IN (
  'tickets.create',
  'tickets.view_own',
  'tickets.view_all',
  'tickets.view_department',
  'tickets.reply',
  'tickets.close_open',
  'tickets.change_priority',
  'tickets.change_status',
  'tickets.transfer',
  'tickets.change_department',
  'users.manage',
  'users.view',
  'departments.manage',
  'departments.view',
  'roles.assign',
  'roles.view',
  'analytics.view',
  'tickets.assign',
  'users.export',
  'email.manage_templates',
  'spam.manage',
  'blocks.manage'
)
ON CONFLICT (role_id, permission_key) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_key)
SELECT
  '11111111-1111-4111-8111-111111111111',
  key
FROM permissions
ON CONFLICT (role_id, permission_key) DO NOTHING;

-- +goose StatementBegin
CREATE FUNCTION validate_instance_owner()
RETURNS TRIGGER AS $$
DECLARE
  current_owner UUID;
  installation_completed TIMESTAMPTZ;
BEGIN
  SELECT owner_id, completed_at
  INTO current_owner, installation_completed
  FROM instance_state
  WHERE id = 1;

  IF NOT FOUND THEN
    RAISE EXCEPTION 'Installation state is missing';
  END IF;

  IF installation_completed IS NOT NULL THEN
    IF NOT EXISTS (
      SELECT 1
        FROM users
        WHERE id = current_owner
        AND role_id = '11111111-1111-4111-8111-111111111111'
        AND state = 'active'
    ) THEN
      RAISE EXCEPTION 'Installation owner must be an active Super Administrator';
    END IF;
  END IF;

  RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE CONSTRAINT TRIGGER instance_state_owner_constraint
AFTER INSERT OR UPDATE OR DELETE ON instance_state
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION validate_instance_owner();

CREATE CONSTRAINT TRIGGER users_owner_constraint
AFTER INSERT OR UPDATE OR DELETE ON users
DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW
EXECUTE FUNCTION validate_instance_owner();

-- +goose StatementBegin
CREATE FUNCTION prevent_installation_reset()
RETURNS TRIGGER AS $$
BEGIN
  IF OLD.completed_at IS NOT NULL
    AND NEW.completed_at IS NULL THEN
    RAISE EXCEPTION 'Cannot reopen a completed installation';
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER instance_state_prevent_reset
BEFORE UPDATE ON instance_state
FOR EACH ROW
EXECUTE FUNCTION prevent_installation_reset();

-- +goose StatementBegin
CREATE FUNCTION prevent_instance_state_deletion()
RETURNS TRIGGER AS $$
BEGIN
  RAISE EXCEPTION 'Installation state cannot be deleted';
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER instance_state_prevent_deletion
BEFORE DELETE ON instance_state
FOR EACH ROW
EXECUTE FUNCTION prevent_instance_state_deletion();

-- +goose StatementBegin
CREATE FUNCTION protect_reserved_roles()
RETURNS TRIGGER AS $$
BEGIN
  IF OLD.id IN
  (
    '11111111-1111-4111-8111-111111111111',
    '44444444-4444-4444-8444-444444444444'
  ) THEN
    IF OLD.id IS DISTINCT FROM NEW.id THEN
      RAISE EXCEPTION 'Reserved role ID cannot be modified';
    END IF;

    IF OLD.key IS DISTINCT FROM NEW.key THEN
      RAISE EXCEPTION 'Role key cannot be modified';
    END IF;

    IF OLD.hierarchy IS DISTINCT FROM NEW.hierarchy THEN
      RAISE EXCEPTION 'Role hierarchy cannot be modified';
    END IF;
  END IF;

  RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER roles_protect_reserved_update
BEFORE UPDATE ON roles
FOR EACH ROW
EXECUTE FUNCTION protect_reserved_roles();

-- +goose StatementBegin
CREATE FUNCTION prevent_reserved_role_deletion()
RETURNS TRIGGER AS $$
BEGIN
  IF OLD.id IN
  (
    '11111111-1111-4111-8111-111111111111',
    '44444444-4444-4444-8444-444444444444'
  ) THEN
    RAISE EXCEPTION 'Reserved roles cannot be deleted';
  END IF;

  RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER roles_prevent_reserved_deletion
BEFORE DELETE ON roles
FOR EACH ROW
EXECUTE FUNCTION prevent_reserved_role_deletion();

-- +goose StatementBegin
CREATE FUNCTION protect_reserved_role_permissions()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'DELETE' THEN

    IF OLD.role_id IN
    (
      '11111111-1111-4111-8111-111111111111',
      '44444444-4444-4444-8444-444444444444'
    ) THEN
      RAISE EXCEPTION 'Reserved role permissions cannot be modified';
    END IF;

    RETURN OLD;

  ELSIF TG_OP = 'UPDATE' THEN

    IF OLD.role_id IN
    (
      '11111111-1111-4111-8111-111111111111',
      '44444444-4444-4444-8444-444444444444'
    ) OR NEW.role_id IN (
      '11111111-1111-4111-8111-111111111111',
      '44444444-4444-4444-8444-444444444444'
    ) THEN
      RAISE EXCEPTION 'Reserved role permissions cannot be modified';
    END IF;

    RETURN NEW;

  ELSIF TG_OP = 'INSERT' THEN

    IF NEW.role_id IN
    (
      '11111111-1111-4111-8111-111111111111',
      '44444444-4444-4444-8444-444444444444'
    ) THEN
      RAISE EXCEPTION 'Reserved role permissions cannot be modified';
    END IF;

    RETURN NEW;

  END IF;

  RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER role_permissions_protect_reserved
BEFORE UPDATE OR DELETE OR INSERT ON role_permissions
FOR EACH ROW
EXECUTE FUNCTION protect_reserved_role_permissions();

-- +goose Down
DROP TABLE instance_state;
DROP TABLE users;
DROP TABLE role_permissions;
DROP TABLE permissions;
DROP TABLE roles;

DROP FUNCTION IF EXISTS protect_reserved_role_permissions();
DROP FUNCTION IF EXISTS prevent_reserved_role_deletion();
DROP FUNCTION IF EXISTS protect_reserved_roles();
DROP FUNCTION IF EXISTS prevent_instance_state_deletion();
DROP FUNCTION IF EXISTS prevent_installation_reset();
DROP FUNCTION IF EXISTS validate_instance_owner();
