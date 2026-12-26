-- 0005_screenshots.sql
-- S1 / US-008 + US-009: capturas PNG subidas por el agente, asociadas a
-- dispositivo/comando, con RLS multi-tenant y resolución de tenant para
-- distinguir 403 cross-tenant de 404.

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

GRANT SELECT, INSERT, UPDATE, DELETE ON screenshots TO samba_app;
-- La función authz_lookup_resource_tenant() es SECURITY DEFINER (samba_auth,
-- BYPASSRLS) y necesita leer el tenant de screenshots para 403 vs 404.
GRANT SELECT ON screenshots TO samba_auth;

ALTER TABLE screenshots ENABLE ROW LEVEL SECURITY;
ALTER TABLE screenshots FORCE ROW LEVEL SECURITY;
CREATE POLICY screenshots_tenant ON screenshots
  FOR ALL USING (tenant_id = app_current_client_id())
  WITH CHECK (tenant_id = app_current_client_id());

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
    WHEN 'screenshot' THEN
      SELECT s.tenant_id INTO v_client FROM screenshots s WHERE s.id = p_id;
    ELSE
      v_client := NULL;
  END CASE;
  RETURN v_client;
END;
$$;
