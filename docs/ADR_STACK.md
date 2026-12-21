# ADR-001: stack para plataforma de pantallas/dispositivos

- Estado: propuesto
- Fecha: 2026-12-19
- Alcance: API central, web admin, agente OS, base de datos, despliegue.

## Contexto

La plataforma necesita:
- API central multi-tenant con auth/RBAC, comandos, contenido y auditoría.
- Web admin para operadores.
- Agente OS en Windows/Linux que consulte comandos y reporte estado.
- Base de datos transaccional con multi-tenant y posibles políticas RLS.
- Despliegue piloto/escalable, no necesariamente alta disponibilidad extremosa al inicio.

El equipo y la flota tienen peso de Windows/empresa, pero el agente debe correr en
Ubuntu/Lubuntu/Mint y compilar/empaquetar bien para ambos OS.

## Opciones evaluadas

1. **C#/ASP.NET Core + React/TypeScript + Go agent.**
2. **Go backend + React/TypeScript + Go agent.**
3. **Node/TypeScript backend + React/TypeScript + Go/Node agent.**
4. **Python/FastAPI + React/TypeScript + Python/Go agent.**

## Decisión

Adoptar como default:

- **API/backend:** C# / ASP.NET Core (LTS), con minimal APIs o controllers según equipo.
- **Web admin:** React + TypeScript + Vite.
- **Agente OS:** Go (binario único, compilación cruzada Windows/Linux, systemd/servicio Windows).
- **Base de datos:** PostgreSQL.
- **Cola/outbox:** cola respaldada en BD para simplicidad; Redis si se necesita alto rendimiento.
- **Almacenamiento:** S3-compatible + CDN.
- **Infra:** Docker Compose para piloto; Kubernetes/managed cloud si escala.
- **Player:** navegador en kiosco (Chrome/Chromium/Edge) como default; player nativo solo si hace falta.
- **Acceso remoto:** scripts/módulo del agente, no un servicio de aplicacion separado; se integra al bootstrap/agente.

## Razones

- C#/ASP.NET Core encaja con una flota Windows/empresa, integración AD/Intune/WSUS,
  rendimiento y toolchain maduro; funciona en Linux.
- React/TypeScript ofrece ecosistema amplio para dashboards y componentes; Blazor queda
  como alternativa si el equipo quiere C# puro.
- Go para el agente prioriza binario único, compilación cruzada y despliegue simple en
  Windows/Linux; el núcleo común + adaptador OS sigue siendo necesario.
- PostgreSQL da transaccionalidad, constraints, RLS posible y cola/outbox respaldada.

## Consecuencias

- Dos lenguajes en el stack (C#/Go) aumentan la carga de aprendizaje; se mitiga con
  contratos/API y un equipo claro por capa. Si el equipo es fuerte en Go/Node, se puede
  reevaluar el backend sin cambiar la arquitectura.
- El agente en Go no reutiliza el stack de C#; se compensa con contratos de comandos y
  configuración compartidos.
- Blazor es una alternativa válida para el frontend si se quiere C# puro; evaluar ecosistema.
- C++ no se usa para el backend general; solo recortes específicos (vídeo/display) si
  hacen falta.

## Disparadores para revisar

- El equipo no tiene experiencia con C#/ASP.NET Core.
- Necesidad extrema de un solo lenguaje en backend/agente.
- Carga de comandos/heartbeats que justifique Go en el backend.
- Cambio de stack corporativo o estándar de la organización.

## No incluido en este ADR

- Elección de hosting/on-prem vs cloud; se decide por datos/complejidad.
- Detalle de autenticación OIDC/OAuth2 vs JWT interno; se especifica en contratos/seguridad.
- Protocolo de OTA A/B y criptografía: ver `CRYPTO_SPEC.md`.
