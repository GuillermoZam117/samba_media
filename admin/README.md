# Consola Admin — consola operativa embebida (S1 / US-009)

Consola web mínima para operadores, servida directamente por la API en `/admin/` mediante
`//go:embed` (`admin/embed.go`). No requiere build de frontend ni Node en producción:
son tres assets estáticos (`index.html`, `app.js`, `styles.css`) en vanilla JS.

- Contrato API: [`openapi/v1.yaml`](../openapi/v1.yaml).
- Evidencia S1: [`docs/delivery/evidence/sprint-01/RESULTS.md`](../docs/delivery/evidence/sprint-01/RESULTS.md).
- Set de pruebas S1: [`docs/delivery/qa/sprint-01/README.md`](../docs/delivery/qa/sprint-01/README.md).
- Arquitectura de consolas y RBAC/RLS: [`docs/PROJECT_ARCHITECTURE.md`](../docs/PROJECT_ARCHITECTURE.md) §5.1.

> **Alcance S1:** consola de operador para el piloto (lista/detalle de dispositivos, consola de
> comandos y auditoría). La consola central de plataforma, gestión de tenants/usuarios y
> controles avanzados siguen planificados para **Sprint S2** (US-010/US-011).
> **Gate S1:** **APROBADO el 2026-12-26** en alcance revisado local/demo (UAT local 10/10
> firmada por el sponsor). El piloto real 1–2 equipos/UAT de campo se trasladó a US-038 (S8,
> no waiver); ver [`docs/delivery/sprints/sprint-01-scope-change.md`](../docs/delivery/sprints/sprint-01-scope-change.md).

## Estado

- [x] Login con email/contraseña y challenge MFA TOTP para cuentas que lo requieren.
- [x] Token de acceso/refresh en `sessionStorage` (nunca `localStorage`), refresh rotado ante
      `401` y limpieza en logout.
- [x] Lista paginada de dispositivos con filtros server-side (`status`, proyecto, sitio,
      `limit`/`offset`), búsqueda client-side sobre la página y estados
      `online/stale/offline/unassigned/retired`.
- [x] Detalle de dispositivo con heartbeat, versiones, bootId, capabilities y comandos recientes.
- [x] Consola de comandos `screenshot`/`reboot` con `idempotencyKey` UUID generada por el cliente,
      TTL 1–3600 s y parámetros de reboot validados; cancelación y visualización de resultados.
- [x] Visualización de la captura en el detalle del dispositivo: extrae `screenshotId` del
      `outputText` del resultado y descarga la imagen autenticada con `fetchBinary`
      (`Authorization: Bearer`, refresh/retry ante `401`), convirtiéndola a data URL mediante
      `FileReader` (compatible con CSP `img-src 'self' data:`, sin `blob:`); cache en memoria
      `state.screenshots` limpiada en `clearSession`.
- [x] Auditoría por comando (`GET /v1/commands/{id}/audit`) desplegable por comando.
- [x] Polling moderado (15 s) solo con la página visible; actualización manual disponible.
- [x] Estados vacíos/errores en español, `aria-live`, `role="alert"`, foco gestionado y
      etiquetas asociadas a todos los campos.
- [x] CSP restrictiva y headers de seguridad; DOM construido sin `innerHTML` dinámico.
- [x] Captura real Linux X11 local (Xvfb+ffmpeg) con descarga/render en consola
      (`scripts/e2e-s1.sh` + `scripts/ui-smoke.cjs`) y UAT local 10/10 firmada (2026-12-26).
- [ ] Matriz OS real (Windows Session 1/captura Windows, Wayland, servicio/reboot en VM) y
      piloto real 1–2 equipos con UAT de campo: trasladados a **US-037/US-038 (S8)** por
      cambio de alcance aprobado (no waiver).

## Rutas y montaje

| Ruta | Método | Respuesta |
|---|---|---|
| `/admin` | GET | `301` a `/admin/` |
| `/admin/` | GET/HEAD | `index.html` (`text/html; charset=utf-8`) |
| `/admin/app.js` | GET/HEAD | JS de la consola (`text/javascript; charset=utf-8`) |
| `/admin/styles.css` | GET/HEAD | CSS de la consola (`text/css; charset=utf-8`) |
| `/admin/<otro>` | cualquiera | `404` (whitelist; sin listado de directorios) |
| `/admin/*` | POST/PUT/… | `405` con `Allow: GET, HEAD` |

El handler se monta en `internal/httpapi/server.go`:

```go
r.Get("/admin", func(w http.ResponseWriter, req *http.Request) {
    http.Redirect(w, req, "/admin/", http.StatusMovedPermanently)
})
r.Handle("/admin/*", http.StripPrefix("/admin", admin.Handler()))
```

## Seguridad

- **CSP:** `default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:;
  connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self';
  frame-ancestors 'none'`.
- **Headers:** `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`,
  `Referrer-Policy: no-referrer`, `Cache-Control: no-store`.
- **Sin inline:** no hay `<script>`/`style` inline ni handlers `on*` en HTML; el JS usa
  `textContent`/`createElement` (helper `h`) y nunca `innerHTML`/`eval`.
- **Sesión:** token en `sessionStorage`; el API valida RBAC/tenant/RLS en cada petición.
  La UI oculta la consola de comandos sin `commands:write` y requiere `devices:read` para
  lista/detalle y `commands:read` para comandos/auditoría.
- **Secretos:** el panel no almacena contraseñas ni códigos TOTP; no se imprime el token en
  logs ni en pantalla.

## Pruebas

```bash
go test -count=1 ./admin ./internal/httpapi
./scripts/e2e-s1.sh
# Smoke opcional con navegador real (requiere Node.js, Playwright y Chrome/Chromium):
# con la API levantada (p. ej. make api):
NODE_PATH=/ruta/a/node_modules UI_BASE=http://127.0.0.1:18081 \
  UI_CHROME=/usr/bin/google-chrome node scripts/ui-smoke.cjs
```

Cobertura de pruebas actual:

- `admin/embed_test.go`: assets embebidos, `Content-Type`, CSP, `nosniff`, `404` y `405`/`HEAD`.
- `internal/httpapi/admin_test.go`: redirect `/admin` → `/admin/`, assets con CSP/`no-store` y
  `404` en rutas desconocidas.
- `scripts/e2e-s1.sh`: `PASS=78 FAIL=0` (incluye redirect, assets, content-type, CSP y
  marcadores de contenido, flujo real de agente y comandos, captura real Xvfb+ffmpeg, subida
  y descarga autenticada de la captura con verificación SHA-256/PNG).
- `scripts/ui-smoke.cjs`: `PASS=38 FAIL=0` con Chromium headless (login/errores/MFA,
  filtros/búsqueda/paginación, detalle, envío de comando, auditoría, cancelación, recarga,
  render de captura como data URL PNG, logout y ausencia de errores JS/CSP/red).
- `internal/httpapi/commands_integration_test.go`, `devices_filter_integration_test.go` y
  `screenshots_integration_test.go`: flujo API equivalente con contrato OpenAPI,
  filtros/paginación y subida/descarga/aislamiento de capturas.

## Limitaciones conocidas (S1)

- No hay consola central/superadmin ni cambio de contexto de cliente en UI (S2).
- La captura se muestra en el detalle del dispositivo; no hay galería ni streaming de vídeo.
- Polling por intervalo (sin WebSocket/push).
- La matriz OS real (Windows Session 1, Wayland, servicio/reboot en VM) y el piloto real con
  1–2 equipos y su UAT de campo quedaron trasladados a US-037/US-038 (S8) por cambio de
  alcance aprobado (no waiver); el release US-036 depende de ambas.
