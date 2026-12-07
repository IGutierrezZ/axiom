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

- [x] T1 · Engram guarda una vez por petición (`aa985662`): `protocol.md`, `testdata/protocol-full.md`, goldens `engram-antigravity-rulesmd` y `engram-codex-instructions`, prueba de cadencia con captura on y off. Commit `6d01624e9`. Comprobaciones: `go vet` y `go test ./internal/components/engram` en verde; `go test ./internal/components -run TestGoldenEngram` en verde tras `-update` de los dos goldens; `go test ./internal/assets -run 'Engram|Protocol'` en verde. `testdata/protocol-old-codex-instructions.md` es un fixture heredado y conserva el texto antiguo a propósito.
- [x] T2 · Writer trigger «launched together in one turn» (`ca01204a`): `delegation.go`, `docs/trigger-rules.md`, prueba y goldens. Comprobaciones: `go test ./internal/components/agentguidance` y `./internal/assets` en verde; `go test ./internal/components -run TestGolden -update` cambia una línea en 11 goldens; `go test ./internal/components/sdd -run 'Delegat|Trigger|Orchestrator|Budget|Size'` en verde. Commit `81b0631c5`.
- [x] T3 · Seguimiento ODD simple (`b08033d8`): viñeta de relectura y espejo en `routing.go`, «un límite de líneas del usuario es un techo» en la viñeta de tamaño, prueba. El bloque de routing no tiene golden (`go test ./internal/components -run TestGolden -update` no cambia nada). Comprobaciones: `go test ./internal/components/agentguidance` en verde. El párrafo ODD de `persistence-contract.md` de upstream no existe en Axiom: no aplica. Commit `7564d80f8`.
- [x] T4 · Regla de cierre ODD (`3ccb9458` + `a559c650`, versión final): `routing.go` paso 7 abre con «Close only when no runnable authorized step remains», el chequeo fallido que se diagnostica y repite dentro de sus límites, «hedged wording is not a stop» y el canon de continuidad; el resto del paso 7 se conserva detrás. Prueba `routing_close_test.go`. No choca con RF-RUT-18: la regla no crea ninguna parada ODD, solo nombra el stop explícito del usuario. Comprobaciones: `go test ./internal/components/agentguidance`, `go test ./internal/components -run TestGolden` y `go test ./internal/components/sdd -run 'Stop|Routing|Delegat|Language'` en verde. Commit `f759cf3a5`.
- [x] T5 · Correcciones agotadas (`6daddcf1`): viñeta «Exhausted corrections» en el Delegated Verification Gate, prueba `internal/components/sdd/verification_gate_test.go` (gate compartido y orquestadores de Claude Code y Codex) y 11 goldens. Comprobaciones: `go test ./internal/components/sdd -run 'TestVerificationGate|Budget|Size|Antigravity|Shared|Orchestrator|Claude'`, `go test ./internal/assets` y `go test ./internal/components -run TestGolden` tras `-update`, en verde. La viñeta de upstream vivía en «Correction bounds», que Axiom no tiene; tampoco se trae la regla de construcción del RED. Commit `7f176e7e4`.
- [x] T6 · Verificador sin repetir la suite (`1ac23b15`): viñeta «Independent verifier» en el Delegated Verification Gate (no repite la suite del writer salvo el comando fallido exacto del usuario; método por tipo de cambio), prueba en `verification_gate_test.go` y 11 goldens. No se traen el método en scratch, el reintento único del setup ni los «probes» duraderos: son el prompt del agente `gentle-ai-verify`, que Axiom no instala. Comprobaciones: las mismas que T5, en verde. Commit `527eefd05`.
- [x] T7 · Rutas de skill por tarea y reanudación (`746f9a91` + `2d324391`): paso 2 de `skill-resolver.md` (rutas ajustadas a los ficheros y acciones de la tarea, nunca un conjunto fijo) y paso 3 (un sub-agente reanudado no relee salvo cambio, detalle perdido por compactación o petición del delegador); prueba `internal/assets/skill_resolver_test.go`. No se traen los informes compactos de `gentle-ai-worker` ni la nota de `paths-injected` de upstream. Comprobaciones: `go test ./internal/assets` en verde; el texto no tiene copias en goldens. Commit `d5a46978b`.
- [x] T8 · Sonda de Codex fijada en `TestMain` de `internal/cli` (`eb55b120`) con `MinimumGPT56RuntimeVersion`, también para el stand-in de subproceso, y prueba `codex_runtime_probe_hermetic_test.go` que lo fija. `agentguidance` no la dispara (ver «Decisiones»): no aplica. Comprobaciones: `go vet ./internal/cli`; `go test ./internal/cli -run 'TestMainPinsCodex|Codex|Engram'` y las 334 pruebas restantes de los 18 ficheros de prueba de `internal/cli` que nombran Codex (por nombre exacto con `-run`), en verde. En esta máquina no hay `codex` en el PATH, igual que en la CI. Commit `63608c77b`.
- [x] T9 · Clases `odd-explorer`/`odd-worker`/`odd-verify` en Claude Code (`e91ab5e4`): claves en `claude_model.go` (heredan `default`, fuera del preset), tabla «Model Assignments» recorrida por `model.ClaudePhaseNames()` con las tres filas y la regla de `model`/`effort` de la herramienta Agent, línea del asset de Claude, panel (valores por defecto de las clases = `default`, destino `.claude/CLAUDE.md`, etapa «Delegación ODD»), `docs/usage.md` y `## Spec viva` integrada. Comprobaciones: `go test ./internal/model -run Claude`, `go test ./internal/components/sdd -run 'Claude|Budget|Size|Shared|Orchestrator|Gate'`, `go test ./internal/dashboard -run 'Claude|PhaseModels|EcosystemModels'`, `go test ./internal/components -run TestGolden` (tras `-update` de `combined-claude-claudemd` y `sdd-claude-claudemd`) y `node --test internal/dashboard/jstest/*.test.mjs` (103), en verde. Con el directorio como argumento (`node --test internal/dashboard/jstest/`) Node falla en Windows sin ejecutar nada; con el glob pasa. Commit `e04ef98e5`.

Ruta: todas en línea (unidades de menos de unas 100 líneas de código propio cada una, con el mapa ya hecho; ningún disparador de delegación).

## Criterio de terminado

- Ninguna copia instalada del protocolo de Engram dice «IMMEDIATELY» ni «mem_save NOW».
- La guía renderizada contiene cada regla nueva y las pruebas la fijan.
- `internal/cli` no depende de `codex` en el PATH.
- El CLAUDE.md generado tiene las filas `odd-explorer`, `odd-worker` y `odd-verify`, y el panel las ofrece en su etapa.
- `pre-pr-check.sh` y los checks obligatorios de la PR en verde.

## Spec viva

### Capacidad: tui-ui-parity

```openspec
## MODIFIED Requirements

### Requirement: Ecosistema por pestañas con los resultados junto a su acción (RF-UIP-05)
La pantalla Ecosistema del dashboard DEBE mostrar una franja fija con la salud de Axiom y cinco pestañas: Estado (operaciones de sincronizar y actualizar, y topología), Agentes, Modelos, Respaldos y Diagnóstico (Axiom Doctor). Cada pestaña DEBE tener su ruta (`#/ecosistema` para Estado y `#/ecosistema/<pestaña>` para las demás), de modo que atrás y adelante cambien de pestaña. El resultado o el error de una acción DEBE aparecer en la tarjeta o en la fila desde la que se lanzó. La pestaña Diagnóstico DEBE indicar cuántos avisos y errores hay. Los modelos por fase de cada adaptador DEBEN agruparse por etapa: Planificación, Implementación, Revisión, Delegación ODD (las clases de trabajador `odd-explorer`, `odd-worker` y `odd-verify` de Claude Code) y Otros; una etapa sin filas no se muestra.

#### Scenario: Pestaña por ruta
- **DADO** el dashboard en `#/ecosistema/respaldos`
- **CUANDO** el usuario pulsa la pestaña Agentes y después atrás
- **ENTONCES** se muestra la pestaña Agentes y después de nuevo Respaldos, con la franja de salud visible en ambas

#### Scenario: Error de instalación en la fila del agente
- **DADO** la pestaña Agentes
- **CUANDO** falla la instalación de un agente
- **ENTONCES** bajo la fila de ese agente aparece la causa, con el detalle completo desplegable

#### Scenario: Modelos agrupados por etapa
- **DADO** un adaptador con modelo por fase
- **CUANDO** se abre la pestaña Modelos
- **ENTONCES** sus fases aparecen bajo Planificación, Implementación, Revisión, Delegación ODD y Otros, en el orden de siempre dentro de cada grupo, sin las etapas que no tienen filas

#### Scenario: Las clases ODD de Claude Code tienen su etapa
- **DADO** el bloque de Claude Code en la pestaña Modelos
- **CUANDO** se pinta la tabla
- **ENTONCES** `odd-explorer`, `odd-worker` y `odd-verify` aparecen bajo Delegación ODD, entre Revisión y Otros
- **Y** la opción vacía de cada una muestra el modelo por defecto de `default`
```

### Capacidad: organic-agent-trigger-rules

```openspec
## ADDED Requirements

### Requirement: Clases de trabajador ODD de Claude Code con modelo y esfuerzo propios (RF-RUT-23)

El estado del proyecto DEBE admitir en `claude_phase_assignments` las claves `odd-explorer`, `odd-worker` y `odd-verify`, con las mismas reglas de modelo y esfuerzo que las fases SDD. La sección «Model Assignments» del CLAUDE.md generado DEBE tener una fila por cada una, entre las de Judgment Day y `default`, y DEBE indicar que son clases de trabajador de la delegación orgánica y no agentes instalados: un explorador o mapeador de solo lectura usa `odd-explorer`, un writer acotado `odd-worker` y un verificador independiente `odd-verify`; el resto de delegaciones genéricas usa `default`. Para una clase de trabajador o `default`, el orquestador DEBE pasar el modelo de la fila como parámetro `model` de la herramienta Agent y su esfuerzo como `effort`, salvo cuando el esfuerzo es `default` o la herramienta no ofrece `effort`, en cuyo caso lo omite. Una clase sin asignación propia DEBE mostrar los valores de `default`, de modo que cambiar `default` siga moviendo la delegación orgánica.

#### Scenario: Una clase sin asignación hereda `default`
- **DADO** un `claude_phase_assignments` con `default` asignado y sin `odd-worker`
- **CUANDO** se genera el CLAUDE.md
- **ENTONCES** la fila `odd-worker` muestra el modelo y el esfuerzo de `default`

#### Scenario: Una clase con asignación propia la conserva
- **DADO** un `claude_phase_assignments` con `odd-explorer` asignado a un modelo distinto del de `default`
- **CUANDO** se genera el CLAUDE.md
- **ENTONCES** la fila `odd-explorer` muestra su modelo y la fila `default` conserva el suyo

#### Scenario: La regla del esfuerzo se lee en la puerta de modelos
- **DADO** la sección «Model Assignments» generada
- **CUANDO** se lee la puerta obligatoria de modelos
- **ENTONCES** pide pasar `effort` para las clases de trabajador y `default` salvo si la fila dice `default` o la herramienta Agent no ofrece ese parámetro

#### Scenario: El panel guarda una clase y regenera la tabla
- **DADO** un proyecto con Claude Code instalado
- **CUANDO** se guarda desde el panel un modelo para `odd-verify`
- **ENTONCES** queda en `claude_phase_assignments` y el `.claude/CLAUDE.md` del proyecto muestra ese modelo en la fila `odd-verify`
```

## Registro

- 2026-12-07: documento creado tras explorar upstream y Axiom. Evidencia del análisis en «Decisiones».
- 2026-12-07: T1–T8 hechas y verificadas (commits en cada tarea).
- 2026-12-07: T9 hecha; la Spec viva se integra con `axiom archive integrate --odd upstream-guia-engram` en el mismo commit.
- 2026-12-07: rama rebasada sobre `origin/main` (`b2dce3f66`, tras #444, #445, #446 y #447) sin conflictos; los commits de las tareas son los de después del rebase.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:RUT:1
    definitive: RF-RUT-23
    capability: organic-agent-trigger-rules
    requirement: Clases de trabajador ODD de Claude Code con modelo y esfuerzo propios (RF-RUT-23)
```
