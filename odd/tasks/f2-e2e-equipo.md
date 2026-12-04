# ODD: prueba de punta a punta del flujo de un equipo nuevo (f2-e2e-equipo)

## Objetivo

Una prueba Go que recorre, en proceso y sobre un repositorio temporal, lo que hace un equipo nuevo con Axiom: `init`, `sync --agent claude-code`, un cambio SDD con su sello, sus puertas y su integración en la spec viva, un cambio ODD con `## Spec viva` integrado con `archive integrate --odd`, y al final `archive check-ids`.

## Problema y porqué

- Cada orden tiene sus pruebas, pero ninguna encadena el recorrido completo de un equipo que empieza: un cambio que rompe el paso de una orden a la siguiente (lo que escribe `init` y lee `branch ensure`, lo que deja el sello y piden las puertas, lo que integra la spec viva y comprueba `check-ids`) no lo detecta nada.
- `e2e/organicruntime` compila el binario real; en local choca con el EDR, que borra los binarios sueltos. La prueba nueva corre en proceso.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño aprobado por el usuario el 2026-12-03).
- **Dónde corre.** En cada PR, sin etiqueta de compilación. Si superase un minuto, pasaría a la nocturna con etiqueta (decisión del usuario, 2026-12-03). Tarda unos 7 s: se queda en cada PR.
- **Aislamiento.** HOME, USERPROFILE, XDG, `LOCALAPPDATA` y `APPDATA` en un temporal propio; gitconfig global de `testenv.GitConfig` con identidad fija y `GIT_CONFIG_NOSYSTEM`; `AXIOM_NO_SELF_UPDATE=1` y `AXIOM_NO_PERSISTENT_PATH=1`; sin remoto, sin `--fetch` y sin `publish`.

## Revalidación contra `main` (`a13aebb15`, 2026-12-04)

- `e2e/` solo tiene `organicruntime`.
- Grupo `rest` de `go-tests`: `.github/workflows/ci.yml:356-372` (sin cambios). La variante con agentes reales ya no está en `ci.yml:812-892` sino en `ci.yml:913-935`.
- `app.RunArgsFrom(args, stdout, startDir)` sigue en `internal/app/app.go:85`, pero solo despacha `sync` (y `install`, `doctor`, `update`…). `init`, `branch`, `sdd` y `archive` se despachan en `cmd/axiom/main.go` (paquete `main`): `initCommand` (`:1747`), `cli.RunBranch` (`:300`), `runSDD` (`:2023`) y `runArchive` (`:1593`), que un paquete de `e2e/` no puede importar.
- `axiom archive integrate` solo admite `--odd`; el cambio SDD se integra con `axiom sdd archive-integrate`.
- **Desvío:** la prueba vive en `cmd/axiom/team_flow_e2e_test.go` y no en `e2e/`: es el único paquete donde se ejercitan en proceso los despachadores reales de todas las órdenes del recorrido. Sigue en el grupo `rest` de `go-tests` (sin etiqueta) y en el `rest` de `windows-full-suite.yml`, que selecciona por paquete.

## Alcance autorizado

- T1: `cmd/axiom/team_flow_e2e_test.go` (nuevo, solo prueba) y este documento.
- Fuera de alcance: cambiar el comportamiento de las órdenes.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go test ./cmd/axiom -run 'TestNewTeamFlowEndToEnd$' -count=1 -v` y pasos rotos a propósito que la hagan fallar (revertidos).

## Entrega

`single-pr`: una PR con un commit por unidad de trabajo. Previsión: unas 400 líneas (real: unas 310 de prueba más este documento).

## Tareas

- [x] T1 · Prueba E2E en proceso: `init`, `sync --agent claude-code`, recorrido SDD hasta `sdd archive-integrate`, recorrido ODD hasta `archive integrate --odd` y `archive check-ids`; medir el tiempo y comprobar que un paso roto la hace fallar.
  - Recorrido de `TestNewTeamFlowEndToEnd`: repositorio con un commit en `main`; `init --worktree-mode in_place` (comprueba `axiom.yaml` y el registro en el hub del HOME temporal); `sync --agent claude-code` por `app.RunArgsFrom` (comprueba `.claude/CLAUDE.md`, `.claude/settings.json`, una skill y `.mcp.json`); SDD: `branch ensure --mode in_place`, `sdd kickoff seal --execution-style checkpointed`, artefactos con un requisito `prov:a:1`, las puertas `spec`, `design`, `tasks` y `role-apply:fullstack` aprobadas (comprueba `gates.yaml` con `kickoff.LoadGates`: orden, decisión y resumen del artefacto), fusión `--no-ff` en `main`, `branch ensure --archive` y `sdd archive-integrate` (la spec viva lleva el número definitivo y ningún provisional); ODD: `branch ensure --lane odd`, documento con `## Spec viva` y `prov:b:1`, `archive integrate --odd` (spec `informes` con su número definitivo, documento reescrito con `## Identificadores asignados`); y `archive check-ids` en verde.
  - Tiempo (Windows con EDR, 2026-12-04): el recorrido tarda entre 6,8 y 7,5 s; el paquete con `-run`, entre 9 y 17 s con la compilación.
  - Roturas a propósito (revertidas): forzar `--check` en `archive integrate --odd` (`internal/cli/archive_integrate.go:169`) hace fallar la prueba al no encontrar `openspec/specs/informes/spec.md`; quitar la fusión antes de `branch ensure --archive` la hace fallar con código 1 en ese paso.
  - Commit `79a75e578`.

Ruta: T1 en línea (una sola unidad de comportamiento; sin motivo para delegar un escritor). Exploración previa delegada a un explorador de solo lectura (más allá del presupuesto de evidencia en línea).

## Criterio de terminado

- `go test ./cmd/axiom -run 'TestNewTeamFlowEndToEnd$'` pasa en local y en la CI de la PR, en menos de un minuto.
- Un paso roto a propósito la hace fallar.
- `scripts/pre-pr-check.sh` en verde.
