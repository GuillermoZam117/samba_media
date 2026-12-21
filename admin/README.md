# Consola Admin — placeholder

> **Estado:** NO IMPLEMENTADO. Este directorio solo reserva la ubicación en el monorepo.
> La consola (central superadmin, consola por cliente y control directo por
> pantalla/dispositivo) se implementa en **Sprint S2** y siguientes, sujeta al Sprint Gate
> de S0 y de cada sprint.

- Arquitectura de consolas y RBAC/RLS: [`docs/PROJECT_ARCHITECTURE.md`](../docs/PROJECT_ARCHITECTURE.md) §5.1.
- Contrato API: [`openapi/v1.yaml`](../openapi/v1.yaml).
- Backlog: [`docs/delivery/backlog/sprint-02.yaml`](../docs/delivery/backlog/sprint-02.yaml).

La API S0 ya expone autenticación, contexto de tenant, RBAC y CRUD base de
clientes/proyectos/sitios/dispositivos/usuarios. La consola consumirá el cliente tipado
generado desde OpenAPI.
