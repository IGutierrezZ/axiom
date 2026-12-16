# ODD: `axiom sync` registra CodeGraph en los agentes nativos que aún no lo tienen (codegraph-sync-agentes)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/codegraph-sync-agentes.md`. Espejo Engram: `odd/codegraph-sync-agentes/tasks`, proyecto `axiom`.
> Rama: `inc/codegraph-sync-agentes` · worktree `C:\repos\axiom-wt\codegraph-sync-agentes\axiom` · base `origin/main` `e95cdf973`.

Tipo: bug

## Objetivo

Que `axiom sync` deje el servidor MCP `codegraph` registrado en cada agente detectado cuyo destino de CodeGraph es nativo (`codegraph install --target <agente>`) y que aún no lo tiene. Hoy solo lo hace `axiom install`.

## Problema y porqué

Observado en la máquina del usuario (2026-12-16): los 14 agentes de `.kiro/agents` declaran `"@codegraph"` en `tools`, pero ningún `mcp.json` de Kiro registra `codegraph` (el de usuario estaba vacío). Arreglado a mano con `codegraph install --target kiro --location global --yes`.

Causa raíz:

- La concesión `@codegraph` (y `mcp__codegraph__codegraph_explore` de Claude) se emite solo con que CodeGraph esté seleccionado (`internal/cli/run.go:2423-2436`, `internal/components/sdd/prompts.go:161-205`). En sync, la selección también se infiere de la guía de cualquier agente (`internal/cli/sync.go:2149`).
- El registro del servidor en los agentes nativos solo lo hace la instalación de la community tool (`internal/components/communitytool/tool.go:186-211`). `codeGraphGuidanceSyncStep` (`internal/cli/sync.go:1106-1146`) solo concilia OpenCode.
- El destino `kiro` entró en `25f06b063` (2026-12-01). Quien instaló CodeGraph antes, o detectó el agente después, se queda con agentes que piden un servidor que no existe, y `sync` no lo repara.

## Alcance autorizado

- `internal/components/communitytool/` (función de conciliación de destinos nativos y sus pruebas).
- `internal/cli/sync.go` (paso `codegraph-guidance`) y sus pruebas.
- Este documento.

## Decisiones

- Un `codegraph install --target <destino> --location global --yes` por destino que falta, no una lista: CodeGraph rechaza la lista entera si no reconoce un destino (p. ej. una CLI anterior a 1.6.7 no conoce `kiro`), y eso tumbaría también los que sí entiende.
- Un fallo del instalador o un destino que sigue sin cablear no rompe `sync`: queda un aviso con la orden que lo repara. CodeGraph es una herramienta opcional.
- Solo se mira el cableado MCP (`hasCodeGraphToolWiring`), no la guía: la guía la refresca el mismo paso justo después.
- Solo corre con la CLI disponible, como la conciliación de OpenCode.
- Descartado condicionar la concesión `@codegraph` al cableado: en `sync` el paso de SDD corre antes que el de CodeGraph, así que la primera pasada quitaría la concesión en la misma ejecución que registra el servidor. Con la conciliación, concesión y servidor convergen.

## Modo TDD

Sin modo TDD configurado (ni `axiom.yaml` ni sesión). Comprobaciones funcionales: `go test ./internal/components/communitytool -run <pruebas> -count=1` y `go test ./internal/cli -run <pruebas> -count=1`.

## Tareas

- [x] T1 — `communitytool.ReconcileNativeCodeGraphTargets`: registra CodeGraph en los agentes nativos detectados sin cableado, destino a destino, y devuelve ficheros cambiados y avisos. `sync` la llama antes de refrescar la guía y pasa los avisos al informe. Pruebas unitarias. Ruta: inline (unidad < 100 líneas). El paso `codeGraphGuidanceSyncStep` se mueve a `internal/cli/sync_codegraph.go` para que `sync.go` no crezca (trinquete de tamaños: baja de 2375 a 2313 líneas).

## Impacto en la spec

Sin impacto en la spec
Motivo: RF-ORQ-34 ya exige la concesión `@codegraph` con CodeGraph activo; la corrección hace que el servidor al que apunta exista, sin cambiar ningún requisito.

## Criterios de aceptación

- Con Kiro detectado, la CLI disponible y sin `codegraph` en `~/.kiro/settings/mcp.json`, la conciliación ejecuta `codegraph install --target kiro --location global --yes` y devuelve el fichero cambiado.
- Un agente nativo ya cableado no lanza el instalador.
- Un fallo del instalador en un destino deja un aviso con la orden y no impide conciliar el siguiente.

## Progreso y evidencia

- `go test ./internal/components/communitytool -count=1`: ok (incluye las tres pruebas nuevas `TestReconcileNativeCodeGraphTargets*`).
- `go test ./internal/cli -run 'Sync' -count=1`: ok (incluye `TestCodeGraphGuidanceSyncStepRegistersMissingNativeTarget` y `...NativeTargetFailureIsANote`).
- `AXIOM_SIZE_BASELINE=update go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow`: ok, línea base de `sync.go` bajada.
- `gofmt -l` y `go vet` de los dos paquetes: limpios.
- No verificado: un `axiom sync` real con este binario (la máquina del usuario ya se arregló a mano) ni que Kiro en Windows resuelva `command: "codegraph"` (shim `.cmd` de npm) tras reiniciarlo.

- Commit de T1: `782660967`.

## Siguiente paso

PR hacia `main` cuando la persona lo pida (`scripts/axiom-worktree.ps1 pr codegraph-sync-agentes -Lane odd`).
