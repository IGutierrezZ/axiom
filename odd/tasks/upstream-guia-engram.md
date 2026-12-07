# ODD: Traer de gentle-ai la guía del orquestador, el protocolo de Engram y los modelos ODD de Claude (upstream-guia-engram)

## Objetivo

Re-derivar en Axiom (sin cherry-pick) los cambios de gentle-ai (`origin/main` = `413c4f92`) a la guía del orquestador, al protocolo de Engram y a los modelos de los subagentes ODD de Claude Code que la revisión del 2026-12-07 marcó como ADOPTAR o PARCIAL, y entregarlos en una sola PR.

## Problema y porqué

- El protocolo de Engram manda guardar «IMMEDIATELY» tras cada disparador y «mem_save NOW» en el autochequeo: una petición con varios arreglos produce un guardado, y a menudo un turno, por arreglo (`aa985662`).
- El Writer trigger dice «launched together» y un padre puede leerlo como un lanzamiento por turno; upstream midió 989 s frente a 373 s en tres módulos (`ca01204a`).
- La viñeta «Read back both writes» no dice cómo leer: los agentes escriben scripts de comparación y repiten escrituras tras un sync parcial (`b08033d8`).
- El cierre ODD no dice cuándo se cierra: el trabajo autorizado se para ante una prueba ausente o un hijo pendiente (`3ccb9458` + `a559c650`).
- Nada dice qué hace el padre cuando un worker agota sus correcciones (`6daddcf1`), ni que el verificador independiente no repite la suite del writer (`1ac23b15`).
- El resolvedor de skills pasa un conjunto fijo de rutas y los hijos reanudados releen lo ya leído (`746f9a91` + `2d324391`).
- Las pruebas de `internal/cli` ejecutan `codex --version` real y el resultado depende del PATH de la máquina (`eb55b120`).
- En Claude Code las delegaciones orgánicas usan siempre el modelo `default`; Codex ya tiene clases `odd-explorer`/`odd-worker`/`odd-verify` (`internal/model/codex_model.go:115-119`) (`e91ab5e4`, adoptado por decisión del coordinador con el visto bueno del usuario).

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora. Rama `feat/upstream-guia-engram`, worktree `C:\repos\axiom-wt\upstream-guia-engram\axiom`. Sin work item: `axiom change start` responde `not_applicable`.
- **`64b0ebc0` no se aplica** (decisión del coordinador): `work-unit-commits` conserva «implementation» en su disparador (`internal/assets/skills/work-unit-commits/SKILL.md:3`) porque Axiom cierra cada tarea ODD con un commit de unidad de trabajo.
- **Continuidad: solo la regla de cierre.** De `3ccb9458`/`a559c650` se trae la versión final de la regla de cierre ODD (`routing.go:77`). No se traen el traspaso de defectos al proveedor (`provider-defect-report.md`), la adjudicación de superficies del writer ni «herramienta antes que texto / agrupar decisiones», que choca con la regla de una pregunta cada vez (`.claude/CLAUDE.md`). Tampoco el `Native Checking Contract` ni `CONTRACT_SEMVER`, que Axiom no tiene.
- **Correcciones agotadas y verificador (T5, T6).** Axiom no tiene «Correction bounds» ni el agente `gentle-ai-verify`; el sitio equivalente es el Delegated Verification Gate de `internal/assets/skills/_shared/sdd-orchestrator-sections.md:52-61` (comprobado), que se aplica solo al trabajo no SDD. Cada regla entra como viñeta nueva en ese gate; el método completo del verificador (sonda en scratch, setup con un reintento) no se trae: es el prompt de un agente que Axiom no instala.
- **Rutas de skill (T7).** Las dos frases van en `internal/assets/skills/_shared/skill-resolver.md` (pasos 3 y 4): Axiom no tiene `odd-orchestrator-sections.md` ni los prompts `gentle-ai-*`.
- **Sonda de Codex (T8).** Solo `internal/cli`: en Axiom `agentguidance` no llama a `ValidateGPT56Runtime` (sus únicos llamantes de producción son `internal/cli/run.go:2592` e `internal/components/engram/inject.go:464`, y `go list -test -deps ./internal/components/agentguidance` no incluye `internal/components/engram` ni `internal/cli`), así que su `TestMain` no hace falta: no aplica.
- **Modelos ODD de Claude (T9).** En Axiom la tabla «Model Assignments» del CLAUDE.md la escribe el componente SDD (`internal/components/sdd/inject.go:3281`, `renderClaudeModelAssignmentsSection`) con las asignaciones guardadas en `claude_phase_assignments`, y `axiom sync` (también en workspace) ya la regenera; no hace falta el paso de guía «solo prompt» de upstream (`internal/cli/sync.go` de `e91ab5e4`). Se re-deriva así:
  - Claves nuevas `odd-explorer`, `odd-worker` y `odd-verify` en `claudePhaseNames` (`internal/model/claude_model.go:157`): el panel las ofrece y `ClaudePhaseAssignmentProblems` las admite.
  - No entran en `ClaudeModelPresetBalanced`: una clase sin asignación propia hereda la fila `default` (igual que `ResolveClaudeAssignment` de upstream). Así, cambiar `default` sigue moviendo la delegación orgánica, como hoy.
  - La tabla gana tres filas y el texto cambia: explorador o mapeador → `odd-explorer`; writer → `odd-worker`; verificador independiente → `odd-verify`; el resto de delegaciones genéricas → `default`. Para esas cuatro filas se pasa `model` y, salvo que la fila diga `default`, `effort` como parámetros de la herramienta Agent; se omite `effort` si la herramienta no lo ofrece. Los agentes SDD/JD instalados llevan su esfuerzo en el frontmatter.
  - Panel: etapa nueva «Delegación ODD» entre Revisión y Otros, y el valor por defecto de cada clase es el de `default` (el guardado o el de Axiom).
  - Kiro no cambia (upstream retiró sus filas ODD; Axiom nunca las tuvo).

## Alcance autorizado

`internal/assets/engram/protocol.md`, `internal/components/engram/testdata/protocol-full.md` y pruebas de `internal/components/engram` (no `inject.go` ni `download.go`); `internal/components/agentguidance/**`; `docs/trigger-rules.md`; `internal/assets/skills/_shared/sdd-orchestrator-sections.md` y `skill-resolver.md`; `internal/cli/protocol_probe_test.go` y una prueba nueva en `internal/cli`; `internal/model/claude_model.go`; la tabla de modelos de `internal/components/sdd/inject.go`; la parte de modelos del panel (`internal/dashboard/service_models.go`, `assets/js/core/phasemodels.js`, sus pruebas); goldens afectados de `testdata/golden/`; `docs/usage.md` y `docs/agents.md` en lo que toca; `openspec/specs/` solo mediante `## Spec viva`.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones por tarea: `gofmt`, `go vet` de los paquetes tocados y `go test -run` acotado de esos paquetes (en `internal/cli`, siempre con `-run`); goldens regenerados con `-run … -update`. La batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 700 líneas, la mitad en goldens regenerados.

## Tareas

- [x] T1 · Engram guarda una vez por petición (`aa985662`): `protocol.md`, `testdata/protocol-full.md`, goldens `engram-antigravity-rulesmd` y `engram-codex-instructions`, prueba de cadencia con captura on y off. Commit `87329c4af`. Comprobaciones: `go vet` y `go test ./internal/components/engram` en verde; `go test ./internal/components -run TestGoldenEngram` en verde tras `-update` de los dos goldens; `go test ./internal/assets -run 'Engram|Protocol'` en verde. `testdata/protocol-old-codex-instructions.md` es un fixture heredado y conserva el texto antiguo a propósito.
- [x] T2 · Writer trigger «launched together in one turn» (`ca01204a`): `delegation.go`, `docs/trigger-rules.md`, prueba y goldens. Comprobaciones: `go test ./internal/components/agentguidance` y `./internal/assets` en verde; `go test ./internal/components -run TestGolden -update` cambia una línea en 11 goldens; `go test ./internal/components/sdd -run 'Delegat|Trigger|Orchestrator|Budget|Size'` en verde. Commit `a979834dd`.
- [x] T3 · Seguimiento ODD simple (`b08033d8`): viñeta de relectura y espejo en `routing.go`, «un límite de líneas del usuario es un techo» en la viñeta de tamaño, prueba. El bloque de routing no tiene golden (`go test ./internal/components -run TestGolden -update` no cambia nada). Comprobaciones: `go test ./internal/components/agentguidance` en verde. El párrafo ODD de `persistence-contract.md` de upstream no existe en Axiom: no aplica. Commit `16ca78233`.
- [x] T4 · Regla de cierre ODD (`3ccb9458` + `a559c650`, versión final): `routing.go` paso 7 abre con «Close only when no runnable authorized step remains», el chequeo fallido que se diagnostica y repite dentro de sus límites, «hedged wording is not a stop» y el canon de continuidad; el resto del paso 7 se conserva detrás. Prueba `routing_close_test.go`. No choca con RF-RUT-18: la regla no crea ninguna parada ODD, solo nombra el stop explícito del usuario. Comprobaciones: `go test ./internal/components/agentguidance`, `go test ./internal/components -run TestGolden` y `go test ./internal/components/sdd -run 'Stop|Routing|Delegat|Language'` en verde. Commit `b1e88f43e`.
- [x] T5 · Correcciones agotadas (`6daddcf1`): viñeta «Exhausted corrections» en el Delegated Verification Gate, prueba `internal/components/sdd/verification_gate_test.go` (gate compartido y orquestadores de Claude Code y Codex) y 11 goldens. Comprobaciones: `go test ./internal/components/sdd -run 'TestVerificationGate|Budget|Size|Antigravity|Shared|Orchestrator|Claude'`, `go test ./internal/assets` y `go test ./internal/components -run TestGolden` tras `-update`, en verde. La viñeta de upstream vivía en «Correction bounds», que Axiom no tiene; tampoco se trae la regla de construcción del RED. Commit `5b97f5e57`.
- [x] T6 · Verificador sin repetir la suite (`1ac23b15`): viñeta «Independent verifier» en el Delegated Verification Gate (no repite la suite del writer salvo el comando fallido exacto del usuario; método por tipo de cambio), prueba en `verification_gate_test.go` y 11 goldens. No se traen el método en scratch, el reintento único del setup ni los «probes» duraderos: son el prompt del agente `gentle-ai-verify`, que Axiom no instala. Comprobaciones: las mismas que T5, en verde. Commit `5ae41c605`.
- [x] T7 · Rutas de skill por tarea y reanudación (`746f9a91` + `2d324391`): paso 2 de `skill-resolver.md` (rutas ajustadas a los ficheros y acciones de la tarea, nunca un conjunto fijo) y paso 3 (un sub-agente reanudado no relee salvo cambio, detalle perdido por compactación o petición del delegador); prueba `internal/assets/skill_resolver_test.go`. No se traen los informes compactos de `gentle-ai-worker` ni la nota de `paths-injected` de upstream. Comprobaciones: `go test ./internal/assets` en verde; el texto no tiene copias en goldens. Commit `41d326336`.
- [x] T8 · Sonda de Codex fijada en `TestMain` de `internal/cli` (`eb55b120`) con `MinimumGPT56RuntimeVersion`, también para el stand-in de subproceso, y prueba `codex_runtime_probe_hermetic_test.go` que lo fija. `agentguidance` no la dispara (ver «Decisiones»): no aplica. Comprobaciones: `go vet ./internal/cli`; `go test ./internal/cli -run 'TestMainPinsCodex|Codex|Engram'` y las 334 pruebas restantes de los 18 ficheros de prueba de `internal/cli` que nombran Codex (por nombre exacto con `-run`), en verde. En esta máquina no hay `codex` en el PATH, igual que en la CI.
- [ ] T9 · Clases `odd-explorer`/`odd-worker`/`odd-verify` en Claude Code (`e91ab5e4`): claves, tabla «Model Assignments», panel, documentación, `## Spec viva` integrada.

Ruta: todas en línea (unidades de menos de unas 100 líneas de código propio cada una, con el mapa ya hecho; ningún disparador de delegación).

## Criterio de terminado

- Ninguna copia instalada del protocolo de Engram dice «IMMEDIATELY» ni «mem_save NOW».
- La guía renderizada contiene cada regla nueva y las pruebas la fijan.
- `internal/cli` no depende de `codex` en el PATH.
- El CLAUDE.md generado tiene las filas `odd-explorer`, `odd-worker` y `odd-verify`, y el panel las ofrece en su etapa.
- `pre-pr-check.sh` y los checks obligatorios de la PR en verde.

## Registro

- 2026-12-07: documento creado tras explorar upstream y Axiom. Evidencia del análisis en «Decisiones».
