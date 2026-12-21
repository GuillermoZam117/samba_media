-- 0002_rls_and_grants.sql
-- S0 / US-002: rol de aplicación sin privilegios de bypass, RLS forzado en tablas
-- con tenant, funciones de contexto y funciones SECURITY DEFINER para autenticación.

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'samba_app') THEN
    CREATE ROLE samba_app NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
  ELSE
    ALTER ROLE samba_app NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
  END IF;
END;
$$;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'samba_auth') THEN
    CREATE ROLE samba_auth NOLOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE;
  ELSE
    ALTER ROLE samba_auth NOLOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE;
  END IF;
END;
$$;

GRANT USAGE ON SCHEMA public TO samba_auth;
-- Solo las tablas que necesitan las funciones SECURITY DEFINER de autenticación.
GRANT SELECT ON users, device_tokens, enrollment_codes, projects, sites, devices TO samba_auth;

GRANT USAGE ON SCHEMA public TO samba_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO samba_app;
REVOKE INSERT, UPDATE, DELETE ON roles FROM samba_app;
REVOKE UPDATE, DELETE ON audit_logs FROM samba_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO samba_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO samba_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO samba_app;

-- Helpers de contexto. Devuelven NULL/false si el setting no existe o es inválido,
-- de modo que una conexión sin contexto no obtiene filas y no puede insertar.
CREATE OR REPLACE FUNCTION app_current_client_id()
RETURNS uuid
LANGUAGE plpgsql
STABLE
AS $$
DECLARE
  v text;
BEGIN
  v := current_setting('app.client_id', true);
  IF v IS NULL OR btrim(v) = '' THEN
    RETURN NULL;
  END IF;
  RETURN v::uuid;
EXCEPTION WHEN invalid_text_representation THEN
  RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION app_current_user_id()
RETURNS uuid
LANGUAGE plpgsql
STABLE
AS $$
DECLARE
  v text;
BEGIN
  v := current_setting('app.user_id', true);
  IF v IS NULL OR btrim(v) = '' THEN
    RETURN NULL;
  END IF;
  RETURN v::uuid;
EXCEPTION WHEN invalid_text_representation THEN
  RETURN NULL;
END;
$$;

CREATE OR REPLACE FUNCTION app_is_platform_admin()
RETURNS boolean
LANGUAGE sql
STABLE
AS $$
  SELECT lower(btrim(coalesce(current_setting('app.is_platform_admin', true), '')))
    IN ('true', 't', '1', 'on', 'yes');
$$;

-- RLS forzado en tablas con tenant.
ALTER TABLE clients ENABLE ROW LEVEL SECURITY;
ALTER TABLE clients FORCE ROW LEVEL SECURITY;
ALTER TABLE projects ENABLE ROW LEVEL SECURITY;
ALTER TABLE projects FORCE ROW LEVEL SECURITY;
ALTER TABLE sites ENABLE ROW LEVEL SECURITY;
ALTER TABLE sites FORCE ROW LEVEL SECURITY;
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;
ALTER TABLE memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE memberships FORCE ROW LEVEL SECURITY;
ALTER TABLE devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE devices FORCE ROW LEVEL SECURITY;
ALTER TABLE enrollment_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE enrollment_codes FORCE ROW LEVEL SECURITY;
ALTER TABLE device_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE device_tokens FORCE ROW LEVEL SECURITY;
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs FORCE ROW LEVEL SECURITY;

-- clients: el admin de plataforma puede gestionar clientes; el resto solo ve su cliente activo.
CREATE POLICY clients_select ON clients
  FOR SELECT USING (id = app_current_client_id() OR app_is_platform_admin());
CREATE POLICY clients_insert ON clients
  FOR INSERT WITH CHECK (app_is_platform_admin());
CREATE POLICY clients_update ON clients
  FOR UPDATE USING (app_is_platform_admin()) WITH CHECK (app_is_platform_admin());
CREATE POLICY clients_delete ON clients
  FOR DELETE USING (app_is_platform_admin());

-- Tablas con client_id directo: acceso solo con el cliente activo (sin bypass de plataforma).
CREATE POLICY projects_tenant ON projects
  FOR ALL USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());

CREATE POLICY sites_tenant ON sites
  FOR ALL USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());

CREATE POLICY devices_tenant ON devices
  FOR ALL USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());

CREATE POLICY enrollment_codes_tenant ON enrollment_codes
  FOR ALL USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());

CREATE POLICY device_tokens_tenant ON device_tokens
  FOR ALL USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());

-- memberships: visibles para el propio usuario (login/refresh) o para el cliente activo.
CREATE POLICY memberships_select ON memberships
  FOR SELECT USING (
    client_id = app_current_client_id()
    OR user_id = app_current_user_id()
    OR (client_id IS NULL AND app_is_platform_admin())
  );
CREATE POLICY memberships_insert ON memberships
  FOR INSERT WITH CHECK (client_id = app_current_client_id());
CREATE POLICY memberships_update ON memberships
  FOR UPDATE USING (client_id = app_current_client_id())
  WITH CHECK (client_id = app_current_client_id());
CREATE POLICY memberships_delete ON memberships
  FOR DELETE USING (client_id = app_current_client_id());

-- users: identidad global; se ve a sí mismo o a usuarios con membership en el cliente activo.
CREATE POLICY users_select ON users
  FOR SELECT USING (
    id = app_current_user_id()
    OR EXISTS (
      SELECT 1
      FROM memberships m
      WHERE m.user_id = users.id
        AND m.client_id = app_current_client_id()
    )
  );
CREATE POLICY users_insert ON users
  FOR INSERT WITH CHECK (
    app_is_platform_admin() OR app_current_client_id() IS NOT NULL
  );
CREATE POLICY users_update ON users
  FOR UPDATE USING (id = app_current_user_id() OR app_is_platform_admin())
  WITH CHECK (id = app_current_user_id() OR app_is_platform_admin());
CREATE POLICY users_delete ON users
  FOR DELETE USING (app_is_platform_admin());

-- audit_logs: append-only; lectura por tenant activo o del propio actor para eventos globales.
CREATE POLICY audit_logs_select ON audit_logs
  FOR SELECT USING (
    tenant_id = app_current_client_id()
    OR (tenant_id IS NULL AND app_current_user_id() IS NOT NULL
        AND actor_id = app_current_user_id()::text)
  );
CREATE POLICY audit_logs_insert ON audit_logs
  FOR INSERT WITH CHECK (
    tenant_id = app_current_client_id()
    OR (tenant_id IS NULL AND app_current_user_id() IS NOT NULL)
  );

-- Funciones SECURITY DEFINER (owner samba_auth, BYPASSRLS) para resolver
-- autenticación antes de tener contexto de tenant. samba_app no puede asumir
-- el rol samba_auth; solo ejecutar estas funciones acotadas.
CREATE OR REPLACE FUNCTION auth_find_user_by_email(p_email text)
RETURNS TABLE (
  id uuid,
  email text,
  display_name text,
  password_hash text,
  status text,
  is_platform_admin boolean,
  mfa_enabled boolean,
  mfa_secret text
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
  SELECT u.id, u.email::text, u.display_name, u.password_hash, u.status,
         u.is_platform_admin, u.mfa_enabled, u.mfa_secret
  FROM users u
  WHERE u.email = p_email::citext;
$$;

CREATE OR REPLACE FUNCTION auth_get_user(p_id uuid)
RETURNS TABLE (
  id uuid,
  email text,
  display_name text,
  status text,
  is_platform_admin boolean,
  mfa_enabled boolean
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
  SELECT u.id, u.email::text, u.display_name, u.status, u.is_platform_admin, u.mfa_enabled
  FROM users u
  WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION auth_get_user_mfa(p_id uuid)
RETURNS TABLE (
  status text,
  mfa_enabled boolean,
  mfa_secret text
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
  SELECT u.status, u.mfa_enabled, u.mfa_secret
  FROM users u
  WHERE u.id = p_id;
$$;

CREATE OR REPLACE FUNCTION auth_device_by_token_hash(p_hash text)
RETURNS TABLE (
  device_id uuid,
  client_id uuid,
  token_id uuid,
  revoked_at timestamptz,
  expires_at timestamptz
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
  SELECT dt.device_id, dt.client_id, dt.id, dt.revoked_at, dt.expires_at
  FROM device_tokens dt
  WHERE dt.token_hash = p_hash;
$$;

CREATE OR REPLACE FUNCTION auth_enrollment_by_hash(p_hash text)
RETURNS TABLE (
  id uuid,
  client_id uuid,
  project_id uuid,
  site_id uuid,
  expires_at timestamptz,
  used_at timestamptz,
  attempts integer,
  max_attempts integer
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
  SELECT ec.id, ec.client_id, ec.project_id, ec.site_id,
         ec.expires_at, ec.used_at, ec.attempts, ec.max_attempts
  FROM enrollment_codes ec
  WHERE ec.code_hash = p_hash;
$$;

-- Devuelve solo el client_id de un recurso (o NULL si no existe). Permite
-- distinguir 403 cross-tenant de 404 sin exponer datos del otro tenant.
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
    ELSE
      v_client := NULL;
  END CASE;
  RETURN v_client;
END;
$$;

ALTER FUNCTION auth_find_user_by_email(text) OWNER TO samba_auth;
ALTER FUNCTION auth_get_user(uuid) OWNER TO samba_auth;
ALTER FUNCTION auth_get_user_mfa(uuid) OWNER TO samba_auth;
ALTER FUNCTION auth_device_by_token_hash(text) OWNER TO samba_auth;
ALTER FUNCTION auth_enrollment_by_hash(text) OWNER TO samba_auth;
ALTER FUNCTION authz_lookup_resource_tenant(text, uuid) OWNER TO samba_auth;

REVOKE ALL ON FUNCTION auth_find_user_by_email(text) FROM PUBLIC;
REVOKE ALL ON FUNCTION auth_get_user(uuid) FROM PUBLIC;
REVOKE ALL ON FUNCTION auth_get_user_mfa(uuid) FROM PUBLIC;
REVOKE ALL ON FUNCTION auth_device_by_token_hash(text) FROM PUBLIC;
REVOKE ALL ON FUNCTION auth_enrollment_by_hash(text) FROM PUBLIC;
REVOKE ALL ON FUNCTION authz_lookup_resource_tenant(text, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION auth_find_user_by_email(text) TO samba_app;
GRANT EXECUTE ON FUNCTION auth_get_user(uuid) TO samba_app;
GRANT EXECUTE ON FUNCTION auth_get_user_mfa(uuid) TO samba_app;
GRANT EXECUTE ON FUNCTION auth_device_by_token_hash(text) TO samba_app;
GRANT EXECUTE ON FUNCTION auth_enrollment_by_hash(text) TO samba_app;
GRANT EXECUTE ON FUNCTION authz_lookup_resource_tenant(text, uuid) TO samba_app;
