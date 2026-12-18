# ODD: texto de sdd-init ante un openspec existente (S62)
> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/sdd-init-texto-bootstrap.md`, en la rama `fix/sdd-init-texto-bootstrap` (worktree `C:\repos\axiom-wt\sdd-init-texto-bootstrap\axiom`, creado desde `origin/main` `8003f9499` el 2026-12-18).
> Espejo de recuperación en Engram: topic `odd/sdd-init-texto-bootstrap/tasks`, proyecto `axiom`.
> Sesión hija S62 de la ronda 9 de correcciones tras la prueba de migración. Hallazgo: H-223.
Tipo: bug
## Objetivo
Que `sdd-init`, ante un `openspec/` que ya existe (multirepo migrado, con specs y cambios archivados), diga exactamente qué crea y que nunca toca `openspec/specs/**` ni `openspec/changes/**`, sin pedir permiso para «actualizar los ficheros bootstrap».
## Problema y porqué
- En F7.8 F2, la «SDD Init Guard» lanzó `sdd-init` en un multirepo migrado (`openspec/` con 57 ficheros y cambios archivados, sin `openspec/config.yaml`). El subagente se detuvo y pidió autorización para «actualizar los ficheros bootstrap existentes»: una frase ambigua que parece tocar los cambios archivados.
- El origen está en `internal/assets/skills/sdd-init/SKILL.md`: la regla «If `openspec/` already exists, report what exists and ask before updating it» y la fila `mode=openspec` «Create/update openspec bootstrap files only».
- Lo que `sdd-init` escribe de verdad (`references/init-details.md`, `_shared/openspec-convention.md`) es `openspec/config.yaml`, las carpetas vacías `openspec/specs/`, `openspec/changes/` y `openspec/changes/archive/` si faltan, y `.atl/skill-registry.md`; en `hybrid` y `engram`, observaciones en Engram. Nunca escribe en `openspec/specs/**` ni en `openspec/changes/**`.
## Alcance autorizado
- `internal/assets/skills/sdd-init/SKILL.md` y `references/init-details.md`.
- Una prueba de contrato en `internal/assets` y los siete golden `testdata/golden/sdd-*-skill-sdd-init.golden`.
- Este documento.
- No toca: la «SDD Init Guard» de `sdd-orchestrator-sections.md` (ver decisiones), `openspec/specs/`, Azure DevOps.
## Restricciones
- El texto de las skills está en inglés y se mantiene en inglés; este documento, los commits y los mensajes, en español.
- Pruebas locales solo de los paquetes tocados, acotadas con `-run` salvo `internal/assets` y `internal/catalog`, que son pequeños. Sin `AXIOM_TEST_BUILD_BINARIES=1`. Sin identificadores heredados numéricos nuevos.
- Fuente canónica: `internal/assets/skills/**`. `git ls-files .agents/skills/sdd-init .claude/skills/sdd-init .kiro/skills/sdd-init` no devuelve nada: esas copias no están versionadas y no hay nada que regenerar. Lo versionado que incrusta el texto son los siete golden.
## Modo de trabajo
- TDD: activado para este arreglo (fuente: instrucción de la sesión); ejecutor `go test ./internal/assets`. RED con la prueba de contrato contra el texto antiguo, GREEN con el nuevo.
- Rutas: todas las tareas en línea (cambio de texto de unas pocas líneas; sin disparador de delegación).
- Entrega: `single-pr`. Previsión ~60 líneas, golden incluidos; `axiom.yaml` no declara umbral que se supere.
## Exploración
Base: `origin/main` `8003f9499`.
- `SKILL.md` línea 41 (regla de `openspec/` existente) y línea 48 (fila `mode=openspec`) son las únicas con «update»; las filas `hybrid` («Do both Engram and openspec persistence.») y `none` no dicen «update» y no se tocan.
- `references/init-details.md`, sección «OpenSpec Skeleton», ya dice que `sdd-init` crea `specs/` vacío; ahí encaja la frase «never modifies specs or changes».
- Los golden que incrustan `SKILL.md` son siete (`opencode`, `cursor`, `gemini`, `vscode`, `kiro`, `codex`, `antigravity`), generados por `TestGoldenSDD_*` de `internal/components/golden_test.go` con `-update`. `init-details.md` no está en ningún golden.
- `git grep` de «ask before updating», «Create/update openspec» y «bootstrap files» fuera de `testdata/golden`: no quedan menciones del texto antiguo en `internal`, `.agents`, `.claude`, `.kiro`, `openspec` ni `docs`.
## Tareas
- [x] **T1 · H-223.** Texto de la skill, prueba de contrato y golden. `SKILL.md`: la regla de `openspec/` existente nombra lo que se crea (`config.yaml` si falta, o solo sus claves `testing:`/`strict_tdd`/`projects:` si existe; las tres carpetas vacías si faltan; `.atl/skill-registry.md`), prohíbe crear, modificar, mover o borrar nada en `openspec/specs/**` y `openspec/changes/**` (archivados incluidos) y solo pide permiso si el `config.yaml` existente cambiaría; la fila `mode=openspec` queda en «Create `openspec/config.yaml` and the missing empty skeleton directories; never touch `openspec/specs/**` or `openspec/changes/**`.». `init-details.md` repite que `sdd-init` nunca modifica specs ni changes. Ruta: inline. Evidencia: `TestSDDInitNeverTouchesSpecsOrChanges` (`internal/assets/sdd_init_existing_openspec_test.go`); RED con el texto antiguo restaurado (`git stash` de `internal/assets/skills`): fallan las 9 comprobaciones; GREEN con el nuevo: `ok internal/assets`. Golden regenerados con `go test ./internal/components -run '^TestGoldenSDD_(OpenCode|Cursor|Gemini|VSCode|Kiro|Codex|Antigravity)$' -update` y verificados sin `-update`: `ok`; el `git diff` toca solo los siete `sdd-*-skill-sdd-init.golden` (2 líneas cada uno). `go test ./internal/assets ./internal/catalog -count=1`: `ok`. `gofmt -l internal/assets internal/components`: vacío. Commit `7a9db1f62`.
- [x] **T2 · Cierre.** Este documento, el espejo Engram (`odd/sdd-init-texto-bootstrap/tasks`) y la comprobación de la spec viva: sin impacto (declarado arriba con su `Motivo:`), por lo que no hay `## Spec viva` ni `axiom archive integrate`. Sin Go de producción tocado: el deadcode ratchet no aplica.
## Criterios de aceptación
- `SKILL.md` de `sdd-init` no contiene «ask before updating it» ni «Create/update openspec bootstrap files», y contiene la prohibición de tocar `openspec/specs/**` y `openspec/changes/**`.
- Los siete golden coinciden con las skills incrustadas.
- La CI de la PR pasa los checks obligatorios.
## Impacto en la spec
Sin impacto en la spec
Motivo: la spec viva no describe el texto de `sdd-init` (`git grep -i sdd-init -- openspec/specs` solo encuentra la lista de agentes Kiro por fase); el cambio aclara una instrucción que ya reflejaba lo que escribe `sdd-init`.
## Decisiones
- No se toca la «SDD Init Guard» (`sdd-orchestrator-sections.md`): el cambio era opcional, incrusta la sección en una docena de plantillas y golden y la ambigüedad nacía en la skill de `sdd-init`, no en el orquestador. Queda como candidato.
## Verificación en F7
- En un multirepo migrado sin `openspec/config.yaml`, `sdd-init` informa de que creará `openspec/config.yaml`, las carpetas que falten y `.atl/skill-registry.md`, y no pide autorización para «actualizar ficheros bootstrap». No verificado aquí: requiere un agente real.
## Candidatos a hallazgo
- **H-236.** La «SDD Init Guard» (`internal/assets/skills/_shared/sdd-orchestrator-sections.md`) dice que `sdd-init` se lanza «silently» sin avisar de que no modifica specs ni changes. Añadir una línea allí obliga a regenerar los golden de todas las plantillas que incrustan la sección. P3, opcional.
## Progreso
- 2026-12-18: exploración hecha; T1 y T2 hechas; pendiente la CI de la PR.
## Siguiente paso
`pr`, `wait`, comprobar checks, fusionar con merge commit y `done`.
