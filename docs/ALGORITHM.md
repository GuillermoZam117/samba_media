# Algoritmo del administrador de pantallas

## 1. Propósito

Documenta los algoritmos del sistema de administración de pantallas y dispositivos:

- resolución de contenido por pantalla/dispositivo;
- reproducción y rotación;
- estado y heartbeat;
- comandos remotos;
- publicación y rollout;
- sincronización opcional con Shopify;
- orquestación del kiosco satélite de SambaPOS;
- comportamiento offline, fallback y watchdog.

El administrador es el centro de contenido y configuración. Shopify es una fuente opcional, no la fuente de verdad obligatoria.

## 2. Supuestos

- Cada dispositivo pertenece a un cliente, proyecto, sitio y pantalla.
- El agente de OS se comunica por salida HTTPS; no se abren puertos de entrada.
- El player reproduce contenido en modo kiosco.
- Los comandos son idempotentes, firmados y auditados.
- Si una fuente de contenido no responde, se conserva la última versión válida.

## 3. Resolución de contenido por pantalla/dispositivo

### Entradas

- `device_id`, `screen_id`, `site_id`, `project_id`, `client_id`.
- Zona horaria, hora actual, idioma, moneda.
- Versión solicitada o más reciente.
- Estado de conectividad y caché local.

### Pasos

1. Autenticar al dispositivo y obtener sus claims: cliente, proyecto, sitio, pantalla y permisos.
2. Resolver perfiles en jerarquía:
   - perfil por defecto del cliente;
   - perfil del proyecto;
   - perfil del sitio;
   - perfil de la pantalla;
   - perfil específico del dispositivo.
3. Fusionar configuraciones:
   - escalares: gana el nivel más específico;
   - listas/playlists: por defecto reemplazan; si el campo marca `merge`, se concatenan o unen según semántica;
   - si un override es inválido o incompleto, se conserva el valor anterior y se registra una advertencia.
4. Seleccionar contenido: menú, plantilla, playlist, programación, filtros, marca, idioma/moneda.
5. Validar el manifiesto: versión, hash, medios disponibles, permisos y esquema.
6. Descargar el paquete de contenido y configuración desde el CMS/CDN.
7. Comparar el hash con la versión local:
   - si es distinto y válido, reemplazar la caché de forma atómica;
   - si falla la descarga o la validación, mantener la última versión buena y alertar.
8. Entregar el paquete al player.

### Pseudocódigo

```text
resolver_contenido(device):
  claims = auth_dispositivo(device.token)
  perfiles = [
    default_cliente(claims.client_id),
    proyecto(claims.project_id),
    sitio(claims.site_id),
    pantalla(claims.screen_id),
    dispositivo(device.id)
  ]
  config = fusionar(perfiles, reglas={escalares: override, listas: reemplazar})
  seleccion = elegir_contenido(config, hora_actual, zona, idioma, moneda)
  manifest = validar(seleccion.manifest)
  si no manifest.valid:
    mantener_ultima_version_buena(device)
    alertar(device, "manifest invalido")
    devolver(ultima_version_buena(device))

  paquete = descargar(manifest.url)
  si paquete == null:
    mantener_ultima_version_buena(device)
    alertar(device, "download failed")
    devolver(ultima_version_buena(device))

  si hash(paquete) != manifest.hash:
    mantener_ultima_version_buena(device)
    alertar(device, "hash invalido")
    devolver(ultima_version_buena(device))

  reemplazar_cache(device, paquete) atomicamente
  devolver(paquete)
```

## 4. Reproducción y rotación

### Estados del player

`IDLE`, `LOADING`, `PLAYING`, `TRANSITION`, `ERROR`, `FALLBACK`.

### Algoritmo

1. Cargar el paquete resuelto y la playlist.
2. Si la playlist está vacía o es inválida, usar la pantalla de fallback.
3. Reproducir la diapositiva/página actual por su duración o por evento.
4. Respetar programación: horarios, días, eventos y ventanas de rotación.
5. Al cambiar de diapositiva, aplicar transición y, si aplica, overlay de marca.
6. Si hay error de carga, reintentar con backoff y pasar a fallback si no se recupera.
7. Al llegar a la fin de la playlist, volver al inicio o seguir la programación siguiente.

### Pseudocódigo

```text
reproducir(paquete):
  estado = LOADING
  si not intentar_cargar(paquete):
    estado = ERROR
    reintentar_con_backoff()
    si sigue fallando:
      mostrar_fallback()
      esperar(siguiente_refresco())
      volver_a_inicio()
  playlist = paquete.playlist
  si vacia(playlist):
    mostrar_fallback()
    esperar(siguiente_refresco())
    volver_a_inicio()

  i = 0
  ultima_evaluacion = ahora()
  mientras activo:
    si ahora() - ultima_evaluacion >= intervalo_evaluacion:
      candidatas = [s for s in playlist if cumple_programacion(s, ahora())]
      si candidatas no vacia:
        slide = elegir(candidatas, i)
        mostrar(slide)
        esperar(min(slide.duracion_o_evento(), siguiente_cambio_programacion()))
        i = (i + 1) % len(playlist)
      si no:
        # no busy-loop: mantener pantalla actual y esperar la siguiente ventana
        esperar(min(siguiente_ventana(), intervalo_evaluacion))
      ultima_evaluacion = ahora()

    si error_carga:
      reintentar()
      si no se recupera:
        mostrar_fallback()
        esperar(siguiente_refresco())
        volver_a_inicio()
```

## 5. Heartbeat y estado

### Payload típico

- `device_id`, token, `screen_id`.
- Versión del agente, SO, resolución, uptime.
- Diapositiva actual, estado del player, errores recientes.
- Latencia y hora local.

### Regla de estado

- `online`: heartbeat dentro del umbral normal.
- `stale`: supera el umbral pero no el umbral crítico.
- `offline`: supera el umbral crítico.
- Evitar flapping: usar histérico y ventana de observación.

### Pseudocódigo

```text
on_heartbeat(payload):
  ahora = now()
  # El servidor calcula la edad con su reloj/recibo, no con last_seen del cliente.
  actualizar(device, last_seen=ahora, metrics=payload, agent_version=payload.agent_version)
  # No recalcular edad aqui: el sweeper es la fuente de estado online/stale/offline.

sweeper():
  cada intervalo_heartbeat:
    para cada device en listado:
      edad = ahora() - device.last_seen
      nuevo =
        online si edad <= umbral_normal
        stale si edad <= umbral_critico
        offline si edad > umbral_critico
      si nuevo != device.status:
        device.status = nuevo
        alertar_si_cambio_significativo(device)
```

## 6. Comandos remotos

### Tipos

Reinicio, reinicio de player, actualización de contenido, actualización de aplicación, cambio de configuración, apertura de URL, diagnóstico, rollback y solicitud de soporte remoto por VPN/agente.

### Ciclo de vida

`CREATED -> VALIDATED -> SIGNED -> QUEUED -> DISPATCHED -> ACKED -> RUNNING -> SUCCEEDED | FAILED | EXPIRED | CANCELLED -> VERIFIED`.
`DUPLICADO` y `EN_PROCESO` son respuestas/reportes, no estados de la cola.

`heartbeat` es un evento periodico del agente, no un comando. El player current slide puede
ser telemetría o una consulta según el modo; no se confunde con el ciclo de comandos.

### Propiedades

- `command_id` único e idempotente.
- Firma del administrador/servicio.
- TTL y reintentos con backoff máximo.
- Bloqueo de comandos incompatibles (por ejemplo, reinicio durante actualización crítica).
- Auditoría de quién, qué, cuándo y resultado.
- Rollback cuando aplique.

### Pseudocódigo del agente

```text
loop:
  cmd = obtener_comando_pendiente(token)
  si cmd == null:
    dormir(intervalo)
    continuar

  si not verificar_firma(cmd, clave_central, cmd.key_id):
    reportar_error(cmd.id, "firma invalida")
    continuar

  si ahora() > cmd.expires_at:
    reportar(cmd.id, "EXPIRADO")
    continuar

  si cmd.device_id != device.id o cmd.tenant_id != claims.tenant_id:
    reportar(cmd.id, "TARGET_INVALIDO")
    continuar

  si existe_ejecutado(cmd.id):
    reportar(cmd.id, "DUPLICADO")
    continuar

  si not adquirir_lock(cmd.id):
    reportar(cmd.id, "EN_PROCESO")
    continuar

  # Persistir ANTES de ejecutar para sobrevivir a un reboot.
  persistir_ejecutado_pre_reboot(cmd.id, hash(cmd))
  marcar_ejecutando(cmd.id)
  resultado = ejecutar(cmd.tipo, cmd.parametros, timeout=cmd.timeout)
  reportar_resultado(cmd.id, resultado)
  liberar_lock(cmd.id)
```

Nota: para `reboot`, marcar el comando como ejecutado/scheduled antes de reiniciar; al
arrancar, reconciliar comandos pendientes y evitar bucles. Los comandos con efectos
requieren idempotency key y journal persistente.

### Pseudocódigo del servidor

```text
crear_comando(tipo, parametros, targets):
  validar(tipo, parametros, targets)
  para cada target:
    exigir target.device_id y target.tenant_id

  payload = canonical_json({
    command_id,
    tipo,
    parametros,
    targets: [{device_id: t.device_id, tenant_id: t.tenant_id} for t in targets],
    issued_at,
    expires_at,
    nonce
  })
  firma = sign(payload, clave_central, key_id)

  para cada target:
    encolar(command_id, target.device_id, {payload, firma, key_id})
  retornar(command_id)
```

La firma debe cubrir `device_id`, `tenant_id`, `command_id`, `nonce`, `issued_at` y
`expires_at`; sin eso hay riesgo de replay entre dispositivos/tenants.

## 7. Publicación y rollout

1. Crear versión de contenido en borrador.
2. Revisar/vista previa.
3. Aprobar y publicar versión.
4. Definir grupos de destino: cliente, proyecto, sitio, pantalla o dispositivo.
5. Rollout escalonado: piloto -> grupo pequeño -> mayoría -> todos.
6. Cada dispositivo descarga la nueva versión al refrescar o por comando.
7. Verificar hash, render y salud; reportar resultado.
8. Si el indicador de error supera el umbral, pausar el rollout y hacer rollback.
9. Registrar auditoría y resultado por dispositivo.

## 8. Sincronización opcional con Shopify

1. Obtener catálogo, productos, precios, colecciones y media desde Shopify (API/webhooks).
2. Normalizar al modelo de contenido del admin.
3. Aplicar reglas de mapeo e idioma/moneda.
4. Calcular diff contra el contenido actual.
5. Publicar solo en los perfiles/pantallas seleccionadas; respetar overrides manuales.
6. Manejar paginación, límites de tasa, reintentos y conflictos.
7. Registrar fuente, fecha y resultado de la sincronización.

Shopify no es la fuente de verdad salvo que se configure explícitamente. Un override manual tiene prioridad y queda auditado.

## 9. Orquestación del kiosco satélite de SambaPOS

El kiosco es una app satélite de SambaPOS para pedido/pago en tienda. El admin no duplica su menú.

Algoritmo:

1. Desplegar/actualizar el artefacto del kiosco en el dispositivo o host.
2. Configurar entidad, departamento, tipo de ticket, comando de impresión y terminal.
3. Verificar salud y versión por API/agente.
4. Diagnosticar impresión/ticket consultando el estado configurado; no reenviar órdenes duplicadas.
5. Permitir rollback a la versión anterior si falla.
6. Reportar versión, estado y errores al panel.

## 10. Offline, fallback y watchdog

- El player conserva la última versión buena en caché.
- Si el CMS/API no responde, sigue reproduciendo la última válida.
- Watchdog reinicia el player/agente si se queda bloqueado.
- Si no hay contenido válido, mostrar pantalla de espera o mensaje comercial.
- Cola de comandos cuando haya conectividad; reintentar sin duplicar efectos.
- Alertar por caída prolongada, fallos de comando y desincronización de versión.

## 11. Reconciliación de estado deseado y actualización del agente

Patrones tomados de balena-supervisor y TomorrowOS, reescritos para nuestro agente Go/PostgreSQL
(ver `spikes/balena-supervisor.md`, `spikes/tomorrowos.md` y `OS_AGENT_ARCHITECTURE.md` §4.1).

### 11.1 Estado deseado vs estado actual

- **Target state:** documento firmado y versionado por dispositivo (`revision` monótona,
  `issuedAt`, `expiresAt`, `config`, `content`, `player`, `agentUpdate`, `locks`). El servidor es la
  fuente de verdad; el agente solo cachea el último target válido para operar offline.
- **Current state:** lo observado/aplicado por el agente; se reporta por diff.
- El agente hace poll con `If-None-Match`/`ETag`: `304` = sin cambios; si cambia `revision`, valida
  firma, `deviceId`, `expiresAt` y `sha256` y programa reconcile.
- Jitter (0–30 s) sobre el intervalo base para evitar picos de flota; backoff exponencial en fallos
  de red con tope = intervalo y `Retry-After` si existe.

### 11.2 Pseudocódigo de reconciliación

```text
on_target_nuevo(target):
  validar_schema(target)
  validar_firma_ed25519(target, clave_por_key_id)
  si target.device_id != device.id: reportar("TARGET_INVALIDO"); return
  si target.expires_at < ahora(): reportar("TARGET_EXPIRADO"); return
  si target.revision <= cache.revision and not force:
    return  # 304 lógico
  guardar_target_cache(target)   # SQLite, atómico
  cancelar_apply_en_curso()
  programar_apply(prioridad=normal)

apply(target):
  con_lock_exclusivo_local():
    current = leer_estado_actual()
    pasos = diff_a_pasos(current, target)  # idempotentes, con timeout
    para paso en pasos:
      si paso.requiere_lock:
        lock = adquirir_lock(device, paso.scope, ttl=paso.timeout+30s)
        si lock == null: reportar("blocked", paso.scope); backoff; return
      journal_escribir(paso, estado="RUNNING")   # antes del efecto
      resultado = ejecutar(paso)
      journal_escribir(paso, estado=resultado)
      si resultado == FAIL:
        liberar_locks()
        reportar("failed", paso, resultado.error)
        backoff_apply()  # 500ms * 2^fallos, tope intervalo de poll
        return
      liberar_locks()
    si health_check_player() == OK:
      reportar("applied", target.revision)
      resetear_failed_updates(); resetear_boot_count()
    si no:
      rollback_slot_previous()
      reportar("rolled_back", target.revision)
```

- Pasos idempotentes: repetir `download`/`verify` no duplica efectos; `reboot` se marca en journal
  (`PRE_REBOOT`) antes de ejecutar y al arrancar se reconcilia sin re-rebootear.
- Un target nuevo cancela el apply en curso; nunca corren dos applies en paralelo.
- `423 Locked` en el servidor y `blocked` en el agente si el lock está tomado; reintento al expirar
  o al liberarse.

### 11.3 Updates del agente/player con slots y rollback

```text
aplicar_update(componente, manifiesto):
  verificar_firma(manifiesto); verificar_sha256(manifiesto)
  si manifiesto.version < instalada.version and manifiesto.action != "rollback":
    reportar("DOWNGRADE_RECHAZADO"); return
  slot = slot_inactivo(componente)      # active -> previous, inactive
  descargar_a(slot + ".part", url_firmada)
  verificar_sha256_archivo(slot + ".part", manifiesto.sha256)
  extraer_con_limites(slot)             # sin "..", sin symlinks, límites de entradas/bytes
  escribir_journal(PRE_ACTIVATE, componente, version, slot)
  cambiar_slot_activo(slot)
  reiniciar_componente()
  si health_check(componente) == OK:
    promover(slot); reportar("activated")
  si no:
    restaurar_slot_previous(); reportar("rolled_back", error)
```

- El servidor puede ordenar `rollback` explícito (firmado); el agente no hace downgrade silencioso.
- `boot_count` se incrementa en cada arranque y se resetea con heartbeat/salud OK; tras 3 arranques
  fallidos el agente entra en `safe_mode`, no aplica updates automáticos y reporta.
- El heartbeat liviano reporta `bootId`, `uptime`, versiones, `appliedRevision`, salud del player,
  `capabilities` y locks; el reporte por diff (máx. cada 10 s; métricas cada 5 min) lleva solo
  cambios contra el último reporte confirmado y se cachea en disco.

## 12. Propiedades del algoritmo

- Determinista para los mismos inputs y versión.
- Idempotente en comandos y sincronizaciones.
- At-least-once en entrega, con efectos idempotentes donde sea posible.
- Fallback conservador: preferir contenido anterior inválido? No: priorizar última versión válida.
- Auditables y trazables por dispositivo.
- Seguros: comandos firmados, tokens de dispositivo, mínimo privilegio.
