-- PostgreSQL 14+ schema (borrador ejecutable). No incluye datos.
-- Regla: tenant_id en todo lo que pertenece a un cliente; RLS por aplicación/servicio.
-- Las políticas RLS concretas dependen del modelo de identidad; ver notas al final.

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE clients (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  name text NOT NULL,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','closed')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (client_id, name)
);

CREATE TABLE sites (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  name text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (project_id, name)
);

CREATE TABLE users (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email citext UNIQUE NOT NULL,
  display_name text,
  status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','disabled')),
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  key text UNIQUE NOT NULL,
  name text NOT NULL
);

CREATE TABLE user_roles (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  client_id uuid REFERENCES clients(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, role_id, client_id)
);

-- Perfiles de contenido: una fila por alcance; devices apunta a su perfil efectivo.
CREATE TABLE content_profiles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  site_id uuid REFERENCES sites(id) ON DELETE CASCADE,
  scope text NOT NULL CHECK (scope IN ('client','project','site','screen','device')),
  parent_profile_id uuid REFERENCES content_profiles(id) ON DELETE SET NULL,
  config_json jsonb NOT NULL DEFAULT '{}',
  version integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_content_profiles_client ON content_profiles(client_id);
CREATE INDEX idx_content_profiles_parent ON content_profiles(parent_profile_id);

CREATE TABLE devices (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  site_id uuid NOT NULL REFERENCES sites(id) ON DELETE CASCADE,
  screen_id uuid,
  name text NOT NULL,
  os text,
  arch text,
  agent_version text,
  player_version text,
  protocol_version text,
  capabilities_json jsonb NOT NULL DEFAULT '{}',
  capabilities_reported_at timestamptz,
  resolution text,
  status text NOT NULL DEFAULT 'unassigned'
    CHECK (status IN ('unassigned','online','stale','offline','retired')),
  last_seen timestamptz,
  last_boot_at timestamptz,
  last_offline_at timestamptz,
  boot_count integer NOT NULL DEFAULT 0,
  last_successful_boot_at timestamptz,
  safe_mode boolean NOT NULL DEFAULT false,
  content_profile_id uuid REFERENCES content_profiles(id) ON DELETE SET NULL,
  token_hash text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (client_id, name)
);
CREATE INDEX idx_devices_client ON devices(client_id);
CREATE INDEX idx_devices_profile ON devices(content_profile_id);

CREATE TABLE enrollment_codes (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  project_id uuid REFERENCES projects(id) ON DELETE CASCADE,
  site_id uuid REFERENCES sites(id) ON DELETE CASCADE,
  code_hash text NOT NULL,
  expires_at timestamptz NOT NULL,
  used_at timestamptz,
  attempts integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL DEFAULT 5,
  last_attempt_at timestamptz,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_enrollment_codes_client ON enrollment_codes(client_id);

CREATE TABLE device_tokens (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz,
  expires_at timestamptz,
  revoked_at timestamptz
);
CREATE INDEX idx_device_tokens_device ON device_tokens(device_id);

-- Estado deseado (target state) firmado por dispositivo. Fuente de verdad en servidor;
-- el agente cachea localmente el último estado válido para operar offline.
CREATE TABLE device_desired_states (
  device_id uuid PRIMARY KEY REFERENCES devices(id) ON DELETE CASCADE,
  revision bigint NOT NULL,
  state_json jsonb NOT NULL,
  sha256 text NOT NULL,
  signature text NOT NULL,
  key_id text NOT NULL,
  issued_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now()
);

-- Slots de despliegue por componente (agente, player, bundle de contenido, kiosco).
-- Permite rollback active -> previous y reporte de estado por slot.
CREATE TABLE device_deployments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  component text NOT NULL CHECK (component IN ('agent','player','content','kiosk')),
  slot text NOT NULL CHECK (slot IN ('active','previous')),
  version text NOT NULL,
  sha256 text NOT NULL,
  artifact_url text,
  status text NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','downloaded','verified','active','failed','rolled_back')),
  failure_reason text,
  installed_at timestamptz,
  activated_at timestamptz,
  rolled_back_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (device_id, component, slot)
);
CREATE INDEX idx_device_deployments_device ON device_deployments(device_id);

-- Locks de actualizacion/mantenimiento por dispositivo y ambito. TTL obligatorio;
-- un lock vencido se libera por sweeper. Un conflicto responde HTTP 423.
CREATE TABLE device_update_locks (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  scope text NOT NULL CHECK (scope IN ('agent','player','content','os','maintenance')),
  reason text NOT NULL,
  locked_by text NOT NULL,
  locked_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  released_at timestamptz
);
CREATE UNIQUE INDEX uq_device_update_lock_active
  ON device_update_locks(device_id, scope) WHERE released_at IS NULL;
CREATE INDEX idx_device_update_locks_expiry
  ON device_update_locks(expires_at) WHERE released_at IS NULL;

CREATE TABLE content_versions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  profile_id uuid NOT NULL REFERENCES content_profiles(id) ON DELETE CASCADE,
  version integer NOT NULL,
  revision bigint,
  sync_mode text NOT NULL DEFAULT 'snapshot'
    CHECK (sync_mode IN ('latest','snapshot')),
  manifest_json jsonb NOT NULL,
  sha256 text NOT NULL,
  signature text,
  key_id text,
  min_agent_version text,
  min_player_version text,
  status text NOT NULL DEFAULT 'draft'
    CHECK (status IN ('draft','published','rolled_back','rejected')),
  published_at timestamptz,
  rollback_of uuid REFERENCES content_versions(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (profile_id, version)
);
CREATE UNIQUE INDEX uq_content_versions_profile_revision
  ON content_versions(profile_id, revision) WHERE revision IS NOT NULL;

CREATE TABLE playlist_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  content_version_id uuid NOT NULL REFERENCES content_versions(id) ON DELETE CASCADE,
  position integer NOT NULL,
  type text NOT NULL CHECK (type IN ('image','video','url','html')),
  url text,
  path text,
  duration_sec integer,
  transition_json jsonb,
  schedule_json jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (content_version_id, position)
);

CREATE TABLE media (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  content_version_id uuid REFERENCES content_versions(id) ON DELETE CASCADE,
  url text,
  local_path text,
  sha256 text,
  mime text,
  width integer,
  height integer,
  duration_sec integer,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE commands (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  type text NOT NULL,
  payload_json jsonb NOT NULL,
  signature text NOT NULL,
  key_id text NOT NULL,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  issued_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  nonce text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'CREATED'
    CHECK (status IN ('CREATED','VALIDATED','SIGNED','QUEUED','DISPATCHED','ACKED','RUNNING','SUCCEEDED','FAILED','EXPIRED','CANCELLED','VERIFIED'))
);
CREATE INDEX idx_commands_tenant_created ON commands(tenant_id, created_at DESC);

CREATE TABLE command_targets (
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  tenant_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'QUEUED'
    CHECK (status IN ('QUEUED','DISPATCHED','ACKED','RUNNING','SUCCEEDED','FAILED','EXPIRED','CANCELLED','DUPLICATE','EN_PROCESO')),
  attempts integer NOT NULL DEFAULT 0,
  locked_at timestamptz,
  PRIMARY KEY (command_id, device_id)
);

CREATE TABLE command_results (
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  status text NOT NULL,
  exit_code integer,
  output_text text,
  error_text text,
  started_at timestamptz,
  finished_at timestamptz,
  PRIMARY KEY (command_id, device_id)
);

-- Journal persistente para sobrevivir a reboot y evitar bucles de reinicio.
CREATE TABLE command_executions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  state text NOT NULL CHECK (state IN ('PRE_REBOOT','RUNNING','SUCCEEDED','FAILED','ABORTED')),
  command_hash text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz
);
CREATE UNIQUE INDEX uq_command_execution_device
  ON command_executions(command_id, device_id, state);

CREATE TABLE command_locks (
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  locked_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (command_id, device_id)
);

-- Capturas PNG subidas por el agente (S1 / US-008 + US-009). Contenido limitado a
-- 25 MiB, hash SHA-256 verificado y asociación opcional a un comando screenshot.
CREATE TABLE screenshots (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  command_id uuid REFERENCES commands(id) ON DELETE SET NULL,
  sha256 text NOT NULL CHECK (sha256 ~ '^[a-f0-9]{64}$'),
  bytes bigint NOT NULL CHECK (bytes > 0 AND bytes <= 26214400),
  content bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT screenshots_content_size CHECK (octet_length(content) = bytes)
);
CREATE INDEX idx_screenshots_tenant_created ON screenshots(tenant_id, created_at DESC);
CREATE INDEX idx_screenshots_device ON screenshots(device_id);
CREATE INDEX idx_screenshots_command ON screenshots(command_id);

CREATE TABLE audit_logs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tenant_id uuid REFERENCES clients(id) ON DELETE CASCADE,
  actor_type text NOT NULL CHECK (actor_type IN ('user','device','system','admin')),
  actor_id text,
  action text NOT NULL,
  entity_type text,
  entity_id text,
  payload_json jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_tenant_created ON audit_logs(tenant_id, created_at DESC);

CREATE TABLE optimization_profiles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  name text NOT NULL,
  config_json jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE optimization_actions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  profile_id uuid NOT NULL REFERENCES optimization_profiles(id) ON DELETE CASCADE,
  action_type text NOT NULL,
  params_json jsonb NOT NULL,
  requires_approval boolean NOT NULL DEFAULT false,
  rollback_json jsonb
);

CREATE TABLE optimization_runs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  profile_id uuid NOT NULL REFERENCES optimization_profiles(id) ON DELETE CASCADE,
  device_id uuid REFERENCES devices(id) ON DELETE SET NULL,
  status text NOT NULL DEFAULT 'planned'
    CHECK (status IN ('planned','dry_run','approved','running','succeeded','failed','rolled_back','cancelled')),
  started_at timestamptz,
  finished_at timestamptz,
  result_json jsonb
);

CREATE TABLE sync_states (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  source text NOT NULL,
  status text NOT NULL DEFAULT 'idle',
  last_run_at timestamptz,
  last_error text
);

CREATE TABLE sync_runs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sync_state_id uuid REFERENCES sync_states(id) ON DELETE CASCADE,
  started_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz,
  status text,
  result_json jsonb
);

CREATE TABLE kiosk_deployments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  client_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  device_id uuid REFERENCES devices(id) ON DELETE CASCADE,
  version text NOT NULL,
  artifact_url text,
  sha256 text,
  status text NOT NULL DEFAULT 'planned'
    CHECK (status IN ('planned','deployed','failed','rolled_back')),
  deployed_at timestamptz,
  rolled_back_at timestamptz
);

CREATE TABLE agent_updates (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  version text NOT NULL UNIQUE,
  channel text NOT NULL DEFAULT 'stable' CHECK (channel IN ('stable','beta','canary')),
  artifact_url text NOT NULL,
  sha256 text NOT NULL,
  size_bytes bigint NOT NULL CHECK (size_bytes > 0),
  signature text NOT NULL,
  key_id text NOT NULL,
  min_agent_version text,
  rollout_percent integer NOT NULL DEFAULT 0 CHECK (rollout_percent BETWEEN 0 AND 100),
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','paused','retired')),
  rollback_of uuid REFERENCES agent_updates(id) ON DELETE SET NULL,
  published_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Seguimiento de rollout por dispositivo (slots active/previous en device_deployments).
CREATE TABLE agent_update_targets (
  update_id uuid NOT NULL REFERENCES agent_updates(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','downloaded','verified','activated','failed','rolled_back','skipped')),
  attempts integer NOT NULL DEFAULT 0,
  last_error text,
  activated_at timestamptz,
  rolled_back_at timestamptz,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (update_id, device_id)
);
CREATE INDEX idx_agent_update_targets_device ON agent_update_targets(device_id);

-- Notas:
-- 1) RLS: habilitar row level security en tablas con tenant_id/client_id y políticas
--    usando current_setting('app.client_id') o el contexto de la aplicación. No confiar
--    solo en la API para aislamiento.
-- 2) token_hash se guarda hash; nunca el token en claro.
-- 3) content_versions.min_agent_version/min_player_version implementan el gate de versión.
-- 4) command_executions pre-reboot evita bucles de reinicio y permite reconciliar.
-- 5) Los comandos multi-target deben firmar device_id/tenant_id por target; ver CRYPTO_SPEC.md.
-- 6) device_desired_states es el target state firmado (revision monotona, expires_at, sha256);
--    el agente envia If-None-Match/ETag y el servidor responde 304 si no cambio.
-- 7) device_update_locks: unique parcial por (device_id, scope) activo; TTL + sweeper;
--    conflicto => HTTP 423 con reason/retryAfter.
-- 8) device_deployments: slots active/previous por componente; el agente reporta
--    downloaded/verified/active/failed/rolled_back.
-- 9) agent_updates exige firma Ed25519 (signature/key_id) y size_bytes; agent_update_targets
--    registra el resultado por dispositivo.
-- 10) devices.capabilities_json: mapa {"<metodo>": {"supported": bool}} reportado por el agente;
--     el servidor no despacha comandos no soportados. safe_mode/boot_count cubren boot loop.
-- 11) enrollment_codes: codigo aleatorio one-time, hash en DB, attempts/max_attempts y rate limit;
--     device_tokens.last_used_at permite rotacion/revocacion auditada.
-- 12) screenshots: PNG del agente (<=25 MiB) con sha256/bytes verificados, RLS por tenant_id;
--     POST /v1/screenshots (deviceBearer) y GET /v1/screenshots/{id} (commands:read).
--     La función authz_lookup_resource_tenant incluye 'screenshot' para 403 vs 404.
