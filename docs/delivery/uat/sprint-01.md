# Lista de UAT — Sprint S1

- **Estado:** **NO EJECUTADA — SIN FIRMA**
- **Entorno:** Staging/piloto **no disponible**; existe entorno local dev (`make bootstrap` + seed) solo para prechecks automatizados.
- **Datos de prueba:** Locales dev disponibles (tenant A/B, operador, admin MFA); equipos piloto Windows/Linux **pendientes**.
- **Responsable:** PO/cliente — pendiente de asignación
- **Fecha de ejecución:** —
- **Referencias:** [Sprint plan](../sprints/sprint-01.md) · [Set de pruebas](../qa/sprint-01/README.md) · [Gate](../sprints/sprint-01-gate.md) · [Backlog](../backlog.md) · [Evidencia local](../evidence/sprint-01/RESULTS.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. No se acepta "aprobado con pendientes" ni waiver para UAT de impacto directo al cliente. La automatización local **no sustituye** la UAT de piloto.

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S1-005-01 | [US-005](../user-stories/US-005.md) | Admin genera un código y lo usa en un equipo de piloto. | El equipo aparece enrolado y el código no puede reutilizarse. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-005-02 | [US-005](../user-stories/US-005.md) | Se intenta enrolar con un código vencido o ya usado. | Error claro sin datos sensibles y registro de auditoría. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-006-01 | [US-006](../user-stories/US-006.md) | Instalar el agente en un equipo Windows y un Linux de piloto. | Ambos aparecen online con versión, OS y bootId. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-006-02 | [US-006](../user-stories/US-006.md) | Desconectar red durante un minuto y reconectar. | El agente reintenta con backoff y vuelve a online sin duplicar dispositivo. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-007-01 | [US-007](../user-stories/US-007.md) | Operador con permiso envía un comando y otro usuario sin permiso intenta repetirlo. | El primero se ejecuta y audita; el segundo recibe 403. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-007-02 | [US-007](../user-stories/US-007.md) | Se reenvía el mismo comando dos veces. | No hay doble ejecución ni doble efecto. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-008-01 | [US-008](../user-stories/US-008.md) | Operador envía screenshot a un equipo Windows y a uno Linux del piloto. | Recibe imagen o error explicable; la acción queda auditada. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-008-02 | [US-008](../user-stories/US-008.md) | Operador envía reboot a un equipo de piloto. | El equipo reinicia una sola vez, vuelve online y el estado es visible. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-009-01 | [US-009](../user-stories/US-009.md) | Piloto con 1–2 equipos enrolados (Windows/Linux). | Los equipos se ven online, se captura screenshot y se reinicia con evidencia. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |
| UAT-S1-009-02 | [US-009](../user-stories/US-009.md) | Se apaga un equipo del piloto. | El panel lo muestra offline tras el umbral y no genera falsos positivos. | Pendiente (staging/piloto) | NO EJECUTADO | — | Pendiente PO/cliente |

**Resumen UAT:** 0/10 ejecutados; 10 pendientes; 0 firmados.

## 2. Evidencia local previa (prechecks, no UAT)

Ejecutado el 2026-12-23 sobre el árbol de código `2ce3d83` / `2722e8e`, con actualización de tests/cobertura el 2026-12-26 en `4db1fd6` (detalle en [evidence/sprint-01/RESULTS.md](../evidence/sprint-01/RESULTS.md)):

- `scripts/e2e-s1.sh`: `PASS=78 FAIL=0` — enrolamiento one-time, agente real, reinicio con estado persistido, comando firmado/idempotente, auditoría, rotación/revocación de token y captura X11 real local con Xvfb+ffmpeg: subida `POST /v1/screenshots`, descarga autenticada `GET /v1/screenshots/{id}`, verificación de PNG/SHA-256/bytes y journal `screenshot_uploaded`; el caso headless termina `FAILED` limpio.
- `scripts/ui-smoke.cjs`: `PASS=38 FAIL=0` — login/MFA, lista/detalle, filtros, consola de comando, auditoría, cancelación y render de captura como data URL PNG con Chrome headless.
- `scripts/e2e-s0.sh`: `PASS=12 FAIL=0`; `scripts/smoke.sh`: `PASS=28 FAIL=0`.
- Unit `go test -count=1 ./...`: `17` paquetes `ok`; integration/contract contra PostgreSQL 16 real: `17` paquetes `ok`; OpenAPI 35 paths/60 schemas; `govulncheck` sin vulnerabilidades; cobertura 39.1% global / 82.9% en código nuevo/modificado (umbral ≥80% cumplido; incluye pruebas de scope de sitio en tokens/screenshots).
- Empaquetado de servicio Linux (systemd endurecido + polkit + scripts) y Windows Service/scripts PowerShell verificado localmente (`systemd-analyze verify`, `bash -n`, parser PowerShell, cross-build/vet Windows); instalación real en VM pendiente.

Estos prechecks no cubren equipos piloto reales Windows/Linux, servicio instalado y en operación en VM, captura Windows Session 1, Wayland real, reboot real en VM, desconexión de red física ni firma PO/cliente; por tanto **la UAT sigue NO EJECUTADA / SIN FIRMA**.

## 3. Defectos encontrados

Ninguno registrado en UAT — no hubo ejecución de UAT. Los pendientes técnicos conocidos están en [QA S1](../qa/sprint-01/README.md) §5 (`S1-DEBT-01..06`). No se puede concluir que no existan defectos.

## 4. Resultado UAT

**`NO EJECUTADA / NO APROBADA`** — bloquea el Sprint Gate.

## 5. Firmas

| Rol | Nombre | Decisión | Fecha | Evidencia |
|---|---|---|---|---|
| Product Owner / cliente | | Pendiente | | |
| Tech Lead | | Pendiente | | |
| QA | | Pendiente | | |
