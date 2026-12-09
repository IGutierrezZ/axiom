# Engram protocol injection Specification

## Purpose

Define observable behavior for how gentle-ai renders and injects the Engram save-trigger protocol into each supported adapter's context, so the same normative content is not duplicated across channels within a single model session, while never breaking `engram setup` on older binaries or dropping adapter-specific content.

## Requirements

### Requirement: Single canonical Codex protocol asset (RF-ENG-01)

The system MUST render the Codex AGENTS.md protocol section, the `model_instructions_file`, and the compact prompt from one canonical source asset rather than three independently maintained files. Codex-only content (the PASSIVE CAPTURE section) MUST be preserved in the rendered `model_instructions_file` output. No normative rule present in today's rendered Codex outputs MUST be lost after consolidation.

#### Scenario: Codex outputs render from one source

- GIVEN the canonical protocol asset
- WHEN axiom renders the Codex AGENTS.md section, `model_instructions_file`, and compact prompt
- THEN all three outputs MUST derive from that single canonical asset

#### Scenario: PASSIVE CAPTURE content survives consolidation

- GIVEN the canonical asset includes Codex-only PASSIVE CAPTURE content
- WHEN the `model_instructions_file` is rendered
- THEN the rendered output MUST include the PASSIVE CAPTURE section unchanged

#### Scenario: No normative rule regression

- GIVEN the pre-consolidation rendered Codex outputs (AGENTS.md section, `model_instructions_file`, compact prompt)
- WHEN the same outputs are rendered after consolidation
- THEN every normative rule (MUST/SHALL/SHOULD statement) present before consolidation MUST still be present after
(Previously: the scenarios named the product `gentle-ai`.)

### Requirement: Conditional per-adapter section slimming (RF-ENG-02)

The system MUST slim an adapter's system-prompt Engram protocol section ONLY when a redundant channel delivering equivalent protocol content is verified for that adapter's runtime. The set of adapters with a verified redundant channel is owned by design. For any adapter where no redundant channel is verified, the system MUST inject the full section unchanged. When a section is slimmed, the slim variant MUST include a pointer directing the model to where the full protocol content lives.

#### Scenario: Verified adapter gets the slim section

- GIVEN an adapter is on the design-verified redundant-channel list
- WHEN axiom injects the Engram protocol section for that adapter
- THEN it MUST inject the slim variant
- AND the slim variant MUST contain a pointer to the full protocol location

#### Scenario: Unverified adapter keeps the full section

- GIVEN an adapter is NOT on the design-verified redundant-channel list
- WHEN axiom injects the Engram protocol section for that adapter
- THEN it MUST inject the full section, unchanged from today's content
(Previously: the scenarios named the product `gentle-ai`.)

### Requirement: Version-gated protocol-verbosity forwarding to engram setup (RF-ENG-03)

When invoking `engram setup`, the system MUST detect whether the installed engram binary supports a protocol-verbosity option. When supported, it MUST pass the configured verbosity value. When not supported, it MUST invoke setup exactly as today, without any unknown flag, and MUST continue using full-text injection. Setup invocation MUST NOT fail as a result of this detection or forwarding.

#### Scenario: Supported binary receives the verbosity flag

- GIVEN the installed engram binary supports the protocol-verbosity option
- WHEN axiom invokes `engram setup`
- THEN it MUST pass the configured verbosity value to the invocation

#### Scenario: Unsupported binary is invoked unchanged

- GIVEN the installed engram binary does not support the protocol-verbosity option
- WHEN axiom invokes `engram setup`
- THEN it MUST invoke setup with no unknown flags, identical to current behavior
- AND full-text injection MUST remain in effect

#### Scenario: Setup never fails due to verbosity detection

- GIVEN any installed engram binary, supported or unsupported
- WHEN axiom performs verbosity detection and forwarding around `engram setup`
- THEN the setup invocation MUST NOT fail as a result of that detection or forwarding logic
(Previously: the scenarios named the product `gentle-ai`.)

### Requirement: Idempotent injection and clean uninstall across upgrades (RF-ENG-04)

Re-running injection over a previously-injected section (full or slim) MUST converge to the currently-targeted state using the existing marker-based mechanism, without duplicating or corrupting content. The uninstaller MUST remove any file introduced or renamed by this change, leaving no orphaned assets after an upgrade or uninstall.

#### Scenario: Re-inject converges to target state

- GIVEN a section previously injected as full is now targeted to render as slim (or vice versa)
- WHEN injection runs again
- THEN the resulting section MUST match the newly targeted state via the existing marker mechanism
- AND no duplicate or corrupted markers MUST remain

#### Scenario: Uninstall removes renamed and new assets

- GIVEN files were renamed or newly introduced by the canonical-asset consolidation
- WHEN the uninstaller runs
- THEN it MUST remove those renamed/new files
- AND it MUST NOT leave orphaned protocol asset files behind

---

### Requirement: Test and golden fixture coverage per adapter (RF-ENG-05)

Behavior for canonical rendering, per-adapter slim/full selection, and verbosity forwarding MUST be asserted by table-driven tests covering each affected adapter, and MUST be backed by updated golden fixtures reflecting the new rendered output.

#### Scenario: Table-driven coverage per adapter

- GIVEN the set of adapters affected by consolidation or slimming
- WHEN the test suite runs
- THEN each affected adapter MUST have a table-driven test case asserting its expected rendered output

#### Scenario: Golden fixtures reflect new output

- GIVEN a golden fixture exists for an adapter's rendered protocol content
- WHEN that adapter's rendering logic changes under this capability
- THEN the corresponding golden fixture MUST be updated to match and MUST pass in CI
### Requirement: Engram Protocol Handles Ambiguous Project (RF-ENG-06)

The Engram MCP integration protocol and guidelines MUST document and provide for the orderly handling of the `ambiguous_project` state in the initial handshake.
(Moved from REQ-18.6 of `rdd-decoupling-v3-stability`, retired with RDD (C-01-e).)

#### Scenario: Project ambiguity in the Engram session handshake

- **GIVEN** a multi-project environment with Engram MCP
- **WHEN** the agent detects an ambiguous-project indication
- **THEN** the protocol instructs the agent to specify the project identifier unambiguously with `--project=<name>` before retrying
### Requirement: Captura de prompts configurable por proyecto (RF-ENG-07)

`axiom.yaml` PUEDE declarar `engram.capture_prompts` con `true` o `false`; sin declarar DEBE valer `true` y cualquier otro valor DEBE ser un error de configuración. Con `false`, `axiom sync` e `install` en el ámbito de proyecto DEBEN inyectar en todas las superficies del protocolo de Engram (sección completa, sección reducida e instrucciones de Codex) la variante que pide `capture_prompt: false` en todos los guardados y NO DEBE mencionar `mem_save_prompt` ni un valor por defecto `true`. Con `true` o sin la clave, el protocolo inyectado DEBE ser byte a byte el anterior a la clave. En el ámbito global, o con un `axiom.yaml` que no carga, la captura DEBE quedar activada. Ajustes del panel DEBE mostrar la clave de solo lectura.

#### Scenario: Proyecto que apaga la captura
- **DADO** un `axiom.yaml` con `engram.capture_prompts: false`
- **CUANDO** se ejecuta `axiom sync` en el proyecto con Claude Code
- **ENTONCES** el `CLAUDE.md` del proyecto pide `capture_prompt: false` en todos los guardados
- **Y** no contiene `mem_save_prompt`

#### Scenario: Proyecto sin la clave
- **DADO** un `axiom.yaml` sin bloque `engram:`
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** el protocolo inyectado es el de siempre

#### Scenario: Valor no booleano
- **DADO** un `axiom.yaml` con `engram.capture_prompts: quizá`
- **CUANDO** se carga la configuración
- **ENTONCES** la carga falla con un error que nombra `engram.capture_prompts`

### Requirement: Proyecto de Engram Fijo en un Multirepo (RF-ENG-08)

En un proyecto `multirepo` de ámbito workspace, `axiom setup` y `axiom sync` DEBEN crear `<maestra>/.engram/config.json` con `project_name` igual al nombre de la carpeta maestra en minúsculas cuando no existe, y NO DEBEN reescribirlo cuando existe. La entrada MCP de Engram de la configuración del proyecto de cada agente DEBE llevar `--project <project_name>`, de modo que Engram resuelva el mismo proyecto desde la maestra, los repositorios y los worktrees. La configuración de usuario y los proyectos de otra topología NO DEBEN cambiar.

#### Scenario: Multirepo sin configuración previa

- **DADO** un multirepo sin `.engram/config.json` en la maestra `maestra`
- **CUANDO** se ejecuta `axiom setup` con Claude Code y Codex
- **ENTONCES** `.engram/config.json` declara `project_name: maestra`
- **Y** la entrada de Engram de `.mcp.json` y de `.codex/config.toml` lleva `--project maestra`

#### Scenario: Nombre fijado por el equipo

- **DADO** un `.engram/config.json` en la maestra con `project_name: equipo-x`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** el fichero no cambia y la entrada MCP lleva `--project equipo-x`

### Requirement: Axiom Resuelve el Proyecto de Engram Fijado en la Maestra (RF-ENG-09)

En un proyecto `multirepo`, cuando `<maestra>/.engram/config.json` declara un `project_name` no vacío, el estado SDD con almacén `engram` y el espejo del índice de skills DEBEN usar ese proyecto, el mismo que recibe la entrada MCP de Engram con `--project` (RF-ENG-08), también desde un repositorio o un worktree con remoto git. `ENGRAM_PROJECT` DEBE seguir mandando en el estado SDD. Sin ese fichero, con un fichero ilegible, con `project_name` vacío o en otra topología, el proyecto resuelto NO DEBE cambiar.

#### Scenario: Repositorio de specs con remoto

- **DADO** un multirepo cuya maestra declara `project_name: equipo-x` en `.engram/config.json`
- **Y** un repositorio de specs con remoto `origin` llamado `specs-repo`
- **CUANDO** se resuelve el proyecto de Engram desde el repositorio de specs
- **ENTONCES** el proyecto es `equipo-x`

#### Scenario: Monorepo sin cambios

- **DADO** un monorepo con remoto `origin` llamado `example-repo`
- **CUANDO** el estado SDD resuelve el proyecto de Engram desde su raíz
- **ENTONCES** el proyecto es `example-repo`, como antes

