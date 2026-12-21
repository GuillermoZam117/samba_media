# Direcciones y arquitectura

## 1. Objetivo

Definir la arquitectura lógica y las direcciones/redes de un administrador central de pantallas y dispositivos, que integre:

- contenido configurable por pantalla/dispositivo;
- player en modo kiosco;
- agente de OS para Windows y Ubuntu;
- orquestación del kiosco satélite de SambaPOS;
- sincronización opcional con Shopify.

El administrador no reemplaza SambaPOS ni Shopify; los orquesta por interfaces.

## 2. Diagrama lógico

```text
Operadores/Administradores
        | HTTPS
        v
   Web Admin (multi-tenant)
        | HTTPS
        v
   API Central
   |        |         \
   |        |          \--> Cola de comandos
   |        |                 |
   |        |                 v
   |        |            Agentes OS (salida HTTPS)
   |        |                 |
   |        |                 v
   |        |            Dispositivos / Player
   |        |
   |        \--> Object Storage / CDN (contenido y medios)
   |                     ^
   |                     |
   +--> Conector Kiosco SambaPOS
   +--> Conector Shopify (opcional)
```

El agente establece salida saliente hacia la API/CMS. No se requieren puertos de entrada en los dispositivos.

## 3. Componentes

- **Web Admin:** panel multi-tenant, usuarios/roles, clientes/proyectos/sitios, dispositivos/pantallas, perfiles de contenido, publicación/rollout, comandos, monitoreo y auditoría.
- **API Central:** autenticación, autorización, reglas de multi-tenancy, resolución de contenido, encolado de comandos, sincronizaciones e integraciones.
- **Base de datos:** PostgreSQL (recomendado) para tenants, dispositivos, contenido, comandos y auditoría.
- **Almacenamiento de objetos/CDN:** imágenes, vídeos y paquetes de contenido; versionado y caché.
- **Cola de comandos:** cola respaldada en BD o Redis; idempotencia y reintentos.
- **Agente OS:** servicio en Windows (servicio programado) y systemd en Ubuntu; heartbeat, polling de comandos, ejecución, métricas, actualizaciones/rollback y diagnóstico. Comunicación saliente HTTPS.
- **Player:** navegador en modo kiosco (Edge/Chrome) o player ligero; carga el contenido/resolución asignada, reproduce y reporta estado.
- **Conector Kiosco SambaPOS:** consulta/despliegue/configuración de la app satélite; no duplica el menú ni procesa pagos.
- **Conector Shopify (opcional):** import/sync de catálogo, precios y medios; mapeo y publicación selectiva.
- **Observabilidad:** logs, métricas, alertas, auditoría y trazas.

## 4. Modelo de datos

Entidades principales:

- `Client` (tenant).
- `Project` / instalación.
- `Site` / ubicación.
- `Device` / `Screen`: hardware, SO, resolución, agente, estado, última conexión.
- `User`, `Role`, `Membership`: acceso por cliente/proyecto.
- `ContentProfile`: perfil de contenido con herencia y overrides.
- `ContentVersion` / `Playlist` / `ContentItem` / `Media`: contenido versionado.
- `Command` / `CommandResult`: comandos y resultados.
- `AuditLog`: acciones y cambios.
- `SyncState`: estado de sincronización Shopify.
- `KioskDeployment`: versión/artifact/configuración del kiosco satélite.

Relación: `Client 1..* Project 1..* Site 1..* Device`; un dispositivo tiene un perfil
efectivo (`Device 1..1 ContentProfile`) y los perfiles pueden heredar de un padre
(`ContentProfile 0..1 ContentProfile`). La resolución efectiva se calcula por jerarquía y
overrides; no se asocia un dispositivo a múltiples perfiles como si fueran independientes.

La configuración por pantalla/dispositivo debe permitir:

- herencia desde cliente/proyecto/sitio;
- override explícito de escalares y listas;
- definición de comportamiento de listas (reemplazar o fusionar);
- fallback a perfil por defecto;
- publicación por grupos y rollback.

## 5. Direcciones y red

> Los valores son sugerencias/placeholders. Confirmar DNS, IPs y puertos reales con la infraestructura del cliente.

| Elemento | Sugerencia | Notas |
|---|---|---|
| Panel admin | `https://admin.sambasoftmx.com` | TLS, MFA para admins; confirmar dominio real |
| API | `https://api.sambasoftmx.com` | TLS, rate limit; confirmar dominio real |
| CMS/media | `https://cms.sambasoftmx.com` o CDN | Caché y versionado; confirmar dominio real |
| Agente OS | salida HTTPS 443 a API/CMS | Sin puerto de entrada |
| Kiosco SambaPOS | `https://<host-sambapos>/api/kiosk` o middleware | Según despliegue actual |
| Shopify | HTTPS API/webhooks | Solo si se usa sync |
| Red de sitios | ejemplo `10.20.0.0/16` por sitio | Reservar rangos para dispositivos |
| Dispositivos | ejemplo `10.20.x.x` | No usar rangos de administración |
| NTP | servidor interno/UTC | Hora consistente para comandos y logs |
| DNS | nombres internos y públicos | Evitar IPs fijas donde sea posible |
| RDP/SSH | solo por VPN/ZTNA o jump host | No exponer a Internet; MFA/claves |

Consideraciones:

- El agente debe poder trabajar con proxy saliente si la red lo exige.
- Los comandos sensibles requieren aprobación o política por rol.
- RDP/SSH son canales de soporte, no funciones de signage; usar VPN/ZTNA, cuentas restringidas y auditoría.
- Definir direcciones de servicio, bases de datos y almacenamiento aparte de la red de dispositivos.
- Documentar cambio de DNS/IP y procedimiento de emergencia.

## 6. Despliegue

- Opción on-premise o nube, según requerimientos de datos y conectividad.
- API y web admin en contenedores o servicios; base de datos con backups y restore probado.
- CDN para medios grandes; compresión y caché estratificada.
- Agentes instalados por OS con instalador/despliegue automático y autoactualización/rollback.
- Player configurado en modo kiosco, autoarranque, bloqueo de sesión y reinicio automático.
- Ventanas de mantenimiento y políticas de actualización por grupo.

## 7. Seguridad

- TLS en todas las comunicaciones.
- Autenticación de usuarios con MFA; autorización por rol y tenant.
- Tokens de dispositivo con expiración, rotación y revocación; no usar larga duración sin rotación. Para operación larga, usar refresh/rotación y revocación por dispositivo.
- Comandos firmados e idempotentes; validación de parámetros.
- Mínimo privilegio en agentes y cuentas de servicio.
- Secretos en gestor de secretos, no en el frontend ni en repositorios.
- Segmentación de red; RDP/SSH solo por VPN/ZTNA.
- Auditoría conservada para revisión.
- Parcheo y gestión de vulnerabilidades.

## 8. Operación y observabilidad

Métricas clave:

- dispositivos online/stale/offline;
- éxito y latencia de comandos;
- publicaciones/rollout y rollback;
- sincronización Shopify;
- versión de agente/player/kiosco;
- uso de CPU/memoria/disco (según agente).

Alertas por caída prolongada, fallos repetidos, desincronización de versión y errores de despliegue. Logs estructurados con `device_id`, `command_id` y `version`.

## 9. Decisiones y alternativas

- **Contenido:** admin como fuente; Shopify opcional. Alternativa: Shopify como fuente única. Se recomienda admin para control por pantalla y overrides.
- **Player:** navegador en kiosco vs player nativo. El navegador es más simple y compatible; el nativo ofrece más control si se necesita.
- **Agente:** agente ligero vs gestor agentless. El agente permite comandos y métricas; agentless depende de SSH/RDP y es más riesgoso.
- **Comandos:** cola con polling vs push. El polling es más simple y robusto offline; push puede agregarse.
- **RDP/SSH:** no como función principal; por VPN/agente para soporte puntual.
- **SO:** Windows 11 preferido; Windows 10 con ESU/aislado si es unavoidable; 8.1 solo excepcional. Linux ligero: Ubuntu Server LTS + LXQt + Chromium kiosk; Debian mínimo para más control; ChromeOS Flex para hardware antiguo. Detalle en `OS_SUPPORT.md`.

## 10. Riesgos y abiertos

- Disponibilidad de red/Internet en las pantallas.
- Variabilidad de Windows/Ubuntu y navegadores; Windows 10/8.1 fuera de soporte estándar.
- Credenciales y privilegios para instalación/actualización.
- Definir cuántas variantes de contenido por pantalla.
- Confirmar direcciones DNS/IP y puertos reales.
- Definir política de RDP/SSH y soporte remoto.

## 11. SO y dispositivos

Resumen operativo; detalle en `OS_SUPPORT.md`.

- Windows 11 cuando el hardware sea compatible; Windows 10 con ESU/aislado si es unavoidable; 8.1 solo excepcional y con plan de salida.
- Linux ligero: Ubuntu Server LTS + LXQt + Chromium kiosk para PCs existentes; Debian mínimo para más control; ChromeOS Flex para hardware muy antiguo; hardware de signage si se compra equipo nuevo.
- Requisitos: CPU 64 bits, 2–4 GB RAM, SSD, decodificación de vídeo por hardware; revisar limitaciones de 32 bits.
- Gestión: agente primero (heartbeat, comandos, estado, actualización/rollback); Ansible/Intune/WSUS para parcheos según SO; SSH/RDP solo por VPN/ZTNA para soporte.
- Piloto con 2–3 equipos mixtos antes de escalar.
