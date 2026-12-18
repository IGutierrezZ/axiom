# ODD: la guía de CodeGraph indica `projectPath` desde la maestra de un multirepo (codegraph-guia-projectpath)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/codegraph-guia-projectpath.md`. Espejo Engram: `odd/codegraph-guia-projectpath/tasks`, proyecto `axiom`.
> Rama: `fix/codegraph-guia-projectpath` · worktree `C:\repos\axiom-wt\codegraph-guia-projectpath\axiom`.

Tipo: bug

## Objetivo

Que la guía de CodeGraph que Axiom inyecta a los agentes diga que, con las herramientas MCP usadas desde la carpeta maestra de un multirepo, hay que pasar `projectPath` con la raíz del repositorio que contiene el código (H-228).

## Problema y porqué (verificado en `main` `ae87f63e3`)

- En un multirepo la sesión se abre en la maestra, que no es un repositorio git y no tiene `.codegraph/`. El servidor MCP de CodeGraph (`codegraph serve`, registrado sin raíz fijada) toma la raíz del cliente, es decir, la maestra, y esa raíz no tiene índice.
- La PR #542 (`9b0981ecc`) amplió el paso 2 de la guía para no ejecutar `axiom codegraph init` en la maestra y usar la raíz del repositorio de rol como `<project-root>`. El paso 6 sigue diciendo solo «Use `codegraph_explore` after initialization», sin mencionar `projectPath`.
- El README de `@colbymchenry/codegraph` 1.6.7 respalda el parámetro: «query any project that has a `.codegraph/` index by passing `projectPath`» (línea 498) y «Even when the server's own root has no `.codegraph/` index, the tools stay available: pass `projectPath` to query any indexed project» (línea 612). La línea 612 está bajo la tabla de herramientas MCP, así que aplica a todas las herramientas; el README no enumera el parámetro por herramienta.
- Resultado observado en F2/A2 de KVP25: CodeGraph falló y el agente resolvió con Grep/Read.

## Decisiones

- Se amplía el paso 6 de `CodeGraphGuidanceMarkdown` (`internal/components/communitytool/codegraph_guidance.go`) con una frase, en inglés como el resto de la guía: desde la maestra se pasa `projectPath` = `<project-root>` del paso 2, porque la raíz del servidor MCP no tiene índice, y si falta `<project-root>/.codegraph/` se inicializa antes como en el paso 4. No se añade un paso nuevo: la numeración no cambia.
- La inyección sustituye la sección gestionada por su marcador (`filemerge.InjectMarkdownSection`), no compara el texto con una versión conocida: un bloque inyectado con el texto anterior se actualiza solo. `isKnownUpstreamCodeGraphLine` y compañía detectan únicamente el bloque de CodeGraph sin marcador (instalador upstream) y no ven la frase nueva. Se añade una prueba que lo fija.
- La guía no está incrustada en ningún golden ni en ninguna copia versionada del repositorio: `git grep` de «Required order for structural/codebase questions», «CodeGraph-aware worktree placement» y la frase de #542 solo encuentra el `.go` y `tool_test.go`. No hay nada que regenerar.
- 2026-12-18: T2. `axiom archive integrate --odd codegraph-guia-projectpath` → «No había nada que integrar: la spec viva no cambia» (sin impacto declarado).
- **No se toca** `axiom codegraph init` (`internal/cli/codegraph.go`) ni el registro del MCP de CodeGraph.

## Impacto en la spec

Sin impacto en la spec
Motivo: ninguna capacidad de `openspec/specs/` fija el texto de la guía de CodeGraph (solo `sdd-orchestrator-assets` y `knowledge-profile-init` nombran CodeGraph, para el cableado de MCP), y #542 tampoco enmendó la spec.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales, con las pruebas nuevas vistas en rojo antes del arreglo. Ejecutor: `go test ./internal/components/communitytool -count=1` y `./internal/components/sdd` acotado con `-run`. No se compilan binarios (Cortex).

## Tareas

Ruta de todas: directa en línea (unidad de unas 5 líneas de producción, sin disparadores de delegación). Previsión: una PR.

- [x] **T1.** Paso 6 de la guía con `projectPath` y pruebas en `internal/components/communitytool/tool_test.go`: `TestCodeGraphGuidanceContainsLazyInitAndUsageRules` (frase nueva) y `TestInjectCodeGraphGuidanceUpdatesPreviousManagedBlock` (un bloque gestionado con el texto de #542 pasa al nuevo, una sola vez, y una segunda inyección no cambia nada).
- [ ] **T2.** Cierre: `pre-pr-check`, `axiom archive integrate --odd`, PR, checks obligatorios, merge commit y `done`. `archive integrate` hecho.

## Criterios de aceptación

- El bloque generado contiene la instrucción de pasar `projectPath` con `<project-root>` desde la maestra de un multirepo y de inicializar antes `.codegraph/` si falta.
- Un bloque gestionado con el texto anterior se actualiza al nuevo sin duplicar la sección, y repetir la inyección no cambia el fichero.
- La guía no recomienda `install`, `uninstall`, `upgrade` ni `uninit`, y `index` sigue limitado a la corrupción del índice.

## Progreso

- 2026-12-18: worktree creado sobre `main` `ae87f63e3`; documento creado.
- 2026-12-18: T1 (commit `3eeba74b6`). Rojo observado antes del texto: `TestCodeGraphGuidanceContainsLazyInitAndUsageRules` (faltaba la frase «When you use the MCP tools from the master folder…») y `TestInjectCodeGraphGuidanceUpdatesPreviousManagedBlock` (`first.Changed = false`). Verde después: `go test ./internal/components/communitytool -count=1` → `ok`; `go test ./internal/components/sdd -run 'CodeGraph|Guidance'` → `ok`; `go test ./internal/cli -run CodeGraph` → `ok`; `go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow` → `ok`; `gofmt -l` y `go vet` limpios. Golden y copias versionadas: ninguno incrusta la guía (`git grep` de sus frases solo encuentra el `.go` y las pruebas), nada que regenerar.
- 2026-12-18: T2. `axiom archive integrate --odd codegraph-guia-projectpath` → «No había nada que integrar: la spec viva no cambia» (sin impacto declarado).

## Siguiente paso

T2: `scripts/axiom-worktree.ps1 pr codegraph-guia-projectpath -Lane odd`, `wait`, merge commit y `done`.
