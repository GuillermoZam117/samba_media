# Cambio de alcance — Sprint S1

- **Sprint:** S1 — Enrolamiento, agente mínimo y comandos firmados
- **Fecha de decisión:** 2026-12-26
- **Tipo:** replanificación de alcance con el PO (no es waiver)
- **Aprobado por:** Product Owner / sponsor Guillermo Zambrano (owner/sponsor; equipo unipersonal,
  aprobación explícita del sponsor conforme a [`docs/delivery/README.md`](../README.md) §7)
- **Referencias:** [Sprint plan S1](sprint-01.md) · [Gate S1](sprint-01-gate.md) ·
  [Backlog](../backlog.md) · [QA S1](../qa/sprint-01/README.md) · [UAT S1](../uat/sprint-01.md)

## 1. Motivo

La evaluación del 2026-12-26 mostró que los bloqueadores P1 de S1
(`S1-DEBT-01..04`) dependen de entornos no disponibles a corto plazo:

- VM Windows con sesión interactiva (Session 1) para broker/captura;
- VM Windows/Linux para instalar y operar el servicio del agente;
- VM/equipo con Wayland y reboot real;
- 1–2 equipos piloto reales para la UAT de campo.

La regla del repositorio prohíbe cerrar el sprint con P1 abiertos, AC incumplidos o UAT sin
firmar, y prohíbe waivers para esos casos (`docs/delivery/README.md` §5, §6 y §9). La regla §10
permite corregir dentro del sprint o **renegociar el alcance con el PO**. El sponsor/owner
instruyó el 2026-12-26 replantear el alcance de S1 en lugar de mantener el sprint bloqueado.

## 2. Decisión

1. **S1 conserva el alcance local/demo verificable**: enrolamiento y ciclo de tokens, agente Go
   base con heartbeat/journal y empaquetado de servicio validado localmente, comandos firmados
   con outbox/idempotencia/auditoría, pipeline de screenshot Linux X11 real local
   (Xvfb+ffmpeg)/headless/descarga/render y máquina de estados de reboot con reconciliación,
   consola admin y liveness, con UAT ejecutada en el entorno local dev/demo (mismo criterio
   que el gate S0 aprobado el 2026-12-22).
2. **Se traslada a historias explícitas de S8** el trabajo que requiere hardware/OS real:
   - **US-037 (8 SP) — Matriz OS real: Windows Session 1, Wayland, reboot y servicio en VM**:
     broker Windows Session 1 con IPC autenticado, captura Windows real, instalación/operación
     real del servicio Windows/systemd en VMs, Wayland real y reboot real con
     offline→online.
   - **US-038 (6 SP) — Piloto real 1–2 equipos y UAT de campo**: enrolar y operar 1–2 equipos
     reales, ejecutar la UAT de campo y firmar la evidencia.
   - **SQLite local del agente** ya está planificada en US-024 (S5), por lo que no se duplica.
3. **S1 no recibe alcance nuevo**: US-005, US-006, US-007, US-008 y US-009 mantienen ID y
   estimación (32 SP); se ajustan criterios de aceptación, alcance, tasks y UAT para reflejar
   la validación local y el traslado a US-037/US-038.
4. **S8 se replanifica**: pasa de 24 SP / 10 días hábiles a **38 SP / 15 días hábiles**
   (Semanas 16–18), con 6 historias (US-033..US-038). US-036 (release) depende de US-037 y
   US-038, de modo que el release no se declara sin la matriz OS real ni el piloto real.
   S2–S7 no cambian de alcance.

## 3. Trazabilidad de la deuda original

| Deuda original | Disposición | Seguimiento |
|---|---|---|
| S1-DEBT-01 (Windows Session 1 / captura Windows) | Diferido fuera de S1 | US-037 (S8) |
| S1-DEBT-02 (instalación/operación del servicio en VM) | Diferido fuera de S1 | US-037 (S8); SQLite en US-024 (S5) |
| S1-DEBT-03 (Wayland real, reboot real en VM; X11/subida/descarga local ya cubierto) | Parte local en S1; entorno real diferido | US-037 (S8) |
| S1-DEBT-04 (piloto 1–2 equipos/UAT de campo) | Diferido fuera de S1 | US-038 (S8); UAT local S1 se ejecuta en entorno dev/demo |
| S1-DEBT-05 (rotación/revocación de token) | Resuelto localmente | `2722e8e`, validado en UAT S1 |
| S1-DEBT-06 (cobertura ≥80% + CVE) | Resuelto localmente | `4db1fd6` (82.9% en código nuevo/modificado; govulncheck verde) |

## 4. Entorno y validación de S1 revisado

- **Entorno:** local dev/demo — Linux, PostgreSQL 16 (`127.0.0.1:55432`), API local, Xvfb +
  ffmpeg para captura X11 real, Chrome headless + Playwright para consola admin.
- **Staging/rollback de producción:** se traslada a US-036 (S8); en S1 se valida migración
  fresh/partial/idempotente y se documenta el rollback.
- **UAT:** 10 casos locales (2 por historia) derivados de US-005..US-009 revisadas; se ejecutan
  con `e2e-s1.sh`, `e2e-s0.sh`, `smoke.sh`, `ui-smoke.cjs`, tests de integración y tests de
  reboot del agente, y se firman por el sponsor/owner bajo la excepción de equipo unipersonal
  (§7).

## 5. Aprobación y efecto

- **Aprobación:** Product Owner / sponsor Guillermo Zambrano (owner/sponsor), 2026-12-26,
  por instrucción explícita de replanificar el alcance de S1.
- **Waivers:** ninguno. El alcance diferido no se waiveriza: queda como historias P0 en S8 con
  criterios de aceptación y UAT propias que bloquearán el gate de S8.
- **Efecto:** el gate de S1 se re-evalúa contra este alcance revisado. Las historias
  US-005..US-009 solo pasan a `Done` al aprobarse el gate. S2 queda habilitado; S3–S8 siguen
  dependiendo de sus gates previos y el release (US-036) sigue bloqueado hasta S8.
- **Resolución (2026-12-26):** el gate S1 fue **APROBADO** el 2026-12-26 tras verificar este
  alcance revisado (ver [sprint-01-gate.md](sprint-01-gate.md)); US-005..US-009 pasaron a
  `Done` y S2 quedó habilitado para planificación (no iniciado). El release (US-036) sigue
  bloqueado hasta S8, que incluye US-037/US-038.
