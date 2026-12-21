# Plan de proyecto (PM)

## 1. Resumen

Construir un administrador central para pantallas y dispositivos de negocio (hamburgueserías, cafeterías y similares) que permita:

- configurar contenido y menús por pantalla/dispositivo;
- publicar contenido de forma escalonada;
- monitorear estado de pantallas y dispositivos;
- ejecutar comandos seguros (reinicio, configuración, actualizaciones, rollback);
- orquestar el kiosco satélite de SambaPOS;
- sincronizar opcionalmente contenido desde Shopify, sin que Shopify sea la fuente de verdad obligatoria.

El sistema es multi-tenant: cliente → proyecto → sitio → dispositivo/pantalla. Se entrega por fases; no es un único lanzamiento con todo.

## 2. Antecedentes y problema

- Las pantallas de negocio muestran menús en línea, con diseños y contenido que cambian por ubicación o dispositivo.
- Hoy no hay una sola vista para administrar contenido, publicación, estado de pantallas y dispositivos.
- El kiosco de SambaPOS es una app satélite para pedido/pago en tienda; su menú no debe duplicarse en el administrador de pantallas.
- Shopify puede aportar diseños/catálogo, pero no necesita ser la fuente única de contenido.
- La gestión a nivel de OS (reinicio, configuración, actualizaciones) requiere un agente o acceso remoto seguro.

## 3. Objetivo y propuesta de valor

Objetivo: centralizar la configuración y operación de pantallas/dispositivos, reduciendo trabajo manual, errores de despliegue y tiempo de respuesta.

Beneficios:

- contenido configurado por pantalla/dispositivo con herencia y overrides;
- publicación controlada y rollback;
- visibilidad de estado y comandos;
- menor dependencia de visitas técnicas;
- integración opcional con Shopify y orquestación del kiosco SambaPOS.

## 4. Alcance

### Incluido

- Plataforma multi-tenant con clientes, proyectos, sitios, dispositivos y pantallas.
- Editor de contenido y perfiles por pantalla/dispositivo, con herencia/overrides.
- Player en modo kiosco y caché/fallback.
- Publicación, rollout escalonado y rollback.
- Registro, heartbeat y monitoreo de dispositivos.
- Agente de OS para Windows 10/11 y Ubuntu en piloto; Windows 8.1 solo si es unavoidable. Incluye heartbeat, métricas básicas, reinicio, configuración básica y actualización/rollback.
- Linux ligero para digital media (Lubuntu/Xubuntu/Mint Xfce o alternativa según hardware) con agente y configuración por dispositivo.
- Aprovisionamiento y soporte remoto desatendido por bootstrapper/agente: usuario de soporte, Tailscale, SSH y acceso gráfico (RDP/RDP Wrapper en Windows; SSH/RustDesk/VNC/xrdp en Linux), restringido a la red privada de Tailscale. El acceso remoto operativo forma parte de la operación del sistema.
- Orquestación del kiosco SambaPOS: despliegue, configuración, estado y diagnóstico básico.
- Sincronización opcional con Shopify (catálogo/precios/medios) y mapeo a contenido.
- Auditoría y roles/permisos.

### No incluido en la primera versión

- Reemplazar SambaPOS o procesar pagos.
- HelpDesk completo, gestión de activos o mantenimiento preventivo.
- Abrir puertos públicos en el router/firewall hacia Internet; el acceso remoto se hace por Tailscale/núcleo privado, no por Internet público.
- Diseño gráfico de menús; se trabaja con diseños existentes (Shopify u otros).
- Soporte nativo para todos los OS/equipos posibles; se empieza con Windows 10/11 y Ubuntu, y 8.1 solo como excepción con plan de salida.
- Tratar Windows 10/8.1 como soportados indefinidamente; tienen fin de soporte y requieren plan de actualización, aislamiento o reemplazo.

## 5. Stakeholders y usuarios

- Patrocinador/operador del negocio.
- Administradores de multitenant (clientes/proyectos).
- Operadores de pantallas/dispositivos.
- Equipo de TI/infraestructura.
- Equipo de desarrollo.
- Proveedores: SambaPOS, Shopify, hosting/CDN, sistema operativo.
- Alojamiento/instalación de dispositivos.

Roles: superadmin, administrador de cliente/proyecto, operador de pantalla, técnico de dispositivo, auditor (solo lectura).

## 6. Casos de uso

1. Crear cliente/proyecto/sitio y registrar pantallas/dispositivos.
2. Configurar un perfil de contenido por defecto y sobrescrituras por pantalla/dispositivo.
3. Subir/importar contenido (imágenes, vídeos, menús, configuración).
4. Publicar contenido y hacer rollout por grupos.
5. Ver estado online/stale/offline y salud del dispositivo.
6. Enviar reinicio, reinicio de player, cambio de configuración o actualización.
7. Diagnosticar fallo y hacer rollback.
8. Conectar el kiosco SambaPOS y desplegar/actualizar la app satélite.
9. Sincronizar catálogo desde Shopify de forma opcional y publicar en pantallas seleccionadas.
10. Revisar auditoría y reportes.

## 7. Requisitos funcionales

- FR-01: multi-tenancy con aislación de datos y permisos.
- FR-02: CRUD de clientes, proyectos, sitios, dispositivos y pantallas.
- FR-03: perfiles de contenido con herencia y overrides por pantalla/dispositivo.
- FR-04: editor/importación de contenido y versionado.
- FR-05: publicación, vista previa, rollout escalonado y rollback.
- FR-06: player que consume el perfil resuelto y reproduce en kiosco, con caché/fallback.
- FR-07: heartbeat y estados online/stale/offline.
- FR-08: comandos remotos con aprobación/política, firma, idempotencia y auditoría.
- FR-09: agente OS para Windows/Ubuntu con heartbeat, métricas básicas y ejecución de comandos permitidos.
- FR-10: despliegue/configuración/estado/diagnóstico del kiosco SambaPOS.
- FR-11: sincronización opcional con Shopify y publicación selectiva.
- FR-12: reportes básicos (estado, publicaciones, comandos, sincronización).
- FR-13: auditoría de acciones y cambios.

## 8. Requisitos no funcionales

- NFR-01: seguridad (TLS, MFA, RBAC, tokens de dispositivo, comandos firmados, secretos).
- NFR-02: disponibilidad y tolerancia a fallos; fallback offline.
- NFR-03: rendimiento: resolución de contenido y heartbeat adecuados; comandos con tiempos esperados.
- NFR-04: escalabilidad a múltiples clientes/pantallas/dispositivos.
- NFR-05: mantenibilidad y observabilidad (logs, métricas, alertas).
- NFR-06: compatibilidad con Windows y Ubuntu principales y navegadores en kiosco.
- NFR-07: respaldo/restore de base de datos y contenido.
- NFR-08: usabilidad para operadores no técnicos.

## 9. Entregables y fases

Orden realista: primero el agente mínimo, porque sin él no se puede publicar contenido ni
controlar un player real. La API debe validar versiones mínimas de agente/player antes de
publicar/desplegar.

### Fase 1 — Fundación + Agente Mínimo MVP (1–2 semanas)

- Modelo multi-tenant, auth/roles, auditoría.
- Enrolamiento con código/token de un solo uso y TTL; registro de dispositivos/pantallas.
- Agente Windows/Ubuntu: heartbeat, métricas básicas, `screenshot` y `reboot`, con
  política de privilegios, idempotencia y auditoría.
- Panel base y conexión saliente; version mínima de agente.
- Piloto en 1–2 equipos de prueba.

### Fase 2 — Contenido + Player Kiosco (2–4 semanas)

- Perfiles de contenido, herencia/overrides, editor/importación.
- Modos URL, slides y mixto; imágenes/vídeo/URL como slides.
- Caché atómico, fallback offline y despliegue en 2–3 equipos piloto.
- Gate de versión mínima: la API no publica/despliega contenido incompatible.
- Reportes básicos y estado de player.

### Fase 3 — Orquestación Kiosco SambaPOS (1–2 semanas)

- Despliegue/configuración/estado del kiosco satélite.
- Monitoreo de salud y rollback.
- Diagnóstico de impresión/ticket y integración con el panel.

### Fase 4 — Optimización avanzada y Expansión (2–4+ semanas)

- Perfiles de optimización con dry-run, aprobación, verificación y rollback.
- Sincronización Shopify opcional.
- VPN/ZTNA para soporte remoto just-in-time.
- Más dispositivos/sitios/clientes, observabilidad avanzada, capacitación y operación.

## 10. Hitos/calendario

- H1: fundación + agente mínimo/enrolamiento.
- H2: contenido/player piloto en 2–3 equipos con gate de versión.
- H3: kiosco SambaPOS integrado.
- H4: optimización/expansión y soporte remoto seguro.
- H5: escalamiento y operación.

El calendario depende de la cantidad de clientes/sitios/dispositivos y de la disponibilidad de acceso a los equipos.

## 11. Estimación de esfuerzo

Rangos gruesos para un equipo con experiencia en web/OS, suponiendo un cliente inicial y pocos dispositivos:

- Fundación + Agente Mínimo MVP: 1–2 semanas.
- Contenido/Player Kiosco: 2–4 semanas.
- Kiosco SambaPOS: 1–2 semanas.
- Optimización avanzada/Expansión: 2–4+ semanas.

MVP (Fases 1–2): 3–6 semanas. Con kiosco (Fase 3): 4–8 semanas. Con optimización/expansión (Fase 4): 8–16+ semanas. La integración completa con multi-sede y soporte remoto puede extenderse. No incluye diseño gráfico ni desarrollo de funciones de SambaPOS/Shopify.

## 12. Supuestos y dependencias

- Se puede acceder a los equipos para instalar agentes/player.
- ~90% de los equipos serán Windows 10/11 y quizá algunos 8.1; el resto Linux ligero para digital media. Hay que validar compatibilidad, soporte y requisitos por equipo.
- Hay DNS/TLS y una base para el panel/API/almacenamiento.
- Se dispone de credenciales/API de SambaPOS y, si aplica, Shopify.
- Los diseños de menú ya existen (Shopify u otra fuente).
- Hay un responsable de contenido y uno de operación/TI.
- Se respeta la política de seguridad para RDP/SSH; no se exponen servicios a Internet.

## 13. Riesgos y mitigaciones

- **Conectividad insuficiente:** caché/fallback, monitoreo y alertas.
- **Variabilidad de OS/navegadores:** matriz de pruebas y agente por SO; Windows 10/8.1 fuera de soporte estándar requieren plan de actualización o aislamiento.
- **Fin de soporte de Windows:** priorizar Windows 11; 8.1 solo excepcional; Linux LTS para equipos que no puedan actualizar.
- **Seguridad de acceso remoto:** VPN/ZTNA, mínimo privilegio, auditoría.
- **Contenido inconsistente:** validación, versionado y rollout por grupos.
- **Dependencia de terceros:** integraciones desacopladas y fallback.
- **Alcance creciente:** fases y control de cambios.

## 14. Criterios de aceptación y éxito

- Un dispositivo nuevo puede enrollarse y recibir contenido sin intervención manual complicada.
- Un cambio de contenido se publica y se propaga a los grupos definidos, con rollback posible.
- El estado de pantallas/dispositivos es visible y confiable.
- Los comandos se ejecutan, se auditan y fallan de forma segura.
- El kiosco SambaPOS se despliega/configura/actualiza desde el panel.
- La sincronización Shopify (si se usa) no sobrescribe overrides manuales.
- Cada sprint se acepta solo con el **Sprint Gate** aprobado (backlog, sprint plan, historias,
  tasks, DoR, DoD, smoke/unit/integration/e2e y UAT firmada); ver `AGENTS.md` y
  `docs/delivery/README.md`.
- Indicadores: tiempo de publicación, tiempo de onboarding, uptime de pantallas, éxito de comandos, rollback/incidentes.

## 15. Comunicación, reporte y cambios

- Reuniones breves de avance por fase.
- Reporte de hitos, riesgos y decisiones.
- Cambios de alcance con impacto en tiempo/costo.
- Bitácora de decisiones arquitectónicas.
- Documentación actualizada con el proyecto.
- **Regla de entrega:** ningún sprint se cierra ni se pasa al siguiente sin el
  [`Sprint Gate`](./delivery/README.md) aprobado por PO, Tech Lead y QA; el checklist se archiva
  por sprint.

## 16. Próximos pasos

0. Antes de ejecutar el primer sprint, completar el backlog, el sprint plan, las user stories con
   tasks, DoR/DoD, el plan de pruebas (smoke/unit/integration/e2e) y la lista de UAT; registrar el
   gate en `docs/delivery/SPRINT_GATE_CHECKLIST.md`.
1. Confirmar alcance final, número de clientes/sitios/dispositivos y accesos.
2. Validar el modelo de perfiles/overrides con ejemplos reales.
3. Ejecutar Fase 1 y Fase 2 en un piloto, con el gate de versión mínima.
4. Conectar kiosco SambaPOS y montar el piloto de agente/optimización en 1–2 equipos.
5. Escalar por grupos y operar.
