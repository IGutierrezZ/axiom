# ODD: la delta de la spec viva admite casillas, la barrera documenta que exige el verify y `spec-baseline-integration` sin citas heredadas (spec-viva-y-baseline)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/spec-viva-y-baseline.md`. Espejo Engram: `odd/spec-viva-y-baseline/tasks`, proyecto `axiom`.
> Rama: `fix/spec-viva-y-baseline` · worktree `C:\repos\axiom-wt\spec-viva-y-baseline\axiom` · base `origin/main` `791010a3b`.
> Ronda 5 de correcciones tras F7.4 de KVP25, sesión S57 (H-182 P3, H-183 P3, H-185 P3).

Tipo: bug

## Objetivo

- **H-182 (decisión del usuario, 2026-12-13).** Retirar la regla `checkbox_in_delta` de la spec viva: su motivo («el listado del documento la contaría como tarea») dejó de valer con H-154 (#515).
- **H-183 (documentar).** La barrera de archivo sigue exigiendo el informe de verify del rol aunque su compuerta `role-apply` esté aprobada; se documenta en la spec y en el manual.
- **H-185 (decisión del usuario).** Reescribir el Propósito y los Términos de `spec-baseline-integration` sin citar los requisitos retirados de la serie 24 y borrar su entrada de `internal/idmigration/residues.yaml`.

## Exploración (en `791010a3b`)

### H-182

- `internal/livespec/odddoc.go:386-389` (delta de requisitos) y `:415-418` (vallas tipadas) rechazan una línea de casilla con `checkbox_in_delta` y el motivo «el listado del documento la contaría como tarea». `checkboxLine` (`:356-364`) y la expresión `checkboxInText` (`:50`) solo los usan esas dos reglas.
- Tras H-154, `parseODDDoc` cuenta con `multirole.ScanTaskLines`, que salta las vallas: la premisa cae. Lo fija `internal/dashboard/odd_livespec_test.go:51-61`, que además afirma que `ParseFeatureDoc` sigue rechazando la casilla.
- Pruebas que fijan la regla: `internal/livespec/odddoc_test.go:144-146` (tres casos) y `internal/livespec/typed_odd_test.go:48`.
- Spec: RF-SPD-05 (`openspec/specs/spec-typed-documents/spec.md:103`) declara la casilla en una valla tipada como defecto. RF-OLS-01 (`odd-living-spec-integration`, `:51`) no la nombra y su «la sección NO DEBE alterar el listado ni el recuento de casillas» sigue valiendo por H-154. El diseño archivado `2026-11-12-spec-viva-openspec` la justifica con la premisa retirada; los cambios archivados no se tocan.
- ¿Dónde más? Ningún otro código usa `checkbox_in_delta` (`grep` en `*.go` y `*.md` fuera de archivados y documentos ODD cerrados).

### H-183

- `internal/multirole/barrier.go:93-150`: `EvaluateBarrier` solo lee `tasks.<rol>.md` y `verify-report.<rol>.md`; nunca `gates.yaml`. Un rol `blocking` sin informe con veredicto `pass` bloquea aunque su `role-apply` esté aprobada. Callers: `axiom role status` y `axiom role barrier` (`cmd/axiom/main.go:822`, `:896`) y el panel (`internal/dashboard/service.go:600`, `:661`).
- RF-FAN-04 (`openspec/specs/multi-role-fan-out/spec.md:86-91`) dice qué exige la barrera pero no que la compuerta no la sustituye. El manual (`docs/manual-de-inicio.md:880`) explica que, fuera de ISO, `integration` se abre sin verify con los `role-apply` aprobados; no dice que la barrera, en cambio, sí lo exige.

### H-185

- `openspec/specs/spec-baseline-integration/spec.md:6-26`: el Propósito y los Términos describen la composición, la edición dirigida y la comprobación previa, ya retiradas de esta capacidad (RF-ARC-11 a RF-ARC-15 de `sdd-archive-lifecycle`, RF-CTX-14 a RF-CTX-16 de `project-technical-context`), y citan cinco requisitos de la serie 24. Solo queda RF-BAS-01 (consulta de un requisito existente para el bug sin delta).
- `internal/idmigration/residues.yaml:226-230`: la entrada con esos cinco tokens (`scope: all`). `checkResidues` falla si un token declarado deja de aparecer, así que la entrada se borra en el mismo commit que la reescritura.
- La introducción de la capacidad (`:48`), el ejemplo de traza y «No cubre» describen también el mecanismo retirado; se ajustan con el Propósito para que el preámbulo sea coherente con RF-BAS-01.

## Alcance

- `internal/livespec/odddoc.go` (+ `odddoc_test.go`, `typed_odd_test.go`); `internal/dashboard/odd_livespec_test.go`, solo la prueba de `:51-61`: **excepción autorizada por la coordinadora** (2026-12-13), porque la ficha excluye `internal/dashboard`; ante un conflicto al rebasar se conserva lo de S54.
- `docs/manual-de-inicio.md` (compuertas de bloque formales).
- `openspec/specs/spec-baseline-integration/spec.md` (edición directa del preámbulo) e `internal/idmigration/residues.yaml` (solo su entrada).
- Spec viva: RF-SPD-05 de `spec-typed-documents` y RF-FAN-04 de `multi-role-fan-out`.
- No toca: `internal/dashboard` (salvo la prueba citada), `internal/sddstatus`, `internal/integrations`, `internal/cli/integrations_*`, `azure-devops-adapter`, `integration-plugins`, `local-web-dashboard`.

## Tareas

- [x] **T1** · H-185: preámbulo de `spec-baseline-integration` sin citas heredadas y entrada de `residues.yaml` borrada. Ruta: inline.
- [x] **T2** · H-183: RF-FAN-04 y el manual dicen que la barrera exige el verify del rol aunque `role-apply` esté aprobada; prueba `TestEvaluateBarrierIgnoresApprovedRoleApplyGateWithoutVerifyReport` (`internal/multirole`). Ruta: inline.
- [x] **T3** · H-182: retirar `checkbox_in_delta`; las pruebas pasan a afirmar que la casilla se acepta; RF-SPD-05 sin la casilla. Ruta: inline.
- [x] **T4** · Cierre: `axiom archive integrate --odd spec-viva-y-baseline`, revisión de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues`. Ruta: inline.

Ruta de todas las tareas: inline (unidades de menos de 100 líneas, sin disparadores de delegación).

## Verificación

- TDD: sin modo TDD configurado; las pruebas cambiadas reproducen H-182. Sin `go test` local (regla de la ronda): RED y GREEN en la CI de la PR.
- Local: `gofmt -l`, `go vet ./internal/livespec` y `bash scripts/deadcode-ratchet.sh`.
- CI: `internal/livespec` (`TestParseFeatureDoc*`, tipadas), `internal/dashboard` (`TestParseODDDoc*`), `internal/idmigration` (residuos).

## Spec viva

### Capacidad: multi-role-fan-out

```openspec
## MODIFIED Requirements

### Requirement: Evaluación de la Barrera de Sincronización con Gate Policy (RF-FAN-04)

El motor DEBE evaluar la barrera de sincronización (*Fan-In*) examinando el estado de todos los roles participantes declarados en el diseño:
1. Para que la barrera sea superada (`Satisfied = true`), TODOS los roles con `gate_policy: blocking` DEBEN tener sus tareas al 100% completadas y su informe de verificación con veredicto `pass`.
2. Los roles con `gate_policy: deferred` (ej. `e2e`) NO bloquean la barrera si tienen tareas pendientes, pero se reportan como advertencia (`Warning`).
3. Los roles con `gate_policy: optional` NO bloquean la barrera.

La barrera solo lee el fichero de tareas y el informe de verificación de cada rol; NO DEBE leer las decisiones de las compuertas (`gates.yaml`). Una compuerta `role-apply:<rol>` aprobada no sustituye al informe: un rol `blocking` con su `role-apply` aprobada y sin informe con veredicto `pass` sigue bloqueando la barrera, aunque fuera de un cambio ISO la compuerta `integration` ya pueda abrirse sin verify.
(Previously: no decía que la barrera ignora las compuertas, así que una compuerta `role-apply` aprobada parecía bastar)

#### Scenario: Barrera superada con roles bloqueantes conformes y rol diferido en progreso
- **DADO** un cambio con roles `backend` (`blocking`) y `frontend` (`blocking`) con 100% tareas y verificación `pass`
- **Y** un rol `e2e` (`deferred`) con 2 de 5 tareas completadas
- **CUANDO** se evalúa la barrera de sincronización
- **ENTONCES** el resultado es aprobado (`Satisfied: true`)
- **Y** se emite una advertencia indicando que `e2e` tiene tareas diferidas pendientes

#### Scenario: Barrera denegada por rol bloqueante con tareas pendientes
- **DADO** un cambio donde el rol `backend` (`blocking`) completó todo pero `frontend` (`blocking`) tiene tareas incompletas
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** el informe detalla que `frontend` no ha concluido sus tareas obligatorias

#### Scenario: Barrera denegada por verificación fallida en rol bloqueante
- **DADO** un rol `backend` (`blocking`) cuyo `verify-report.backend.md` tiene veredicto `fail`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** se reporta el fallo de verificación del rol

#### Scenario: Una compuerta role-apply aprobada no sustituye al informe de verify
- **DADO** un rol `backend` (`blocking`) con sus tareas completadas, su compuerta `role-apply:backend` aprobada en `gates.yaml` y sin `verify-report.backend.md`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** se reporta que `backend` no tiene informe de verificación
```

### Capacidad: spec-typed-documents

```openspec
## MODIFIED Requirements

### Requirement: Integración de los Documentos Tipados desde el Documento ODD (RF-SPD-05)

En la sección `## Spec viva` de `odd/tasks/<feature>.md`, cada `### Capacidad: <dominio>` PUEDE traer, además de su valla `openspec` con la delta de requisitos, una valla `openspec <tipo>` por documento tipado, con `<tipo>` de la lista cerrada y su delta `Entries` dentro. Una capacidad PUEDE traer solo vallas tipadas. Dos vallas del mismo tipo en una capacidad, o una valla tipada que no se puede analizar como delta `Entries` o que contiene secciones que no son una operación, DEBEN ser defectos del documento con la línea y la capacidad. Una casilla (`- [ ]`, `- [x]`) dentro de una valla, tipada o de requisitos, es texto de la delta y no un defecto: el listado del documento ODD no cuenta las casillas de los bloques vallados.

`axiom archive integrate --odd <feature>` DEBE integrar cada valla tipada con las mismas reglas que el archivo SDD (RF-SPD-04): crear el documento con un título y su origen cuando no existe, componer, reanudar o dar `already_integrated`, y escribirlo en el mismo conjunto atómico que las capacidades y el documento ODD. Una valla de un tipo que el proyecto no activa DEBE rechazar la integración con el código `spec_document_disabled`. El informe `axiom.odd-integration/v1` DEBE añadir `documents` solo cuando el documento trae vallas tipadas.
(Previously: una casilla `- [ ]` dentro de una valla tipada era un defecto del documento, porque el listado la contaba como tarea; tras H-154 el listado salta las vallas)

#### Scenario: Una feature ODD añade una entrada de glosario

- **DADO** un proyecto con `sdd: {spec_documents: [glosario]}` y un documento ODD con `### Capacidad: pagos` y una valla `openspec glosario` con `## ADDED Entries` y `### Recibo`
- **CUANDO** se ejecuta `axiom archive integrate --odd f`
- **ENTONCES** se crea `openspec/specs/pagos/glosario.md` con la entrada `Recibo`
- **Y** el informe lista el documento con el resultado `created`

#### Scenario: Dos vallas del mismo tipo son un defecto del documento

- **DADO** un documento ODD con `### Capacidad: pagos` y dos vallas `openspec glosario`
- **CUANDO** se ejecuta `axiom archive integrate --odd f`
- **ENTONCES** la orden se niega con un defecto que nombra la capacidad `pagos`, el tipo `glosario` y la línea, sin escribir nada

#### Scenario: Una casilla dentro de la valla no es un defecto

- **DADO** un documento ODD con `### Capacidad: pagos` y una valla `openspec glosario` cuya entrada `### Recibo` contiene la línea `- [ ] pendiente`
- **CUANDO** se analiza el documento
- **ENTONCES** el documento es válido y la entrada conserva la línea como texto
- **Y** el listado de tareas del documento no la cuenta
```

## Candidatos a hallazgo

- **Título de `spec-baseline-integration`.** Tras H-185 la capacidad solo conserva RF-BAS-01 (consulta de un requisito de la baseline), pero su título sigue siendo «Integración de los Cambios en la Baseline del Proyecto (INC-24)» y su cabecera cita la rebanada de integración de `inc-24`. La decisión del triaje solo cubre el Propósito y los Términos; renombrarla o reubicar RF-BAS-01 queda para el usuario.

## Progreso

- 2026-12-13: exploración hecha; pregunta enviada a la coordinadora sobre `internal/dashboard/odd_livespec_test.go`.
- 2026-12-13: T1 en `8e802a584` (`grep` sin `REQ-24.` en la spec). T2 en `2d7eaac78`. T3: regla retirada en `internal/livespec` y pruebas cambiadas; `gofmt -l` vacío, `go vet ./internal/livespec ./internal/multirole` limpio, deadcode sin funciones nuevas, `axiom archive integrate --odd spec-viva-y-baseline --check` compone `multi-role-fan-out` y `spec-typed-documents`. La coordinadora autoriza cambiar solo `TestParseODDDocIgnoresCheckboxesInsideFencesAndTheDeltaStillMayNotHaveThem`, que pasa a `...AndTheDeltaMayHaveThem` y afirma que el documento es válido; `go vet ./internal/dashboard` limpio.
- 2026-12-13: T3 en `a75afe778`. T4: `axiom archive integrate --odd spec-viva-y-baseline` compone RF-FAN-04 y RF-SPD-05 (sin provisionales: el documento no cambia). Guardas revisadas a mano: la única función de producción tocada (`parseRequirementBlock`, `parseDocumentBlocks` de `internal/livespec/odddoc.go`) se acorta (`TestProductionSizesDoNotGrow`), y el diff contra `origin/main` no añade ningún `REQ-n.m` (`TestRepositoryLegacyIDResidues`). Las pruebas se confirman en la CI de la PR.
