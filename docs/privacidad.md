# Privacidad de los datos locales

Esta página dice qué datos guarda Axiom en tu equipo, dónde, quién los lee, qué sale del equipo y cómo borrar cada cosa. Sirve de base para la evaluación de impacto que haga tu organización; Axiom no puede hacerla por ella.

Axiom no envía telemetría ([telemetry.md](telemetry.md)). Todo lo que se describe aquí se queda en tu equipo, salvo lo que enumera [Qué sale del equipo](#qué-sale-del-equipo).

En las rutas, `~/.axiom` es la raíz de estado de Axiom: `AXIOM_STATE_DIR` si está definida, y si no `.axiom` en tu carpeta de usuario.

## Qué se guarda y dónde

| Dato | Dónde | Quién lo escribe | Quién lo lee | Se limpia solo |
| :--- | :--- | :--- | :--- | :--- |
| Memorias de Engram y prompts capturados | La base de Engram: `~/.engram`, o `ENGRAM_DATA_DIR` | El agente, con las herramientas MCP de Engram | El agente, `engram search`, `engram tui` | No |
| Exportaciones de Engram del proyecto | `<proyecto>/.engram/` (`config.json` se versiona; `chunks/` y `manifest.json`, no) | `engram sync` | `engram sync --import` | No |
| Contexto de work items y adjuntos (staging) | `<git common dir>/axiom/change-start/v1/<cambio>/context/` | `axiom change start --from` | `axiom change start --adopt` | Sí, al adoptar o descartar |
| Contexto de work items adoptado | `openspec/changes/<cambio>/context/` (SDD) u `odd/context/<cambio>/` (ODD) | `axiom change start --adopt` | Los agentes y las fases SDD/ODD | No |
| Estado de Axiom | `~/.axiom/state.json`, `~/.axiom/workspaces.json` | `install`, `sync`, `upgrade`, el panel | La CLI y el panel | No |
| Copias de seguridad | `~/.axiom/backups/<id>/` | `install`, `sync`, `upgrade`, el panel | `axiom restore` y el panel | Se conservan las 5 últimas sin fijar |
| Secreto de la sesión del panel | `~/.axiom/panel-secret` (`0600`) | El panel | El panel | No; `axiom ui --rotate-secret` lo cambia |
| Identidad en los trackers | `~/.axiom/integration-identities.json` (`0600`; sin secretos) | Los plugins de work items | Los plugins de work items | No |
| Servidores MCP gestionados | `~/.axiom/mcp/` (por ejemplo, Azure DevOps) | `axiom sync` | El agente | No |
| Cachés | `~/.axiom/cache/`; `<proyecto>/.axiom/cache/autoskills` | `sync` y autoskills | La CLI | No |
| Estado del proyecto | `<proyecto>/.axiom/` (excluido de git en `.git/info/exclude`) | La CLI | La CLI | No |
| Registro del panel | `<caché de usuario>/axiom/ui.log`: `%LOCALAPPDATA%\axiom\ui.log` en Windows, `~/Library/Caches/axiom/ui.log` en macOS, `~/.cache/axiom/ui.log` en Linux (`0600`; un `ui.log` anterior se restringe al abrirse) | `axiom ui --detach` y el relanzamiento tras actualizar | Tú | No: crece sin rotar |

Además, el panel guarda en memoria, mientras está abierto, la última versión publicada (6 horas) y el resultado del doctor (5 minutos). Al cerrarlo se pierde. El sello de la última comprobación de actualizaciones de la CLI va dentro de `state.json`.

### Contexto de work items

`axiom change start --from <id|url>` copia el work item y sus adjuntos (hasta 10 MiB cada uno y 50 MiB por work item) en el staging. `--adopt` los copia al cambio y retira el staging; `--discard` retira un staging que no vas a adoptar. Si el borrado del staging retirado falla, la siguiente operación del cambio lo barre, incluida una adopción repetida. Axiom nunca borra por su cuenta un staging sin adoptar: retirarlo es decisión tuya.

- **Permisos.** Los ficheros se escriben con `0600` y los directorios con `0700`: solo tu usuario los lee. Los directorios que creó una versión anterior conservan su modo; los ficheros se restringen al reescribirse. En Windows estos permisos no se aplican: rigen los de tu carpeta de usuario.
- **Git.** La adopción añade `openspec/changes/*/context/` y `odd/context/` a `.git/info/exclude`, así que el contexto no se versiona. Excluirlo de git no lo borra.
- **Cifrado.** No se cifra. Si tu organización lo exige, cifra el disco.

### Memoria de Engram

Engram es la memoria persistente de los agentes. Su base es personal: no se comparte por git ([engram.md](engram.md#memory-stays-local)). Guarda lo que el agente decide guardar (decisiones, hallazgos, resúmenes) y, salvo que lo apagues, el texto literal del prompt de la persona que originó cada memoria.

## Captura de prompts

Por defecto, el protocolo de Engram que Axiom inyecta en las instrucciones del agente deja que cada guardado capture el prompt literal de la persona. Para apagarlo en un proyecto, declara en su `axiom.yaml`:

```yaml
engram:
  capture_prompts: false
```

Y ejecuta `axiom sync` en el proyecto. A partir de ahí, el protocolo inyectado en el proyecto (`CLAUDE.md`, `AGENTS.md` y equivalentes) pide `capture_prompt: false` en todos los guardados y no menciona `mem_save_prompt`, como tampoco el aviso de carga de herramientas del plugin de Engram que Axiom instala en Antigravity. Engram sigue guardando las decisiones, con las palabras del agente. Para volver a activarla, quita la clave o ponla a `true` y repite `axiom sync`. En Ajustes del panel la clave se ve en la sección «Memoria (Engram)», de solo lectura: se edita en `axiom.yaml`.

Límites que conviene conocer:

- Es una instrucción al agente, no un bloqueo técnico. Engram 3.7.2 no tiene un interruptor propio de captura: un agente que ignore el protocolo podría seguir capturando.
- Las instrucciones que publica el propio servidor de Engram y sus *hooks* no las genera Axiom y siguen describiendo la captura activada. El protocolo del proyecto dice expresamente que manda sobre ellas.
- Solo rige en el ámbito de proyecto. Una instalación global (`--scope global`) no tiene `axiom.yaml` y deja la captura como siempre.
- No borra lo ya capturado: véase [Cómo borrar cada dato](#cómo-borrar-cada-dato).

## Qué sale del equipo

- **El proveedor de tu agente** (Anthropic, OpenAI, GitHub y otros) recibe lo que el agente le envía: prompts, código y el contexto que lea, incluidos los work items adoptados. Eso lo rige tu contrato con ese proveedor, no Axiom.
- **GitHub**: Axiom consulta la última versión publicada (como mucho cada 6 horas) y descarga las actualizaciones que aceptes, Engram y, cuando lanzas el análisis de skills, el registro público de autoskills. Una versión [compilada sin autoskills](usage.md#compilar-axiom-sin-autoskills) nunca consulta ese registro.
- **Tu GitLab**, solo si tu organización distribuye un Axiom [compilado con las actualizaciones en GitLab](usage.md#compilar-axiom-con-las-actualizaciones-en-gitlab): ese proyecto, y no GitHub, recibe la consulta de versión y las descargas de Axiom, con tu token (`GITLAB_TOKEN` o el de `glab`). El token no se envía a ningún otro sitio ni se guarda.
- **npm**: CodeGraph, con versión fijada, y el servidor MCP de Azure DevOps (`npm ci --ignore-scripts`).
- **Context7**: el agente consulta su servidor remoto (`https://mcp.context7.com/mcp`) con las búsquedas de documentación que haga. Axiom solo lo registra.
- **Azure DevOps**, si activas el plugin: Axiom lee el work item y sus adjuntos y escribe el enlace de vuelta. El token se toma de una variable de entorno o del llavero del sistema; Axiom no lo guarda en ficheros ([proteccion-credenciales.md](proteccion-credenciales.md)).

## Cómo borrar cada dato

| Dato | Cómo borrarlo |
| :--- | :--- |
| Un prompt capturado | `engram delete prompt <id>` (permanente) |
| Una memoria | `engram delete <id> --hard` (sin `--hard`, el borrado es lógico) |
| Toda la memoria de un proyecto | `engram delete project <nombre> --hard` |
| Toda la memoria de Engram | Borra la carpeta de datos de Engram (`~/.engram` o `ENGRAM_DATA_DIR`) con el agente cerrado |
| Staging de un work item sin adoptar | `axiom change start --discard --change <cambio>` |
| Contexto adoptado | Borra `openspec/changes/<cambio>/context/` u `odd/context/<cambio>/` |
| Servidor MCP de Azure DevOps (`~/.axiom/mcp/azure-devops/`) y su entrada en los agentes | `axiom uninstall --all --scope global` retira la instalación; `axiom uninstall --scope workspace --all` (o `--agents <agentes> --components context7`) retira la entrada de cada proyecto |
| Estado, copias, secreto del panel, cachés y MCP gestionados | `axiom uninstall --all --scope global --purge-state` (y `--purge-hub` para borrar también el registro de proyectos si lista otros) |
| Estado del proyecto | Borra `<proyecto>/.axiom/` |
| Registro del panel | Borra `ui.log` en tu carpeta de caché |
| Token de Azure DevOps | Retíralo del llavero del sistema o de tu entorno |

`--purge-state` no toca Engram, el contexto de work items, `ui.log` ni el llavero.

## Retención

Axiom no purga nada por antigüedad, salvo las copias de seguridad (se conservan las 5 últimas sin fijar). Engram 3.7.2 tampoco ofrece purga por antigüedad: borra por identificador o por proyecto. Si tu organización fija un plazo de conservación, aplícalo con las órdenes de la tabla anterior.
