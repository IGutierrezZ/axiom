# ODD: versión mínima de Axiom en `axiom.yaml` (axiom-min-version)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/axiom-min-version.md`. Espejo Engram: `odd/axiom-min-version/tasks`.
> Rama: `inc/axiom-min-version` · worktree `C:\repos\axiom-wt\axiom-min-version\axiom`.

## Objetivo

Que un proyecto pueda exigir una versión mínima de Axiom con `axiom.min_version` en `axiom.yaml`, y que un binario más antiguo no escriba en él con reglas viejas. Es la acción F1-6 de la fase 1 de la auditoría de producción (`docs/audits/2026-11-27-auditoria-produccion-multiequipo.md`, hallazgo B-05, parte del proyecto).

## Problema y porqué

- `WorkspaceConfig` (`internal/workspace/types.go`) no tiene versión mínima ni de esquema, y `parseLayered` (`internal/workspace/loader.go`) ignora las claves desconocidas.
- Nada compara el binario con el proyecto: en un equipo con versiones mezcladas, quien tiene un Axiom antiguo escribe `kickoff.yaml`, `gates.yaml` o documentos con reglas viejas.

## Decisiones

- **F1-6, aprobada (2026-12-01).** Versión mínima, no exacta; solo se bloquean las órdenes que escriben; sin campo `schema` por ahora; se reutiliza `versionAtLeast`.
- **La clave.** `axiom.min_version: "X.Y.Z"`, con `v` inicial opcional. Cualquier otro valor es un error de configuración de la base (`validateBaseConfig`): el proyecto no carga hasta corregirlo.
- **Comparación.** `versionAtLeast` pasa a `system.VersionAtLeast`, exportada en su sitio, sin variante nueva. Se amplía `parseVersionParts` para tolerar la `v` inicial y el sufijo de prerrelease (`v3.9.1-0.<fecha>-<sha>`): antes `"v3"` se leía como 0. Las dependencias ya llegan sin `v` por la expresión regular, así que su comparación no cambia.
- **Builds `dev`.** El mismo criterio que la autoactualización (`internal/app/selfupdate.go`): `version == "dev"` no se compara ni se bloquea. Una pseudo-versión de `main` se compara por sus cifras `X.Y.Z`.
- **Dónde va la puerta de la CLI.** `main()` de `cmd/axiom/main.go` es el único punto por el que pasan todas las órdenes (cada una se despacha desde su `switch`), así que la puerta va justo antes del `switch`, en una función de `internal/cli` que se puede probar sin `os.Exit`. Repartirla por cada `runX` dejaría huecos con cada orden nueva. La puerta falla cerrado: lo que no está en la lista de exentas se trata como escritura.
- **Qué proyecto se mira.** El de `--cwd` o `--path` si la orden los recibe (`--cwd X` o `--cwd=X`), y si no el directorio actual, con `workspace.Locate`. Sin `axiom.yaml`, o con una configuración que no carga, la puerta no decide: la propia orden informa del error de configuración.
- **Órdenes exentas en la CLI** (lectura, diagnóstico o actualización):
  - `version`, `--version`, `-v`, `help`, `--help`, `-h`, y cualquier orden con `--help` o `-h`;
  - `upgrade`, `update`, `doctor`;
  - `ui` (el panel aplica su propia puerta a las escrituras);
  - `sdd status` (y `sdd-status`), `sdd gate show`, `sdd kickoff show`, `sdd archive-check`, `sdd trace`;
  - `workspace validate`, `workspace context`;
  - `branch status`, `branch scope`, `branch guard` (la guarda solo decide si una escritura del agente va en la rama correcta; bloquearla negaría todas sus escrituras en el hook);
  - `project list`, `role list`, `role status`, `handoff show`, `handoff validate`;
  - `change start` sin `--from`, `--adopt` ni `--discard` (solo informa de si aplica).
  - Todo lo demás (`sync`, `install`, `init`, `branch ensure`, `sdd gate record`, `archive`, `autofetch`, `integrations`, `codegraph`…) se bloquea.
- **Puerta del panel.** Un envoltorio de `Server.handler()` dentro de `withHeaders` (después de la sesión): rechaza con `409` y `code: "axiom_too_old"` toda petición a `/api/` que no sea `GET`/`HEAD`, salvo la actualización y el reinicio (`/api/system/update`, `/api/system/restart`, `/api/ecosystem/upgrade`), la sesión (`/api/session/challenge`, `/auth`) y el cambio de proyecto activo (`/api/projects/switch`, que solo escribe el hub del usuario y permite salir del proyecto). Las acciones del doctor del panel sí se bloquean, porque ejecutan remedios que escriben.
- **Aviso del panel.** `GET /api/system/version` añade `project_min_version` y `below_project_min`, calculados en cada consulta (no se cachean con la versión publicada). El aviso superior lo muestra con prioridad y ofrece «Actualizar».
- **Ajustes.** `axiom.min_version` entra en el catálogo de solo lectura, sección `axiom`, con su valor y su línea. No es editable porque el catálogo exige que toda clave editable «solo afecte a cambios nuevos», y esta rige en cuanto se guarda. Quien mantiene el proyecto la sube a mano. `axiom sync` no la toca.

## Alcance autorizado

- `internal/system/deps.go` y sus pruebas.
- `internal/workspace` (tipos, cargador y pruebas).
- `internal/cli` (puerta nueva y pruebas) y `cmd/axiom/main.go` (llamada).
- `internal/dashboard` (versión, envoltorio, `update.js` y pruebas).
- `internal/settings` (catálogo y documento) y `internal/dashboard/assets/js/core/settings.js` (etiqueta de sección).
- Documentación: `axiom.example.yaml`, `docs/usage.md`, `docs/manual-de-inicio.md` si describe las claves.
- Spec viva: `workspace-topology`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./<paquete> -run '<pruebas>'` en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 600 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Clave `axiom.min_version` y comparación:
  - `system.VersionAtLeast` exportada; `parseVersionParts` tolera `v` y prerrelease;
  - `WorkspaceConfig.Axiom` con `MinVersion`; validación semver en `validateBaseConfig`;
  - pruebas de carga con valor válido, con `v`, no semver y sin clave; pruebas de comparación mayor, igual y menor.

  **Ruta:** inline (diseño cerrado, unas 150 líneas).
  **Evidencia:**
  - `go test ./internal/system -run 'TestVersionAtLeast|TestParseVersionParts|TestDetectSingleDep'` correcto;
  - `go test ./internal/workspace -run 'MinVersion|TestDeclarations|TestExampleConfig'` correcto: `TestMinVersionIsLoaded`, `TestMinVersionRejectsNonSemver` y `TestCheckMinVersion` (mayor, igual, menor, pseudo-versión y `dev`).
  - La comprobación compartida vive en `WorkspaceConfig.CheckMinVersion` (`internal/workspace/minversion.go`), que usan la puerta de la CLI y el panel.
- [x] T2 · Puerta de la CLI:
  - `cli.CheckMinVersion(args, version, getwd)` con la lista de exentas y la resolución de `--cwd`/`--path`;
  - llamada en `main()` antes del `switch`;
  - pruebas: binario mayor, igual y menor que la mínima; `dev`; exentas; orden que escribe bloqueada con el mensaje.

  **Ruta:** inline.
  **Evidencia:**
  - `go vet ./internal/cli ./cmd/axiom` limpio;
  - `go test ./internal/cli -run 'TestMinVersionGate'` correcto: `TestMinVersionGateBlocksWritingCommands` (siete órdenes que escriben, con `--cwd X`, `--cwd=X`, `-cwd X` y `--path X`), `TestMinVersionGateLetsExemptCommandsRun` (todas las exentas de la lista), `TestMinVersionGateUsesTheWorkingDirectory` y `TestMinVersionGateLetsCompliantBinariesRun` (igual, mayor, `dev`, sin clave, sin proyecto, clave inválida).
  - Exentas añadidas a la lista inicial tras revisar el código: `sdd archive-check` y `sdd trace` («sin escribir» según su ayuda), `sdd kickoff show`, `branch scope` y `branch guard` (la guarda solo decide; bloquearla negaría todas las escrituras del agente en el hook).
- [x] T3 · Panel:
  - `VersionInfo` con `project_min_version` y `below_project_min`;
  - envoltorio que bloquea las escrituras con `409 axiom_too_old` y deja pasar las exentas;
  - aviso en `update.js` con «Actualizar»; clave en el catálogo de Ajustes;
  - pruebas del endpoint de versión, del bloqueo, de las exentas y del aviso.

  **Ruta:** inline.
  **Evidencia:**
  - `go vet ./internal/dashboard ./internal/settings` limpio;
  - `go test ./internal/dashboard -run 'MinVersion|TestUpdateBanner|TestVersionEndpoint|TestSecurity'` y `-run 'Settings|MinVersion|TestUpdateBanner'` correctos: `TestVersionEndpoint_ReportsProjectMinVersion` (más antiguo, igual, más nuevo, `dev`), `TestMinVersionGuardRejectsPanelWrites` (409 con el mensaje de la CLI; `GET` y `/api/projects/switch` pasan), `TestMinVersionGuardLetsCompliantBinariesWrite`, `TestMinVersionGuardedRoutes` y `TestUpdateBannerWarnsWhenBelowProjectMinVersion`;
  - `go test ./internal/settings` correcto, con `TestCatalogShowsMinVersionReadOnly` y el caso «solo lectura axiom.min_version» de `TestPatchRejectsUnknownReadOnlyAndNotApplicableKeys`.
  - `TestUpdateBannerOnlyShowsForAvailableUpdate` cambia el marcador de la condición de ocultar el aviso, que ahora incluye `belowMin`.
  - La primera versión hacía la clave editable y fallaba `TestCatalogDefaultsAndEffects` (toda clave editable «solo afecta a cambios nuevos»): de ahí la decisión de solo lectura.
- [x] T4 · Documentación y spec viva: `axiom.example.yaml`, `docs/usage.md`, requisito en `workspace-topology` e integración.

  **Ruta:** inline.
  **Evidencia:**
  - `axiom.example.yaml` documenta el bloque `axiom:` comentado; `docs/manual-de-inicio.md` gana la sección «Versión Mínima de Axiom» (con la lista de exentas y su entrada en el índice); `docs/usage.md` la cita en `update / upgrade` y en las claves de solo lectura de Ajustes.
  - `axiom archive integrate --odd axiom-min-version --check` compone `workspace-topology` y asigna `prov:TOP:1 → RF-TOP-25`; la integración real va en este mismo commit.
  - `go test ./internal/workspace -run 'TestExampleConfig'` correcto.

## Spec viva

### Capacidad: workspace-topology

```openspec
## ADDED Requirements

### Requirement: Versión mínima de Axiom del proyecto (RF-TOP-25)

`axiom.yaml` PUEDE declarar `axiom.min_version` con una versión `X.Y.Z` (con `v` inicial opcional); cualquier otro valor DEBE ser un error de configuración. Cuando el binario es más antiguo que esa versión, las órdenes que escriben DEBEN fallar antes de escribir con un mensaje que nombre la versión exigida, la del binario y `axiom upgrade`, y el panel DEBE rechazar sus escrituras y mostrar el aviso con la opción de actualizar. `version`, `help`, `upgrade`, `update`, `doctor`, las órdenes de solo lectura y las lecturas del panel DEBEN seguir funcionando. Un binario `dev` NO DEBE bloquearse. `axiom sync` NO DEBE escribir la clave.

#### Scenario: Binario más antiguo que la mínima
- **DADO** un `axiom.yaml` con `axiom.min_version: "3.12.0"`
- **Y** un binario `v3.11.0`
- **CUANDO** se ejecuta una orden que escribe, como `axiom sdd gate record`
- **ENTONCES** la orden termina con error sin escribir
- **Y** el mensaje dice «este proyecto exige Axiom ≥ 3.12.0; tienes v3.11.0; ejecuta `axiom upgrade`»

#### Scenario: Órdenes exentas con un binario antiguo
- **DADO** el mismo proyecto y el mismo binario
- **CUANDO** se ejecuta `axiom version`, `axiom doctor` o `axiom sdd status`
- **ENTONCES** la orden se ejecuta con normalidad

#### Scenario: Valor que no es una versión
- **DADO** un `axiom.yaml` con `axiom.min_version: "pronto"`
- **CUANDO** se carga la configuración
- **ENTONCES** la carga falla con un error que nombra `axiom.min_version`

#### Scenario: Panel con un binario antiguo
- **DADO** el panel abierto sobre ese proyecto con un binario más antiguo
- **CUANDO** se consulta la versión
- **ENTONCES** el aviso muestra la versión exigida y ofrece «Actualizar»
- **Y** una petición que escribe se rechaza con `409` y `axiom_too_old`
```

## Criterios de aceptación

- Con un binario más antiguo, una orden que escribe falla antes de escribir y explica cómo actualizar.
- Las órdenes exentas funcionan con un binario antiguo.
- Un binario igual o más nuevo, o `dev`, no se bloquea.
- Un valor no semver es un error de configuración.
- El panel muestra el aviso, ofrece actualizar y rechaza sus escrituras.

## Progreso

- 2026-12-02: worktree creado desde `origin/main` (`0d674e7df`).
- 2026-12-02: T1 en `c4ceea1fc`, T2 en `794348c82`, T3 en `bd68af2d9`.
- 2026-12-02: T4 con la integración de la spec viva en `eda53a827`.
- 2026-12-02: merge de `origin/main` (`7ec6ca810`) para resolver el conflicto de `openspec/INDEX.md`, regenerado con `axiom archive sync`.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr axiom-min-version -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:TOP:1
    definitive: RF-TOP-25
    capability: workspace-topology
    requirement: Versión mínima de Axiom del proyecto (RF-TOP-25)
```
