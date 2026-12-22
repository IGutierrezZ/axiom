# ODD: la guía de CodeGraph comprueba el índice, no la carpeta (codegraph-indice-real)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/codegraph-indice-real.md`. Espejo Engram: `odd/codegraph-indice-real/tasks`, proyecto `axiom`.
> Rama: `fix/codegraph-indice-real` · worktree `C:\repos\axiom-wt\codegraph-indice-real\axiom`.

Tipo: bug

## Objetivo

Que la guía de CodeGraph que Axiom inyecta a los agentes decida si inicializar por la existencia de `.codegraph/codegraph.db`, no por la de la carpeta `.codegraph/` (H-247). Y que la documentación diga qué `.codegraph/.gitignore` conviene versionar (H-245).

## Problema y porqué (verificado en `main` `8c14aa07b`)

- **H-247.** Los pasos 3, 4, 5 y 6 de `CodeGraphGuidanceMarkdown` (`internal/components/communitytool/codegraph_guidance.go:54-57`) miran si falta la carpeta. Un repositorio que versiona solo `.codegraph/config.json` y `.codegraph/.gitignore` tiene carpeta sin índice: el agente no inicializa y CodeGraph responde «isn't indexed». En F7.9, el agente siguió con Grep en `Kvp.Api`.
- CodeGraph 1.6.7 decide por el fichero: `isInitialized` (`lib/dist/directory.js`) exige `codegraph.db` con su esquema.
- **`axiom codegraph init` no se detiene con la carpeta sin base de datos.** `RunCodeGraph` (`internal/cli/codegraph.go`) no mira `.codegraph/`; valida la raíz y llama a `codegraph init`, que solo responde «Already initialized» si `isInitialized` es cierto. Coincide con F7.9: en `Kvp.App`, con la carpeta y sin base, terminó con salida 0. No hay que ampliar el alcance.
- **H-245.** CodeGraph reescribe un `.codegraph/.gitignore` que empieza por su cabecera `# CodeGraph data files` y no tiene una línea `*` (`isStaleDefaultGitignore`). Con esa línea no lo toca. Lo hace al inicializar y al abrir el índice, así que restaurarlo desde Axiom no sería estable.

## Alcance

- `internal/components/communitytool/codegraph_guidance.go` y `tool_test.go`.
- `docs/manual-de-inicio.md`, sección «CodeGraph en Uso Directo».
- Fuera: `internal/cli/codegraph.go`, `internal/assets/skills/_shared/**` e `internal/assets/claude/**`.

## Decisiones

- Cambian los pasos 3, 4, 5 y 6; la numeración se mantiene. El paso 3 explica que la carpeta sola no es un índice. El paso 6 cubre el repositorio de rol de un multirepo.
- Siguen igual las menciones de `.codegraph/` que no deciden nada: la regla de los worktrees y el final del paso 2.
- Ningún golden ni copia versionada incrusta la guía (`git grep` de sus frases solo encuentra el `.go` y sus pruebas): nada que regenerar.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` fija el texto de la guía de CodeGraph ni la condición para inicializar.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`; la coordinadora de la ronda exige rojo observado antes de verde. Ejecutor: `go test ./internal/components/communitytool -count=1 -run <patrón>`. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidades de menos de 100 líneas, sin disparadores de delegación). Previsión: unas 130 líneas, una PR.

- [x] **T1.** Pasos 3 a 6 de la guía con `codegraph.db` y pruebas en `tool_test.go`.
- [x] **T2.** `docs/manual-de-inicio.md`: formato recomendado de `.codegraph/.gitignore` versionado.
- [x] **T3.** Cierre: `axiom archive integrate --odd`, comprobaciones y evidencia.

## Criterios de aceptación

- La guía manda inicializar cuando falta `<project-root>/.codegraph/codegraph.db`, aunque exista la carpeta, también para el repositorio de rol de un multirepo.
- Ningún paso condiciona la inicialización a que falte la carpeta.
- El manual recomienda versionar el `.gitignore` con `*` y `!.gitignore`, y explica por qué.

## Progreso

- 2026-12-22: worktree creado sobre `main` `8c14aa07b`; documento creado.
- 2026-12-22: T1 (commit `ac41dc482`). Rojo antes del cambio: `go test ./internal/components/communitytool -count=1 -run 'TestCodeGraphGuidance|TestInjectCodeGraphGuidance'` → fallan `TestCodeGraphGuidanceContainsLazyInitAndUsageRules` (falta «Check for `<project-root>/.codegraph/codegraph.db`») y `TestCodeGraphGuidanceChecksTheIndexNotTheFolder` (4 frases ausentes y 5 condiciones sobre la carpeta). Verde después: `go test ./internal/components/communitytool -count=1` → `ok`; `./internal/components/sdd -run 'CodeGraph|Guidance'`, `./internal/cli -run CodeGraph` y `./internal/sizeratchet` → `ok`; `gofmt -l` y `go vet` del paquete, limpios.
- 2026-12-22: T2 (commit `a940e142a`). Sección «CodeGraph en Uso Directo» del manual, contrastada con `GITIGNORE_CONTENT` e `isStaleDefaultGitignore` de CodeGraph 1.6.7. `go test ./internal/workspace -count=1 -run Doc` → `ok`.
- 2026-12-22: T3. `axiom archive integrate --odd codegraph-indice-real` → «No había nada que integrar: la spec viva no cambia». Sin ejecutar: `scripts/pre-pr-check.sh` (lo lanza `pr`) y la batería completa (CI).

## Relación con `origin/main`

- `origin/main` ha avanzado 7 commits desde la base. `git merge-tree` no da conflictos. `docs/pi.md`, que describía la condición antigua, ya está retirado allí: no queda documentación por corregir.

## Siguiente paso

Autorización del usuario para publicar: `scripts/axiom-worktree.ps1 pr codegraph-indice-real -Lane odd`, `wait`, merge commit y `done`.
