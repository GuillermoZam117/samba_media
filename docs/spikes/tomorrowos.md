# Spike TomorrowOS (Runtime + SDK + repo central)

- Fecha: 2026-12-19
- Alcance: análisis estático en **solo lectura** de los clones en `references/`:
  - `references/tomorrowos` (repo central, docs/gobernanza) — commit `63f7222`, 2026-11-17
  - `references/tomorrowos-sdk` (`@tomorrowos/sdk` servidor Node/TS) — commit `f2bedf8`, 2026-12-12
  - `references/tomorrowos-runtime` (shell/HTML5 SDK de aplicación) — commit `247aa62`, 2026-12-03
- No se modificó ningún archivo de `references/` ni del proyecto; no se hicieron commits. Este informe se consolidó en `docs/spikes/tomorrowos.md` (original de trabajo en `/tmp/opencode/spike-tomorrowos.md`).
- No se levantaron servidores ni demos locales; la evidencia de código es lectura directa y la actividad/estrellas se contrastó con la API de GitHub y el registro npm el 2026-12-19.
- Repos relacionados **no clonados** (y motivo): `TomorrowOS_Windows` y `TomorrowOS_Tizen` no se clonaron porque no tienen archivo `LICENSE`. Por tanto, el host/player real de Windows/Tizen queda fuera de esta revisión; solo se analizó el Runtime (shell) que depende de ese host.

---

## 1. Resumen ejecutivo y veredicto

**Veredicto: solo patrones (inspiración + reescritura propia acotada). Ni integrar el Runtime como base del player web kiosco, ni adoptar el SDK como backend/protocolo.**

Maquinaria real y bienintencionada, pero todavía es un **prototipo de un solo proveedor, en developer preview**, con decisiones de seguridad incompatibles con Samba Media:

- El Runtime **no es un player standalone**: es un shell de aplicación que exige un host nativo `TomorrowOSHost` disponible solo para Windows 11 Pro x64 y Samsung Tizen 6.5/7.0 (`references/tomorrowos-runtime/README.md:11-13`, `:127-138`). Abrir `index.html` no arranca nada y `package.json` no tiene scripts (`references/tomorrowos-runtime/README.md:127-129`, `references/tomorrowos-runtime/package.json:1-6`). Nuestro player es un kiosco **navegador** (Chromium/Edge) sin ese host; usarlo obligaría a implementar un `TomorrowOSHost` completo o reemplazar el bridge.
- El Runtime **no verifica integridad ni firma** de paquetes/actualizaciones (`references/tomorrowos-runtime/README.md:797-801`; el manifiesto no exige checksum; el extractor ZIP no valida CRC ni tamaño descomprimido). Los propios docs admiten que la seguridad de terceros está pendiente.
- El pairing del SDK es **inseguro por diseño**: código de 6 caracteres determinístico y **permanente** derivado de HMAC con secreto por defecto (`TomorrowOSDefaultPairingV1`), token aleatorio guardado **en claro** en PostgreSQL y en `localStorage`, y `device.hello` reenvía el token existente a cualquier socket que afirme un `deviceId` (`references/tomorrowos-sdk/src/pairing-code.ts:4-8,41-60`; `references/tomorrowos-sdk/src/tomorrowos.ts:1080-1099,2961-2968,3002`). Además, los endpoints HTTP de gestión del SDK **no tienen autenticación**; solo la plantilla starter añade opcionalmente un password único de panel.
- Los comandos remotos **no se persisten**: se espera `command.result` en memoria hasta 60 s, sin idempotencia, TTL, reintento ni firma (`references/tomorrowos-sdk/src/tomorrowos.ts:1259-1318`). Nuestro catálogo v1 exige comandos firmados, idempotentes, con TTL y auditoría, y ya tenemos esquema PostgreSQL para ello (`db/schema.postgres.sql:162-220`).
- El SDK está orientado a **un CMS propio de un solo tenant** y declara explícitamente que no impone multi-tenancy (`references/tomorrowos-sdk/README.md:76,91-96`). No encaja como dependencia directa de nuestro backend multi-cliente (cliente → proyecto → sitio → dispositivo con RLS).

**Sí hay material útil como patrón o para reescribir en pequeño**, en Apache-2.0:

1. **Formato de manifiesto + validación estricta** (appId, versión, entry relativo HTML, packageUrl `.zip/.wgt` http(s), resolución de URL directorio→`manifest.json`): `references/tomorrowos-runtime/runtime/manifest.js:25-98`.
2. **Máquina de estados de actualización con `active`/`previous` y rollback** ante fallo de apertura, más fallback a manifiesto en caché: `references/tomorrowos-runtime/runtime/state.js:90-118`, `references/tomorrowos-runtime/runtime/update-manager.js:23-121`, `references/tomorrowos-runtime/runtime/bootstrap.js:158-212`.
3. **Mapa de capacidades por dispositivo** `{ "<method>": { "supported": bool } }` y gating de comandos por capacidad: `references/tomorrowos-sdk/protocol/capabilities.schema.json:1-22`, `references/tomorrowos-runtime/runtime/cms-commands.js:45-57,124-131`.
4. **Forma de política de contenido** versionada por `revision` + `syncMode` + playlists/items con schedule y `references` acotadas: `references/tomorrowos-sdk/protocol/policy.schema.json:1-64`.
5. **Handshake nonce + `MessageChannel` privado + verificación de origin del iframe** para aislar apps de terceros: `references/tomorrowos-runtime/runtime/platform-bridge.js:71-98,355-358,389-413`; `references/tomorrowos-runtime/sdk/tomorrowos.js:13-15,200-206`.
6. **Guard de path traversal en extracción ZIP** (normalizar y rechazar `..`): `references/tomorrowos-runtime/runtime/zip-extract.js:18-28` (a completar con CRC, límites de tamaño/entradas, firma y sin fallback por basename).
7. **Vocabulario/UX de pairing** (`device.hello` / `pairing.code` / `pairing.verified` / `device.resume` / `device.resumed`, ping/pong con barrido de offline): útil para el contrato y la UX, **no** su implementación de tokens.

**Descartar por completo:** copiar el Runtime JS al kiosco, el SDK Node como dependencia, pairing determinístico/permanente, tokens en claro, endpoints sin auth, espera de comandos en memoria, `localStorage` como fuente de verdad de despliegue, auth de panel por password único compartido y la ruta de `device.firmware.update` (Tizen-only).

---

## 2. Qué es realmente cada repositorio

| Repo | Qué es | Código / tamaño | Licencia | Estrellas / forks / releases | Actividad (GitHub API + clon) | Tests / CI |
|---|---|---|---|---|---|---|
| `tomorrowos` | Hub central: documentación, changelog, roadmap, compatibilidad, gobernanza y marca. No implementa protocolo. | Docs + un script `scripts/generate-platform-compatibility.mjs`; ~672 KB. | Apache-2.0 + `NOTICE` (marca no licenciada) | 4 / 0 / 0 | Creado 2026-05-29; último push 2026-11-17; ~92 commits; 2 contribuyentes humanos | Sin tests; workflow solo regenera docs de compatibilidad |
| `tomorrowos-sdk` | SDK servidor Node/TS (`@tomorrowos/sdk` 1.2.8): HTTP + WebSocket, pairing, catálogo de playlists/política, subida de medios, stores SQLite/Postgres/memoria, plantillas CMS starter. | `src/` ~9.828 LOC; `templates/cms-starter*` y `templates/style-tokens`; 2,1 MB con `.git`. | Apache-2.0 + `NOTICE` | 1 / 0 / 0 | Creado 2026-06-25; último push 2026-12-11; ~61 commits; 1 autor + dependabot; 10 ítems abiertos (casi todos bumps de deps) | Sin archivos test/spec; CI solo `npm ci && npm run build`; `scripts/validate-protocol-schemas.mjs` para schemas |
| `tomorrowos-runtime` | Shell HTML5/JS para alojar aplicaciones de signage y hablar con el host. **No es player ni runtime autónomo.** | `runtime/` + `sdk/` + `index.html` ~2.578 LOC totales; `package.json` privado sin scripts ni deps; 424 KB. | Apache-2.0 (README de licencia obsoleto) | 0 / 0 / 0 | Creado 2026-10-28; último push 2026-12-03; 6 commits; 1 autor | Sin tests ni CI |

Detalles de madurez y consistencia:

- **Shallow clones**: cada clon local tiene 1 commit, pero el historial real en GitHub es corto (92/61/6 commits). No hay releases publicadas en ninguno de los tres (GitHub API devuelve `[]`).
- **Versión divergente**: el repo/paquete SDK está en `1.2.8` (`references/tomorrowos-sdk/package.json:3`, npm latest 1.2.8), mientras el repo central sigue documentando SDK `1.1.8` (`references/tomorrowos/CHANGELOG.mdx:7-10`; `references/tomorrowos/README.md:177-185`). Señal de documentación desincronizada.
- **Estado declarado**: Runtime en Developer Preview (`references/tomorrowos-runtime/README.md:11-13`); SDK y players “Released/Supported” solo para Tizen 6.5/7.0, BrightSign Series 3–6 y Windows 11 Pro x64; Android/webOS planificados (`references/tomorrowos/README.md:177-185`, `references/tomorrowos-sdk/README.md:102-113`).
- **Un solo proveedor**: todo el código y docs son de TomorrowOS Pty Ltd (autores `jameszhao1021`, `itsme-nobody`), sin comunidad ni ecosistema verificable; 4 estrellas en el repo central es el máximo.
- **Dependencias pesadas del SDK**: `ws`, `pg`, `better-sqlite3` (nativo), `cloudinary`, `@vercel/blob`, `@replit/object-storage`, `fflate` (`references/tomorrowos-sdk/package.json:34-42`). No encaja con nuestro backend Go/C# ni con nuestro modelo de almacenamiento.
- **LICENSE**: los tres clones tienen Apache License 2.0 con copyright “Copyright 2026 TomorrowOS Pty Ltd” (`references/tomorrowos/LICENSE:189-191`, `references/tomorrowos-sdk/LICENSE:189-191`, `references/tomorrowos-runtime/LICENSE:189-191`).

---

## 3. Evidencia por área

### 3.1 Pairing, autenticación y sesión de dispositivo

- **Código 6 caracteres `0-9A-Z`**, con generador aleatorio y generador determinístico HMAC-SHA256(`identidad:attempt`, secreto) y secreto por defecto `TomorrowOSDefaultPairingV1` si `PAIRING_CODE_SECRET` no está definido: `references/tomorrowos-sdk/src/pairing-code.ts:4-8,25-32,34-39,41-60`.
- **Código permanente por dispositivo**: `getOrCreatePermanentPairingCode` persiste `permanent_pairing_code` en `device_registry` (`references/tomorrowos-sdk/src/tomorrowos.ts:1080-1105`; `references/tomorrowos-sdk/src/store/postgres-store.ts:151-158`). La doc lo presenta explícitamente como permanente y reutilizable tras unpair (`references/tomorrowos-sdk/PLAYER_INSTALL.md:176-189`).
- **Flujo WebSocket**:
  - Runtime: al conectar envía `device.hello` con `deviceId` e identidad; si tiene token guardado envía `device.resume` con `pairingToken`; ping cada 15 s y cierre tras 2 pongs perdidos (`references/tomorrowos-runtime/runtime/pairing-session.js:7,87,103,126-152,185-228`).
  - SDK: en `device.hello`, si el dispositivo ya está emparejado **reenvía el `pairingToken` almacenado** al socket (`references/tomorrowos-sdk/src/tomorrowos.ts:2931-2968`), sin autenticar la identidad: el `deviceId` lo aporta el propio cliente (`:2932`). Si no está emparejado, crea/reutiliza el código permanente y envía `pairing.code` (`:2947-2985`).
  - `pairingVerify`: busca código en `device_registry` o `pending_codes`, genera `pairingToken` con `randomBytes(32).toString("hex")`, lo guarda en claro y lo envía por WS con `pairing.verified` (`references/tomorrowos-sdk/src/tomorrowos.ts:596-640`; tabla `paired_devices.pairing_token TEXT` en `references/tomorrowos-sdk/src/store/postgres-store.ts:160-173`).
  - `device.resume`: compara el token recibido con el almacenado usando `!==` en claro (`references/tomorrowos-sdk/src/tomorrowos.ts:2994-3009`); si falla, `device.resume.failed` y el runtime borra el almacenamiento y vuelve a `hello` (`references/tomorrowos-runtime/runtime/pairing-session.js:222-233`).
- **Almacenamiento del jugador**: `{deviceId, pairingToken, pairedAt}` en `localStorage` (`references/tomorrowos-runtime/runtime/pairing-session.js:28,137-141,206-214`).
- **Latido/sweep**: timeout de 30 s sin `device.ping`, sweep periódico marca offline (`references/tomorrowos-sdk/src/tomorrowos.ts:83,1002-1015,3038-3050`). Es una idea razonable (aunque nuestro esquema ya tiene heartbeat/estado).
- **Endpoints HTTP**: `/pairing/verify` y `/pairing/unpair` se sirven sin auth (`references/tomorrowos-sdk/src/tomorrowos.ts:2467-2491`), igual que `/devices`, `/playlists` y acciones `/device/:id/...` (`:2493-2560`, `parseDevicePath` en `:484-493`). La única protección viva en todo el SDK es la plantilla `cms-starter`, con un **password único** opcional por `CMS_PASSWORD`; las rutas de dispositivo (`/brand.json`, `/devices`, `/status`, `/uploads/*`, `/firmware/*` y WebSocket upgrades) quedan siempre públicas (`references/tomorrowos-sdk/templates/cms-starter/cms-auth.ts:1-9,25-40,190-297`; `references/tomorrowos-sdk/templates/cms-starter/server.ts:1-6`). Sin usuarios, roles, tenants, rate limiting ni bloqueo por intentos.

**Riesgos concretos de seguridad del pairing/sesión (no copiar):**
1. Código determinístico trivialmente reproducible si el atacante conoce la identidad (p. ej. serial) y el secreto por defecto; el espacio de 36^6 con código permanente no tiene expiración ni rate limit.
2. `device.hello` con un `deviceId` ya emparejado entrega el token de sesión sin comprobar nada (`tomorrowos.ts:2961-2968`). Cualquier cliente que pueda abrir el WS y afirmar un `deviceId` conocido (o enumerable) obtiene credenciales permanentes.
3. Token en claro en DB y en `localStorage`; sin expiración, rotación, revocación por token ni hash en reposo.
4. Endpoints de administración sin auth en el SDK base; la Plantilla solo protege la UI del panel con un password compartido y deja WebSocket público.

### 3.2 Comandos y protocolo WebSocket

- **Comandos del shell** (`cms-commands.js`): allowlist fija `device.info.get`, `device.info.getCapabilities`, `device.power.reboot`, `device.telemetry.captureScreen`, `device.display.setOnOffTimer`, `device.firmware.update` (solo Tizen), `device.content.setPolicy` y `device.content.clear`; las respuestas se rutean a handlers registrados por la app guest (`references/tomorrowos-runtime/runtime/cms-commands.js:1-12,45-57,124-131`). Tiempos máximos: 55 s para `setPolicy`, 15 s para screenshot (`:11-12`).
- **Comandos del SDK**: `sendCommandToSocket` genera `commandId` UUID, envía `{type:"command", commandId, method, params}` y espera `command.result` cuyo `commandId` y `method` coincidan, con timeout de 60 s; si no hay socket lanza `DEVICE_OFFLINE` (`references/tomorrowos-sdk/src/tomorrowos.ts:562-565,1259-1318`). No hay persistencia, reintento, idempotencia, TTL, firma ni verificación de origen/autenticidad del resultado; el resultado solo se ata al `commandId` efímero.
- **Capacidades**: forma `{capabilities: {"<método>": {"supported": boolean}}}` con `additionalProperties:false` (`references/tomorrowos-sdk/protocol/capabilities.schema.json:1-22`); el runtime reporta las soportadas según el host (`references/tomorrowos-runtime/runtime/cms-commands.js:45-57`). El README del SDK advierte consultar capacidades antes de usar controles (`references/tomorrowos/README.md:27-39`).
- **Bridge del Runtime**: allowlist `ALLOWED` de métodos, nonce de lanzamiento de 16 bytes en la URL, `MessageChannel` privado entregado solo si `event.source === frame.contentWindow`, origen `http(s)` esperado y nonce coincidente; el SDK de la app anuncia `{source:"tomorrowos-app", hello:true, bridge:1, apiVersion:"7", nonce}` (`references/tomorrowos-runtime/runtime/platform-bridge.js:4,49-50,71-98,121-130,247,355-358,389-413`; `references/tomorrowos-runtime/sdk/tomorrowos.js:13-15,200-206`). El propio README reconoce que el nonce no protege contra una app maliciosa y que faltan permisos por app y autenticidad de paquetes (`references/tomorrowos-runtime/README.md:795-801`).
- El SDK de la app expone `apiVersion: "7"` y métodos `device.getInfo/getCapabilities/reboot/captureScreen/setPanelMute/setPowerSchedule/playback.play/stop/getState/onContentPolicy/onContentClear` (`references/tomorrowos-runtime/sdk/tomorrowos.js:304-358`). `apiVersion` no se negocia con el host en el manifiesto.

### 3.3 Contenido: policy, schedules, tags y referencias

- **Contrato de política** (`references/tomorrowos-sdk/protocol/policy.schema.json:1-64`):
  - Raíz: `playlists` (requerido), `revision` (número; el comentario del schema dice que el player actual no lo lee, `:13-16`), `syncMode: "latest"|"snapshot"` (`:17-19`), `references` (hasta 32 claves con regex `^[A-Za-z][A-Za-z0-9_]{0,63}$`, valores string 1–500, `:20-25`).
  - Playlist: `{id, name, items, schedule}` (`:28-41`); `playlistSchedule` = `startDate/endDate` YYYY-MM-DD y `start/end` HH:mm (una ventana continua, `:42-51`).
  - Item: `{url, type?, assetId?, durationMs?}` (`:52-62`); el schema de item-schedule añade `startDate/endDate/startTime/endTime/days[7]` booleanos (`references/tomorrowos-sdk/protocol/item-schedule.schema.json:1-19`).
- El SDK construye la política por dispositivo con playlist catalog y filtros de tags/referencias (`references/tomorrowos-sdk/src/playlist-catalog.ts:19-30` y `references/tomorrowos-sdk/src/screen-tags.ts`, `screen-references.ts`); los tags/referencias se guardan en DB (`references/tomorrowos-sdk/src/store/postgres-store.ts:139-230`) y se eliminan antes de enviar la política al player (`screen-tags.ts:1-14`). Idea aprovechable: resolver targeting en servidor y enviar solo lo aplicable; la forma de `references` acotada es buena como límite de contrato.
- **No hay integridad en la política**: ni `sha256`, ni firma de envelope, ni `etag`/versión monótona efectiva (el player no lee `revision`, `policy.schema.json:13-16`). El SDK sí guarda `sha256`/`contentHash` para assets subidos (`references/tomorrowos-sdk/src/tomorrowos.ts:1450,1572,1696`), pero el manifiesto de app y el runtime no lo verifican; los docs de assets describen el flujo como “shipped” sin verificación de integridad en el borde (`references/tomorrowos/docs/guides/assets-and-atomic-activation.md:1-30`).

### 3.4 Manifiesto y actualización de aplicaciones (Runtime)

- **Manifiesto** (`references/tomorrowos-runtime/runtime/manifest.js:25-98`):
  - Campos normalizados: `appId`, `version`, `packageUrl`, `entry` (`:60-63`).
  - Validaciones: `appId` regex `^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$` (`:35`); `version` no vacía, ≤64 chars sin `\`, `/` ni espacios (`:38`); `entry` ruta relativa HTML segura (`:4-14,41`); `packageUrl` resuelta contra la URL del manifiesto y obligada `http(s)` y extensión `.zip`/`.wgt` (`:44-57`).
  - URL directorio (`https://host/app`) → `https://host/app/manifest.json`; cache-busting de manifiesto (`:68-90`).
  - **No exige checksum, tamaño, firma, `minRuntimeVersion` ni `hostApi`**; el propio README lo confirma (`references/tomorrowos-runtime/README.md:799`; el manifiesto interno del Runtime tiene `hostApi` pero no se aplica a apps externas, `:285`).
- **Comparación de versiones** (`references/tomorrowos-runtime/runtime/version.js:13-24`): si ambas son semver `x.y.z` (con `v` opcional) compara numéricamente; si no, cualquier string distinto cuenta como actualización (para permitir etiquetas libres). No hay anti-downgrade si se usan etiquetas no semver; las semver rechazan downgrade.
- **Máquina de actualización** (`references/tomorrowos-runtime/runtime/update-manager.js:23-121`): obtiene manifiesto con fallback a manifiesto en caché; si no hay activo o la versión remota es más nueva, descarga e instala; si falla, arranca la última instalada (`:96-121`); en background reintenta y solo instala si es más nueva (`:33-60`).
- **Estado y rollback** (`references/tomorrowos-runtime/runtime/state.js:90-118`): por `sourceUrl` guarda `{active, previous}`; al commit con versión distinta mueve `active`→`previous` y descarta el anterior obsoleto; `rollbackInstalledApp` intercambia y devuelve `{active, broken}`. Todo en `localStorage` (`state.js:5-12,41-86`).
- **Fallback de arranque** (`references/tomorrowos-runtime/runtime/bootstrap.js:150-212`): requiere `TomorrowOSHost.createAppPlatform()`; lanza la app en iframe; si falta entry, falla load o error de activación, hace rollback a `previous` si existe y su entry existe; si no, cae a la app built-in (`:189-212,233`). El comentario `:158-161` explica que la app debe correr en iframe para no perder el contexto privilegiado del shell.

### 3.5 Extracción ZIP

`references/tomorrowos-runtime/runtime/zip-extract.js` (122 líneas, JS puro en navegador):

- Normaliza rutas y rechaza `..` (`:18-28`).
- Localiza EOCD y recorre directorio central; rechaza ZIP64 (`:30-43,60-63`), exige firma de directorio central (`:69-71`), solo métodos 0 (stored) y 8 (deflate) (`:86-87`); inflado con `DecompressionStream("deflate-raw")` (`:45-51`); `findZipEntry` busca entrada por nombre con fallback a basename (`:105`).
- **Ausencias**: sin verificación CRC32, sin límite de tamaño descomprimido ni número de entradas (riesgo de zip bomb), sin comprobación de symlinks/permisos, sin firma, y `findZipEntry` por basename puede resolver a una entrada distinta de la esperada. Solo sirve el guard de path traversal como idea.

### 3.6 Multi-tenancy, auth y plantillas

- El SDK declara: “Keep your auth, users, tenancy model, and UI… Map device IDs to your own tenant records - the SDK does not impose multi-tenancy” (`references/tomorrowos-sdk/README.md:74-76`) y lista como fuera de alcance “Your product UI, authentication, billing, or business workflows” (`:91-96`).
- `templates/cms-starter` añade solo un login de panel con password único por env (`cms-auth.ts:1-9,17-23`), cookie HMAC con el password como clave y TTL 7 días (`:15,44-60`), y mantiene públicos los paths de dispositivo (`:25-40`). No hay usuarios, sesiones por usuario, CSRF explícito, RBAC ni aislamiento por cliente. `templates/cms-starter-v0` es una variante más; no aporta modelo de identidad.
- `tomorrowos` central es solo documentación/gobernanza/marca y un script de matriz de compatibilidad; no hay código de servidor ni de player allí.

---

## 4. ¿Se puede reutilizar directamente el Runtime JS en nuestro kiosco?

**No.** Razones técnicas:

1. **Acoplamiento al host**: cada operación de dispositivo pasa por `root.TomorrowOSHost` (`getInfo`, `getCapabilities`, `reboot`, `captureScreen`, `setPanelMute`, `setPowerSchedule`, `play`, `stop`, `getPlaybackState`, `downloadFile`, `readFile`, `writeFile`, `extractArchive`, `statFile`, `restorePowerSchedule`, `onPlayback`, `onRemoteKey`, `openBuiltin`, `createAppPlatform`) (`references/tomorrowos-runtime/runtime/platform-bridge.js:206-320`; `bootstrap.js:141-156`; `update-manager.js:9`). Ese host no está en el repo y solo existe para Windows 11 Pro x64 / Tizen 6.5–7.0. Nuestro kiosco corre en Chromium/Edge; habría que implementar un host o reescribir el bridge, con lo que la reutilización real sería mínima.
2. **Modelo de ejecución de apps**: el Runtime asume un manifiesto que apunta a `.zip`/`.wgt` y un paquete de aplicación externa dentro de un iframe, con almacenamiento de archivos gestionado por el host. Nuestro player web kiosco sirve la app propia y contenido desde nuestra API; no necesitamos un “shell de apps de terceros” en v1.
3. **Estado crítico en `localStorage` y sin integridad**: `active`/`previous` viven en el navegador y el paquete no se verifica. Para nuestro caso, la verdad de despliegue debe ser del servidor (tabla de despliegue/OTA) y el cliente solo cachea lo firmado/verificado.
4. **Seguridad de protocolo**: pairing, tokens y comandos no cumplen el estándar de nuestro catálogo v1. Reescribir el Runtime para arreglarlo costaría más que implementar nuestras piezas propias.
5. **Licencia/marca**: Apache-2.0 permite reutilizar con atribución, pero no queremos introducir el nombre/marca TomorrowOS ni un runtime de terceros en un producto multi-tenant propio; además `TomorrowOS_Windows`/`TomorrowOS_Tizen` (los hosts reales) no tienen LICENSE revisada.

**Conclusión de reutilización:** inspiración de diseño + reescritura propia de fragmentos pequeños (manifiesto, estados de update, capabilities, policy shape, bridge nonce/MessageChannel, validación de rutas ZIP). Nada de arrastrar `runtime/*.js` ni `@tomorrowos/sdk` como dependencia.

---

## 5. Tomar / Adaptar / Descartar

### Tomar (como idea/forma de contrato; reescribir en nuestro código)

| Qué | Evidencia | Uso propuesto en Samba Media |
|---|---|---|
| Campos y validaciones base de manifiesto (`appId`, `version`, `entry` HTML relativo, `packageUrl` http(s) `.zip/.wgt`, URL directorio→`manifest.json`) | `references/tomorrowos-runtime/runtime/manifest.js:4-14,25-98` | Contrato de `/agent/updates` y del bundle de player/widget en OpenAPI; validación estricta en backend y agente |
| Máquina de estados `active`/`previous` + rollback por fallo de activación + fallback a manifiesto en caché | `references/tomorrowos-runtime/runtime/state.js:90-118`; `update-manager.js:23-121`; `bootstrap.js:189-212` | Máquina de despliegue OTA en servidor (`device_deployments`) y espejo local en agente/player; health check + rollback |
| Mapa de capacidades por dispositivo y gating de comandos | `references/tomorrowos-sdk/protocol/capabilities.schema.json:1-22`; `references/tomorrowos-runtime/runtime/cms-commands.js:45-57` | `devices.capabilities_json` + validación antes de despachar comandos y publicar player/bundles |
| Política de contenido con `revision`, `syncMode`, playlists/items y schedules | `references/tomorrowos-sdk/protocol/policy.schema.json:1-64`; `protocol/item-schedule.schema.json:1-19` | Forma base del manifiesto de contenido (`/content/manifest`) y `content_versions`; añadir `sha256` por item, firma y `revision` monótona usada de verdad |
| `references` acotadas por pantalla (≤32 claves, regex, ≤500 chars) | `references/tomorrowos-sdk/protocol/policy.schema.json:20-25` | Límites de contrato para variables por pantalla si se añade personalización |
| Nonce de lanzamiento + `MessageChannel` + verificación de `event.source`/origin | `references/tomorrowos-runtime/runtime/platform-bridge.js:71-98,355-358,389-413`; `sdk/tomorrowos.js:13-15,200-206` | Si en el futuro se embeben widgets/apps de terceros en el kiosco, usar este patrón (más allowlist de métodos y permisos por app) |
| Normalización y rechazo de `..` en rutas ZIP | `references/tomorrowos-runtime/runtime/zip-extract.js:18-28` | Validación en extracción de paquetes en el agente (completando CRC, límites, firma) |
| Vocabulario de eventos de pairing y heartbeat (`hello/resume/pairing.code/verified/pong`) | `references/tomorrowos-runtime/runtime/pairing-session.js:126-228` | Nombres/UX del flujo de enrolamiento en nuestros endpoints/WebSocket, con semántica de seguridad correcta |

### Adaptar (mismo concepto, implementación y garantías nuestras)

| Qué | Evidencia de origen | Cambios obligatorios |
|---|---|---|
| Pairing de 6 caracteres | `pairing-code.ts:4-32`; `PLAYER_INSTALL.md:176-189` | Código **aleatorio** (no derivado de identidad), un solo uso, TTL 5–10 min, hash en DB, límite de intentos y rate limit por IP/dispositivo; canje por token de dispositivo aleatorio guardado como hash, con rotación/revocación; emparejar a `client_id/project_id/site_id/screen_id`; WebSocket autenticado con ese token antes de aceptar comandos/resultados |
| `device.hello`/`device.resume` y recuperación de pairing | `tomorrowos.ts:2931-2985,2994-3030`; `pairing-session.js:137-233` | Nunca reenviar token almacenado a un `hello` no autenticado; `hello` solo debe anunciar identidad y recibir código/estado; `resume` solo con prueba de posesión del token (hash/timing-safe o sesión corta); bind del socket solo tras verificar credencial |
| Update manager con versiones semver/no-semver | `version.js:13-24`; `update-manager.js:33-121` | Versión de bundle inmutable y monótona; `revision` entero/`published_at` controlado por servidor; rechazar downgrade salvo rollback explícito; manifiesto firmado (Ed25519) + `sha256` + `sizeBytes` + `minAgentVersion`/`minPlayerVersion`; verificar antes de instalar; health check real antes de confirmar activo |
| Estado `active/previous` en `localStorage` | `state.js:41-118` | Persistir estado deseado en servidor (`device_deployments`) y reconciliar en heartbeat; en cliente guardar solo caché de paquetes verificados con cuota y última versión conocida; soportar al menos 2 slots y limpieza de obsoletos |
| Extracción ZIP en navegador | `zip-extract.js:18-103` | Añadir verificación CRC32, límite de bytes descomprimidos y de entradas, rechazo de symlinks/rutas absolutas, allowlist de extensiones/MIME, búsqueda exacta de entry (sin fallback basename), verificación de firma/hash del paquete; preferir extracción en agente/servicio controlado |
| Auth de panel starter | `templates/cms-starter/cms-auth.ts:1-9,190-297` | No usar password único ni dejar rutas de dispositivo sin auth; usar nuestro esquema de usuarios/roles/sesiones y bearer de dispositivo ya definido en OpenAPI v1 |

### Descartar (no copiar ni portar)

- Runtime JS como base del kiosco o dependencia del player (`references/tomorrowos-runtime/README.md:11-13,127-138`).
- SDK Node `@tomorrowos/sdk` como dependencia del backend (multi-tenancy inexistente, Node/TS, stores propios, endpoints sin auth).
- Código de pairing permanente determinístico, secreto por defecto y tokens en claro (`pairing-code.ts:4-8,41-60`; `tomorrowos.ts:2961-2968,3002`; `postgres-store.ts:160-173`).
- Endpoints `/pairing/verify`, `/pairing/unpair`, `/devices`, `/playlists`, `/device/:id/*` sin autenticación (`tomorrowos.ts:2467-2560`).
- `sendCommandToSocket` con espera en memoria de 60 s y sin persistencia/idempotencia/firma (`tomorrowos.ts:1259-1318`).
- `device.firmware.update` Tizen-only (`cms-commands.js:55`) y cualquier control dependiente de `TomorrowOSHost`.
- ZIP extractor sin CRC/límites/firma (`zip-extract.js:53-122`) y `findZipEntry` por basename.
- `tomorrowos.packages`/CORS especiales del host Windows (`tomorrowos.ts:495-499`).
- Marca/nombre/logo TomorrowOS en producto, dominio o empresa (NOTICE `:15-26`).

---

## 6. Fragmentos pequeños y autocontenidos que valdría la pena portar (descripción, sin copiar)

> Licencia de todos los fragmentos propuestos: **Apache License 2.0**, Copyright 2026 TomorrowOS Pty Ltd (`references/tomorrowos-runtime/LICENSE:189-191`, `references/tomorrowos-sdk/LICENSE:189-191`). No se copió código a ningún archivo del proyecto. Si finalmente se reescribe una porción derivada, añadir atribución en `THIRD_PARTY_NOTICES.md`/NOTICE y nota de cambios (ver §8).

### 6.1 Máquina de estados de pairing y de actualización

**Pairing (idea a reescribir):** separar dos máquinas explícitas:

- Dispositivo: `UNPAIRED → CODE_SHOWN → RESUME_PENDING → PAIRED → OFFLINE` (con `RESUME_REJECTED → UNPAIRED`); el cliente muestra código solo cuando el servidor lo emite y guarda únicamente un token de dispositivo con TTL/rotación; heartbeat ping/pong y barrido de inactividad marcan offline.
- Servidor: `pending_code` (`code_hash`, `device_id`, `expires_at`, `attempts`, `used_at`) → al canjear emite credencial (`token_hash` en `device_tokens`, `expires_at`, `revoked_at`) → `device_sessions`/socket autenticado; nunca reenviar credenciales en un `hello` anónimo.
- Nuestro esquema ya tiene `enrollment_codes` (`code_hash`, `expires_at`, `used_at`) y `device_tokens` (`token_hash`, `expires_at`, `revoked_at`) (`db/schema.postgres.sql:96-117`); el patrón de eventos y UX de TomorrowOS (`references/tomorrowos-runtime/runtime/pairing-session.js:126-228`) sirve para nombrar los mensajes, no para copiar su verificación.

**Actualización (idea a portar/reescribir):** por `appId`/fuente, mantener como mínimo dos slots `active` y `previous`; descargar e instalar solo si la versión publicada es más nueva; conservar el manifiesto en caché para arranque offline; validar entry/health antes de confirmar; ante fallo de apertura, hacer rollback a `previous`, borrar el slot roto y, si no hay anterior sano, caer a fallback built-in. En Samba Media el estado autoritativo pasa al servidor (`device_deployments` con `active`/`previous`) y el agente/player solo refleja y reporta el resultado. Evidencia del patrón original: `references/tomorrowos-runtime/runtime/state.js:90-118`, `update-manager.js:23-121`, `bootstrap.js:189-212`.

### 6.2 Formato de manifiesto

Forma base (4 campos) y reglas de validación:

```json
{
  "appId": "string matching ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$",
  "version": "string <= 64, sin \\, / ni espacios",
  "packageUrl": "URL http(s) que termina en .zip o .wgt (resoluble respecto al manifiesto)",
  "entry": "ruta relativa HTML segura dentro del paquete"
}
```

- URL de manifiesto: si la fuente es un directorio (`https://host/app`), resolver `https://host/app/manifest.json`; añadir cache-busting en la consulta (`references/tomorrowos-runtime/runtime/manifest.js:68-90`).
- **No portar tal cual**: faltan `sha256`, `sizeBytes`, `signature`/`keyId`, `minRuntimeVersion`/`minPlayerVersion`, `publishedAt` y `revision`; `version` admite etiquetas no semver que en el original tratan cualquier cambio como actualización (`version.js:13-24`). Nuesta versión del contrato debe exigir HTTPS, hash+firma obligatorios, versión inmutable y gating de versión mínima.

---

## 7. Integración recomendada en nuestros contratos (propuesta, sin tocar archivos aún)

### 7.1 OpenAPI (`openapi/v1.yaml`)

- **`POST /enrollments` / `POST /device/enroll`**: alinear con pairing de un solo uso: código aleatorio con `ttlSeconds` (ya existe 60–3600 en `/enrollments`, `openapi/v1.yaml:14-40`), hash en `enrollment_codes`, rate limit e intentos máximos; respuesta con token de dispositivo una sola vez; errores genéricos para no filtrar si el código existe. El pairing de 6 caracteres puede mantenerse como formato UX, pero generado aleatoriamente con `expires_at` y `used_at`, nunca permanente.
- **`POST /device/heartbeat`**: extender el body con `protocolVersion`, `agentVersion`, `playerVersion`, `capabilities` (mapa `{ "<método>": { "supported": bool } }`, shape de `capabilities.schema.json:1-22`), `installedBundle` (`{appId, version, slot, sha256, lastError}`) y estado de reproducción; respuesta opcional con `desiredState`/`updateAvailable`/`rollback`, y rechazo de publicación si `agent_version`/`player_version` < mínimos.
- **`GET /content/manifest`**: documentar el manifiesto de contenido con `revision` entero monótono (usado por el cliente), `syncMode: "latest"|"snapshot"` (semántica explícita: `latest` reemplaza al aplicar, `snapshot` fija una versión inmutable), `playlists[]` con `items[] {url/assetId, type, sha256, durationMs, schedule}` y `references` acotadas (`policy.schema.json:1-64`, `item-schedule.schema.json:1-19`); envelope firmado (`signature`, `keyId`) o protegido por TLS+token; los `tagRule` internos se resuelven en servidor y no viajan al cliente; añadir `Cache-Control`/ETag por revisión.
- **`POST /agent/updates`**: especificar manifiesto de bundle con `{appId, version, packageUrl (https), entry, sha256, sizeBytes, minRuntimeVersion, minPlayerVersion, publishedAt, revision, signature, keyId}`; respuesta con acción `none|update|rollback`, slots `active`/`previous` y URL firmada de descarga. Validar `appId`/`entry`/extensión como en `manifest.js:25-65` más las garantías faltantes.
- **`/commands/{commandId}/ack` y `/result`**: mantener idempotencia por `commandId` + `deviceId`; documentar TTL/`expires_at`, reintentos con backoff y que el servidor no espera en memoria; el estado final se reconcilia por `command_results`/`command_executions` existentes (`db/schema.postgres.sql:162-220`). Añadir gating por `capabilities` y `min_*_version` antes de encolar.
- **`/screenshots`**: conservar el contrato actual; añadir razón de fallo estructurada para entornos sin display (Wayland/headless), como ya prevé `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md:15-16`.

### 7.2 PostgreSQL (`db/schema.postgres.sql`)

- `devices`: añadir `protocol_version text`, `capabilities_json jsonb` (validado contra schema), `capabilities_reported_at timestamptz`, `last_boot_at timestamptz`, `last_offline_at timestamptz` (ya existen `os`, `arch`, `agent_version`, `player_version`, `token_hash`, `last_seen` en `:72-92`).
- `content_versions`: ya tiene `version integer`, `manifest_json`, `sha256`, `min_agent_version`, `min_player_version`, `status` y `rollback_of` (`:119-133`); añadir `sync_mode text CHECK (... IN ('latest','snapshot'))`, `revision bigint`, `signature text`, `key_id text` y `references_json jsonb` acotado si se usa personalización por pantalla.
- `playlist_items`: añadir `asset_id uuid REFERENCES media(id)`, `sha256 text` (o derivarlo de `media`), `duration_ms integer` (hoy `duration_sec integer`, `:135-147`); validar `schedule_json` con JSON Schema (item vs playlist schedule) en backend.
- Nueva tabla `device_deployments` (o `player_deployments`): `device_id`, `bundle_id`/`app_id`, `version`, `slot active|previous`, `sha256`, `status` (`pending|downloaded|verified|active|failed|rolled_back`), `failure_reason`, `installed_at`, `activated_at`, `updated_at`; PK/único por `(device_id, slot)`. Sustituye el `localStorage` del Runtime como fuente de verdad y alimenta el rollback servidor→cliente.
- Nueva tabla `device_references` (`device_id`, `key`, `value`, `updated_at`, límites de 32 claves/500 chars) solo si se adopta el patrón de referencias por pantalla; alternativamente guardar en `devices.metadata_json`.
- `enrollment_codes`/`device_tokens`: reforzar con `attempts integer`, `max_attempts`, índice/limitación por cliente y `last_used_at`/`rotated_at`; ya usan hashes (`:96-117`) — mantener esa línea y no copiar el modelo en claro del SDK.
- `commands`: ya tiene `signature`, `key_id`, `expires_at`, `nonce` único y estados (`:162-176`); no hace falta cambiar el núcleo, solo documentar TTL/idempotencia y añadir `capability`/`min_version` en la validación de despacho.

### 7.3 Documentación (`docs/`)

- Actualizar `docs/ALGORITHM.md` (resolución de contenido, heartbeat, comandos, publicación/rollout, offline) con las secciones de máquina de estados de pairing, gating por capabilities y rollback OTA inspiradas en los patrones anteriores.
- Alinear `docs/V1_COMMAND_CATALOG_AND_ENROLLMENT.md` con el gating de versiones y el pairing de un solo uso.
- Dejar constancia de atribución Apache-2.0 si se reescriben fragmentos derivados (aunque no se copie literalmente el código).

---

## 8. Riesgos de adoptar TomorrowOS y mitigaciones

| Riesgo | Evidencia | Mitigación |
|---|---|---|
| Runtime no ejecutable sin host nativo Windows/Tizen | `references/tomorrowos-runtime/README.md:11-13,127-138` | No integrar Runtime; construir player web propio |
| Sin firmas/checksums en manifiesto, policy o ZIP | `references/tomorrowos-runtime/README.md:799`; `manifest.js:25-65`; `zip-extract.js:53-122` | Manifiesto y envelope firmados (Ed25519), `sha256` + `sizeBytes` obligatorios, verificación antes de instalar/activar; CRC y límites en ZIP |
| Zip bomb / path traversal / entry ambiguo | `zip-extract.js:18-28,86-90,105` | Límite de descompresión y entradas, sin symlinks, búsqueda exacta de entry, rechazo de métodos no soportados, extracción en entorno controlado |
| Robo de pairing token vía `device.hello` no autenticado | `tomorrowos.ts:2932,2961-2968` | No reenviar token en hello; autenticar socket con token/hash y sesión de corta duración; rotación y revocación |
| Código permanente determinístico con secreto por defecto | `pairing-code.ts:8,41-60`; `PLAYER_INSTALL.md:187` | Código aleatorio de un solo uso, TTL, hash, rate limit, intentos máximos |
| Tokens en claro en DB y navegador | `postgres-store.ts:160-173`; `pairing-session.js:208-212` | Guardar solo `token_hash`, token de vida corta/rotativo; nunca en `localStorage` sin protección adicional |
| Endpoints de gestión sin auth y sin multi-tenancy | `tomorrowos.ts:2467-2560`; `README.md:76` | Mantener nuestro auth por rol/tenant y bearer de dispositivo; RLS por `client_id` |
| Comandos efímeros sin idempotencia/TTL/firma | `tomorrowos.ts:1259-1318` | Usar nuestro outbox firmado, estados persistentes, ack/result separados y TTL ya modelados en `db/schema.postgres.sql:162-220` |
| API/protocolo cambiante (preview, 1.2.8 vs docs 1.1.8) | `README.md:11-13`; `package.json:3` vs `CHANGELOG.mdx:9` | Tratar cualquier detalle como inspiración, no como contrato estable; versionar nuestro propio contrato |
| Licencia/marca | `NOTICE:15-26,40-42` | Apache-2.0 con atribución y NOTICE si hay derivados; no usar nombre/logo TomorrowOS en producto/empresa/dominio |
| Procedencia incompleta de hosts Windows/Tizen | No clonados por falta de `LICENSE` | No basar decisiones ni código en esos repos; si se necesitan, revisar licencia primero |

---

## 9. Madurez, esfuerzo y veredicto final

**Madurez (0–5):**

- `tomorrowos-runtime`: **1.5/5** — Developer Preview, 6 commits, 0 estrellas, 0 releases, sin tests, dependiente de host no incluido, seguridad incompleta reconocida.
- `tomorrowos-sdk`: **2.5/5** — funcional y con variedad de stores/plantillas, versión npm activa y Dependabot, pero 1 estrella, 0 releases, sin tests, sin auth/multi-tenancy, comandos efímeros y pairing inseguro.
- `tomorrowos` (central): **2/5** — documentación ordenada y matriz de compatibilidad, pero docs desincronizadas respecto al SDK y sin código de producto.

**Esfuerzo estimado para aprovechar lo útil (1 dev):**

- Llevar los patrones a nuestros contratos/docs (OpenAPI, `docs/ALGORITHM.md`, schema PostgreSQL): **1–2 días**.
- Implementar en agente/player el manifiesto firmado + `sha256`, slots `active`/`previous`, health check, rollback y reconciliación por heartbeat: **3–5 días**.
- Endurecer extracción ZIP/paquetes (límites, CRC, verificación de firma, allowlist): **2–3 días**.
- Pairing de un solo uso + capabilities gating + endpoints: **2–3 días** (en gran parte ya hay tablas base en nuestro esquema).
- Total realista si se integra todo lo anterior con pruebas: **~1.5–2 semanas**. Integrar el Runtime o el SDK como dependencia costaría mucho más y dejaría deuda de seguridad y acoplamiento.

**Veredicto final:** **PATTERNS ONLY**. Usar los patrones y formas de contrato listados en §5–§7, reescritos en nuestro stack y con nuestras garantías de seguridad; descartar el código y el protocolo de transporte/autenticación de TomorrowOS. No hay integración directa recomendada.

---

## 10. Licencia, procedencia y atribución

- **Clones analizados**: los tres tienen `LICENSE` = Apache License 2.0 con `Copyright 2026 TomorrowOS Pty Ltd` (`references/tomorrowos/LICENSE:189-191`, `references/tomorrowos-sdk/LICENSE:189-191`, `references/tomorrowos-runtime/LICENSE:189-191`). Apache-2.0 es compatible con nuestro uso propietario/comercial.
- **NOTICE**: existe en `references/tomorrowos/NOTICE` y `references/tomorrowos-sdk/NOTICE`; **no existe** en `references/tomorrowos-runtime`. Contenido relevante: copyright, licencia Apache-2.0, aviso de marca (nombre/logo TomorrowOS **no** licenciados, no usar en producto/empresa/dominio ni implicar endoso, `NOTICE:15-26`), y obligación de preservar el NOTICE al redistribuir TomorrowOS o derivados (`NOTICE:40-42`).
- **Obligaciones si se reutiliza código derivado (Apache-2.0 §4)**: incluir copia de la licencia, conservar avisos de copyright y NOTICE, indicar cambios si se modificó, y no usar las marcas del proyecto. En la práctica, si se reescribe una pieza derivada, documentar procedencia y licencia en un `THIRD_PARTY_NOTICES.md`/NOTICE del proyecto.
- **Inconsistencia documental**: el README del Runtime (`:934-942`) afirma que el repo “debe incluir su propia licencia” antes de redistribuir, pero el archivo `LICENSE` Apache-2.0 sí está presente; el README está desactualizado y además falta `NOTICE`. Antes de copiar cualquier fragmento literal del Runtime, conviene aclarar con los mantenedores la procedencia del NOTICE, aunque Apache-2.0 en `LICENSE` es la licencia declarada del repo.
- **Repos no analizados**: `TomorrowOS_Windows` y `TomorrowOS_Tizen` no se clonaron porque no tienen `LICENSE`. Sin licencia, no hay permiso de reutilización; quedan fuera del alcance y no deben servir de base para código.
- **Cumplimiento del alcance de este spike**: no se modificó `references/`, no se hicieron commits y no se copiaron fragmentos de código; este informe se consolidó en `docs/spikes/tomorrowos.md`.
