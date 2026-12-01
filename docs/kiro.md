# Kiro

← [Agentes](agents.md#kiro) · [Volver al README](../README.md)

---

Un único agente de Axiom, `kiro`, cubre **Kiro IDE (1.0+)** y **Kiro CLI (V3+, binario `kiro-cli`)**: los dos leen la misma configuración en `~/.kiro` (global) y en `<proyecto>/.kiro` (workspace). Nivel de soporte: completo (orquestador SDD, subagentes, skills, MCP y hook).

## Instalación

Axiom no instala Kiro: instálalo desde [kiro.dev](https://kiro.dev). Después:

```bash
# Ámbito workspace (predeterminado): escribe en <proyecto>/.kiro
axiom install --agent kiro

# Ámbito global: escribe en ~/.kiro
axiom install --agent kiro --scope global
```

Axiom detecta Kiro por el binario `kiro-cli` o `kiro` en el `PATH`, o por la carpeta `~/.kiro`. `axiom doctor` no exige `kiro-cli`: una instalación solo con el IDE es válida.

## Qué escribe y dónde

La raíz es `~` con `--scope global` y el proyecto con `--scope workspace`.

| Ruta bajo `<raíz>/.kiro` | Contenido |
| --- | --- |
| `steering/axiom.md` | Orquestador SDD y persona, sin cabecera (Kiro lo incluye siempre). El `AGENTS.md` del equipo no se toca; Kiro también lo lee. |
| `agents/` | 14 agentes personalizados en Markdown: las 11 fases `sdd-*` y `jd-judge-a`, `jd-judge-b` y `jd-fix-agent`. |
| `skills/` | Las skills de Axiom (`<nombre>/SKILL.md`). |
| `settings/mcp.json` | Servidores `engram`, `context7` y, si CodeGraph está activo, `codegraph` (clave `mcpServers`), fusionados con los tuyos. |
| `hooks/axiom-skill-registry.json` | Hook `SessionStart` que ejecuta `axiom skill-registry refresh --quiet --no-gitignore --cwd .`. |

Las skills de workspace se quedan en `.kiro/skills`: Kiro IDE no lee `.agents/skills`. Kiro CLI 3.7.1+ también la lee, pero dentro del mismo ámbito gana `.kiro/skills`, así que no hay duplicados ([documentación de skills](https://kiro.dev/docs/skills/)).

## Subagentes y solo lectura

Los agentes de `.kiro/agents` llevan un `tools` explícito sin `subagent`, `includeMcpJson: true` y ningún campo `model`: usan el modelo activo en Kiro. Los jueces y `sdd-research` son de solo lectura (`permissions` con `deny` de `fs_write` y `shell`). Cualquier agente de esa carpeta se puede invocar como subagente desde el chat de Kiro ([agentes personalizados](https://kiro.dev/docs/custom-agents/)).

El orquestador usa la plantilla genérica de Axiom (la misma que VS Code Copilot) y una persona genérica. Los metacomandos (`/sdd-new`, `/sdd-continue`, `/sdd-ff`) los resuelve el orquestador por texto, no hay comandos de barra.

## MCP y CodeGraph

`settings/mcp.json` ([configuración MCP](https://kiro.dev/docs/mcp/configuration/)) recibe `engram` y `context7`, y `codegraph` cuando eliges CodeGraph. CodeGraph tiene compatibilidad nativa con el destino `kiro`, y los subagentes reciben `@codegraph` en `tools` mientras esté activo.

## Hook

`hooks/axiom-skill-registry.json` (esquema `version: "v1"`) refresca el registro de skills al iniciar la sesión; fuera de un proyecto Axiom no hace nada. El fichero de `~/.kiro/hooks` solo lo carga Kiro CLI V3 ([hooks](https://kiro.dev/docs/hooks/)).

## Permisos

Axiom no escribe ningún `settings.json` de permisos para Kiro ni impone autoaprobación: cada agente de `.kiro/agents` lleva los suyos.

## Desinstalación

`axiom uninstall` retira lo de Axiom: el steering, los 14 agentes, las skills, el hook (solo si su contenido no se editó; si se editó se conserva con aviso) y las entradas `engram` y `context7` de `mcp.json`. Lo tuyo se conserva.

## Limitaciones conocidas

- Sin guarda de rama (`axiom branch guard`): Kiro no documenta la carga que recibe Pre Tool Use para sus herramientas nativas.
- Sin `.kiro/prompts/` ni comandos de barra.
- Sin instalador de Kiro: Axiom solo lo detecta.
- Sin selector de modelos: los agentes heredan el modelo activo de Kiro.
- La expansión de `~` en rutas de skills en Windows no se ha comprobado en una máquina real.
- Versiones mínimas: Kiro IDE 1.0 y Kiro CLI V3. No se generan los campos de agentes de Kiro CLI 2.x; los perfiles antiguos de tu persona se migran con `/upgrade-agent` de Kiro.
- Un `state.json` antiguo con el agente `kiro-ide` se sigue ignorando con un aviso: no se migra a `kiro`.

Fuentes de Kiro: [steering](https://kiro.dev/docs/steering/), [agentes personalizados](https://kiro.dev/docs/custom-agents/), [MCP](https://kiro.dev/docs/mcp/configuration/), [skills](https://kiro.dev/docs/skills/) y [hooks](https://kiro.dev/docs/hooks/).
