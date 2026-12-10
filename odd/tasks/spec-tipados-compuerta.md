# ODD: los documentos tipados cuentan como artefacto de `spec` (S28)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/spec-tipados-compuerta.md`, en la rama `fix/spec-tipados-compuerta` (worktree `C:\repos\axiom-wt\spec-tipados-compuerta\axiom`, creado desde `origin/main` `e26b40863` el 2026-12-11).
> Espejo de recuperación en Engram: topic `odd/spec-tipados-compuerta/tasks`, proyecto `axiom`.
> Sesión hija S28 de la ronda 3 de correcciones tras la prueba de migración. Hallazgos: H-143, H-121, H-122, H-138 y H-151d.

Tipo: bug

## Objetivo

Que un cambio cuyos únicos artefactos de spec son documentos tipados (`specs/<capacidad>/<tipo>.md`) de un tipo activado en `sdd.spec_documents` abra y apruebe la compuerta `spec` sin inventar requisitos, con el estado, la compuerta, la huella y los consumidores secundarios de acuerdo.

## Problema y porqué

`sdd status` solo cuenta `spec.md` como delta: un cambio de adopción solo con glosario o modelo de datos sale `specs: partial` con un mensaje en inglés que pide un `spec.md`, y `gate record --gate spec` rechaza porque «su artefacto todavía no existe». La huella de la compuerta replica esa regla, así que editar un documento tipado tampoco reabre una compuerta aprobada. Decisión del usuario (TRIAJE › Ronda 3): un documento tipado cuenta como artefacto de `spec` en cualquier cambio, si su tipo está activado; un tipo no activado no cuenta.

## Alcance autorizado

- `internal/sddstatus` (regla de artefactos, compuerta, mensajes; no `edit_authority.go`), `internal/cli/sdd_gate_digest.go`, `internal/cli/integrations_summary.go`, `internal/cli/sdd_tests.go`, `internal/dashboard/service.go` (compartido con S36, que va después) y sus pruebas.
- Spec viva: `spec-typed-documents` (requisito nuevo) y `sdd-block-review-gates` (RF-GAT-35).
- Fuera de alcance: `internal/docpaths`, `internal/sddpublish`, `internal/livingdoc` y `internal/sddstatus/edit_authority.go`.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. El RED y el GREEN se ven en la CI de la PR.
- Fixtures sintéticos: ningún dato real del proyecto migrado.
- Un commit por tarea, Conventional Commits, sin atribución de IA.

## Modo de trabajo

- TDD: activado en la forma que permite el EDR (fuente: reglas de la ronda 3, §9.1): la prueba que reproduce cada hallazgo va en el mismo commit que la corrección y su RED/GREEN se observa en la CI; sin ejecutor local.
- Ruta: todas las tareas en línea (unidades de menos de unas 100 líneas de producción, sin disparador de delegación; la lectura cupo en el presupuesto con CodeGraph).
- Entrega: `single-pr`, PR a mano (sin el verbo `pr`), `wait`, merge commit y `done`.

## Exploración

- **H-143 / H-121 (estado).** `findSpecFiles` solo recoge `spec.md` (`internal/sddstatus/status.go:1474-1493`); `resolveArtifactPaths` cae al `spec.md` plano (`:1442-1452`). Con solo `specs/pagos/glosario.md`, `multiArtifactState` ve la carpeta con entradas y devuelve `partial` (`:1505-1518`), y `openSpecSpecsLayoutReason` añade el motivo en inglés que pide `<domain>/spec.md` (`:709-710`, `:1608-1617`). Se confirma en `main` `e26b40863`.
- **H-143 (compuerta).** `governanceArtifactInputs` digiere `artifactPaths.Specs` (o `proposal.md` en un bug sin delta, D20) (`internal/sddstatus/governance.go:486-519`); sin ruta no hay digest y la compuerta no se abre: «su artefacto todavía no existe o está vacío» (`internal/sddstatus/gate_opening.go:62`). `gateEvidence` lista las mismas rutas (`governance.go:248-251`).
- **H-122 (huella).** `specArtifactPathsForDigest` copia la regla a mano: `specs/**/spec.md`, plano y D20 (`internal/cli/sdd_gate_digest.go:110-145`; comentario `:22-26`). Ya importa `sddstatus` (`TasksGateArtifactPaths`), así que puede usar la regla compartida en vez de copiarla.
- **Tipos activados.** La lista cerrada está en `workspace.SpecDocumentTypes()` (`internal/workspace/sdd_spec_documents.go:21`); los activados, en `Declarations.SDD.SpecDocuments` (`internal/workspace/sdd.go:30`). La integración lee `specs/<capacidad>/<tipo>.md` de cada capacidad (`internal/livespec/change.go:227-255`). `resolveArtifactPaths` solo recibe `changeRoot`; hay precedente de `workspace.Locate(changeRoot)` en el paquete (`internal/sddstatus/branch_context.go:127`).
- **Consumidores secundarios.** `ChangeArtifactPaths` (`internal/sddstatus/change_artifacts.go:8`) alimenta el panel (`internal/dashboard/service.go:630-631`, `:667`), el explicador (`internal/sddstatus/explainer.go:79-84`) y las pruebas de aceptación (`internal/sddstatus/acceptance_tests.go:139-153`, `internal/cli/sdd_tests.go:101-106`). Los lectores de requisitos usan `paths.Specs`: `readDeltaRequirements` (`internal/sddstatus/iso.go:100-103`, `:122`, `:297`; `acceptance_tests.go:153`) y `decorateRequirements` (`internal/sddstatus/requirements.go:28-45`). `summaryDeltasExist` mira solo `specs/*/spec.md` (`internal/cli/integrations_summary.go:123-127`) y es el artefacto que exige `summary push` en `continuous` (`internal/cli/integrations_lifecycle.go:312-319`). `iso.go:153` es la base canónica (`readBaselineRequirements`), no el cambio: los requisitos solo viven en `spec.md`, así que no cambia.
- **Riesgo.** Meter los documentos tipados en `Specs` sin más haría que los lectores de requisitos los parsearan como deltas de requisitos. Se filtran: los requisitos solo salen de `spec.md`.
- **¿Dónde más pasa esto?** Mismo patrón «solo `spec.md`» en: `summaryDeltasExist` (se corrige), `readBaselineRequirements` (base canónica, correcto), `internal/livingdoc` (fuera de alcance; ya lista tipados) y `ChangeArtifactPaths` (hereda la corrección). `archive-compose` no compone tipados (H-123, de otra sesión).
- **H-138.** RF-GAT-35 (`openspec/specs/sdd-block-review-gates/spec.md:1242-1244`) dice «todos los roles `blocking` tienen su `role-apply` aprobado», que leído tal cual se cumple sin roles; el código exige al menos uno (`LastBlockingRoleClosed`, `internal/kickoff/machine.go:193-205`; `integrationGateOpen`, `:279-284`). El manual ya lo explica (S27, T4).
- **H-151d.** En inglés: `gateQuestionNarrative` (`internal/sddstatus/governance_handoff.go:141-152`), `governanceBlockedReason` y `openSpecSpecsLayoutReason` (`internal/sddstatus/status.go:1596-1617`). Pruebas que los fijan: `status_test.go:943`, `governance_handoff_test.go:74`, `governance_publication_test.go:88`.
- **Decisión del triaje.** Sigue siendo válida con lo encontrado: no hace falta decisión nueva.

## Tareas

- [x] **T1 · H-143, H-121 y H-122.** Regla única de artefactos de `spec` con los documentos tipados activados (estado, compuerta, huella, evidencia, panel, explicador) y filtro de requisitos para los lectores de deltas; `summary push` y `tests check` con la misma regla. Pruebas: estado `done`, compuerta abierta y aprobada, huella que cambia al editar el tipado, tipo no activado que no cuenta. Evidencia: `085e950ab`. `findSpecFiles` y la regla nueva viven en `internal/sddstatus/spec_artifacts.go` (`enabledSpecDocuments` con `workspace.Locate(changeRoot)`, `isTypedSpecDocument`, `RequirementDeltaPaths`, `SpecGateArtifactPaths`); la huella de `cli/sdd_gate_digest.go` deja de copiar la regla y llama a `SpecGateArtifactPaths`. El motivo de disposición de `status.go` pasa a castellano y nombra `sdd.spec_documents` (parte de H-151d). `status.go` baja de 1988 a 1969 líneas y `.size-baseline.txt` baja con él. Pruebas: `internal/sddstatus/spec_artifacts_test.go`, `internal/cli/sdd_gate_typed_spec_test.go`, `internal/dashboard/detail_typed_specs_test.go`, `status_test.go` (motivo). Local: `gofmt -l` vacío, `go vet` de `sddstatus`, `cli` y `dashboard` limpio, deadcode sin funciones nuevas; RED/GREEN en la CI.
- [x] **T2 · H-138.** Spec viva: RF-GAT-35 aclara que sin ningún rol `blocking` la compuerta `integration` solo se abre con `verify-report.md`. Evidencia: `7186aa3ff`; delta MODIFIED de RF-GAT-35 en `## Spec viva` con el escenario «Un roster sin roles `blocking` necesita el verify», fijado por `TestEvaluateGatesIntegrationWithoutBlockingRolesNeedsTheVerify` (`internal/kickoff/integration_no_blocking_test.go`); el código ya lo cumplía (`internal/kickoff/machine.go:193-205`, `:279-284`) y el motivo de cierre ya lo explica (`internal/sddstatus/gate_opening.go:79-81`). T1 queda en `085e950ab`.
- [x] **T3 · H-151d.** Castellano en la pregunta de la compuerta y en los motivos de `status.go`; pruebas actualizadas. Evidencia: `c06cfa0e1`; `gateQuestionNarrative` (`internal/sddstatus/governance_handoff.go:138-160`) y `governanceBlockedReason` (`internal/sddstatus/status.go:1575-1584`) en castellano, el motivo de disposición ya en T1; pruebas `internal/sddstatus/gate_narrative_es_test.go`, `governance_handoff_test.go:74` y `governance_publication_test.go:88`. Ninguna skill, documento ni golden cita esos textos (búsqueda en todo el repositorio). T2 queda en `7186aa3ff`.
- [x] **T4 · Cierre.** `axiom archive integrate --odd spec-tipados-compuerta`, comprobaciones de entrega. Evidencia: commit de cierre; la integración compone `spec-typed-documents` (`prov:SPD:1` → `RF-SPD-06`) y `sdd-block-review-gates` (RF-GAT-35 modificado). `gofmt -l` vacío, `go vet` limpio y `bash scripts/deadcode-ratchet.sh` sin funciones nuevas; RED/GREEN en la CI de la PR.

## Criterios de aceptación

- Un cambio con solo documentos tipados activados sale `specs: done`, la compuerta `spec` se abre y `gate record --decision approved` la registra; la siguiente lectura de `status` la proyecta `approved`.
- Editar un documento tipado cambia la huella de `spec`.
- Un tipo no activado no cuenta: el estado sigue `partial` con un motivo en castellano que nombra `sdd.spec_documents`.
- Los lectores de requisitos no leen documentos tipados.
- `gofmt -l` vacío, `bash scripts/deadcode-ratchet.sh` en verde y la CI de la PR `CLEAN` o `UNSTABLE`.

## Verificación en F7

- F7.3: un cambio de adopción solo con documentos tipados abre y aprueba `spec` sin inventar RF.

## Candidatos a hallazgo

- **`summary push` no resume documentos tipados.** `trackersync.SpecModel` solo lee requisitos; con un cambio solo de documentos tipados, `axiom integrations summary push` se niega con `artifact_missing` («no tiene deltas de spec que resumir», `internal/cli/integrations_summary.go:239-241`) aunque la compuerta `spec` esté aprobada. Decidir si el resumen incluye las entradas tipadas o si ese caso es `not_applicable`.
- **Otros motivos del estado siguen en inglés.** Por ejemplo, `artifactBlockedReasons` («`<path>` is missing or partial.», fijado en `internal/sddstatus/status_test.go:977`) y los efectos y etiquetas de la pregunta de compuerta (`internal/sddstatus/governance_handoff.go:173-195`, `publicationKeepsApprovalNote` en `:89`), fuera de las líneas de H-151d.

## Spec viva

### Capacidad: spec-typed-documents

```openspec
## ADDED Requirements

### Requirement: Un Documento Tipado Activado Es Artefacto de la Spec del Cambio (RF-SPD-06)

Con `sdd.spec_documents` declarada, en cualquier cambio, el fichero `openspec/changes/<c>/specs/<dominio>/<tipo>.md` de un tipo activado DEBE contar como artefacto de spec junto a cada `spec.md`, con la misma regla en todos sus lectores: `axiom sdd status` (el estado `specs`, las rutas de `artifactPaths.specs` y los motivos), la apertura y la evidencia de la compuerta `spec`, la huella que guarda `axiom sdd gate record`, el detalle del cambio en el panel y el artefacto que exige `axiom integrations summary push` en un cambio `continuous`. Un cambio cuyos únicos artefactos de spec son documentos tipados activados DEBE tener su artefacto de spec hecho y su compuerta `spec` abierta sin ningún `spec.md`. Un fichero de un tipo de la lista cerrada que el proyecto no activa NO DEBE contar; si es el único contenido de `specs/`, el estado queda `partial` y el motivo DEBE nombrar `sdd.spec_documents`. Un documento tipado no declara requisitos: las reglas ISO, la proyección `requirements` del estado y el cruce de `pruebas.md` solo leen los `spec.md`.

#### Scenario: Un cambio de adopción solo con glosario aprueba `spec`

- **DADO** un proyecto con `sdd: {spec_documents: [glosario]}` y un cambio `checkpointed` con solo `specs/identidad/glosario.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate spec --decision approved`
- **ENTONCES** la aprobación se registra sin ningún `spec.md`
- **Y** `axiom sdd status` proyecta `specs: done` y la compuerta `spec` aprobada

#### Scenario: Corregir el documento tipado reabre un rechazo

- **DADO** un cambio con `specs/identidad/spec.md` y `specs/identidad/glosario.md`, y la compuerta `spec` rechazada
- **CUANDO** se edita solo `glosario.md`
- **ENTONCES** la huella de `spec` cambia y la compuerta vuelve a `pending`

#### Scenario: Un tipo no activado no cuenta

- **DADO** un proyecto con `sdd: {spec_documents: [modelo-datos]}` y un cambio con solo `specs/identidad/glosario.md`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** `specs` queda `partial` y el motivo nombra `sdd.spec_documents`
- **Y** `axiom sdd gate record --gate spec --decision approved` se rechaza con `gate_not_open`
```

### Capacidad: sdd-block-review-gates

```openspec
## MODIFIED Requirements

### Requirement: `gate record` Solo Aprueba una Compuerta Abierta (RF-GAT-35)

En un cambio sellado `checkpointed`, `axiom sdd gate record --decision approved` DEBE aplicar a la compuerta el mismo criterio de apertura que `axiom sdd status`, con las mismas entradas: `spec`, `design` y `tasks` se abren cuando existe su artefacto; `role-apply:<rol>` se abre cuando el fichero de tareas del rol existe y no tiene tareas pendientes; `integration` se abre cuando existe `verify-report.md` o, en un cambio no ISO, cuando el roster tiene al menos un rol `blocking` y todos sus roles `blocking` tienen su `role-apply` aprobado. Un roster sin ningún rol `blocking` (todos `deferred` u `optional`) NO DEBE abrir `integration` por la regla de los roles: sin `verify-report.md` la compuerta sigue cerrada. En un cambio ISO, `integration` DEBE seguir exigiendo `verify-report.md`. Si la compuerta no está abierta, `gate record` DEBE rechazar la aprobación con el código `gate_not_open`, sin escribir `gates.yaml`, y el mensaje DEBE decir por qué no está abierta (tareas pendientes del rol con su fichero, artefacto ausente, roles sin aprobar o verify ausente en ISO) y cómo consultarlo con `axiom sdd status`. Un rechazo (`--decision rejected`) y los cambios sin sellar o sellados `continuous` NO cambian.

#### Scenario: Aprobar un rol con tareas pendientes se rechaza

- **DADO** un cambio `checkpointed` con el rol `fullstack` y una tarea sin marcar en `tasks.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate role-apply:fullstack --decision approved`
- **ENTONCES** sale con el código `gate_not_open`, nombra las tareas pendientes y `tasks.md`
- **Y** `gates.yaml` no cambia

#### Scenario: `integration` se abre sin verify fuera de ISO

- **DADO** un cambio `checkpointed` no ISO con el `role-apply` de su único rol `blocking` aprobado y sin `verify-report.md`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** la compuerta `integration` figura como `pending` y la ruta es `await-gate`, no `resolve-blockers`
- **Y** `axiom sdd gate record --gate integration --decision approved` con evidencia la registra y `status` la proyecta `approved`

#### Scenario: `integration` exige el verify en un cambio ISO

- **DADO** un cambio ISO `checkpointed` con todos sus `role-apply` aprobados y sin `verify-report.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate integration --decision approved`
- **ENTONCES** sale con el código `gate_not_open` y el mensaje nombra `verify-report.md`

#### Scenario: Un roster sin roles `blocking` necesita el verify

- **DADO** un cambio `checkpointed` no ISO cuyos roles son todos `deferred` u `optional`, con sus `role-apply` aprobados y sin `verify-report.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate integration --decision approved`
- **ENTONCES** sale con el código `gate_not_open`
- **Y** con `verify-report.md` la compuerta `integration` se abre
```

## Progreso

- 2026-12-11: worktree creado, CodeGraph inicializado, exploración completa.
- 2026-12-11: T1 (`085e950ab`), T2 (`7186aa3ff`), T3 (`c06cfa0e1`) y cierre con la integración de la spec viva. Siguiente paso: PR a mano, `wait`, merge commit y `done`.
- 2026-12-11: PR #503. La CI falló en `TestResolveRoutesToAwaitGateWhenABlockReviewGateIsPending` (`internal/sddstatus/status_test.go:1075` buscaba el motivo en inglés, `gate "spec"`; la búsqueda previa de textos fijados por pruebas buscaba frases completas y no lo vio). Commit corrector de la prueba, sin rebase: la PR es `MERGEABLE` y la CI de la PR prueba el merge con `main`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:SPD:1
    definitive: RF-SPD-06
    capability: spec-typed-documents
    requirement: Un Documento Tipado Activado Es Artefacto de la Spec del Cambio (RF-SPD-06)
```
