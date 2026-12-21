-- 0001_foundation.sql
-- S0 / US-002: esquema base multi-tenant (clientes, proyectos, sitios, usuarios,
-- roles/memberships, sesiones, dispositivos, enrolamiento, tokens y auditoría).
-- Las políticas RLS y los grants al rol de aplicación se aplican en 0002.

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$;

CREATE TABLE clients (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  name text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT projects_client_name_key UNIQUE (client_id, name),
  CONSTRAINT projects_id_client_key UNIQUE (id, client_id)
);

CREATE TABLE sites (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid NOT NULL,
  name text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT sites_project_name_key UNIQUE (project_id, name),
  CONSTRAINT sites_id_client_key UNIQUE (id, client_id),
  CONSTRAINT sites_id_project_client_key UNIQUE (id, project_id, client_id),
  CONSTRAINT sites_project_client_fkey FOREIGN KEY (project_id, client_id)
    REFERENCES projects(id, client_id) ON DELETE CASCADE
);

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email citext NOT NULL UNIQUE,
  display_name text,
  password_hash text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'disabled')),
  is_platform_admin boolean NOT NULL DEFAULT false,
  mfa_enabled boolean NOT NULL DEFAULT false,
  mfa_secret text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT users_mfa_secret_required CHECK (NOT mfa_enabled OR mfa_secret IS NOT NULL)
);

CREATE TABLE roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  key text NOT NULL UNIQUE,
  name text NOT NULL
);

INSERT INTO roles (key, name) VALUES
  ('superadmin', 'Superadministrador de plataforma'),
  ('client_admin', 'Administrador de cliente'),
  ('project_admin', 'Administrador de proyecto'),
  ('site_admin', 'Administrador de sitio'),
  ('operator', 'Operador'),
  ('technician', 'Técnico'),
  ('auditor', 'Auditor')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE memberships (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
  client_id uuid REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid,
  site_id uuid,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT memberships_project_requires_client CHECK (project_id IS NULL OR client_id IS NOT NULL),
  CONSTRAINT memberships_site_requires_project CHECK (site_id IS NULL OR project_id IS NOT NULL),
  CONSTRAINT memberships_project_client_fkey FOREIGN KEY (project_id, client_id)
    REFERENCES projects(id, client_id) ON DELETE CASCADE,
  CONSTRAINT memberships_site_project_client_fkey FOREIGN KEY (site_id, project_id, client_id)
    REFERENCES sites(id, project_id, client_id) ON DELETE CASCADE,
  CONSTRAINT memberships_scope_key UNIQUE NULLS NOT DISTINCT (user_id, role_id, client_id, project_id, site_id)
);

CREATE INDEX idx_memberships_user ON memberships(user_id);
CREATE INDEX idx_memberships_client ON memberships(client_id);

CREATE TABLE sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  active_client_id uuid REFERENCES clients(id) ON DELETE SET NULL,
  refresh_token_hash text NOT NULL UNIQUE,
  refresh_expires_at timestamptz NOT NULL,
  mfa_verified boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz,
  revoked_at timestamptz,
  replaced_by uuid REFERENCES sessions(id) ON DELETE SET NULL
);

CREATE INDEX idx_sessions_user ON sessions(user_id);

CREATE TABLE devices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid,
  site_id uuid,
  name text NOT NULL,
  os text,
  arch text,
  agent_version text,
  player_version text,
  protocol_version text,
  capabilities_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  capabilities_reported_at timestamptz,
  resolution text,
  status text NOT NULL DEFAULT 'unassigned'
    CHECK (status IN ('unassigned', 'online', 'stale', 'offline', 'retired')),
  last_seen timestamptz,
  last_boot_at timestamptz,
  last_boot_id text,
  last_offline_at timestamptz,
  boot_count integer NOT NULL DEFAULT 0,
  last_successful_boot_at timestamptz,
  safe_mode boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT devices_client_name_key UNIQUE (client_id, name),
  CONSTRAINT devices_id_client_key UNIQUE (id, client_id),
  CONSTRAINT devices_project_client_fkey FOREIGN KEY (project_id, client_id)
    REFERENCES projects(id, client_id) ON DELETE SET NULL (project_id),
  CONSTRAINT devices_site_project_client_fkey FOREIGN KEY (site_id, project_id, client_id)
    REFERENCES sites(id, project_id, client_id) ON DELETE SET NULL (site_id)
);

CREATE INDEX idx_devices_client ON devices(client_id);
CREATE INDEX idx_devices_project ON devices(project_id);
CREATE INDEX idx_devices_site ON devices(site_id);

CREATE TABLE enrollment_codes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid,
  site_id uuid,
  code_hash text NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  attempts integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL DEFAULT 5,
  last_attempt_at timestamptz,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT enrollment_codes_project_client_fkey FOREIGN KEY (project_id, client_id)
    REFERENCES projects(id, client_id) ON DELETE SET NULL (project_id),
  CONSTRAINT enrollment_codes_site_project_client_fkey FOREIGN KEY (site_id, project_id, client_id)
    REFERENCES sites(id, project_id, client_id) ON DELETE SET NULL (site_id)
);

CREATE INDEX idx_enrollment_codes_client ON enrollment_codes(client_id);

CREATE TABLE device_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id uuid NOT NULL,
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz,
  expires_at timestamptz,
  revoked_at timestamptz,
  CONSTRAINT device_tokens_device_client_fkey FOREIGN KEY (device_id, client_id)
    REFERENCES devices(id, client_id) ON DELETE CASCADE
);

CREATE INDEX idx_device_tokens_device ON device_tokens(device_id);
CREATE INDEX idx_device_tokens_client ON device_tokens(client_id);

CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES clients(id) ON DELETE CASCADE,
  actor_type text NOT NULL CHECK (actor_type IN ('user', 'device', 'system', 'admin')),
  actor_id text,
  action text NOT NULL,
  entity_type text,
  entity_id text,
  payload_json jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_tenant_created ON audit_logs(tenant_id, created_at DESC);

CREATE TRIGGER trg_clients_updated_at
  BEFORE UPDATE ON clients FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_projects_updated_at
  BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_sites_updated_at
  BEFORE UPDATE ON sites FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_users_updated_at
  BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_memberships_updated_at
  BEFORE UPDATE ON memberships FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_devices_updated_at
  BEFORE UPDATE ON devices FOR EACH ROW EXECUTE FUNCTION set_updated_at();
