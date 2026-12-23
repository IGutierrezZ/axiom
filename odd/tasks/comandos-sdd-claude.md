# ODD: los comandos `/sdd-*` vuelven a funcionar en Claude Code (comandos-sdd-claude)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/comandos-sdd-claude.md`. Espejo Engram: `odd/comandos-sdd-claude/tasks`, proyecto `axiom`.
> Rama: `fix/comandos-sdd-claude` · worktree `C:\repos\axiom-wt\comandos-sdd-claude\axiom`.

Tipo: bug

## Objetivo

Que la persona pueda escribir `/sdd-init`, `/sdd-explore`, `/sdd-apply`, `/sdd-verify`, `/sdd-archive`, `/sdd-onboard` y `/sdd-research` en Claude Code (H-259).

## Problema y porqué (verificado en `main` `829108941`)

- Axiom instala `.claude/commands/sdd-init.md` y `.claude/skills/sdd-init/SKILL.md`. En Claude Code la skill gana al comando del mismo nombre, y la nuestra lleva `user-invocable: false`: `/sdd-init` responde «This skill can only be invoked by Claude». Visto con `claude -p` 2.1.356 en la prueba F7.10 P2.
- El defecto ya se había corregido con el prefijo `gentle-sdd-*` (`86a3a6e8f`). INC-11 (`efbf67f2b`, 2026-09-16) quitó el prefijo y las comprobaciones que vigilaban el choque; la función que lo detecta quedó sin llamantes.

Variantes probadas con Claude Code 2.1.356 (carpeta de juguete, un comando y una skill `tres`):

| Variante | `/tres` ejecuta |
|---|---|
| Skill con las dos marcas (actual), o solo `user-invocable: false` | Nada: rechazado |
| Skill sin marcas, o solo `disable-model-invocation: true` | La skill, no el comando |
| Otro `name` en la cabecera de la skill | Nada: rechazado |
| `skillOverrides: {"tres": "off"}` | Nada: rechazado |
| Skill en una subcarpeta, en otra carpeta o sin llamarse `SKILL.md` | El comando |

## Decisiones

- **En Claude Code, las instrucciones de las once fases se instalan en `skills/sdd-*/PHASE.md`.** Los subagentes las leen por su ruta. Se conserva la carpeta, y con ella los ficheros que acompañan a la skill, las referencias `../_shared/` y la desinstalación. Una subcarpeta o un cambio de nombre de carpeta romperían esas referencias.
- Se aplica a las once fases, no solo a las siete con comando, para tener una regla única. Los demás agentes no cambian.
- **`install` y `sync` retiran el `SKILL.md` anterior sin compararlo.** `sync` ya lo sobrescribía entero en cada ejecución, así que no se pierde nada que antes se conservara. Entra en la copia de seguridad previa. Los demás ficheros de la carpeta no se tocan.
- Los comandos conservan su nombre (RF-MRK-03).

## Efectos

- El panel deja de listar las fases SDD en proyectos que solo tienen Claude Code, porque su catálogo busca `SKILL.md`. El registro de skills ya las descartaba.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas las valida la CI de la PR. En local, `gofmt`, `go vet` de los paquetes tocados y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta: exploración delegada (el mapa de rutas excedía el presupuesto en línea); implementación directa en línea, sin motivo para delegarla. Previsión: unas 350 líneas, una PR.

- [x] **T1.** Instalar las fases en `PHASE.md` en Claude Code, retirar el `SKILL.md` anterior y recuperar la comprobación de choques.
- [x] **T2.** Spec viva, comprobaciones y evidencia.

## Criterios de aceptación

- Tras `install` o `sync`, ningún fichero de `.claude/commands/` comparte nombre con una carpeta de `.claude/skills/` que tenga `SKILL.md`.
- Los subagentes y comandos de Claude Code nombran `PHASE.md`; ese fichero existe.
- Una instalación anterior queda corregida con un `sync`, sin tocar ficheros propios del usuario.
- Los demás agentes instalan exactamente lo mismo que antes.

## Spec viva

### Capacidad: orchestrator-commands-markers

```openspec
## MODIFIED Requirements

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
```

## Progreso

- 2026-12-23: worktree creado sobre `main` `829108941`; documento creado.
- 2026-12-23: T1 (commit `82f1e25b1`). `inject.go` no crece y `run.go` baja de 2604 a 2596 líneas; línea base de tamaños ajustada a mano. Los catorce golden de Claude se editaron sustituyendo solo el nombre del fichero: los confirma la CI.
- 2026-12-23: T2. RF-MRK-03 integrado en la spec viva; repetir la integración no cambia nada. `gofmt`, `go vet` de los paquetes tocados y `scripts/deadcode-ratchet.sh`, limpios.
- 2026-12-23: prueba con Claude Code 2.1.356 y los textos instalados en la copia F710, con las fases renombradas a mano: la sesión ofrece los once comandos (antes, cuatro) y `/sdd-init` ejecuta el comando de Axiom (lee `axiom sdd status`). Se cortó ahí por el tope de gasto.

**Pendiente:** ejecutar las pruebas (CI de la PR), repetirlo con el binario que salga de este cambio y mirar el menú `/` en modo interactivo.

## Siguiente paso

Publicar cuando la persona lo autorice: `git push` y `gh pr create` a mano, sin el script `pr`, que lanza `go test`.
