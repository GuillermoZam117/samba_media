# Arquitectura consolidada del proyecto

## 1. Alcencia y objetivos

Plataforma para administrar pantallas y dispositivos de negocio (signage/digital menu), con contenido configurable por pantalla/dispositivo, player en kiosco, agente de SO para Windows/Ubuntu, optimizaciones por perfil, orquestación del kiosco satélite de SambaPOS y sincronización opcional con Shopify.

Principios: multi-tenant desde el modelo, control central con agentes en el borde, comunicación saliente, contratos versionados, planes separados (control/contenido/soporte), seguridad y operación desde el inicio.

## 2. Vista lógica

```text
Operadores/Administradores
        | HTTPS
        v
   Web Admin (multi-tenant)
        | HTTPS
        v
   API Central
   |        |         \
   |        |          \--> Cola/Outbox de comandos y eventos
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
   +-> Observabilidad (logs, métricas, alertas, auditoría)

Soporte: VPN/ZTNA -> RDP/SSH just-in-time (no público)
```

## 3. Componentes y responsabilidades

- **Web Admin:** panel multi-tenant; clientes/proyectos/sitios/dispositivos/pantallas; perfiles de contenido; editor/importación; publicación/rollout/rollback; comandos; perfiles de optimización; kiosco SambaPOS; sincronización Shopify; reportes; auditoría; usuarios/roles.
- **API Central:** autenticación/autorización (OIDC/OAuth2 o JWT + RBAC/MFA), tenants, inventario, resolución de contenido, encolado de comandos, sincronizaciones, integraciones y auditoría. API versionada.
- **Base de datos:** PostgreSQL para transaccionalidad, tenants, dispositivos, contenido, comandos, auditoría y estado de sincronización.
- **Cola/Outbox:** comandos y eventos con idempotencia, reintentos y orden por dispositivo; BD respaldada para simplicidad, Redis si se necesita alto rendimiento.
- **Object Storage/CDN:** medios, paquetes de contenido, artefactos; versionado, caché por versión/perfil, URLs firmadas cuando aplique.
- **Servicio de contenido/manifiesto:** resuelve perfiles por jerarquía, construye paquetes, calcula hash/versión y sirve al player. Puede integrarse con la API central o ser un servicio separado.
- **Conectores:** Kiosco SambaPOS (despliegue/configuración/estado/diagnóstico; no duplicar menú ni pagos) y Shopify (opcional: catálogo/precios/medios, mapeo, diff, publicación selectiva).
- **Agente OS:** instalador/bootstrap, servicio (Windows service/systemd), heartbeat, polling/ejecución de comandos, configuración local, optimizaciones, actualización/rollback, telemetría y auditoría.
- **Acceso remoto integrado:** módulo/script en el borde para aprovisionar/configurar Tailscale, SSH y RDP/RustDesk/VNC/xrdp sobre Tailscale, independiente del player, con auditoría y credenciales aprovisionadas.
- **Player:** navegador en kiosco o player ligero; modos URL, slides y mixto; imágenes/vídeo/URL como slides; transiciones, caché, watchdog y reporte de diapositiva actual.
- **Optimización:** perfiles tipados (servicios, apps basura permitida, autostart, energía/pantalla, memoria/disco, actualizaciones) con dry-run/impacto, aprobación cuando aplique, verificación y rollback.
- **Observabilidad:** logs estructurados, métricas, trazas, alertas, auditoría; estado de dispositivos, comandos, publicaciones, sincronizaciones y versiones.
- **Soporte remoto:** acceso por overlay Tailscale (IP 100.x.y.z) para SSH/RDP/RustDesk, desatendido y auditado; nunca por puertos públicos. HelpDesk de tickets no está en alcance.

## 4. Flujos principales

- **Enrolamiento:** instalador/bootstrap -> token/código -> agente/player -> perfil asignado -> paquete de contenido -> reproducción. El agente reporta heartbeat y estado.
- **Publicación de contenido:** crear versión -> vista previa/impacto -> aprobar -> rollout por grupos -> dispositivos descargan/verifican -> reporte -> pausar/rollback si falla.
- **Comando:** crear/validar/firmar -> encolar -> agente polling -> ejecutar con privilegio/política -> reportar -> verificar -> rollback si aplica.
- **Optimización:** perfil -> preview/impacto -> aprobación si aplica -> dry-run/aplicar -> verificar métricas -> rollback si empeora.
- **Kiosco SambaPOS:** desplegar/actualizar artefacto -> configurar entidad/departamento/ticket/impresión/terminal -> salud/versión -> diagnóstico -> rollback.
- **Shopify (opcional):** obtener/mapeo/diff -> publicar en perfiles seleccionados -> respetar overrides manuales -> registrar ejecución/conflictos.
- **Offline/fallback:** player conserva última versión válida; comandos se encolan; alerta por caída; no duplicar efectos.

## 5. Modelo de datos

Entidades: `clients`, `projects`, `sites`, `devices`, `screens` (o dispositivo con tipo), `users`, `roles`, `permissions`, `memberships`; `content_profiles`, `profile_overrides`, `content_versions`, `playlists`, `playlist_items`, `content_items`, `media`; `commands`, `command_targets`, `command_results`, `command_executions`, `command_locks`; `device_desired_states` (target state firmado), `device_deployments` (slots active/previous), `device_update_locks`; `optimization_profiles`, `optimization_actions`, `optimization_runs`; `audit_logs`; `sync_states`, `sync_runs`; `kiosk_deployments`; `agent_updates`, `agent_update_targets`.

El ciclo del agente (target-state, reconciliación, locks, self-update/rollback, API local) está detallado en `OS_AGENT_ARCHITECTURE.md` §4.1; el algoritmo en `ALGORITHM.md` §11 y los contratos en `openapi/v1.yaml` / `db/schema.postgres.sql`.

Reglas: configuración efectiva por jerarquía (cliente/proyecto/sitio/pantalla/dispositivo) con overrides; contenido versionado con manifiesto/hash; comandos idempotentes y auditados; dispositivo cachea paquete y reporta versión; no copiar todo el contenido a cada dispositivo.

### 5.1 Alcance de control y modelo de acceso (consola central y por cliente)

La consola es **una plataforma central multi-tenant**, con dos niveles de alcance que comparten
API, modelo de datos y auditoría:

- **Consola central / plataforma (superadmin):** ve y controla toda la flota (todos los
  clientes/proyectos/sitios/dispositivos), gestiona tenants, configuración global, versiones,
  plantillas y auditoría global. Puede cambiar de contexto (cliente/proyecto/sitio) de forma
  explícita y auditada; no es un bypass silencioso de RLS.
- **Consola por cliente (tenant):** usuarios del cliente ven y operan solo sus proyectos, sitios,
  pantallas y dispositivos. Pueden gestionar contenido, publicación/rollout, estado y comandos
  permitidos de sus propios dispositivos directamente desde su consola, sin ver otros clientes.

Reglas del modelo:

1. **Jerarquía y pertenencia:** `clients -> projects -> sites -> devices/screens` (más
   `device_groups`/tags). Todo recurso pertenece a un tenant (`client_id`) y se filtra también por
   proyecto/sitio/recurso.
2. **Aislamiento en BD:** RLS en PostgreSQL por tenant (`app.current_tenant_id`/`org_id`) con rol
   de aplicación no-superuser y pruebas de aislamiento; el worker con privilegios amplios se
   reserva para tareas internas acotadas. La autorización por recurso (proyecto/sitio/dispositivo)
   se valida además en la capa de aplicación.
3. **Roles/memberships:** superadmin de plataforma; admin de cliente; admin de proyecto/sitio;
   operador de pantalla; técnico de dispositivo; auditor (solo lectura). Un usuario puede tener
   memberships en varios ámbitos y se resuelve el conjunto de permisos efectivo (mínimo privilegio).
4. **Control directo por pantalla/dispositivo:** desde el detalle del dispositivo, un usuario con
   permiso puede ver estado/heartbeat/versión/contenido actual, enviar comandos de la allowlist
   (`screenshot`, `reboot`, `restart_player`, `refresh_content`, diagnóstico, etc.), ver
   resultados y auditoría. Las acciones destructivas o masivas requieren permiso específico y
   aprobación/PIN según la matriz de privilegios; los comandos son firmados, idempotentes, con TTL
   y auditados por usuario/tenant/dispositivo.
5. **Acciones masivas:** por cliente, proyecto, sitio, grupo o tag; se expanden a targets por
   dispositivo con el mismo pipeline de comandos firmados y reporte por dispositivo (nunca shell
   broadcast).
6. **Tokens de dispositivo:** un token de agente/player solo identifica y autoriza a su propio
   dispositivo; no puede consultar ni operar otros recursos del tenant.
7. **UI:** selector de contexto (cliente/proyecto/sitio) para usuarios con varios ámbitos; vista de
   flota global solo para plataforma; vistas de detalle de dispositivo y consola de comandos
   disponibles tanto en consola central como en consola de cliente según permisos.
8. **Auditoría:** toda acción registra actor, tenant, alcance, recurso, comando/resultado y origen;
   visible para el cliente en su ámbito y para plataforma de forma global.

## 6. Interfaces y contratos

- **API central:** auth, tenants, dispositivos, pantallas, perfiles/contenido, publicación/rollout, comandos, optimización, kiosco, sync, reportes, auditoría. Versionada (`/v1`), paginación/filtros, errores estructurados. **Gate de versión:** el manifiesto de contenido incluye `min_agent_version`/`min_player_version`; la API no publica/enruta a dispositivos incompatibles.
- **Agente:** enroll/token, heartbeat, comando pendiente, ejecución, resultado, actualización/rollback, telemetría. Comandos firmados, idempotentes, TTL, allowlist y matriz de privilegios.
- **Player:** paquete de contenido o URL/playlist; modes URL/slides/mixto; heartbeats/diapositiva actual; reinicio/watchdog; caché/fallback. Control local desde el agente, no debugger/teclado remoto.
- **Kiosco SambaPOS:** endpoints/middleware existentes para despliegue, configuración, estado y diagnóstico; no duplicar menú ni procesar pagos.
- **Shopify:** API/webhooks opcional; paginación/límites de tasa; mapeo/diff/publicación selectiva; conflictos y overrides manuales.
- **Seguridad/identidad:** TLS, OIDC/OAuth2 o JWT + MFA, RBAC por tenant/recurso, tokens de dispositivo con rotación/revocación, secretos en gestor, comandos firmados, auditoría, RDP/SSH solo por VPN/ZTNA.

## 7. Despliegue y operación

- Entornos dev/staging/piloto/prod; CI/CD; migraciones versionadas; backup/restore probado; DR.
- API/web en contenedores o servicios; PostgreSQL administrado o replicado según escala; CDN para medios; cola respaldada.
- Agentes por OS (instalador/servicio/paquete) con autoactualización firmada y rollback; player configurado en kiosco/autoarranque/watchdog.
- Piloto con 2–3 equipos mixtos (Windows 11, Windows 10 si aplica, 8.1 excepcional, Linux Lubuntu/Mint) y múltiples salidas; escalar por grupos.
- Ventanas de mantenimiento; políticas de actualización; monitoreo/alertas; revisión de drift.
- Soporte: VPN/ZTNA, JIT, MFA, auditoría; RDP/SSH no expuestos a Internet.

## 8. Decisiones y alternativas

1. **Control central + agentes en el borde** vs agentless por SSH/RDP. Recomendado: agent-first, salida saliente; agentless solo soporte puntual.
2. **Contenido en el admin** vs Shopify como fuente única. Recomendado: admin como centro; Shopify opcional; perfiles por pantalla/dispositivo con overrides.
3. **Player navegador kiosco** vs player nativo. Recomendado: navegador para simplicidad/compatibilidad; nativo si se necesita control fino/vídeo/DRM.
4. **Modo URL, slides o mixto.** Recomendado: perfil configurable; slides para imágenes/vídeo, URL para contenido dinámico; mixto según necesidad.
5. **Agente y player separados** vs todo en un proceso. Recomendado: separados para aislar reinicios/actualizaciones; agente controla player localmente.
6. **Stack:** arquitectura neutral al lenguaje. Opciones: C#/ASP.NET Core (equipo .NET/Windows), Go (servicios/agente/binario), Node/TypeScript o Python/FastAPI (equipo/ritmo). Frontend React/TypeScript o Blazor. C++ no para backend general; solo recortes específicos. Elegir por equipo/operación.
7. **Optimización:** perfiles curados vs “cleaners” genéricos. Recomendado: curado, medible, dry-run/aprobación/verificación/rollback; no deshabilitar seguridad/actualizaciones.
8. **Soporte remoto:** agente para operación; SSH/RDP por VPN para soporte. No exponer puertos.
9. **SO:** Windows 11 preferido; Windows 10 con ESU/aislado si es unavoidable; 8.1 excepcional. Linux Lubuntu/Mint con escritorio ligero + agente; headless solo servidor de contenido si se necesita.

## 9. Seguridad y resiliencia

- TLS en todas las comunicaciones; MFA para admins; RBAC; tokens de dispositivo; secretos seguros.
- Comandos/paquetes firmados; allowlist y matriz de privilegios; acciones destructivas con aprobación; auditoría completa.
- Segmentación de red; agente saliente; RDP/SSH por VPN/ZTNA/JIT; sin exposición pública.
- Actualizaciones firmadas, rollback, verificaciones de integridad; protección de canal de distribución.
- Disponibilidad: fallback local, reintentos, colas, salud por componente; backups/restore; monitoreo/alertas.
- Supuestos de amenaza: compromiso de un dispositivo/token, error humano, caída de red/CMS, dependencia de proveedores.

## 10. Fases y entregables

Orden realista: agente mínimo primero; sin él no se puede publicar contenido ni controlar
un player real.

1. **Fundación + Agente Mínimo MVP:** multi-tenant, auth/roles, enrolamiento con código/token
   de un solo uso, registro de dispositivos, heartbeat, métricas básicas y comandos
   `screenshot`/`reboot` con política/privilegios/auditoría. Incluye el módulo/script de
   acceso remoto (Tailscale + SSH + RDP/RustDesk) aprovisionado y verificado. Piloto en 1–2 equipos.
2. **Contenido + Player Kiosco:** perfiles/overrides, editor/importación, modos URL/slides/
   mixto, imágenes/vídeo/URL como slides, caché atómica y fallback offline. Gate de versión
   mínima de agente/player; despliegue en 2–3 equipos piloto. Validar que el player no
   dependa del acceso remoto para reproducir contenido.
3. **Kiosco SambaPOS:** despliegue/configuración/estado/diagnóstico/rollback; integración
   al panel.
4. **Optimización avanzada y Expansión:** perfiles con dry-run/aprobación/verificación/
   rollback, Shopify opcional, más dispositivos/clientes/sitios, observabilidad y operación.

Cada fase con criterios de aceptación y piloto antes de escalar. Ver
`V1_COMMAND_CATALOG_AND_ENROLLMENT.md` para el catálogo exacto y el flujo de enrolamiento.

## 12. Acceso remoto integrado (RDP/SSH/RustDesk sobre Tailscale)

- **Alcance:** aprovisionamiento automatizado de usuario de soporte, Tailscale, SSH y acceso
  gráfico desatendido (RDP/RDP Wrapper en Windows; SSH/RustDesk/VNC/xrdp en Linux), restringido
  a la red privada de Tailscale. Nunca puertos públicos ni HelpDesk de tickets complejo.
- **Capas:** plano de control/operación (API, Web Admin, PostgreSQL + Outbox, Object Storage/CDN,
  conectores, observabilidad); borde (Agente OS, Player, orquestación kiosco SambaPOS y
  módulo/script de acceso remoto); soporte remoto sobre overlay Tailscale por IP `100.x.y.z`,
  con auditoría y credenciales.
- **Independencia del player:** si falla Tailscale/SSH/RDP/RustDesk, el player debe seguir
  reproduciendo contenido. El acceso remoto es una puerta de operación, no una dependencia
  de reproducción.
- **RDP Wrapper:** parche no soportado de `termsrv.dll`/`rdpwrap.ini`; Windows Update puede
  romperlo. Mantener SSH + Tailscale y RustDesk (o RDP nativo donde aplique) como alternativas.
- **Linux:** verificar entorno gráfico X11 si se usan RustDesk/VNC sobre pantalla activa;
  xrdp para RDP, con sesiones/configuración adecuadas y manejo de X11/Wayland.
- **Seguridad:** secretos por ejecución, tags/ACLs de Tailscale, claves SSH, NLA/RDP,
  auditoría y monitoreo; sin exposición pública.

## 11. Riesgos y abiertos

- Confirmar volumen de clientes/sitios/dispositivos, versiones de OS y navegadores.
- Direcciones DNS/IP, puertos, cortafuegos/proxy y conectividad por sitio.
- Elección de stack según equipo/operación; política de RDP/SSH y soporte.
- Modos de contenido y cantidad de variantes por pantalla; calidad/medidas de optimización.
- Dependencias de SambaPOS/Shopify y disponibilidad; compatibilidad de vídeo/codecs/decodificación.
- Riesgo de agente con mucho privilegio: mitigar con allowlist, aprobaciones, auditoría, actualización firmada y segmentación.
