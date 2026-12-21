# Go backend y frontend ligero pero bonito

Recomendación pragmática para el ADR de stack. No impone una arquitectura nueva;
complementa ADR-001 y los docs existentes.

## Backend en Go

### Forma general
- Monolito modular en un solo servicio, no microservicios al inicio.
- Layout sugerido: `cmd/api`, `cmd/agent` (binario aparte), `internal/{config,http,auth,tenant,command,content,device,store,observe}`, `db/migrations`, `db/query` (sqlc).
- HTTP: `net/http` + `chi` (o estándar con middleware) para mantener dependencias bajas.
- DB: `pgx` + `pgxpool` y `sqlc` para consultas tipadas; migraciones con `goose`/`atlas`.
- Contratos: OpenAPI como fuente de contrato; generar cliente tipos cuando aplique.

### API/control
- `/v1` en todas las rutas; errores estructurados; request IDs; paginación/filtros.
- Middleware: request ID, auth, tenant/RBAC, rate limit, logging, métricas, recovery, CORS solo si hace falta.
- Enrolamiento: código/token de un solo uso, TTL, hash de código/token, uso único; no guardar secretos en claro.
- Comandos: firma Ed25519 sobre JSON canónico JCS, `key_id`, TTL, nonce, `device_id`/`tenant_id`; idempotencia; lease/`FOR UPDATE SKIP LOCKED`; DLQ; journal pre-reboot; anti-downgrade/OTA A/B.
- Contenido: manifiesto/hash, versiones mínimas de agente/player, URLs firmadas/CDN, caché/304; paquete atómico solo para slides/local; URL/Shopify con estrategia offline explícita.
- Config: env/secret manager; sin secretos en código/logs; migraciones versionadas.
- Observabilidad: `slog`, OpenTelemetry, Prometheus, health/readiness, shutdown graceful.
- Seguridad: TLS en proxy/servidor, headers, rate limit, RLS/tenant, auditoría, secretos en DPAPI/credenciales systemd/TPM según caso.
- Testing: unit, integración con testcontainers, contrato OpenAPI, carga, `go test -race`.

### Agente Go (binario aparte)
- Núcleo común + adaptador Windows/Linux; heartbeat, polling de comandos, resultado, actualización/rollback.
- Comunicación saliente; comandos firmados/TTL/device/tenant; journal persistido; locks.
- Windows: servicio; Linux: systemd; configuración y secretos con DPAPI/credenciales systemd según SO.
- No shell general; allowlist y matriz de privilegios.

### Despliegue
- Docker multi-stage, binario estático, usuario no root, health probes, shutdown graceful.
- Piloto Compose; Kubernetes/managed cloud si escala.
- Antivirus/EDR y firma de artefactos; rollback/anti-downgrade.

## Frontend ligero y bonito

### Base
- React + TypeScript + Vite (SPA interna). Next.js solo si se necesita SSR/SEO; el panel admin no lo requiere.
- TypeScript strict, ESLint/Prettier, Vitest/Playwright según necesidad.
- UI: Tailwind + Radix/shadcn o componentes propios con tokens de diseño; evitar librerías pesadas innecesarias.
- Datos: cliente generado desde OpenAPI (`openapi-typescript`/fetch) o fetch tipado; React Query/SWR para caché/invalidación; paginación y virtualización donde aplique.
- Rendimiento: lazy routes/code splitting, imágenes optimizadas, evitar grandes bundles; analizador de bundle; no traer charts/tablas completas antes de necesitarlas.

### “Bonito” sin complicarse
- Sistema de diseño pequeño: paleta neutral + un acento, tipografía legible (Inter/system), escala de espaciado/radios/sombras, estados de carga/error/vacío.
- Jerarquía visual clara, cards/tablas/drawers, modos claro/oscuro opcional, movimiento sutil y accesible (WCAG, foco, teclado, contraste).
- Pantallas: login, dashboard, dispositivos, detalle de dispositivo, perfiles/contenido, publicación/rollout, consola de comandos, perfiles de optimización, despliegues de kiosco, estado de acceso remoto, auditoría.
- El editor de contenido es lo más complejo: formularios/drawers, vista previa, autosave/descarte, validación clara; no construir un editor de diseño completo.
- El player no es este frontend: es el reproductor/kiosco con URL/slides/mixto. Si se necesita una página pública de signage, es un template/player aparte, no el admin.

### Calidad
- Accesibilidad (teclado, foco, contraste, ARIA), responsive, estados de error/offline.
- Contract tests contra OpenAPI; E2E Playwright para flujos críticos (enrolar, publicar, comando).
- Bundle budget y revisión periódica; evitar dependencias que no se usan.

## Combinación recomendada

- API C#/ASP.NET Core o Go según ADR; si se elige Go: `chi` + `pgx`/`sqlc` + `slog` + OpenTelemetry.
- Frontend React/TypeScript/Vite + Tailwind/Radix; API generada/ tipada; React Query.
- Agente Go aparte, con el mismo contrato de comandos y versiones.
- Base PostgreSQL, outbox/colas respaldadas, CDN para medios, observabilidad unificada.
