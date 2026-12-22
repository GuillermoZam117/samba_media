# Lista de UAT — Sprint S0

- **Estado:** **EJECUTADA — APROBADA**
- **Entorno:** local de desarrollo (PostgreSQL 16 `127.0.0.1:55432` + API `127.0.0.1:18081`, commit `390ec4d`)
- **Datos de prueba:** seed determinista de desarrollo (`samba_media`)
- **Responsable:** sponsor/owner Guillermo Zambrano (equipo unipersonal)
- **Fecha de ejecución:** 2026-12-22
- **Referencias:** [Sprint plan](../sprints/sprint-00.md) · [Set de pruebas](../qa/sprint-00/README.md) · [Gate](../sprints/sprint-00-gate.md) · [Evidencia](../evidence/sprint-00/RESULTS.md)

> Regla: todos los casos deben ejecutarse en un entorno representativo y estar firmados por el PO/cliente. Aprobación explícita del sponsor para equipo unipersonal (`docs/delivery/README.md` §7).

## 1. Casos de UAT

| ID | Historia | Caso | Resultado esperado | Datos/entorno | Resultado | Defectos | Firma |
|---|---|---|---|---|---|---|---|
| UAT-S0-001-01 | [US-001](../user-stories/US-001.md) | Desarrollador clona repo y sigue bootstrap del README. | Servicios base arriba y comando único de test devuelve éxito. | local, `make bootstrap` + `make validate`/`make smoke` | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-001-02 | [US-001](../user-stories/US-001.md) | Se abre PR con test roto. | CI bloquea merge y muestra fallo con evidencia. | `.github/workflows/ci.yml` restaurado; fallo verificado con `go test` y e2e spec roto | PASS (local; bloqueo de merge depende de branch protection en GitHub) | — | Sponsor 2026-12-22 |
| UAT-S0-002-01 | [US-002](../user-stories/US-002.md) | Revisión de consulta con dos tenants sembrados. | Cada usuario ve solo sus datos y auditoría registra accesos. | local, integration tests store/httpapi | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-002-02 | [US-002](../user-stories/US-002.md) | Migración en base limpia y sobre versión previa. | Ambas terminan en la misma versión sin errores. | local, `db/migrations` integration tests | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-003-01 | [US-003](../user-stories/US-003.md) | Admin de cliente consulta usuarios y asigna roles acotados. | Cada usuario ve su ámbito y acciones auditadas. | local, integration tests auth/RBAC/memberships | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-003-02 | [US-003](../user-stories/US-003.md) | Usuario intenta acceder a dispositivo de otro cliente. | Recibe 403 y no se muestran datos del dispositivo. | local, `make smoke` + e2e cross-tenant | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-004-01 | [US-004](../user-stories/US-004.md) | Revisión de contratos del flujo enrolamiento/heartbeat/comandos v1. | No faltan operaciones ni campos para MVP. | local, `openapi/v1.yaml` (28 paths, 49 schemas) | PASS | — | Sponsor 2026-12-22 |
| UAT-S0-004-02 | [US-004](../user-stories/US-004.md) | Generar cliente tipado y consumir endpoint de prueba. | Cliente compila y llamada cumple contrato. | local, contract integration tests con `pkg/openapiclient` | PASS | — | Sponsor 2026-12-22 |

## 2. Defectos encontrados

- Ninguno abierto al cierre. Se corrigieron antes del cierre: CI eliminado, evidencia obsoleta y E2E-003 sin validación de token revocado (ver `evidence/sprint-00/RESULTS.md`).

## 3. Resultado UAT

**`APROBADA`** — aprobación explícita del sponsor/owner (2026-12-22).

## 4. Firmas

| Rol | Nombre | Decisión | Fecha | Evidencia |
|---|---|---|---|---|
| Product Owner / cliente | Guillermo Zambrano (owner/sponsor) | APROBADA | 2026-12-22 | Instrucción explícita de cierre de S0 y paso a S1; `evidence/sprint-00/RESULTS.md` |
| Tech Lead | Guillermo Zambrano (owner/sponsor) | APROBADA | 2026-12-22 | Revisión de evidencia y aprobación explícita de sponsor |
| QA | Verificación automatizada QA + sponsor | APROBADA | 2026-12-22 | `qa/sprint-00/README.md`, `scripts/e2e-s0.sh`, `scripts/ci-local.sh` |
