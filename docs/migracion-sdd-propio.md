# Migrar a Axiom un proyecto que ya tiene su propio SDD

Esta guía es para equipos que ya trabajan con un SDD propio: agentes y skills de la casa, incrementos y bugs en carpetas con un `metadata.yml` y un estado, un registro maestro y una especificación en documentos. Explica en qué orden pasar a Axiom sin perder lo que está en marcha y sin que el sistema antiguo y Axiom se contradigan. El ejemplo sale de una prueba real de migración, con nombres inventados.

El detalle de cada orden está en el [Manual de Arranque y Operación](manual-de-inicio.md) y en [Uso y comandos](usage.md): aquí solo se cuenta qué hacer, en qué orden y por qué.

## Camino rápido

| Paso | Qué haces | Lo hace |
|---|---|---|
| 1 | [Alta del proyecto](#1-alta-del-proyecto) por CLI y push de `axiom.yaml` | quien mantiene el proyecto, una vez |
| 2 | [Instalación en cada puesto](#2-qué-se-versiona-y-qué-instala-cada-persona): puntero, `setup` y `doctor` | cada persona |
| 3 | [Aprobar los MCP del proyecto](#3-aprobar-los-mcp-del-proyecto) | cada persona |
| 4 | [Skills de dominio y convivencia con el SDD previo](#4-skills-de-dominio-y-convivencia-con-el-sdd-previo) | el equipo, una vez |
| 5 | [Modelo de ramas](#5-modelo-de-ramas-del-equipo) en `axiom.yaml` | el equipo, una vez |
| 6 | [Adoptar la spec por áreas](#6-adoptar-la-spec-por-áreas) | un cambio por área |
| 7 | [Convertir el trabajo en vuelo al retomarlo](#7-convertir-el-trabajo-en-vuelo-al-retomarlo) | quien retoma cada elemento |
| 8 | [Reescribir los alias del contexto técnico](#8-reescribir-los-alias-del-contexto-técnico) | el equipo, una vez |
| 9 | [Tareas que esperan un despliegue](#9-tareas-que-esperan-un-despliegue) | durante cada cambio |

Las reglas que más cuestan si se descubren tarde:

- **Nada de lo que escribe `setup` viaja por git en un multirepo.** Solo se comparten `axiom.yaml`, `openspec/` y la documentación del repositorio de specs.
- **Un área se adopta antes de convertir sus bugs.** Si no, cada bug crea requisitos nuevos que duplican los del documento antiguo.
- **No hay importador por lotes.** Cada incremento o bug se convierte cuando alguien lo retoma, y el original se marca como migrado.

## Ejemplo de referencia

```text
proyecto/                      carpeta maestra, no versionada
├── .axiom-workspace           puntero: config: repo-specs/axiom.yaml
├── repo-specs/                especificaciones (git): axiom.yaml, openspec/ y la spec antigua
│   ├── axiom.yaml
│   ├── openspec/
│   ├── requisitos/            spec antigua: 01-funcionales.md, reglas-de-negocio/…
│   └── context/               documentación técnica que se mantendrá
├── repo-api/                  código backend (git)
├── repo-web/                  código frontend (git)
├── repo-qa/                   pruebas E2E (git)
└── repo-sdd-previo/           el SDD propio: agentes, skills e instrucciones (git)
```

El SDD previo guarda sus incrementos (`US-1001`) y sus bugs (`BUG-2002`) en carpetas con un `metadata.yml` y un estado (Especificado, Planificado, En Desarrollo, En Validación…). Integra en `develop`, publica en `master` y sus ramas de código son `feature/<id>` y `fix/<id>`.

---

## 1. Alta del proyecto

Desde la carpeta maestra, una sola vez, quien mantiene el proyecto:

```bash
axiom init --name "Proyecto" --topology multirepo \
  --specs-repo repo-specs --integration-branch develop \
  --role backend=repo-api --role frontend=repo-web --role qa=repo-qa \
  --role-tech backend=dotnet --role-tech frontend=angular --role-tech qa=cypress
```

- **El CLI es la vía oficial y no pregunta nada.** Escribe `repo-specs/axiom.yaml` y `repo-specs/openspec/`, y deja en la maestra el puntero `.axiom-workspace`. El repositorio del SDD previo no es un rol: no lo declares con `--role`.
- **El alta confirma `axiom.yaml` con un commit local** que solo lleva ese fichero. El push es tuyo, y conviene hacerlo antes de publicar ningún cambio: lo que suba `axiom sdd publish` depende de esa configuración. Mientras siga sin versionar, `axiom sdd status` y `axiom doctor` lo avisan.
- **Comprueba la estructura** con `axiom workspace validate --path proyecto`. Avisa si la spec o un repositorio de rol no están en ningún repositorio git.
- **`.gates.lock`** (el cerrojo de `gates.yaml`) va solo a `.git/info/exclude`: no hace falta ignorarlo a mano.

Las rutas de `roles` y `repositories` son relativas a la carpeta maestra; las de `technical_context`, relativas a la carpeta del `axiom.yaml` (`context/arquitectura.md`, no `repo-specs/context/arquitectura.md`). Detalle: [Para un Multirepo](manual-de-inicio.md#2-para-un-multirepo) y [Contexto Técnico](manual-de-inicio.md#contexto-técnico-technical_context).

## 2. Qué se versiona y qué instala cada persona

En un multirepo, `axiom setup` y `axiom sync` escriben en la carpeta maestra, que no es un repositorio. Ningún repositorio de código recibe nada.

| Fichero | Dónde | ¿Se versiona? | Por qué |
|---|---|---|---|
| `axiom.yaml` | repositorio de specs | **sí** | política compartida: roles, ramas, patrón de IDs, contexto técnico |
| `openspec/` | repositorio de specs | **sí** | spec viva y cambios; los publica `axiom sdd publish` |
| `.axiom-workspace` | maestra | no | puntero local; cada persona lo escribe |
| `.claude/`, `.github/`, `.agents/`, `.mcp.json` | maestra | no | agentes, skills, hooks y MCP del proyecto; los regenera `axiom sync` |
| `.engram/config.json` | maestra | no | nombre del proyecto de Engram; `setup` lo crea si falta |
| `.axiom/state.json` | maestra | no | estado de la instalación; Axiom lo excluye en `.git/info/exclude` |
| `.claude/settings.local.json` | maestra | no | personal: directorios adicionales y MCP aprobados |

**`.mcp.json` lleva rutas de cada persona.** Con el plugin `azure-devops` activo, su entrada MCP lanza `node` con el punto de entrada instalado en `~/.axiom/mcp/azure-devops/<versión>/`, una ruta absoluta del HOME de quien ejecutó `sync`. En un monorepo, donde `.mcp.json` sí está dentro del repositorio, no lo versiones con esa entrada: cada persona lo regenera con `axiom sync`.

### Pasos de cada persona

1. Clona los repositorios dentro de su carpeta maestra con los mismos nombres.
2. Escribe `proyecto/.axiom-workspace` con una línea: `config: repo-specs/axiom.yaml`. No ejecutes `axiom init`: sin el puntero, el alta no ve el `axiom.yaml` del repositorio de specs y escribiría uno nuevo encima.
3. Registra el proyecto en el hub: `axiom project add <ruta de proyecto/>` (o desde `axiom ui`). Ahí se fijan también tus preferencias personales de worktree (`--worktree-mode`, `--worktree-root`).
4. Desde la maestra: `axiom setup --agent claude-code,vscode-copilot`.
5. Ejecuta `axiom doctor` y resuelve sus avisos de proyecto:
   - `project:mcp_approval`: MCP del proyecto sin aprobar (paso 3 del camino rápido);
   - `project:git_identity`: falta `user.name` o `user.email` en algún repositorio, y las compuertas quedarían firmadas por `cli`;
   - `project:code_workspace`: un `.code-workspace` junto a la maestra no la incluye entre sus raíces, y Copilot no vería las instrucciones, los agentes ni los MCP de Axiom. Abre la maestra o añádela como primera carpeta del `.code-workspace`.

En multirepo, `setup` también añade a `.claude/settings.local.json` la raíz de los worktrees y los repositorios que quedan fuera de la maestra, para que una sesión abierta en la maestra trabaje en ellos sin pedir permiso en cada acceso.

## 3. Aprobar los MCP del proyecto

Claude Code no carga los servidores MCP del `.mcp.json` de un proyecto hasta que la persona los aprueba. Sin aprobarlos, la sesión arranca sin ellos: por ejemplo, sin `context7`, aunque Engram aparezca porque está en la configuración global.

- `axiom doctor` lo detecta (`project:mcp_approval`) y nombra los servidores pendientes.
- Apruébalos en una sesión del proyecto con `/mcp`, o añádelos a `enabledMcpjsonServers` en `.claude/settings.local.json`.
- En VS Code, el `.mcp.json` depende de la confianza del espacio de trabajo (Workspace Trust), que `setup` ya avisa al instalar.

## 4. Skills de dominio y convivencia con el SDD previo

El SDD previo trae dos cosas distintas: un **proceso** (agentes, estados, órdenes sobre el tracker) que Axiom sustituye, y un **conocimiento de dominio** (convenciones .NET, Angular, Cypress, reglas de negocio) que conviene conservar.

### Conservar las skills de dominio con `skill_roots`

1. Clasifica las skills del SDD previo: las de proceso (ciclo de estados, cierre de incrementos, escritura en el tracker) se retiran; las de dominio se conservan.
2. Declara en `axiom.yaml` las carpetas que las contienen, relativas a la carpeta maestra:

   ```yaml
   workspace:
     skill_roots:
       - "repo-sdd-previo/.github/skills/back"
       - "repo-sdd-previo/.github/skills/front"
       - "repo-sdd-previo/.github/skills/shared"
   ```

3. Ejecuta `axiom sync` y comprueba que el índice de skills de `AGENTS.md` las lista.

Tres detalles que evitan sorpresas:

- **Un solo nivel.** El registro lee `<raíz>/<skill>/SKILL.md`. Si las skills están agrupadas por categorías (`skills/back/<skill>/`), declara cada categoría, no la carpeta `skills/`.
- **Sin duplicados.** Si el SDD previo repite las mismas skills en `.github/skills` y en `.agents/skills`, declara solo una de las dos: con ambas, cada skill se indexa dos veces.
- **La sugerencia automática no llega al SDD previo.** `setup` y `sync` proponen `skill_roots` para las carpetas de skills de los repositorios de specs y de rol que no estén declaradas, pero el repositorio del SDD previo no es de rol: decláralo a mano.

`setup` y `sync` filtran además las skills genéricas por `roles.*.tech`: `go-testing` solo se instala si algún rol declara `go`. Detalle en [El Archivo de Configuración Maestro](manual-de-inicio.md#6-el-archivo-de-configuración-maestro-axiomyaml).

### Que el SDD previo no dé órdenes contrarias

Las instrucciones del SDD previo (`CLAUDE.md`, `.github/copilot-instructions.md`, sus agentes) siguen vivas si alguien abre su repositorio. Suelen ordenar justo lo contrario que Axiom: un ciclo propio de estados, escribir en el tracker, «git solo lectura».

- **Abre las sesiones de agente en la carpeta maestra**, nunca en `repo-sdd-previo/`.
- **En VS Code, abre la maestra** o ponla como primera carpeta del `.code-workspace`; `doctor` avisa si no está entre sus raíces.
- **Retira o neutraliza las instrucciones de proceso** del SDD previo cuando el equipo empiece a trabajar con Axiom, por ejemplo con una primera línea que remita a Axiom. Las skills de dominio declaradas en `skill_roots` no se ven afectadas.
- **Que sus lanzadores y agentes dejen de tocar lo migrado** (véase el [paso 7](#7-convertir-el-trabajo-en-vuelo-al-retomarlo)).
