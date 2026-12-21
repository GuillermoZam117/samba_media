# Third-Party Notices

Samba Media se construye con núcleo propio. Los repositorios de `references/` se usaron
únicamente en modo lectura para evaluar arquitectura, seguridad y patrones; **no se ha copiado
código de ellos a este proyecto** y `references/` está ignorado por Git (no se distribuye).

Si en el futuro se incorpora o reescribe un fragmento derivado de alguno de estos proyectos, debe
añadirse aquí su aviso de copyright y licencia, junto con una nota de los cambios realizados.

| Proyecto | Repo | Versión analizada | Licencia | Uso actual en Samba Media |
|---|---|---|---|---|
| ScreenTinker | https://github.com/screentinker/screentinker | `v3.4.0` (`21dc34c7b1742c447614a0e0646fcc9245f204e3`) | MIT | Solo patrones (OTA/rollout, SSRF guard, capabilities, proof-of-play). Sin código copiado. |
| Tilecast | https://github.com/gbyo/tilecast | `v1.6.0` (`9b4d72986844f4e918ceacabd9619ad29f95a4c3`) | AGPL-3.0 (core/Studio/players); SDKs/contratos Apache-2.0 según `LICENSING.md` | Solo patrones (pairing, cola persistente, OTA firmado/canary, CAS). Sin código copiado. |
| Vitrail | https://github.com/edkahall/vitrail | `v1.1.0` (`bf448246e91ac8c6b77688d3da4b61d3ac370f08`) | AGPL-3.0-or-later | Solo patrones (RLS PostgreSQL, content store atómico, rollback, PoP). Sin código copiado. |
| TomorrowOS | https://github.com/TomorrowOS/TomorrowOS | `63f722236248b5cc9daa6f7d5fd75dcedf2c228a` | Apache-2.0 | Solo patrones de contrato (manifiesto, slots `active`/`previous`, capabilities, policy, bridge). Sin código copiado. |
| TomorrowOS SDK | https://github.com/TomorrowOS/TomorrowOS_SDK | `f2bedf8a184d6181f2bdbc45ee9b6f8be96dd645` | Apache-2.0 | Análisis de pairing/comandos/policy; descartado como dependencia. Sin código copiado. |
| TomorrowOS Runtime | https://github.com/TomorrowOS/TomorrowOS-Runtime | `247aa62596b875e7538567e30355e647a5e01012` | Apache-2.0 (el README está desactualizado) | Análisis de manifiesto/actualización/rollback/ZIP; descartado como runtime. Sin código copiado. |
| balena-supervisor | https://github.com/balena-os/balena-supervisor | `v20.1.2` (`840b4ddd5f33eafdef7b25019d4e65899224a958`) | Apache-2.0 (`LICENSE.md`; `package.json`) | Solo patrones del agente (target-state, reconcile, update locks, healthcheck, API local). Sin código copiado. |

## Repositorios no utilizados

- `TomorrowOS_Windows` y `TomorrowOS_Tizen`: no incluyen archivo `LICENSE`; no se clonaron ni se
  usó su código.
- AISignX, Castmill, MeshCentral, DisplayGrid y `openBalena`: no clonados; solo se revisaron
  metadatos/licencias para descartarlos o posponerlos.
- SambaPOS (repositorios oficiales/comunitarios): no se encontró un repo oficial con licencia
  reutilizable; no se copió código.

## Marcas

Ninguna marca, logo o nombre de los proyectos anteriores (ScreenTinker, Tilecast, Vitrail,
TomorrowOS, balena, MeshCentral, etc.) se usa en el producto ni implica endoso. Las marcas
pertenecen a sus respectivos titulares.

## Licencias AGPL

Tilecast y Vitrail son AGPL-3.0. Cualquier reutilización de código o derivado de esos repositorios
queda fuera de este aviso y requiere revisión legal previa; hasta ahora solo se han usado como
referencia de patrones y decisiones de diseño.
