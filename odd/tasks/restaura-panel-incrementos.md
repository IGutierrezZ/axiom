# ODD: Devolver su documento a la feature panel-incrementos del 2026-12-01 (restaura-panel-incrementos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/restaura-panel-incrementos.md`. Espejo Engram: `odd/restaura-panel-incrementos/tasks`.
> Rama: `fix/restaura-panel-incrementos` · worktree `C:\repos\axiom-wt\restaura-panel-incrementos\axiom`.

## Objetivo

La sesión S36 de la ronda 3 (PR #509, fusión `478090ff6`) escribió su documento ODD en `odd/tasks/panel-incrementos.md`. Ese nombre ya era el documento de otra feature, la del 2026-12-01: «Pantalla de incrementos del panel: tablero legible y avisos de worktree accionables». S36 lo pisó, y también su espejo Engram `odd/panel-incrementos/tasks` (#2883).

Este cambio deshace esa sobrescritura:

- devuelve a `odd/tasks/panel-incrementos.md` la feature antigua;
- guarda el documento de S36 con un nombre propio;
- restaura los espejos de los dos documentos.

Este cambio no corrige ningún hallazgo de la ronda 3. No toca código ni la spec viva ya integrada.

## Alcance

- `odd/tasks/panel-incrementos.md`: vuelve a tener el contenido de `38def9153`. Es el mismo objeto git que el padre de `fe4ddddac`: `79a4af0164d0`, comprobado con `git hash-object`.
- `odd/tasks/panel-incrementos-r3.md`: es el documento de S36, movido con `git mv` sin cambiar su contenido.
- Espejos Engram:
  - `odd/panel-incrementos/tasks` vuelve a tener el documento antiguo;
  - `odd/panel-incrementos-r3/tasks` es el espejo nuevo del documento de S36.
- Fuera de alcance: la spec viva de `local-web-dashboard`. RF-WEB-61 y RF-WEB-56 se integraron en la PR #509 y quedan como están.

## La cabecera de `panel-incrementos-r3.md` cita el nombre antiguo

La cabecera del documento movido sigue diciendo `(panel-incrementos)`, `odd/tasks/panel-incrementos.md` y `odd/panel-incrementos/tasks`. Se queda así a propósito:

- `axiom branch guard` bloquea toda escritura del agente en `odd/tasks/panel-incrementos-r3.md` desde esta rama, porque espera `inc/panel-incrementos-r3`.
- `axiom branch ensure --change panel-incrementos-r3 --lane odd --branch fix/restaura-panel-incrementos --mode in_place` lo rechaza con `branch_checked_out_elsewhere` y no cambia nada.
- La coordinadora de la ronda decidió no rodear el guard. Por eso el documento conserva el texto con el que se fusionó.

Su fichero real es `odd/tasks/panel-incrementos-r3.md` y su espejo es `odd/panel-incrementos-r3/tasks`.

Dos operaciones se hicieron por Bash con git, antes de que el guard bloqueara la primera edición: `git mv` del documento de S36 y `git show 38def9153:odd/tasks/panel-incrementos.md` para restaurar el antiguo. El guard no vigila Bash. Esas dos operaciones mueven o restauran contenido sin editarlo.

## Tareas

- [x] T1 · Restaurar `odd/tasks/panel-incrementos.md` y mover el documento de S36 a `odd/tasks/panel-incrementos-r3.md`. Ruta: en línea.
  **Evidencia:** `git hash-object` del fichero restaurado da `79a4af0164d0`, igual que `38def9153:odd/tasks/panel-incrementos.md`; `git status` muestra el renombrado.
- [x] T2 · Restaurar el espejo `odd/panel-incrementos/tasks` con el documento antiguo y crear `odd/panel-incrementos-r3/tasks`. Ruta: en línea.
- [ ] T3 · PR a mano tras `gofmt -l` y `bash scripts/deadcode-ratchet.sh`; `wait`, fusión con commit de fusión y `done`.

## Verificación

- No hay código Go: `gofmt -l` y el deadcode ratchet son comprobaciones previas del procedimiento.
- La CI ejecuta las guardas que revisan `odd/tasks`, entre ellas `TestRepositoryLegacyIDResidues` y `TestCubreLinesUseExistingRFIDs`. Tienen que pasar con el documento movido.
- No se ejecuta `go test`, `go build` ni `go run` en local.

## Candidatos a hallazgo

- `axiom branch guard` no deja renombrar ni restaurar un documento ODD cuya rama ya no existe, y `ensure` no ofrece ninguna vía para hacerlo. `ensure --branch` con la rama actual se rechaza con `branch_checked_out_elsewhere`. Así, corregir el nombre o el contenido de un documento ODD ya fusionado obliga a dejar texto obsoleto o a rodear el guard.
- `scripts/axiom-worktree.ps1 new` no avisa si `odd/tasks/<slug>.md` ya existe de una feature anterior. Por eso S36 pudo pisar este documento.
