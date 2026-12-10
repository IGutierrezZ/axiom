# ODD: la instalación por agente guarda la selección explícita (S35 · ronda 3)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/instalacion-seleccion.md`.
> Espejo de recuperación en Engram: topic `odd/instalacion-seleccion/tasks`, proyecto `axiom`.

Tipo: bug

## Objetivo

- **H-146 (P2, corregir).** `axiom setup --agent <a> --skills <lista>` guarda la lista explícita (y `--component`/`--sdd-mode`) en el estado aunque el estado previo no tuviera la selección configurada, de modo que `sync` la restaura y `doctor` muestra `project:skill_stack` (H-74, RF-SKI-09).
- **H-132 (P3, mejorar o documentar).** Decidir si el hook del pre-flight acepta respuestas ya decididas sin `AskUserQuestion` y, si no, documentar por qué.

## Exploración

### H-146

- Causa confirmada en `main` (`6834b8e59`): `mergeExplicitAgentInstallState` (`internal/cli/run.go:433-443`) solo copia `Components`, `Skills` y `SDDMode` explícitos cuando `merged.SelectionConfigured` ya era verdadero. `MergeAgents` (`internal/state/state.go:315-358`) copia `SelectionConfigured` del estado previo.
- El camino explícito por agente pasa por `persistInstallState` (`internal/cli/install_state_persist.go:20-25`); sin `--agent` se usa `mergeFullInstallState` (`run.go:360-383`), que sí copia la selección entera.
- En un proyecto nuevo, `Store.Read` (`internal/state/store.go:75-91`) devuelve la semilla global con `ProjectView`, que conserva `SelectionConfigured` del global; si el global no tenía selección configurada (caso de F7.2), la lista explícita se pierde y `.axiom/state.json` sale sin `skills`.
- Consecuencias: `skillStackDoctorChecks` sale en `len(installed.Skills) == 0` (`internal/cli/doctor_skill_stack.go:26-29`) y `RestorePersistedSelection` (`internal/cli/sync.go:439-442`) tampoco restaura nada, así que un `sync` posterior vuelve al conjunto de skills por defecto.
- `newState` lleva la selección completa de esta ejecución (`run.go:337`, `SetSelection(input.Selection)`); sin `--component` son los componentes por defecto (`internal/cli/validate.go:33-42`), sin `--skills` es `nil` (`validate.go:91-94`), que significa «conjunto por defecto».
- **Dónde más pasa:** `SelectionConfigured` se consulta además en `internal/agents/discovery.go:111` (ámbito de agentes, no selección), `internal/app/app.go:447` (argumentos de `sync` por permisos) y `sync.go:440`. Solo `run.go:433` descarta una selección explícita; los demás leen el estado ya guardado y quedan bien con la corrección.
- **Decisión del triaje sigue válida.** Corrección: si el estado previo no tiene selección configurada y la orden trae algún campo de selección explícito, se adopta la selección completa de esta ejecución (lo que se acaba de instalar), con `SelectionConfigured`. Un `--agent` sin campos de selección no fija nada (se conserva el comportamiento).
- Pruebas que lo reproducen (RED en la CI): `TestMergeExplicitAgentInstallStateAdoptsExplicitSelectionWithoutPriorOne` y `TestDoctorShowsSkillStackAfterExplicitAgentInstallWithoutPriorSelection` (`internal/cli/run_state_test.go`, `internal/cli/doctor_skill_stack_test.go`).

### H-132

- El hook solo concede autoridad a una llamada `AskUserQuestion` del padre emparejada por id con su `tool_result` con `toolUseResult.answers` (`internal/cli/sdd_preflight_hook.go:252-334`). La doctrina instalada dice que los valores escritos por el modelo, los resúmenes, las sesiones previas y el texto de agentes hijos no establecen autoridad (`internal/components/sdd/session_preflight.go:31`), y la spec viva lo exige: «el texto del modelo NO crea autoridad» (`openspec/specs/sdd-preflight-configuration/spec.md:534`, escenario de la línea 569).
- En las sesiones hijas de la ronda 2 (S14, S23), las respuestas «decididas» llegaron en el primer mensaje de la sesión, que escribe otra sesión (la coordinadora), no la persona; en la transcripción ese mensaje es un registro `user` indistinguible de uno tecleado. Aceptarlo convertiría texto de un modelo en autoridad y rompería RF-PRE-09.
- **Decisión:** documentar por qué no (la ficha lo admite). Se mejora la causa de denegación del hook para que lo diga y cómo resolverlo en un paso (preguntar una vez; la persona elige la respuesta ya decidida), y se documenta en `docs/agents.md`. Las instrucciones instaladas no cambian, así que no hay goldens que regenerar.
- **Dónde más pasa:** el plugin de OpenCode aplica la misma regla con `question` (`docs/agents.md:137`); VS Code Copilot no instala el hook (`docs/agents.md:179`). No se cambian.

## Impacto en la spec

Sin impacto en la spec
Motivo: H-146 restaura el comportamiento que ya exige RF-SKI-09 (H-74) y H-132 solo documenta la regla de autoridad que la spec ya fija (`sdd-preflight-configuration`, RF-PRE-09).

## Tareas

TDD: desactivado como ejecución local (Cortex XDR impide `go test`, decisión del 2026-12-10); el RED y el GREEN se ven en la CI de la PR. Comprobaciones locales: `gofmt -l`, `go vet` de los paquetes tocados y `bash scripts/deadcode-ratchet.sh`.

- [x] **T1 · H-146** — `mergeExplicitAgentInstallState` adopta la selección explícita sin selección previa; pruebas de fusión, de restauración en `sync` y de `doctor`. Ruta: inline (unidad < 100 líneas). Commit `453dbb3f6`; GREEN en la CI de la PR.
- [x] **T2 · H-132** — causa de denegación del hook explica que las respuestas decididas fuera de la pregunta nativa no cuentan; `docs/agents.md`; prueba de la causa. Ruta: inline. Commit `89efe0927`; GREEN en la CI de la PR.
- [x] **T3 · Cierre** — `axiom archive integrate --odd instalacion-seleccion`, PR a mano, `wait`, merge y `done`.

## Criterios de aceptación

- Tras `setup --agent X --skills go-testing` sobre un estado sin selección configurada, el estado guarda `selection_configured: true` y `skills: [go-testing]`; `RestorePersistedSelection` devuelve esa lista; `doctor` presenta `project:skill_stack`.
- Un `--agent X` sin campos de selección sobre ese estado no fija la selección.
- La denegación del hook nombra que las respuestas decididas en el prompt o por otra sesión no son autoridad.

## Verificación en F7

- F7.3: tras `axiom setup --scope workspace --agent claude-code --skills go-testing` en el proyecto de prueba, `axiom doctor` muestra `project:skill_stack` (fila H-74) y `axiom sync` no reinstala el conjunto por defecto.

## Progreso

- Worktree `C:\repos\axiom-wt\instalacion-seleccion\axiom`, rama `fix/instalacion-seleccion`.
- T1 y T2 con commit; `axiom archive integrate --odd` sin nada que integrar (sin impacto en la spec). PR a mano tras `gofmt -l` y el deadcode ratchet; RED y GREEN en la CI.
- CI: `TestProductionSizesDoNotGrow` falló porque `run.go` creció (2974 → 2983); las funciones de fusión del estado pasan a `install_state_persist.go` y la línea base de `run.go` baja a 2881.

## Candidatos a hallazgo

- (ninguno)
