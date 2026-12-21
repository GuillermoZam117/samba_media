# Resumen para desarrollador — Plataforma de pantallas/dispositivos y kiosco

Documento resumen para dar contexto a un dev. Los detalles están en los otros `docs/`:
`PROJECT_ARCHITECTURE.md`, `ALGORITHM.md`, `ARCHITECTURE.md`, `PM_PLAN.md`,
`TECH_LEAD.md`, `OS_SUPPORT.md`, `OS_AGENT_ARCHITECTURE.md`,
`OPTIMIZATION_PROFILES.md`.

> **Regla de entrega obligatoria:** ningún sprint se cierra ni se pasa al siguiente sin el
> Sprint Gate aprobado (backlog, sprint plan, user stories, tasks, DoR, DoD, smoke/unit/
> integration/e2e y UAT firmada). Ver `AGENTS.md`, `docs/delivery/README.md` y
> `docs/delivery/SPRINT_GATE_CHECKLIST.md`.

## 1. Qué es el proyecto

Plataforma para administrar pantallas y dispositivos de negocio (signage/digital menu):
contenido configurable por pantalla/dispositivo, player en modo kiosco, agente de sistema
operativo, optimizaciones por perfil, orquestación del kiosco satélite de SambaPOS y
sincronización opcional con Shopify.

Es multi-tenant: cliente -> proyecto/instalacion -> sitio -> dispositivo/pantalla. El
control es central; la ejecución ocurre en el dispositivo mediante un agente. No se
reemplaza SambaPOS ni Shopify; se integran por APIs/eventos.

## 2. Problema y objetivo

- Hoy no hay una vista unificada para contenido, publicación, estado de pantallas,
  dispositivos, optimizaciones y el kiosco de SambaPOS.
- Objetivo: centralizar configuración y operación, reducir trabajo manual, permitir
  publicación controlada y rollback, monitorear dispositivos, ejecutar comandos seguros,
  aplicar optimizaciones y orquestar el kiosco satélite.
- beneficio: menor dependencia de visitas técnicas, mejor consistencia por pantalla y
  operación más predecible.

## 3. Alcance

Incluido:
- multi-tenant, usuarios/roles, auditoría;
- perfiles de contenido con herencia/overrides por pantalla/dispositivo;
- player en kiosco con modos URL, slides y mixto; imágenes/vídeo/URL como slides;
- agente OS para Windows/Ubuntu, heartbeat, comandos, configuración, optimización,
  actualización/rollback;
- orquestación del kiosco satélite de SambaPOS (despliegue, configuración, estado,
  diagnóstico; no duplicar menú ni procesar pagos);
- sincronización opcional con Shopify;
- observabilidad, backups, despliegue por fases.

No incluido en la primera version:
- reemplazar SambaPOS o procesar pagos;
- HelpDesk completo/gestión de activos;
- RDP/SSH publicados a Internet;
- diseño grafico de menus (se usan diseños existentes);
- C++ como backend general (solo recortes técnicos específicos);
- soporte nativo de todos los OS/equipos posibles.

## 4. Usuarios y casos de uso

- Administrador multi-tenant, operador de pantallas, TI/infraestructura, desarrollador,
  proveedores (SambaPOS, Shopify, hosting/CDN).
- Crear/editar tenants y dispositivos; configurar perfiles; publicar contenido;
  monitorear estado; enviar comandos; aplicar optimizaciones; desplegar/actualizar
  kiosco; sincronizar Shopify opcional; revisar auditoría.

## 5. Arquitectura recomendada

Vista logica:

```text
Operadores
   | HTTPS
Web Admin (multi-tenant)
   | HTTPS
API Central
   |        |         \
   |        |          \--> Cola/Outbox de comandos/eventos
   |        |                 |
   |        |                 v
   |        |            Agentes OS (salida HTTPS)
   |        |                 |
   |        |                 v
   |        |            Dispositivo / Player
   |        |
   |        +-> Object Storage/CDN (contenido, medios, artefactos)
   |        +-> Conector Kiosco SambaPOS
   |        +-> Conector Shopify (opcional)
   |
   +-> Observabilidad (logs, metricas, alertas, auditoria)

Soporte: VPN/ZTNA -> RDP/SSH just-in-time (no publico)
```

Capas/componentes:
- **Plano de control:** Web Admin + API Central + PostgreSQL + cola/outbox + auth.
- **Plano de contenido:** Object Storage/CDN + servicio/manifiesto + conectores.
- **Borde:** instalador/bootstrap + agente OS + player.
- **Soporte/operacion:** VPN/ZTNA, RDP/SSH JIT, observabilidad/auditoria.

Decisiones clave:
1. Agent-first: el agente hace salida saliente HTTPS; no se abren puertos de entrada.
2. El central orquesta; el agente ejecuta. No es un backend completo en cada equipo.
3. Contenido en el admin; Shopify opcional; perfiles por pantalla/dispositivo.
4. Player navegador en kiosco por defecto; nativo solo si se necesita control fino.
5. Modos de contenido: URL, slides y mixto; imagenes/videos/URL como slides.
6. Agente y player separados/procesos independientes para aislar reinicios/actualizaciones.
7. Optimizacion curada y reversible, no "cleaners" genericos.
8. SO: Windows 11 preferido; Windows 10 con ESU/aislado si es unavoidable; 8.1
   excepcional. Linux Lubuntu/Mint con escritorio ligero + agente; headless solo para
   servidor de contenido si se necesita.
9. Stack neutro al lenguaje: C#/ASP.NET Core, Go, Node/TypeScript o Python/FastAPI
   según equipo/operación; frontend React/TypeScript o Blazor. C++ no para backend general.

## 6. Modelo de datos (resumen)

Entidades: clientes, proyectos, sitios, dispositivos/pantallas, usuarios/roles/permisos,
perfiles de contenido/overrides, versiones/playlists/items/medios, comandos/resultados,
perfiles/acciones/ejecuciones de optimizacion, auditoria, sincronizacion, despliegues
de kiosco, actualizaciones de agente.

Regla: configuracion efectiva por jerarquia (cliente/proyecto/sitio/pantalla/dispositivo)
con overrides; contenido versionado con manifiesto/hash; el dispositivo cachea el paquete
y reporta version. Comandos idempotentes y auditados.

## 7. Algoritmos clave

- Resolucion de contenido: jerarquia -> fusion (escalares override, listas reemplazar o
  merge según semántica) -> seleccion -> validar manifiesto/hash -> descargar -> reemplazar
  cache atomicamente o mantener ultima version valida.
- Reproduccion: estados IDLE/LOADING/PLAYING/TRANSITION/ERROR/FALLBACK; playlist, duraciones,
  programacion, transiciones, overlay; fallback si falla carga.
- Heartbeat/estado: online/stale/offline con umbrales e histérico.
- Comandos: CREATED -> VALIDATED -> SIGNED -> QUEUED -> DISPATCHED -> ACKED -> RUNNING ->
  SUCCEEDED/FAILED -> VERIFIED; idempotencia, reintentos, TTL, auditoria.
- Publicacion/rollout: borrador -> revision -> publicacion -> grupos -> piloto -> escalonado
  -> verificacion -> pausa/rollback.
- Optimizacion: perfil -> preview/impacto -> aprobacion si aplica -> dry-run/aplicar ->
  verificar -> rollback; sin deshabilitar seguridad/componentes criticos.
- Shopify: obtener/mapeo/diff -> publicar en perfiles seleccionados -> respetar overrides
  manuales -> registrar conflictos.
- Kiosco SambaPOS: desplegar/actualizar artefacto -> configurar -> salud/version ->
  diagnosticar -> rollback.
- Offline: player conserva ultima version valida; comandos encolados; watchdog/reinicio.

## 8. Sistemas operativos y dispositivos

- Windows 11 cuando el hardware lo permita (TPM 2.0, Secure Boot, CPU soportada).
  Windows 10 salió de soporte estándar (oct 2025; posibles ESU). Windows 8.1 terminó
  soporte en ene 2023; excepcional y con plan de salida. Validar compatibilidad antes
  de prometer actualizacion a Windows 11.
- Linux ligero con escritorio: Lubuntu (LXQt), Xubuntu (XFCE), Linux Mint Xfce, Debian
  + XFCE/LXQt. Ubuntu Server solo si se quiere minima/automatizacion. ChromeOS Flex para
  hardware antiguo si es compatible. Hardware de signage si se compra equipo nuevo.
- Requisitos: CPU 64 bits, 2 GB RAM minimo/4 GB recomendado, SSD, red estable y
  decodificacion de video por hardware para video. 1080p facil; 4K/multi-salida depende
  de GPU/CPU. Ojo: equipos de 32 bits pueden no soportar navegadores modernos.
- Multimonitor: un PC con 3 salidas es punto de fallo unico para las 3; mapear cada
  salida como unidad logica y preferir un player/instancia por pantalla. Si es uno de 3
  equipos el que cae, el panel muestra offline y aplica fallback/redundancia si es critico.
- Headless: complicado para el player; no es la opcion principal. Solo servidor central
  de contenido si se necesita; el player necesita salida/display.

## 9. Optimizacion

Perfiles por dispositivo/grupo/tipo de uso: servicios/tareas no necesarias, apps basura
de lista permitida, autostart, energia/pantalla (signage siempre encendido vs laptop),
swap/zram/pagefile, límites de recursos del player, limpieza de caches/logs con retención,
politicas de actualizacion.

Flujo: preview/impacto -> elegibilidad -> dry-run -> aprobacion si aplica -> aplicar ->
verificar metricas -> rollback si empeora. No deshabilitar antivirus/actualizaciones
criticas ni componentes requeridos. RAM: reducir carga en segundo plano, player ligero,
limitar pestanas/procesos, ajustar swap/zram/pagefile, monitorear fugas y reiniciar por
umbral; no existen "limpiadores de RAM" magicos. Laptop: energia/suspension/bateria/terma;
signage: evitar suspensión no deseada y cuidar térmica.

## 10. Seguridad

TLS; OIDC/OAuth2 o JWT + MFA; RBAC por tenant/recurso; tokens de dispositivo con
rotacion/revocacion; comandos/paquetes firmados; allowlist y matriz de privilegios;
acciones destructivas con aprobacion; auditoria; secretos en gestor; segmentacion de red;
RDP/SSH solo por VPN/ZTNA/JIT; actualizaciones firmadas y rollback; proteccion de canal
de distribucion; backups/restore.

## 11. Despliegue y operacion

- Entornos dev/staging/piloto/prod; CI/CD; migraciones versionadas; backup/restore probado.
- API/web en contenedores o servicios; PostgreSQL según escala; CDN para medios; cola
  respaldada.
- Agentes por OS con instalador/servicio/paquete; autoactualizacion firmada y rollback.
- Player en kiosco/autoarranque/watchdog; monitoreo/alertas; ventanas de mantenimiento.
- Módulo/script de acceso remoto (Tailscale + SSH + RDP/RustDesk/VNC/xrdp) aprovisionado,
  restringido a Tailscale e independiente del player; si falla, la pantalla sigue operando.
- Piloto 2-3 equipos mixtos (Windows 11, Windows 10 si aplica, 8.1 excepcional, Linux
  Lubuntu/Mint) y multi-salida; escalar por grupos.

## 12. Fases

Orden realista: agente mínimo primero; sin él no se publica contenido ni se controla el player.

1. Fundacion + Agente Mínimo MVP: multi-tenant, auth/roles, enrolamiento, heartbeat, metricas
   basicas, `screenshot`/`reboot`, modulo de acceso remoto aprovisionado/verificado; piloto 1-2 equipos.
2. Contenido/player: perfiles/overrides, editor/import, publicacion/rollout/rollback, modos
   URL/slides/mixto, imagenes como slides, cache/fallback; gate de version minima; piloto 2-3 equipos.
3. Kiosco SambaPOS: despliegue/configuracion/estado/diagnostico/rollback.
4. Optimizacion avanzada y expansion: perfiles con dry-run/verificacion/rollback, Shopify opcional,
   mas dispositivos/sitios, observabilidad y operacion.

Ver `V1_COMMAND_CATALOG_AND_ENROLLMENT.md` y `UNATTENDED_BOOTSTRAP_REMOTE_ACCESS.md`.

## 13. Observaciones/pendientes para validar

- Kiosco: verificar modal de versiones frio/caliente (porciones vs order tags) y
  configuracion/impresion de ticket; no dar por hecho que ya funciona en todos los casos.
- samba_customerdisplay puede estar deprecado; usarlo como referencia, no como base.
- ADR de stack y contratos (/v1, DDL, OpenAPI) antes de codificar; ver `docs/README.md`.
- Confirmar volumen de dispositivos/clientes/sitios, versiones de OS/navegador, red/DNS/IP,
  politica de RDP/SSH y modos de contenido.
- Definir catálogo de comandos y matriz de privilegios/impacto/auditoria; corregir bugs
  conocidos de ALGORITHM.md y unificar estados.
