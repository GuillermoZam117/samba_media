# Reglas del repositorio

Este archivo es la regla de entrada para cualquier persona o agente que trabaje en Samba Media.
Si una instrucción de una tarea contradice estas reglas, se detiene y se pide aclaración al owner
del repositorio; no se asume una excepción.

## 1. Regla obligatoria: Sprint Gate

**Ningún sprint se cierra, se acepta ni se pasa al siguiente hasta que el Sprint Gate esté
aprobado por Product Owner, Tech Lead y QA.** "Pasar de sprint" incluye: iniciar la planificación
o ejecución del siguiente sprint, desplegar a producción, declarar demo/release y marcar
historias como `Done`. Staging solo se usa para validación/UAT; no cuenta como release.

El gate exige que existan, estén actualizados y estén aprobados **todos** estos artefactos:

1. Backlog priorizado y refinado.
2. Sprint plan (objetivo, alcance, capacidad, calendario, dependencias, riesgos y plan de pruebas).
3. User stories con criterios de aceptación verificables.
4. Tasks por cada user story (responsable, estimación, estado y tareas de prueba).
5. Definition of Ready (DoR) cumplida por historia.
6. Definition of Done (DoD) cumplida por historia.
7. Set de pruebas **smoke, unit, integration y e2e** planificado, ejecutado y con evidencia.
8. Lista de UAT ejecutada y firmada por el Product Owner/cliente.

No se acepta "aprobado con pruebas pendientes", ni compensar el gate con trabajo del siguiente
sprint. La aprobación verbal no cuenta: debe quedar registrada en el checklist del sprint.

- Proceso completo: [`docs/delivery/README.md`](docs/delivery/README.md)
- Checklist oficial: [`docs/delivery/SPRINT_GATE_CHECKLIST.md`](docs/delivery/SPRINT_GATE_CHECKLIST.md)

## 2. Reglas de trabajo

- **Trazabilidad:** toda historia debe enlazar su task, pruebas y evidencia de UAT. Sin enlaces no
  se considera cumplida.
- **Calidad:** no se marca una historia `Done` sin code review, pruebas verdes y criterios de
  aceptación demostrados.
- **Defectos:** un P0/P1 abierto bloquea el gate. Un P2 requiere triage y aceptación explícita.
- **Seguridad:** no se aceptan waivers para fallos de seguridad, pérdida de datos o exposición de
  secretos. Los secretos nunca se commitean.
- **Referencias upstream:** `references/` es solo lectura y está ignorado por Git. No se copia
  código de ahí sin revisar licencia y registrar la atribución en `THIRD_PARTY_NOTICES.md`.
- **Contratos primero:** cambios de API, esquema o protocolo actualizan `openapi/`, `db/` y la
  documentación correspondiente en el mismo cambio.
- **Alcance:** un cambio no relacionado con la historia se saca a otra historia/task; no se mezcla
  en el mismo PR.

## 3. Definición de "aprobado"

Un artefacto está aprobado cuando:

- tiene responsable y fecha;
- cumple el contenido mínimo definido en `docs/delivery/README.md`;
- fue revisado por alguien distinto de quien lo implementó;
- su evidencia es reproducible (comando, reporte de CI, log o enlace estable);
- queda registrado en el checklist del sprint.

Si falta cualquiera de estas condiciones, el gate se rechaza.
