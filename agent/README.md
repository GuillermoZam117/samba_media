# Agente OS — placeholder

> **Estado:** NO IMPLEMENTADO. Este directorio solo reserva la ubicación en el monorepo.
> El agente se implementa en **Sprint S1** (US-006, US-008, US-009) y se endurece en S5,
> sujeto al Sprint Gate de S0 y al gate de cada sprint.

- Contrato: [`openapi/v1.yaml`](../openapi/v1.yaml) y
  [`docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md`](../docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md).
- Arquitectura: [`docs/OS_AGENT_ARCHITECTURE.md`](../docs/OS_AGENT_ARCHITECTURE.md).
- Backlog: [`docs/delivery/backlog/sprint-01.yaml`](../docs/delivery/backlog/sprint-01.yaml).

El agente será un binario Go único multiplataforma (Windows/Linux), salida HTTPS, heartbeat
con jitter/backoff, journal local y verificación de comandos firmados. No debe abrir
puertos de entrada ni reutilizar runtimes upstream como dependencia.
