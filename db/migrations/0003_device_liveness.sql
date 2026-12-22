-- 0003_device_liveness.sql
-- S1 / US-006 + US-009: sweeper de estado online/stale/offline para dispositivos.
-- La función es SECURITY DEFINER para actualizar dispositivos de todos los tenants
-- sin abrir el acceso normal de samba_app; solo samba_app puede ejecutarla.

GRANT UPDATE (status, last_offline_at) ON devices TO samba_auth;

CREATE OR REPLACE FUNCTION sweep_device_liveness(
  p_stale_seconds double precision,
  p_offline_seconds double precision,
  p_hysteresis_seconds double precision,
  p_now timestamptz
)
RETURNS integer
LANGUAGE sql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
WITH candidates AS (
  SELECT d.id,
         d.status AS previous_status,
         CASE
           WHEN d.last_seen IS NULL THEN 'offline'
           WHEN p_now - d.last_seen <= make_interval(secs => p_stale_seconds +
             CASE WHEN d.status = 'online' THEN p_hysteresis_seconds ELSE 0 END) THEN 'online'
           WHEN p_now - d.last_seen <= make_interval(secs => p_offline_seconds +
             CASE WHEN d.status IN ('online', 'stale') THEN p_hysteresis_seconds ELSE 0 END) THEN 'stale'
           ELSE 'offline'
         END AS new_status
  FROM devices d
  WHERE d.status IN ('online', 'stale', 'offline')
), updated AS (
  UPDATE devices d
  SET status = c.new_status,
      last_offline_at = CASE
        WHEN c.new_status = 'offline' AND d.status <> 'offline' THEN p_now
        ELSE d.last_offline_at
      END
  FROM candidates c
  WHERE d.id = c.id
    AND d.status <> c.new_status
  RETURNING d.id
)
SELECT count(*)::integer FROM updated;
$$;

ALTER FUNCTION sweep_device_liveness(double precision, double precision, double precision, timestamptz)
  OWNER TO samba_auth;
REVOKE ALL ON FUNCTION sweep_device_liveness(double precision, double precision, double precision, timestamptz) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION sweep_device_liveness(double precision, double precision, double precision, timestamptz) TO samba_app;
