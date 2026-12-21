# Optimización y perfiles por dispositivo

## 1. Principio

El agente puede aplicar optimizaciones y perfiles por dispositivo/tipo de uso, pero deben ser **curados, medibles y reversibles**. No es un “cleaner” genérico: cada acción debe tener justificación, límites, verificación y rollback. La prioridad es disponibilidad y seguridad del signage; la optimización no debe debilitar antivirus, actualizaciones ni componentes críticos.

Un perfil puede ser exclusivo de un dispositivo, grupo, cliente/proyecto o tipo de equipo (mini PC, laptop, signage always-on). Hereda defaults y permite overrides; versión y rollback.

## 2. Esquema de perfil

- `id`, nombre, versión, estado.
- Alcance: tipo de dispositivo, OS, modelo, pantalla, cliente/proyecto/grupo.
- Acciones: lista tipada con parámetros.
- Restricciones: hardware mínimo, dependencias, ventana de mantenimiento, aprobación requerida, acciones prohibidas.
- Verificación: métricas/estado esperado tras aplicar.
- Rollback: acciones inversas o restauración de configuración.
- Métricas de éxito: CPU/RAM/disco, tiempo de arranque, estabilidad del player, fugas de memoria, espacio libre, estado de seguridad/actualizaciones.

Acciones típicas:
- deshabilitar/deshabilitar servicios o tareas no necesarias (sin romper dependencias);
- quitar aplicaciones preinstaladas/basura de una lista permitida;
- reducir autostart/arranque del usuario;
- configurar energía/pantalla/suspensión según caso (signage always-on vs laptop);
- ajustar swap/zram/pagefile y límites de recursos del player/navegador;
- limpiar cachés/temp/logs con retención y exclusiones;
- políticas de actualización y ventanas;
- limitar pestañas/procesos del navegador/player;
- telemetría/ruido de logs, manteniendo auditoría/seguridad.

## 3. Flujo de aplicación

1. Definir perfil y previsualizar impacto (qué servicios/apps/se configurarían).
2. Verificar elegibilidad del dispositivo (modelo, OS, RAM, disco, uso).
3. Dry-run/simulación cuando sea posible.
4. Aprobación para acciones destructivas o de alto impacto (desinstalar, deshabilitar servicios críticos).
5. Aplicar por ventana de mantenimiento; ejecutar pasos con dependencias/reinicio si aplica.
6. Verificar métricas y funcionalidad (player, red, pantalla, seguridad).
7. Reportar resultado; si falla o empeora, rollback.
8. Auditar y guardar configuración previa cuando sea posible.

No deshabilitar servicios/aplicaciones críticas ni de seguridad; revisar dependencias; evitar borrar datos de usuario; tener lista de exclusiones.

## 4. Ejemplos por OS

### Windows
- Servicios/tareas: deshabilitar solo lo no necesario y verificado; no deshabilitar actualizaciones/seguridad críticas.
- Aplicaciones: desinstalar basura preinstalada desde lista permitida; mantener driver/player/agentes.
- Arranque: reducir autostart; el player debe arrancar automáticamente.
- Energía/pantalla: `powercfg`, temporizadores, suspensión/hibernación según signage vs laptop.
- RAM/disco: pagefile apropiado, limpieza de temp/cachés con cuidado, monitoreo de fugas; “RAM cleaners” no son la solución.
- Actualizaciones: mantener seguridad; ventana de reinicio.

### Linux / Lubuntu / Mint
- systemd: deshabilitar/mask servicios no necesarios; verificar dependencias; el agente/player no debe romperse.
- Autostart: reducir; asegurar arranque del player/navegador.
- Paquetes: limpiar basura con lista permitida; no remover componentes del escritorio/player.
- Memoria/disco: swap/zram, límites de recursos del player (systemd/cgroups), limpieza de cachés/logs con retención; medir antes/después.
- Energía: perfiles para laptop/suspend/hibrid; para signage always-on, evitar suspensión no deseada y cuidar térmica/batería.
- Display: X11/Wayland; no romper configuración de pantalla/player.

### Laptop
- Plan de energía, suspensión/hibidación, pantalla, ventilación/térmica, batería.
- Si es signage siempre encendido, definir si debe dormir o no; no optimizar a costa de estabilidad.
- Actualizaciones en ventana; evitar reinicios durante operación.

## 5. RAM: expectativas realistas

No existe magia para “liberar RAM” de forma sostenida. Lo que funciona:
- reducir carga en segundo plano (servicios, autostart, pestañas, aplicaciones no usadas);
- usar un navegador/player más ligero y limitar pestañas/procesos;
- ajustar swap/zram/pagefile y límites de recursos según hardware;
- monitorear fugas y reiniciar el player/servicio por umbral o programado;
- medir antes/después; no anunciar optimización sin datos.

## 6. Seguridad

- No deshabilitar antivirus/Defender/actualizaciones de seguridad ni componentes críticos.
- Listas blancas para desinstalación/deshabilitación; excluir software requerido.
- Permisos/privilegios del agente según la matriz de comandos; acciones destructivas con aprobación.
- Auditoría y rollback; respaldo/exportación de configuración cuando aplique.
- Probar en piloto; perfiles conservadores por defecto; permitir desactivar perfil.

## 7. Integración con el agente

Comandos/operaciones sugeridas:
- `list_optimization_profiles`.
- `preview_optimization_profile` (impacto/dry-run).
- `apply_optimization_profile` (con aprobación si aplica).
- `verify_optimization`.
- `rollback_optimization`.

El central gobierna el perfil y la asignación; el agente ejecuta, verifica y reporta. Si una acción requiere privilegio alto, se aplica la matriz de privilegios/auditoría ya definida.
