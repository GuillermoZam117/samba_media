# Evidencia de verificación — Sprint S0

- **Commit:** `390ec4dddbfab5951f245f15563f336adf323e60`
- **Rama:** `main`
- **Fecha:** 2026-12-22 (UTC)
- **Responsable ejecución:** agente IA (OpenCode) en entorno local del owner
- **Entorno:** Linux, Go 1.26, PostgreSQL 16 en `127.0.0.1:55432` (contenedor dev), API local `127.0.0.1:18081`
- **Aprobación:** sponsor/owner (equipo unipersonal, `docs/delivery/README.md` §7)

## Comandos y resultados

| Check | Comando | Resultado |
|---|---|---|
| Formato | `find . -path ./references -prune -o -name '*.go' -print0 \| xargs -0 gofmt -l` | sin salida (OK) |
| Vet | `go vet ./... && go vet -tags=integration ./...` | exit 0 |
| OpenAPI | `go run ./cmd/openapi-check` | OK (`openapi=3.1.0, paths=28, schemas=49, examples=valid, breaking_changes=0`) |
| Unit | `go test -count=1 ./...` | 12 paquetes `ok`, 2 sin tests (`cmd/seed`, `pkg/openapiclient`) |
| Integration + contract | `go test -tags=integration -p 1 -count=1 ./...` | 12 paquetes `ok`, 2 sin tests |
| Smoke | `make smoke` | `PASS=28 FAIL=0` |
| E2E S0 | `./scripts/e2e-s0.sh` | `PASS=12 FAIL=0` (4 casos) |
| Cobertura | `make test-cover` | total 39.4% (paquetes críticos 75.4%–100%) |

## Evidencia de correcciones de cierre

- CI restaurado: `.github/workflows/ci.yml` presente en `390ec4d` (workflow lint, OpenAPI, unit, integration+smoke).
- E2E-003 ahora valida context switch, logout y que el token revocado devuelve 401 sin filtrarse.
- E2E-004 valida que el rechazo del spec incompatible explica `required property became optional`.
- `scripts/ci-local.sh` ejecuta `validate.sh` (gofmt, vet, OpenAPI, unit, integration) y `smoke.sh`.

## Reproducción

```bash
make bootstrap
make lint
make openapi
make test
make test-integration
make smoke
# con API levantada (make api) en otra terminal:
./scripts/e2e-s0.sh
```

## Notas

- Los archivos `docs/delivery/evidence/sprint-00/*.log` antiguos estaban obsoletos y están ignorados por Git (`*.log`); esta es la evidencia canónica versionada.
- La ejecución real de GitHub Actions ocurre al subir la rama/PR al remoto; el pipeline local equivalente (`scripts/ci-local.sh`) quedó verde.
