# ODD: el almacén de las fases SDD es `hybrid` por defecto (S73)
> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/almacen-hybrid-por-defecto.md`, en la rama `fix/almacen-hybrid-por-defecto` (creada desde `main` `8c14aa07b`).
> Espejo de recuperación en Engram: topic `odd/almacen-hybrid-por-defecto/tasks`, proyecto `axiom`.
> Sesión S73 de la ronda 10 de correcciones tras la prueba de migración. Hallazgo: H-251.

Tipo: bug

## Objetivo

Que las fases SDD guarden siempre sus artefactos en OpenSpec y en Engram, también cuando el proyecto no declara `artifact_store` o declara `openspec`.

## Problema y porqué

- Decisión del usuario (2026-12-22): en Axiom los artefactos se guardan siempre en Engram y en OpenSpec.
- La sesión ya fijaba `hybrid` (RF-PRE-07, RF-TOP-13), pero las fases reciben el `artifactStore` de `axiom sdd status`, que sin declaración era `openspec` (RF-PRE-12). Con ese valor, el contrato de persistencia escribe solo ficheros.
- El bloque de instrucciones de fase (`--instructions`) se generaba antes de fijar el almacén, así que un `hybrid` declarado seguía diciendo `Artifact store: openspec`.

## Alcance autorizado

- `internal/sddstatus`: almacén que informa `status`.
- Textos de la doctrina y del contrato de persistencia, con sus golden, y `docs/openspec-config.md`.
- Spec viva: RF-PRE-12 y RF-TOP-13.
- Fuera: los comandos de Claude que fijan `engram` (S67) y el panel (S69).

## Restricciones

- **No cambia de dónde lee el estado.** Sin declaración, los ficheros mandan y `status` no exporta Engram.
- `engram` y `none` declarados se comportan como antes.
- Pruebas locales solo de los paquetes tocados. La batería completa, en la CI.

## Modo de trabajo

- TDD estricto (regla de la ronda): RED observado antes de GREEN; ejecutor `go test <paquete> -count=1 -run <pruebas>`.
- Ruta: todas las tareas en línea (unidades pequeñas, sin disparador de delegación).
- Entrega: `single-pr`, un commit por tarea. Previsión: unas 150 líneas sin contar golden.

## Tareas

- [x] **T1 · `status` informa `hybrid`.** Sin declaración o con `openspec` declarado, en estados normales, bloqueados y archivados, y también en las instrucciones de fase. `resolveStatus` aplica `reportArtifactStore` (`artifact_store_report.go`) en un único punto y vuelve a generar las instrucciones si el almacén cambia; `shouldTryEngram` no se toca. Ruta: inline.
  - RED (`go test ./internal/sddstatus -count=1 -run 'TestFileBackedStatusReportsHybrid|TestDeclaredHybridInstructionsNameHybrid|TestDeclaredNoneIsNotReportedAsHybrid'`): fallan los diez casos de la primera (`ArtifactStore = "openspec", want hybrid`) y la segunda (`Artifact store: openspec` con `hybrid` declarado). La tercera pasa ya: protege lo que no debe cambiar.
  - GREEN: `go test ./internal/sddstatus -count=1`: `ok` salvo las tres pruebas que fijaban el valor antiguo, actualizadas (`TestDeclaredOpenSpecStoreBeatsEngramDataPresence` comprueba ahora además que las rutas son las del disco; el golden de `TestKickoffAbsence…` cambia solo en el almacén).
  - Consumidores: `internal/branch/engine` y `internal/cli` (`-run 'SDDStatus|SDDContinue|SDDGate|SDDPublish|ArchiveContext|Consent|SDDArchive'`): `ok`. En `internal/dashboard` falló `TestIncrementsListingStatusHasATimeBudgetPerRound` con el equipo cargado; repetida doce veces con el cambio y doce sin él, 0 fallos en ambos casos.
- [x] **T2 · Textos y golden.** Doctrina del orquestador (`sdd-orchestrator-sections.md`, `claude/sdd-orchestrator-workflow.md` y la reescritura de `internal/components/sdd/orchestrator.go`), `persistence-contract.md`, `sdd-status-contract.md` y `docs/openspec-config.md`. Además, `sdd-new`, `sdd-continue` y `sdd-ff` de OpenCode decían «Artifact store mode: ask/cache», contra RF-PRE-12. Ruta: inline.
  - RED (`go test ./internal/assets -count=1 -run TestArtifactStoreDoctrine`): fallan los cuatro textos y los tres comandos. GREEN: `ok`.
  - Golden: 9 regenerados, una línea cada uno. `go test ./internal/components ./internal/components/sdd ./internal/assets`: `ok`; `go test ./internal/cli -count=1 -run 'Compatib|ComponentPaths|Preflight|SDDInit|Skill'`: `ok`.
- [x] **T3 · Spec viva y cierre.** RF-PRE-12 y RF-TOP-13 integrados con `axiom archive integrate --odd almacen-hybrid-por-defecto` en el commit de cierre. Ruta: inline. Comprobación previa: `bash scripts/pre-pr-check.sh`.

## Decisiones

- **`openspec` declarado se informa como `hybrid`.** El usuario pidió «siempre». Sigue impidiendo que el estado lea Engram.
- **Un cambio que solo existe en Engram se sigue informando como `engram`** cuando no hay declaración (carpeta `.engram` o `AXIOM_SDD_STATUS_ENGRAM`). No tiene carpeta en `openspec/changes`, así que no se puede presentar como `hybrid` sin inventar rutas.

## Spec viva

### Capacidad: sdd-preflight-configuration

```openspec
## MODIFIED Requirements

### Requirement: La Doctrina del Orquestador Fija el Almacén `hybrid` y Hace que la Topología Decida el Ritmo (RF-PRE-12)

La doctrina de los orquestadores SDD de todos los runtimes (incluidas las reescrituras que hace el instalador para los runtimes de reserva) y el contrato de persistencia compartido DEBEN declarar el almacén de artefactos `hybrid` como fijo: NO DEBEN indicar al orquestador que pregunte el almacén, ni que elija `engram` o `none` según la disponibilidad de Engram. Del mismo modo DEBEN declarar la estrategia de entrega `single-pr` como fija en el pre-vuelo: NO DEBEN indicar al orquestador que pregunte la estrategia de PR. La sección «Execution Mode» NO DEBE decir que por defecto el ritmo es automático: DEBE indicar que lo decide la topología (en `multirepo`, con paradas y reviews por bloque; en `monorepo-embedded`, el ritmo elegido en el pre-vuelo). El texto DEBE ser idéntico en todos los runtimes que lo proyectan. Los artefactos SDD se guardan siempre en OpenSpec y en Engram. Las fases SDD usan el almacén que devuelve `axiom sdd status` (autoridad nativa del binario), y `status` DEBE informar `hybrid` cuando el proyecto no declara `artifact_store` y cuando declara `openspec`, también en un estado bloqueado o archivado; las instrucciones de fase (`--instructions`) DEBEN nombrar ese mismo almacén. Informar `hybrid` NO cambia de dónde lee `status`: en esos dos casos resuelve el cambio desde sus ficheros, y con `openspec` declarado NO DEBE consultar Engram. Un cambio que solo existe en Engram, en un proyecto sin declaración que lo tiene habilitado, se sigue informando como `engram`. Si Engram no está disponible, la fase DEBE conservar los ficheros, declarar pendiente la copia de Engram y continuar.
(Previously: el valor por defecto de `status` sin `artifact_store` declarado era `openspec`, y las fases guardaban solo ficheros)

#### Scenario: La doctrina no pregunta el almacén ni elige `engram` o `none`

- **DADO** la doctrina proyectada a cada runtime y el contrato de persistencia compartido
- **CUANDO** se inspeccionan (pin de texto)
- **ENTONCES** declaran el almacén `hybrid` como fijo
- **Y** no contienen la instrucción de preguntar el almacén ni la de usar `engram` o `none` por defecto

#### Scenario: La doctrina no pregunta la estrategia de PR

- **DADO** la doctrina proyectada a cada runtime
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** declara la entrega `single-pr` como fija en el pre-vuelo
- **Y** no contiene la instrucción de preguntar la estrategia de PR ni ofrece `ask-on-risk`, `auto-chain` o `exception-ok` como elección del pre-vuelo

#### Scenario: El ritmo por defecto ya no es automático

- **DADO** la sección «Execution Mode» de cada runtime
- **CUANDO** se inspecciona
- **ENTONCES** no contiene la frase que fija por defecto el ritmo automático
- **Y** dice que el ritmo lo decide la topología

#### Scenario: Todos los runtimes proyectan el mismo texto

- **DADO** los goldens de proyección de la doctrina de todos los runtimes
- **CUANDO** se regeneran y se comparan
- **ENTONCES** el texto de almacén, de entrega y de ritmo es el mismo en todos

#### Scenario: Sin declaración, `status` informa `hybrid` y lee los ficheros

- **DADO** un proyecto sin `artifact_store` declarado en `openspec/config.yaml` y con un cambio activo en `openspec/changes`
- **CUANDO** se ejecuta `axiom sdd status --json --instructions`
- **ENTONCES** el almacén informado es `hybrid`, también en las instrucciones de fase
- **Y** las rutas de los artefactos son las de los ficheros del cambio
- **Y** no se consulta Engram

#### Scenario: `openspec` declarado también se informa como `hybrid`

- **DADO** un proyecto con `artifact_store: openspec`, una carpeta `.engram` y datos del mismo cambio en Engram
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el almacén informado es `hybrid`
- **Y** el cambio se resuelve desde sus ficheros, sin consultar Engram

#### Scenario: Un `none` declarado no se convierte en `hybrid`

- **DADO** un proyecto con `artifact_store: none`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el almacén informado no es `hybrid`
```

### Capacidad: workspace-topology

```openspec
## MODIFIED Requirements

### Requirement: El Almacén de Artefactos Declarado Solo Admite Ficheros: `engram` y `none` se Reportan (RF-TOP-13)

En Axiom el almacén de artefactos de una sesión SDD es siempre `hybrid`. `axiom workspace validate` DEBE reportar como error, en español, un `artifact_store` (clave `artifact_store` o `artifactStore` de `openspec/config.yaml`) declarado `engram` o `none`, con independencia de que exista contexto técnico mantenido. El mensaje DEBE nombrar la clave, el valor declarado, la causa (con esos almacenes no hay paradas de tres salidas, ni publicación de compuertas ni relevo con `--hand-off`) y la migración (retirar la clave o declarar `hybrid`), y la validación DEBE finalizar con código de salida `1`. Un `artifact_store` declarado `openspec` o `hybrid`, o la ausencia de declaración, NO DEBE reportarse. El rechazo es solo de validación: la carga (`workspace.Locate`), `axiom sdd status` (que sin declaración, o con `openspec`, informa `hybrid`: RF-PRE-12 de `sdd-preflight-configuration`), la publicación y el archivado NO cambian de comportamiento. Este binario NO reescribe `openspec/config.yaml`.

#### Scenario: `engram` declarado se reporta con la migración
- **DADO** un `openspec/config.yaml` con `artifact_store: engram` y un `axiom.yaml` válido sin contexto técnico mantenido
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta un error en español que nombra `artifact_store`, `engram`, la ausencia de paradas, publicación y relevo, y la migración (retirar la clave o declarar `hybrid`)
- **Y** el código de salida es `1`

#### Scenario: `none` declarado se reporta
- **DADO** un `openspec/config.yaml` con `artifact_store: none`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta el mismo error nombrando `none`
- **Y** el código de salida es `1`

#### Scenario: `openspec`, `hybrid` y la ausencia de declaración se aceptan
- **DADO** tres proyectos válidos: con `artifact_store: openspec`, con `artifact_store: hybrid` y sin `artifact_store` declarado
- **CUANDO** se ejecuta `axiom workspace validate` en cada uno
- **ENTONCES** ninguno reporta error por el almacén

#### Scenario: La carga no se rompe con `engram` o `none`
- **DADO** un proyecto con `artifact_store: engram` declarado
- **CUANDO** se resuelve con `workspace.Locate` y se ejecuta `axiom sdd status --json`
- **ENTONCES** la carga y el status funcionan como antes de este cambio
- **Y** el almacén declarado sigue leyéndose como `engram`
```

## Criterios de aceptación

- Un proyecto sin `openspec/config.yaml` obtiene `artifactStore: hybrid`, y ese `status` no llama a la exportación de Engram.
- Las instrucciones de fase nombran el mismo almacén que el estado.
- La CI de la PR pasa los checks obligatorios.

## Revisión final (2026-12-22)

- **Trae recibía «Artifact store: default `engram` when available»** (`internal/assets/generic/sdd-orchestrator.md`): la sustitución de `orchestrator.go` solo cubría VS Code Copilot, Copilot CLI y Kiro. Se corrige en la plantilla y se quita la sustitución. RED: `TestNoOrchestratorDefaultsTheArtifactStoreToEngram/trae-ide`; GREEN después. Los golden no cambian.
- `docs/agents.md` decía que el almacén se elige en la preflight de sesión; corregido.
- `.size-baseline.txt`: `internal/sddstatus/status.go` baja de 1969 a 1963 líneas.
- Comprobaciones: `go test ./internal/components/sdd ./internal/components ./internal/assets -count=1` → `ok`.

## Candidatos a hallazgo

- `TestIncrementsListingStatusHasATimeBudgetPerRound` (`internal/dashboard`) usa un presupuesto de 40 ms y falla con el equipo muy cargado. Sin relación con este cambio.
- Con `hybrid` declarado y un cambio resuelto desde Engram, `decorateDeferredTasks` trata las claves de tema como rutas de fichero. Deducido leyendo el código (`internal/sddstatus/deferred_tasks.go`); no reproducido. Ya ocurría antes.

## Verificación en F7.10

- No verificado aquí: que las fases lanzadas por un agente real escriban las dos copias. Se prueba con `/sdd-init` y `/sdd-explore`.
