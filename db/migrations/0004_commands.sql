-- 0004_commands.sql
-- S1 / US-007: comandos firmados con allowlist, outbox con lease, TTL,
-- idempotencia, ACK/resultado y auditoría. RLS multi-tenant en todas las tablas.

CREATE TABLE commands (
  id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  type text NOT NULL CHECK (type IN ('screenshot', 'reboot')),
  payload_json jsonb NOT NULL DEFAULT '{}'::jsonb,
  signature text NOT NULL,
  key_id text NOT NULL,
  created_by uuid REFERENCES users(id) ON DELETE SET NULL,
  idempotency_key text,
  created_at timestamptz NOT NULL DEFAULT now(),
  issued_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  nonce text NOT NULL UNIQUE,
  status text NOT NULL DEFAULT 'QUEUED'
    CHECK (status IN ('CREATED','VALIDATED','SIGNED','QUEUED','DISPATCHED','ACKED','RUNNING','SUCCEEDED','FAILED','EXPIRED','CANCELLED','VERIFIED')),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT commands_expires_after_issued CHECK (expires_at > issued_at)
);
CREATE INDEX idx_commands_tenant_created ON commands(tenant_id, created_at DESC);
CREATE INDEX idx_commands_tenant_status_expires ON commands(tenant_id, status, expires_at);
CREATE UNIQUE INDEX uq_commands_tenant_idempotency
  ON commands(tenant_id, idempotency_key) WHERE idempotency_key IS NOT NULL;

CREATE TABLE command_targets (
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  tenant_id uuid NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'QUEUED'
    CHECK (status IN ('QUEUED','DISPATCHED','ACKED','RUNNING','SUCCEEDED','FAILED','EXPIRED','CANCELLED','DUPLICATE','EN_PROCESO')),
  attempts integer NOT NULL DEFAULT 0,
  max_attempts integer NOT NULL DEFAULT 5,
  locked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (command_id, device_id)
);
CREATE INDEX idx_command_targets_device_status ON command_targets(device_id, status);
CREATE INDEX idx_command_targets_tenant_due ON command_targets(tenant_id, status, updated_at);

CREATE TABLE command_results (
  command_id uuid NOT NULL REFERENCES commands(id) ON DELETE CASCADE,
  device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
  status text NOT NULL CHECK (status IN ('SUCCEEDED','FAILED','EXPIRED','CANCELLED')),
  exit_code integer,
  output_text text,
  error_text text,
  started_at timestamptz,
  finished_at timestamptz,
  PRIMARY KEY (command_id, device_id)
);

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
  locked_until timestamptz NOT NULL,
  PRIMARY KEY (command_id, device_id)
);

CREATE TRIGGER trg_commands_updated_at
  BEFORE UPDATE ON commands FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_command_targets_updated_at
  BEFORE UPDATE ON command_targets FOR EACH ROW EXECUTE FUNCTION set_updated_at();

GRANT SELECT, INSERT, UPDATE, DELETE ON commands, command_targets, command_results, command_executions, command_locks TO samba_app;
-- authz_lookup_resource_tenant() es SECURITY DEFINER (samba_auth, BYPASSRLS) y
-- necesita leer el tenant de commands para distinguir 403 de 404 sin fuga entre clientes.
GRANT SELECT ON commands TO samba_auth;

ALTER TABLE commands ENABLE ROW LEVEL SECURITY;
ALTER TABLE commands FORCE ROW LEVEL SECURITY;
ALTER TABLE command_targets ENABLE ROW LEVEL SECURITY;
ALTER TABLE command_targets FORCE ROW LEVEL SECURITY;
ALTER TABLE command_results ENABLE ROW LEVEL SECURITY;
ALTER TABLE command_results FORCE ROW LEVEL SECURITY;
ALTER TABLE command_executions ENABLE ROW LEVEL SECURITY;
ALTER TABLE command_executions FORCE ROW LEVEL SECURITY;
ALTER TABLE command_locks ENABLE ROW LEVEL SECURITY;
ALTER TABLE command_locks FORCE ROW LEVEL SECURITY;

CREATE POLICY commands_tenant ON commands
  FOR ALL USING (tenant_id = app_current_client_id())
  WITH CHECK (tenant_id = app_current_client_id());

CREATE POLICY command_targets_tenant ON command_targets
  FOR ALL USING (tenant_id = app_current_client_id())
  WITH CHECK (tenant_id = app_current_client_id());

CREATE POLICY command_results_tenant ON command_results
  FOR ALL USING (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  ) WITH CHECK (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  );

CREATE POLICY command_executions_tenant ON command_executions
  FOR ALL USING (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  ) WITH CHECK (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  );

CREATE POLICY command_locks_tenant ON command_locks
  FOR ALL USING (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  ) WITH CHECK (
    EXISTS (SELECT 1 FROM commands c WHERE c.id = command_id AND c.tenant_id = app_current_client_id())
  );

-- Allow distinguishing cross-tenant command lookups from missing ones.
CREATE OR REPLACE FUNCTION authz_lookup_resource_tenant(p_resource text, p_id uuid)
RETURNS uuid
LANGUAGE plpgsql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
  v_client uuid;
BEGIN
  CASE p_resource
    WHEN 'project' THEN
      SELECT p.client_id INTO v_client FROM projects p WHERE p.id = p_id;
    WHEN 'site' THEN
      SELECT s.client_id INTO v_client FROM sites s WHERE s.id = p_id;
    WHEN 'device' THEN
      SELECT d.client_id INTO v_client FROM devices d WHERE d.id = p_id;
    WHEN 'command' THEN
      SELECT c.tenant_id INTO v_client FROM commands c WHERE c.id = p_id;
    ELSE
      v_client := NULL;
  END CASE;
  RETURN v_client;
END;
$$;
