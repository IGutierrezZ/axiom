# ODD: retirar los plugins comunitarios de OpenCode (retirar-plugins-opencode)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/retirar-plugins-opencode.md`. Espejo Engram: `odd/retirar-plugins-opencode/tasks`.
> Rama: `inc/retirar-plugins-opencode` · worktree `C:\repos\axiom-wt\retirar-plugins-opencode\axiom`.

## Objetivo

Axiom deja de instalar, comprobar y actualizar `opencode-subagent-statusline` y `opencode-sdd-engram-manage`. Conserva `axiom uninstall opencode-plugin <id>` para quien aún los tenga.

## Problema y porqué

- Nadie puede instalarlos ya: solo los ofrecía la interfaz de terminal, retirada en `a5a53dd31`.
- `axiom upgrade` sí los actualiza a la última versión publicada, sin versión fijada por Axiom. `opencode-subagent-statusline` 2.x exige OpenCode 2, y Axiom solo admite estos plugins en OpenCode 1.
- Sistemas pide que Axiom no descargue componentes de terceros sin versión fijada.

Decisión del usuario (2026-12-23): retirarlos en lugar de fijarlos.

## Decisiones

- **No se toca la configuración de nadie.** Quien los tenga los conserva y los gestiona OpenCode; Axiom no los borra sin que se pida.
- **La desinstalación respeta el resto de `tui.json`.** Hoy descarta las entradas de otros plugins escritas como `[paquete, opciones]`. Como pasa a ser la única operación de Axiom sobre ese fichero, se corrige aquí, y reconoce también `paquete@versión` y la forma con opciones.
- **Fuera:** los plugins propios de Axiom para OpenCode (`internal/components/sdd`), que no cambian.

## Alcance autorizado

`internal/components/opencodeplugin`, `internal/update` (y `upgrade`), `internal/cli`, `internal/model`, `internal/opencode`, sus pruebas y documentación.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales. En este equipo no se ejecutan binarios de Go; las pruebas las pasa la CI.

## Entrega

`single-pr`, un commit por tarea. Diff formado sobre todo por borrados.

## Tareas

- [x] T1 · Retirar la comprobación y la actualización (`internal/update`). Ruta: inline. Commit: `ae250858e`.
- [x] T2 · Retirar la instalación y corregir la desinstalación (`opencodeplugin`, `internal/cli`, `internal/model`). Ruta: inline. Commit: `73d98d678`.
  - Prueba nueva: `TestUninstallKeepsOtherTUIEntriesVerbatim` (entradas con opciones, con versión y de nombre parecido).
- [x] T3 · Nota de retirada, `versionado.md`, `usage.md` y guías del código. Ruta: inline.

## Comprobaciones

En local: `gofmt -l`, `go vet` y `scripts/deadcode-ratchet.sh`. Las pruebas de Go, en la CI.

## Impacto en la spec

Sin impacto en la spec
Motivo: ningún requisito vivo menciona estos plugins.
