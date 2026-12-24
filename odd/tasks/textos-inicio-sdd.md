# ODD: `sdd-init` pide permiso y las dos copias mandan por igual (textos-inicio-sdd)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/textos-inicio-sdd.md`. Espejo Engram: `odd/textos-inicio-sdd/tasks`, proyecto `axiom`.
> Rama: `fix/textos-inicio-sdd` · worktree `C:\repos\axiom-wt\textos-inicio-sdd\axiom`.

Tipo: bug

## Objetivo

Que `sdd-init` no cambie un `openspec/config.yaml` existente sin el sí de la persona, y que los textos SDD usen y completen siempre las dos copias (OpenSpec y Engram). Cierra H-257, H-260, H-261 y H-262.

## Problema y porqué (verificado en `main` `cd084f039`)

Vistos en la prueba F7.10 con Claude Code 2.1.356, salvo H-257, detectado por lectura:

- **H-260.** Con datos falsos en `config.yaml`, `/sdd-init` los corrigió sin preguntar. La regla solo está en la skill, que lee el subagente. Este no puede preguntar y tomó el encargo del orquestador como permiso. La guarda común añade «Do NOT ask the user — just run init silently».
- **H-261.** Sin la sección `testing:` y con la copia de Engram, `/sdd-init` dijo que no había nada que cambiar. La skill pide guardar las capacidades de prueba en Engram **o** en el fichero.
- **H-262.** Sin `config.yaml`, `/sdd-explore` leyó la guarda y no lanzó `sdd-init`, porque el comando dice que `exploration.md` es el único fichero que puede crear.
- **H-257.** «Strict TDD Forwarding» busca `strict_tdd` solo en Engram. Si la búsqueda falla, no reenvía el TDD aunque el fichero lo declare. En Codex, además, se para.

## Alcance

- La guarda de inicio y el reenvío del TDD en sus fuentes: `skills/_shared/sdd-orchestrator-sections.md`, `claude/`, `opencode/`, `antigravity/` y, solo el TDD, `codex/`.
- La skill `sdd-init` y sus agentes; los comandos `sdd-init` de Claude Code y OpenCode; los comandos de fase de Claude Code que lanzan una fase (`explore`, `apply`, `verify`, `archive` y `onboard`).
- La lectura del TDD en `sdd-apply`.
- Fuera: `/sdd-research`, que no exige inicialización.

## Decisiones

- **El subagente no escribe: propone.** Si el contenido de `config.yaml` cambiaría, `sdd-init` no escribe nada, ni en Engram, y devuelve `blocked` con cada clave, su valor actual y el propuesto. Así las dos copias no se separan si la persona dice que no.
- **Solo vale la respuesta de la persona, citada en el relanzamiento.** Ni el encargo del orquestador, ni el ritmo automático, ni una aprobación anterior.
- Añadir la sección `testing:` que falta también cambia el fichero, así que también se pregunta.
- Crear un `config.yaml` que no existe sigue sin preguntarse.
- Para el TDD, con `hybrid` manda el fichero, que está versionado y lo aprueba la persona; Engram solo completa lo que el fichero no declare.
- La recuperación con `sdd-init` va antes de la fase, y los límites de ficheros de un comando no la afectan.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas de contrato las valida la CI de la PR. En local, el rojo y el verde se comprueban buscando en los textos las mismas frases que exigen las pruebas, junto con `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea; son textos ya localizados y no hay motivo para delegar. Previsión: unas 350 líneas sin contar los golden, una PR.

- [x] **T1.** `sdd-init` pide permiso y guarda las capacidades en las dos copias (H-260, H-261).
- [x] **T2.** Guarda antes de la fase y TDD leído de las dos copias (H-257, H-262).
- [x] **T3.** Spec viva, comprobaciones y evidencia.

## Criterios de aceptación

- En los once agentes, la guarda dice que cambiar un `config.yaml` existente lo aprueba la persona, y ninguna frase manda hacerlo en silencio.
- La skill `sdd-init` trata una copia que falta como escritura pendiente.
- Ningún orquestador resuelve el TDD mirando solo Engram.
- Los comandos de fase de Claude Code aplican la guarda antes de la fase.

## Spec viva

### Capacidad: sdd-preflight-configuration

```openspec
## ADDED Requirements

### Requirement: `sdd-init` No Cambia un `config.yaml` Existente sin la Aprobación de la Persona (RF-PRE-18)

Cuando `openspec/config.yaml` ya existe y su contenido cambiaría, la fase `sdd-init` NO DEBE escribir ninguna copia: DEBE devolver `blocked` con cada clave afectada, su valor actual y el propuesto. El orquestador DEBE presentar ese cambio completo a la persona y esperar su respuesta, también con ritmo automático, y relanzar `sdd-init` citándola. El encargo del orquestador, el ritmo de la sesión y una aprobación anterior NO DEBEN valer como aprobación. Si la persona lo rechaza, `sdd-init` DEBE dejar el fichero como está y escribir lo demás. Crear un `config.yaml` que no existe no requiere aprobación. Esta regla DEBE estar en la guarda de inicio de todos los runtimes, en los comandos `sdd-init` y en la skill.

#### Scenario: Un dato desactualizado se propone, no se escribe
- **DADO** un `openspec/config.yaml` cuyo comando de pruebas no coincide con el repositorio
- **CUANDO** la persona lanza `/sdd-init`
- **ENTONCES** la persona recibe la clave, el valor actual y el propuesto, con la pregunta
- **Y** ni el fichero ni Engram cambian hasta que responde

#### Scenario: La persona rechaza el cambio
- **DADO** un cambio propuesto por `sdd-init`
- **CUANDO** la persona responde que no
- **ENTONCES** `openspec/config.yaml` queda igual
- **Y** se escriben las demás copias que falten

### Requirement: Inicialización y TDD se Resuelven con las Dos Copias (RF-PRE-19)

Con el almacén `hybrid`, `sdd-init` DEBE guardar las capacidades de prueba en Engram y en la sección `testing:` de `openspec/config.yaml`; si falta una de las dos, DEBE tratarla como escritura pendiente aunque la otra esté completa. La guarda de inicio DEBE aplicarse antes de lanzar una fase, también cuando la persona escribe el comando de esa fase, y los límites de ficheros de un comando de fase NO DEBEN impedir la recuperación con `sdd-init`. El orquestador DEBE resolver `strict_tdd` y el comando de pruebas leyendo primero `openspec/config.yaml` con `openspec` e `hybrid`, y Engram con `engram` o para lo que el fichero no declare. Una búsqueda fallida en Engram NO DEBE desactivar el TDD que declara el fichero.

#### Scenario: Falta `config.yaml` y la persona escribe `/sdd-explore`
- **DADO** un proyecto con las observaciones de `sdd-init` en Engram y sin `openspec/config.yaml`
- **CUANDO** la persona escribe `/sdd-explore <cambio>`
- **ENTONCES** el orquestador lanza `sdd-init`, que crea el fichero
- **Y** después lanza la exploración

#### Scenario: Engram no responde y el fichero declara TDD estricto
- **DADO** un `openspec/config.yaml` con `strict_tdd: true` y Engram no disponible
- **CUANDO** el orquestador lanza `sdd-apply`
- **ENTONCES** reenvía el modo TDD estricto con el comando de pruebas del fichero

#### Scenario: Falta la sección `testing:`
- **DADO** un `openspec/config.yaml` sin `testing:` y Engram con las capacidades de prueba
- **CUANDO** se ejecuta `sdd-init`
- **ENTONCES** propone añadir la sección y no informa de que no hay nada que cambiar
```

## Progreso

- 2026-12-24: worktree creado sobre `main` `cd084f039`; documento creado.
- 2026-12-24: T1 (commit `c541bd507`). Pruebas nuevas: `TestSDDInitAsksThePersonBeforeChangingConfig` y `TestSDDInitPersistsTestingCapabilitiesInBothCopies`; `TestInitGuardChecksBothCopiesOnEveryRuntime` exige además la regla del permiso y prohíbe «just run init silently».
- 2026-12-24: T2 (commit `4ecc2df3b`). Pruebas nuevas: `TestStrictTDDIsResolvedFromTheReportedStoreOnEveryRuntime` y `TestPhaseCommandsApplyTheInitGuardFirst`. `/sdd-onboard` de OpenCode tampoco nombraba la guarda y ahora la nombra.
- 2026-12-24: T3. Spec integrada: RF-PRE-18 y RF-PRE-19. `docs/openspec-config.md` describe la aprobación. `gofmt`, `go vet` de los paquetes tocados y `scripts/deadcode-ratchet.sh`, limpios. Las frases que exigen las pruebas están en los textos, y los golden de `sdd-init` y de los comandos coinciden con sus fuentes. Los golden se editaron con un script, no con `-update`. **Pendiente:** ejecutar las pruebas (CI de la PR) y repetir P3b y P5a de F7.10 con un binario nuevo.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:PRE:1
    definitive: RF-PRE-18
    capability: sdd-preflight-configuration
    requirement: '`sdd-init` No Cambia un `config.yaml` Existente sin la Aprobación de la Persona (RF-PRE-18)'
  - provisional: prov:PRE:2
    definitive: RF-PRE-19
    capability: sdd-preflight-configuration
    requirement: Inicialización y TDD se Resuelven con las Dos Copias (RF-PRE-19)
```
