<!-- Especificación Viva generada orgánicamente (Zero-Doc Cold Start) a partir de '2026-09-16-inc-11-orchestrator-slash-commands-and-markers' -->

# Especificación de Requerimientos: axiom-orchestrator y Comandos Slash Canónicos (INC-11)

## Propósito

Definir los requerimientos funcionales y escenarios de prueba para el agente orquestador `axiom-orchestrator`, la simplificación de comandos slash (`/sdd-*`) y el soporte dual de marcadores de sección.

---

## 1. Capacidad: `axiom-orchestrator-identity`

Identidad y configuración formal del agente orquestador en perfiles de OpenCode.

### Requirement: Registro de axiom-orchestrator en overlays de OpenCode (RF-MRK-01)
El generador de configuración de OpenCode DEBE registrar el agente principal bajo la clave `axiom-orchestrator`, con descripción y prompt alineados con la metodología SDD de Axiom.

#### Scenario: Generación de opencode.json con agente axiom-orchestrator
- **DADO** una instalación o sincronización de agentes donde OpenCode está activo
- **CUANDO** se escribe el archivo `opencode.json`
- **ENTONCES** contiene la clave `"axiom-orchestrator"` en la sección `"agent"`
- **Y** la descripción indica "Axiom SDD Orchestrator - coordinates sub-agents, never does work inline"

### Requirement: Retrocompatibilidad de lectura con gentle-orchestrator (RF-MRK-02)
Si un archivo `opencode.json` existente contiene asignaciones de modelo para `gentle-orchestrator`, el parser DEBE reconocerlas y aplicarlas a `axiom-orchestrator`.

#### Scenario: Migración transparente de configuraciones existentes
- **DADO** un `opencode.json` previo con `agent["gentle-orchestrator"].model = "openai/gpt-5.6-sol"`
- **CUANDO** Axiom lee la configuración del agente
- **ENTONCES** la asignación de modelo es adoptada por `axiom-orchestrator`
- **Y** no se pierden las elecciones de modelo previas del desarrollador

---

## 2. Capacidad: `canonical-sdd-commands`

Provisión de comandos slash limpios y estandarizados para Claude Code.

### Requirement: Comandos slash sin prefijo en Claude Code (RF-MRK-03)
Los comandos slash instalados en `~/.claude/commands/` DEBEN utilizar la convención directa `/sdd-*` sin prefijos propietarios, y la persona DEBE poder ejecutarlos por su nombre. Claude Code da prioridad a una skill sobre un comando con el mismo nombre; por eso, en Claude Code, en el ámbito global y en el de proyecto, las instrucciones de cada fase SDD DEBEN instalarse en `skills/sdd-*/PHASE.md` y NO DEBEN instalarse como `SKILL.md`. Los subagentes y comandos de Claude Code DEBEN nombrar ese fichero. `install` y `sync` DEBEN retirar el `SKILL.md` de fase que dejó una instalación anterior, incluirlo en la copia de seguridad previa y conservar los demás ficheros de la carpeta. Los demás agentes conservan `SKILL.md`.

#### Scenario: Nombres de comandos slash en Claude Code
- **DADO** la instalación de comandos para Claude Code
- **CUANDO** se despliegan en el directorio de comandos del usuario
- **ENTONCES** los archivos creados son `sdd-apply.md`, `sdd-verify.md`, `sdd-archive.md`, `sdd-status.md`, `sdd-continue.md`, etc.
- **Y** no se crea ningún archivo con el prefijo `gentle-sdd-`

#### Scenario: Ninguna skill tapa un comando
- **DADO** una instalación de Axiom para Claude Code
- **CUANDO** termina `install` o `sync`
- **ENTONCES** ningún comando de `commands/` comparte nombre con una carpeta de `skills/` que contenga `SKILL.md`
- **Y** el subagente `sdd-init` lee `skills/sdd-init/PHASE.md`, que existe

#### Scenario: Migración de una instalación anterior
- **DADO** una instalación de Claude Code con `skills/sdd-init/SKILL.md` y un fichero propio del usuario en esa carpeta
- **CUANDO** se ejecuta `sync`
- **ENTONCES** `SKILL.md` se retira y `PHASE.md` contiene las instrucciones de la fase
- **Y** el fichero del usuario se conserva

---

## 3. Capacidad: `dual-section-markers`

Soporte de marcadores de inyección en archivos Markdown y centinelas de cambio.

### Requirement: Soporte de marcadores axiom: con lectura de marcadores legados (RF-MRK-04)
Las rutinas de inyección y eliminación de secciones en Markdown DEBEN emitir marcadores canónicos `<!-- axiom:<id> -->` y reconocer tanto `axiom:` como `gentle-ai:` para operaciones de limpieza o reemplazo.

#### Scenario: Inyección de secciones con marcador canónico
- **DADO** un archivo como `CLAUDE.md` o `SOUL.md` donde se inyecta el orquestador
- **CUANDO** se realiza la inyección de la sección de orquestación
- **ENTONCES** la sección queda delimitada por `<!-- axiom:sdd-orchestrator -->` y `<!-- /axiom:sdd-orchestrator -->`

#### Scenario: Limpieza de secciones con marcadores legados
- **DADO** un archivo que contiene delimitadores antiguos `<!-- gentle-ai:sdd-orchestrator -->`
- **CUANDO** se ejecuta la actualización o desinstalación
- **ENTONCES** la sección legada es detectada y purgada correctamente
