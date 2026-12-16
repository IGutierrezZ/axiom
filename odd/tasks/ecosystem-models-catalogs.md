# ODD: Catálogos y presentación de «Modelos» en Ecosistema

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ecosystem-models-catalogs.md`.
> Espejo de recuperación en Engram: topic `odd/ecosystem-models-catalogs/tasks`, proyecto `axiom`.
> Rama: `inc/ecosystem-models-catalogs` · Worktree: `axiom-wt/ecosystem-models-catalogs/axiom`.

## Objetivo

Que la sección «Modelos» de Ecosistema en `axiom ui` ofrezca los modelos que la persona tiene de verdad, para cada adaptador que los admite, y que sea manejable con varios adaptadores instalados.

## Problema

1. Con OpenCode V2 (comprobado en v2.4.2), `opencode api get /api/model?location[directory]=<dir>` responde `"data": []` la primera vez que se consulta un directorio que su servicio de fondo aún no ha cargado. A partir de la segunda consulta devuelve el catálogo completo. Axiom toma la lista vacía como un catálogo válido. La pantalla cae al texto libre sin ningún aviso, aunque github-copilot y litellm estén configurados.
2. Copilot ofrece tres sugerencias fijadas en el código (`copilotModelSuggestions`) en lugar de los modelos disponibles.
3. Kiro no aparece. Su formato de agente admite `model:` ([referencia](https://kiro.dev/docs/custom-agents/configuration-reference/)), pero Axiom lo prohíbe en sus agentes y el panel no tiene bloque para Kiro.
4. Cada adaptador se pinta siempre desplegado, y con varios la pantalla es muy larga.

## Alcance

- Dentro: el descubrimiento del catálogo de OpenCode, los bloques del panel (Go y JS), el estado por proyecto de los modelos de Kiro y la generación de `.kiro/agents` con `model:`.
- Fuera: la lectura de la configuración de VS Code y la validación de los modelos BYOK de Copilot (LiteLLM en VS Code). No hay forma verificada de obtener esa lista, así que el campo sigue siendo de texto libre.

## Restricciones

- Mensajes nuevos en español. Las pruebas locales cubren solo los paquetes tocados (`go test <paquetes> -run …`) y `node --test` para `core/`.
- Las rutas que llegan del panel pasan por `pathsafe`.
- Ninguna función de producción sin llamante, y nada crece por encima de `.size-baseline.txt`.
- TDD: desactivado (fuente: sin configuración en `axiom.yaml` ni en la sesión). Se usan comprobaciones funcionales con `go test` y `node --test`.
- Entrega: `single-pr`, un commit de unidad de trabajo por tarea. Previsión: unas 500-700 líneas.

## Tareas

- [x] **T1 · Catálogo vacío de OpenCode V2.** Si la API V2 devuelve `data: []`, se reintenta con una espera corta dentro del plazo del catálogo. Si sigue vacía, el bloque avisa de que el catálogo llegó vacío y no cae en silencio al texto libre. Ruta: inline.
- [x] **T2 · Sugerencias reales de Copilot.** Se sustituyen las tres sugerencias fijas por los modelos `github-copilot` del catálogo de OpenCode, con el formato de VS Code «Nombre (copilot)». Se consulta el catálogo una sola vez por petición. Sin catálogo no hay sugerencias, y una nota lo explica. Ruta: inline.
- [x] **T3 · Kiro con modelo por agente.** Se añaden el estado por proyecto, la validación, la generación de `model:` en `.kiro/agents`, el bloque del panel con texto libre y el guardado. Se actualiza `TestKiroAgentsUseTheCurrentKiroSchema`: la plantilla sigue sin `model:` y solo se inyecta cuando hay asignación. Ruta: por decidir tras explorar.
- [x] **T4 · Adaptadores plegables.** Cada bloque se pinta en un `<details>` plegado por defecto, con el nombre y el número de fases asignadas. El estado abierto se conserva al guardar. Ruta: inline.

## Criterios de aceptación

- Con OpenCode V2 y un directorio aún no cargado, el bloque OpenCode muestra los proveedores en la primera carga, o un aviso explícito si el catálogo sigue vacío.
- Con OpenCode y github-copilot configurados, las sugerencias de Copilot son los modelos reales de ese proveedor.
- Con Kiro instalado en el proyecto aparece su bloque. Guardar escribe `model:` en `.kiro/agents/<fase>.md` y quitar la asignación lo retira.
- Cada adaptador aparece plegado y se despliega por separado.

## Progreso y evidencia

- **T1** (inline, commit `fef6896dc`). Lo nuevo es `discoverV2Catalog` en `internal/opencode/catalog.go`, que reintenta tras 300, 700 y 1500 ms y devuelve `empty_catalog` si nunca llegan modelos. El panel lo explica con un texto propio.
  - `go test ./internal/opencode -run Catalog`: PASS, incluida `TestDiscoverCatalogV2RetriesAnEmptyCatalog`.
  - `go test ./internal/dashboard -run "PhaseModels|EcosystemModels"`: PASS.
  - Reproducción real con OpenCode v2.4.2 sobre un directorio nuevo: primera consulta `data: []`, siguientes con 49 modelos.
- **T2** (inline). `copilotSuggestions` en `internal/dashboard/service_models.go` toma los modelos con herramientas de `github-copilot`, quita «(latest)», omite `auto` y añade « (copilot)». OpenCode y Copilot comparten una sola consulta al catálogo con `sync.OnceValues`.
  - `go test ./internal/dashboard -run "PhaseModels|EcosystemModels"`: PASS, incluida `TestEcosystemModelsCopilotWithoutCatalogHasNoSuggestions`.

- **T3** (inline; un explorador de solo lectura mapeó primero el cableado de Copilot porque no cabía en el presupuesto de lectura).
  - Datos: estado `kiro_phase_assignments` (fase → identificador), `Selection.KiroPhaseAssignments`, `PhaseModelOverrides.Kiro` y `model.KiroPhaseAssignmentProblems`, que reutiliza el validador de Copilot.
  - Generación: `injectKiroModelFrontmatter` en `internal/components/sdd/kiro_agents.go` añade `model:` como primera clave del front matter. Las plantillas siguen sin modelo, así que `TestKiroAgentsUseTheCurrentKiroSchema` no cambia.
  - Panel: el bloque `kiro` es de texto libre, sin esfuerzo y con destino `.kiro/agents`.
  - Trinquete: para que `componentSyncStep.Run` no creciera se extrajeron `sddInjectOptions` y `restoreFreeTextPhaseModels` a `internal/cli/sync_phase_models.go`. La línea base bajó en `sync.go` y en `inject.go`.
  - Comprobaciones, todas en PASS:
    - `go test ./internal/components/sdd -run "Kiro|Copilot|FreeText"`
    - `go test ./internal/cli -run "RestoreFreeText|RunSync_.*Copilot|PhaseModels|Kiro|Workspace"`
    - `go test ./internal/dashboard -run "PhaseModels|EcosystemModels"`, incluida `TestEcosystemModelsKiroBlockSavesAndRemovesTheAgentModel`, que pasa por el sync real
    - `go test ./internal/model ./internal/state ./internal/assets`
    - `node --test "internal/dashboard/jstest/*.test.mjs"` (134 pruebas)
    - `go test ./internal/sizeratchet`
- T2 quedó en el commit `c3e12caef` y T3 en `1799e2370`.
- **T4** (inline). Cada adaptador es un `<details>` cuya cabecera muestra el nombre, `assignedSummary` (fases con modelo propio) y el destino.
  - Está plegado por defecto, desplegado si solo hay un adaptador, y sigue abierto tras guardar.
  - `node --test "internal/dashboard/jstest/*.test.mjs"`: 134 PASS.
  - `go test ./internal/dashboard -run "PhaseModels|EcosystemModels|Asset|CSS|Style"`: PASS. Incluye `TestPhaseModelsUIWiring`, que comprueba que las clases usadas estén definidas en `style.css`.
  - Pendiente: no se ha revisado a ojo en el navegador.

## Siguiente paso

Revisión visual en `axiom ui` y PR (decisión de la persona).
