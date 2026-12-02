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
  - Commit `065252d46`. `go test ./internal/branch/engine -run "RegisteredChanges|MissingWorktreeWarning|DoneCleansTheRegistry|ODDWorktree"` ok. Verificado con git real que `Done` marca la rama ausente (`OutcomeAbsent`) y borra el registro.
- [x] T2 · Servicio y endpoints `GET /api/branch/stale` y `POST /api/branch/stale/resolve`, con pruebas y canario. Ruta: inline.
  - `go test ./internal/dashboard -run "StaleWorktree|Canary|Route|Origin|Mutat"` ok (ambas acciones, `done` y `ensure`, ejercitadas con git real).
- [x] T3 · Tablero: columnas iguales, Archive plegada, paginación de archivados en tablero y lista, tarjeta compacta, CSS y pruebas de assets. Ruta: inline.
  - `go test ./internal/dashboard -run "Increments|IncrementStyles|Assets|Workflow"` ok; `node --check` del módulo ok. No se probó en un navegador.
- [x] T4 · Avisos con botón en la pantalla (`confirmDialog`, resultado en línea, recarga) y pruebas de assets. Ruta: inline.
  - `go test ./internal/dashboard -run "Increments|IncrementStyles|Assets|Workflow|Canary"` ok; `node --check` ok. No se probó en un navegador.
- [x] T5 · Spec viva, documentación y cierre. Ruta: inline.
  - `axiom archive integrate --odd panel-incrementos`: `prov:WEB:1` → `RF-WEB-54` en `local-web-dashboard` y `openspec/INDEX.md`. No hay documentación en `docs/` que describa el tablero ni el aviso.
- [x] T6 · Corrección de la CI de la PR #400: `TestResolveOmitsAMissingWorktreeWithANote` (`internal/sddstatus`) esperaba la continuación `ensure` con una rama que no existe; ahora espera `done`. RF-CLI-07 no fija el comando. Ruta: inline.
  - `go test ./internal/sddstatus/ -count=1` ok.

## Spec viva

Se añade un requisito a `local-web-dashboard`: el endpoint de worktrees desaparecidos. Lo demás (columnas iguales del tablero, archivados plegados y paginados, botón en el aviso) es presentación de la pantalla y no está descrito en la spec: la cabecera `X-Axiom-Notes` y su escenario vigente no cambian; solo el texto de la continuación del aviso, que la spec no fija.

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Worktrees Desaparecidos con su Acción (RF-WEB-54)

El servidor DEBE responder a `GET /api/branch/stale` con las entradas del registro local de ramas, de los carriles `sdd` y `odd`, cuyo worktree ya no existe, cada una con su cambio, carril, clase (`change` o `archive`), rama, ruta del worktree, si la rama sigue existiendo (`branch_exists`, en local o como rama de seguimiento de `origin`), la acción que la resuelve (`action`) y el aviso de texto que la nombra. La acción es `ensure` si la rama existe y `done` si no: restaurar el worktree de una rama ya inexistente recrearía una rama de un cambio terminado. La consulta es de solo lectura y NO DEBE lanzar procesos de git. El servidor DEBE responder a `POST /api/branch/stale/resolve` con `{change, lane, kind}`: recalcula la lista, localiza la entrada y ejecuta en proceso `done` (rama ausente) o `ensure` en modo `worktree` (rama presente); NUNCA acepta rutas ni órdenes del cliente. Una entrada que ya no es obsoleta DEBE responder `404`, un rechazo de `done` o `ensure` un `409` tipado con su código y su continuación, y un nombre, carril o clase no válidos un `400`.

#### Scenario: Una rama inexistente se limpia del registro

- **DADO** una entrada del registro local de `x` cuyo worktree y cuya rama ya no existen
- **CUANDO** se solicita `GET /api/branch/stale`
- **ENTONCES** la entrada de `x` lleva `branch_exists` falso y la acción `done`
- **Y** `POST /api/branch/stale/resolve` con `{"change":"x","lane":"sdd"}` responde `200`, borra la entrada del registro y no crea ninguna rama

#### Scenario: Una rama existente se restaura

- **DADO** una entrada del registro local de `x` cuyo worktree no existe pero cuya rama sí
- **CUANDO** se solicita `POST /api/branch/stale/resolve` con `{"change":"x","lane":"sdd"}`
- **ENTONCES** la respuesta es `200` con la acción `ensure` y el worktree de la rama vuelve a existir

#### Scenario: Una entrada ya resuelta responde 404

- **DADO** un cambio que ya no figura como worktree desaparecido
- **CUANDO** se solicita `POST /api/branch/stale/resolve` para él
- **ENTONCES** la respuesta es `404`
```

## Correcciones de la revisión

- El texto de confirmación del aviso con rama inexistente decía que solo se borraba la entrada del registro. Es falso: `done` procesa todas las ramas del cambio en todos sus repositorios, elimina las fusionadas con su worktree, conserva las no fusionadas y borra del registro las entradas de las ramas ausentes. El botón pasa a «Cerrar con done», el diálogo lo explica y el resultado resume lo eliminado, lo conservado y lo que ya no existía; un 409 o un resultado parcial se muestra como «No se completó: …» con su continuación.
- La existencia de la rama la decide ahora git, como `Done` (rama local y, si no, la de seguimiento de `origin`), solo para entradas con worktree desaparecido; si git no responde, se cae a leer las referencias de los ficheros.
- Con el filtro «Archivados» la sección de archivados se abre por defecto (paginada de 20 en 20); en los demás filtros sigue plegada salvo que lo recordado diga lo contrario.
- El estado «Ejecutando…» se ve en la línea de estado de los avisos hasta que la recarga repinta, y los botones quedan deshabilitados mientras tanto.

## Progreso y evidencia

- T1 `065252d46`, T2 `58fd233f7`, T3 `3cfecc9eb`, T4 `238d24c7f`, T5: commit de cierre (spec viva).

## Siguiente paso

PR #400 abierta; fusionar cuando pasen los checks obligatorios y ejecutar `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-54
    capability: local-web-dashboard
    requirement: Worktrees Desaparecidos con su Acción (RF-WEB-54)
```
