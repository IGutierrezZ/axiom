# ODD: Pantalla de incrementos del panel: tablero legible y avisos de worktree accionables (panel-incrementos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/panel-incrementos.md`. Espejo Engram: `odd/panel-incrementos/tasks`.
> Rama: `inc/panel-incrementos` · worktree `C:\repos\axiom-wt\panel-incrementos\axiom`.

## Objetivo

Que la pantalla de incrementos del panel sea usable con cientos de cambios archivados y que los avisos de worktree desaparecido se resuelvan con un botón, sin copiar una orden a la terminal.

## Problema y porqué

- El tablero se ve mal: la columna Verify es la única ancha cuando está vacía (`ALWAYS_OPEN`) y las demás vacías se pliegan a franjas de texto vertical.
- La columna Archive vuelca todas las tarjetas archivadas (193 hoy, con 1500 sería inmanejable), tanto en el tablero como en la lista con el filtro «Archivados».
- El aviso «el worktree … figura en el registro local pero ya no existe» recomienda `axiom branch ensure`, que para un cambio ya fusionado (rama inexistente en local y en `origin`) recrearía una rama desde la integración: la acción equivocada. La correcta es `axiom branch done`, que marca la rama como ausente y borra la entrada del registro.

## Decisiones

- **Tablero.** Siete columnas del mismo ancho, sin franjas verticales ni `ALWAYS_OPEN`; el vacío se muestra igual en todas las fases. Scroll horizontal del contenedor en pantallas estrechas (a 640 px o menos se apilan, como hasta ahora).
- **Archive.** Los archivados van plegados por defecto en cualquier filtro: la cabecera muestra título y cuenta más un botón `aria-expanded`/`aria-controls` «Mostrar archivados» / «Ocultar archivados», recordado en las preferencias locales. Los cambios activos pendientes de archivar de esa fase siguen visibles. Al desplegar se pintan 20 tarjetas y «Mostrar 20 más» (patrón `.ix-more`); la lista con el filtro «Archivados» pagina igual. Las tarjetas archivadas son compactas.
- **Columna Archive del filtro «Activos».** Cuenta y lista todos los archivados SDD (se retira `RECENT_ARCHIVED = 3`); los documentos ODD integrados siguen fuera, como hasta ahora, y solo salen con «Archivados».
- **Datos estructurados.** El motor expone `StaleWorktree` (cambio, carril, rama, clase, ruta, `BranchExists`, acción `done`|`ensure`) y el aviso de texto se deriva de él. La cabecera `X-Axiom-Notes` no cambia de contenido (escenario vigente de `local-web-dashboard`); el panel pide los registros a `GET /api/branch/stale` y pinta un botón en las filas cuyo texto coincide con el aviso de un registro.
- **Acción.** `POST /api/branch/stale/resolve` `{change, lane, kind?}`: el servidor recalcula la lista, localiza la entrada y ejecuta en proceso `Done` (rama ausente) o `Ensure` en modo `worktree` (rama presente). Nunca acepta rutas ni órdenes del cliente. 404 si ya no es obsoleta; los rechazos de `ensure`/`done` salen como 409 tipado.
- La rama «existe» si hay referencia local o de seguimiento de `origin`, leída de ficheros (`refs/` y `packed-refs`): el listado nunca lanza procesos de git.

## Alcance autorizado

`internal/dashboard/assets/` (JS, CSS), `internal/dashboard/` (servicio, servidor, pruebas), `internal/branch/engine/` (listado, aviso, `StaleWorktree`, pruebas), `docs/` y la spec viva si cambia algo documentado.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales con `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. Sin binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Motor: `StaleWorktree`, aviso con `done` o `ensure` según exista la rama, y prueba en repos temporales de que `Done` limpia el registro de una rama ausente. Ruta: inline.
  - Commit `03cf7617f`. `go test ./internal/branch/engine -run "RegisteredChanges|MissingWorktreeWarning|DoneCleansTheRegistry|ODDWorktree"` ok. Verificado con git real que `Done` marca la rama ausente (`OutcomeAbsent`) y borra el registro.
- [x] T2 · Servicio y endpoints `GET /api/branch/stale` y `POST /api/branch/stale/resolve`, con pruebas y canario. Ruta: inline.
  - `go test ./internal/dashboard -run "StaleWorktree|Canary|Route|Origin|Mutat"` ok (ambas acciones, `done` y `ensure`, ejercitadas con git real).
- [x] T3 · Tablero: columnas iguales, Archive plegada, paginación de archivados en tablero y lista, tarjeta compacta, CSS y pruebas de assets. Ruta: inline.
  - `go test ./internal/dashboard -run "Increments|IncrementStyles|Assets|Workflow"` ok; `node --check` del módulo ok. No se probó en un navegador.
- [x] T4 · Avisos con botón en la pantalla (`confirmDialog`, resultado en línea, recarga) y pruebas de assets. Ruta: inline.
  - `go test ./internal/dashboard -run "Increments|IncrementStyles|Assets|Workflow|Canary"` ok; `node --check` ok. No se probó en un navegador.
- [ ] T5 · Spec viva, documentación y cierre. Ruta: inline.

## Spec viva

(Pendiente de T5.)

## Progreso y evidencia

- T1: 03cf7617f. T2: ver el registro de git (commit `feat(dashboard): endpoints de worktrees obsoletos`).

## Siguiente paso

T5.
