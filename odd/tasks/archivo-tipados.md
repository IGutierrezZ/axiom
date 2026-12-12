# ODD: `archive context verify` admite los documentos tipados del cambio (archivo-tipados)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/archivo-tipados.md`. Espejo Engram: `odd/archivo-tipados/tasks`, proyecto `axiom`.
> Rama: `fix/archivo-tipados` · worktree `C:\repos\axiom-wt\archivo-tipados\axiom` · base `origin/main` `e30810074`.
> Sesión S40 de la ronda 4 de correcciones tras la prueba de migración (F7.3).

Tipo: bug

## Objetivo

Cerrar **H-176 (corregir P1)**: `axiom archive context verify` rechaza los documentos tipados que acaba de escribir `archive-integrate`, de modo que un cambio de adopción que solo trae documentos tipados no se puede archivar. Decisión del usuario (`TRIAJE.md` › «Ronda 4»): el alcance de la verificación admite los `<tipo>.md` cuyo tipo está activado en `sdd.spec_documents`, con la misma regla que H-143.

## Exploración (en `e30810074`)

### H-176 · el alcance solo admite `spec.md`

- `internal/techcontext/verify.go:404-421` (`scopeSets`): el conjunto `defaults` solo añade `<planning home>/specs/<dominio>/spec.md` de cada dominio del cambio que trae `specs/<dominio>/spec.md`. `checkScope` (`verify.go:438-452`) da `[scope] … no pertenece al conjunto permitido` para todo lo demás que cambia fuera de la carpeta del cambio.
- `archive-integrate` escribe los documentos tipados en `<planning home>/specs/<capacidad>/<tipo>.md` (`internal/livespec/typed.go:107-110`, `documentPath`), solo para los tipos activados (`internal/livespec/change.go:231-255`, `changeDocuments`, que rechaza con `spec_document_disabled` una delta de un tipo no activado). La lista cerrada de tipos es `workspace.SpecDocumentTypes()` (`internal/workspace/sdd_spec_documents.go:21-30`) y los activados, `Location.Declarations.SDD.SpecDocuments` (`internal/workspace/sdd.go:28-30`).
- Reproducción: un cambio de adopción solo con `specs/dominio/glosario.md` y `specs/dominio/modelo-datos.md`, con los dos tipos activados; tras integrar, la verificación rechaza `openspec/specs/dominio/glosario.md` y `modelo-datos.md`. Afecta también a un cambio mixto (`spec.md` y documentos tipados) en cualquier proyecto con contexto técnico mantenido.
- Corrección: el conjunto `defaults` añade, por cada dominio del cambio, `spec.md` y el `<tipo>.md` de cada tipo activado, siempre que el cambio traiga esa delta (la misma condición que ya tenía `spec.md`). Un tipo no activado, un documento de un dominio que el cambio no toca o un `spec.md` sin delta siguen fuera.
- Decisión del triaje: sigue siendo válida; es exactamente la regla de H-143 (`internal/sddstatus/spec_artifacts.go:12-25`, `enabledSpecDocuments`).
- Patrón («¿dónde más?»): `grep '"spec.md"'` fuera de `sddstatus`, `sddpublish` y `docpaths`. Los lectores de la integración (`livespec`, `adoption/claims.go`, `livingdoc`) ya conocen los documentos tipados. No bloquean el archivado: `internal/cli/sdd_archive_check.go:288` (provisionales pendientes de `spec.md`; las entradas tipadas no llevan identificador), `internal/dashboard/service.go:395` (ya cuenta cualquier carpeta de `specs/`), `internal/livespec/registry.go:98,126` (registro de identificadores, solo de requisitos). `internal/trackersync/specmodel.go:78` resume solo `spec.md`: va a candidatos.
- Requisito: RF-CTX-15 (c) dice que el diff solo toca «los documentos nombrados en las entradas del delta de contexto y los ficheros de la propia carpeta del cambio»; no nombra la spec viva de los dominios del cambio, que el código ya admitía para `spec.md`. Requisito nuevo en `project-technical-context` (sin reescribir RF-CTX-15, cuyo texto cita un identificador heredado).

### `adopt status` contaba como adoptadas las unidades de un cambio sin archivar

- `internal/adoption/status.go:84-96` (`AdoptionStatus`) lee las reclamaciones con `ReadClaims(planningHome, ClaimOptions{})`: sin `IncludeActive`, un cambio activo no cuenta (`internal/adoption/claims.go:66-69`). Pero `ReadClaims` también lee la spec viva (`claims.go:92`, `specClaims(<planning home>/specs, "", …)`), incluidos los documentos tipados (`claims.go:136-139`), y RF-ADP-08 cuenta como adoptada toda unidad que cite un `Origen:` de la spec viva.
- En F7.3, `archive-integrate` había escrito `openspec/specs/dominio/glosario.md` y `modelo-datos.md` con sus `Origen:` y la verificación falló después: mientras esos ficheros estuvieron en la spec viva, `adopt status` los contó como adoptados «por la spec viva». No es otro fallo: es la consecuencia de H-176 (la integración quedó a medias en disco). Con H-176 corregido el archivado termina y el estado es el esperado; si una verificación falla, la continuación del rechazo retira lo integrado y el estado vuelve a pendiente.

## Alcance autorizado

`internal/techcontext/verify.go`, `internal/techcontext/verify_test.go`, `internal/components/engram/save.go` y `healthprobe.go` (T3, la CI de la PR), la spec viva `project-technical-context` (por la integración ODD) y este documento. No se toca `internal/sddpublish`, `internal/docpaths` ni `internal/sddstatus`.

## Verificación

- TDD: desactivado (sin configuración de TDD en el proyecto ni en la sesión).
- Sin `go test`, `go build` ni `go run` en local (Cortex XDR, decisión del 2026-12-10): RED y GREEN en la CI de la PR. En local, `gofmt -l`, `go vet ./internal/techcontext` y `bash scripts/deadcode-ratchet.sh`.
- Previsión: unas 150 líneas; sin `delivery.split_hint_lines`, entrega `single-pr`.

## Tareas

- [x] **T1 · H-176** — inline (unidad de menos de 100 líneas de código). `verifier.specDocuments` y `scopeSets` admiten el `<tipo>.md` activado de cada dominio del cambio que trae esa delta. Prueba `TestVerifyScopeAdmitsTheEnabledTypedDocumentsOfTheChange` (`internal/techcontext/verify_test.go`): cambio de adopción solo con documentos tipados que pasa, y tipo no activado, otro dominio y `spec.md` sin delta que siguen fuera (RED y GREEN en la CI). Commit `16b1ccf20`.
- [x] **T2 · Cierre** — `axiom archive integrate --odd archivo-tipados`: requisito nuevo en `project-technical-context`, `prov:CTX:1` → `RF-CTX-22`, también en el comentario del código y en la prueba.
- [x] **T3 · CI de la PR** — inline. La CI de la PR #514 falló en `TestSaveTopic_FailureModesAlwaysTerminateChild/child_exits_before_initialize` (`internal/components/engram`), ajena al cambio: carrera real del código. Si el hijo sale antes de leer, la escritura de `initialize` falla con «broken pipe» y `SaveTopic` (`save.go:144`) y `stdioHandshake` (`healthprobe.go:215`) devolvían «write engram mcp initialize request» en lugar del diagnóstico de salida temprana que da la lectura con EOF. Ahora las dos rutas dicen «engram mcp exited without answering initialize» con la causa de la escritura. Las pruebas existentes (`TestSaveTopic_FailureModesAlwaysTerminateChild`, `TestStdioHandshake_EarlyExit`) cubren las dos llegadas.

## Progreso

- 2026-12-12: exploración hecha; H-176 sigue en `main` (`e30810074`). T1 con `gofmt -l` limpio y `go vet ./internal/techcontext` sin avisos.
- 2026-12-12: T1 en `16b1ccf20`; T2 integra la spec viva (`RF-CTX-22`). `gofmt -l`, `go vet ./internal/techcontext` y `bash scripts/deadcode-ratchet.sh` limpios. RED y GREEN, en la CI de la PR.
- 2026-12-12: la CI de la PR #514 falla por la carrera de T3 (no por T1: `internal/techcontext` pasa). T3 con `gofmt -l` limpio y `go vet ./internal/components/engram` sin avisos.
- 2026-12-12: la segunda CI falla en `TestProductionSizesDoNotGrow`: el comentario de T3 hizo crecer `saveTopicExchange` (169 → 172). El comentario pasa a la documentación de la función y el cuerpo vuelve a 169 líneas (commit correctivo; la PR ya estaba publicada).

## Verificación en F7.4

- Un cambio de adopción solo con documentos tipados (`adopcion-glosario-modelo`) se archiva (`archive context verify` pasa) y se publica.
- Tras archivarlo, `adopt status` cuenta sus unidades como adoptadas por el cambio archivado.

## Candidatos a hallazgo

- `internal/trackersync/specmodel.go:78`: el modelo de spec que alimenta `axiom integrations summary push` solo lee `specs/<capacidad>/spec.md`; un cambio solo con documentos tipados publica un resumen sin contenido de spec. Falta decidir si el resumen debe incluir los documentos tipados activados (regla de H-143).

## Spec viva

H-176: la verificación del contexto admite en la spec viva la spec y los documentos tipados activados de los dominios del cambio.

### Capacidad: project-technical-context

```openspec
## ADDED Requirements

### Requirement: La Verificación Admite la Spec Viva de los Dominios del Cambio (RF-CTX-22)

En la comprobación de alcance de la verificación nativa (RF-CTX-15), el conjunto permitido DEBE incluir, además de los documentos nombrados en el delta de contexto y de la carpeta del cambio, los documentos de la spec viva que archive integra para cada dominio del cambio: `openspec/specs/<dominio>/spec.md` cuando el cambio trae `specs/<dominio>/spec.md`, y `openspec/specs/<dominio>/<tipo>.md` cuando el cambio trae `specs/<dominio>/<tipo>.md` y el tipo está activado en `sdd.spec_documents`. Un documento tipado de un tipo no activado, un documento de un dominio que el cambio no trae y un `spec.md` sin delta en el cambio NO DEBEN pertenecer al conjunto permitido.

#### Scenario: Un cambio de adopción solo con documentos tipados se verifica
- **DADO** un proyecto que activa `glosario` y `modelo-datos` en `sdd.spec_documents` y un cambio que solo trae `specs/dominio/glosario.md` y `specs/dominio/modelo-datos.md`
- **CUANDO** archive integra el cambio y escribe `openspec/specs/dominio/glosario.md` y `openspec/specs/dominio/modelo-datos.md`
- **ENTONCES** la verificación no da ninguna violación de alcance por esos documentos

#### Scenario: Un tipo no activado queda fuera del alcance
- **DADO** un proyecto que no activa `flujos` y un diff que crea `openspec/specs/dominio/flujos.md`
- **CUANDO** se ejecuta la verificación
- **ENTONCES** falla nombrando el fichero y la comprobación de alcance

#### Scenario: Un documento tipado de otro dominio queda fuera del alcance
- **DADO** un cambio que solo trae deltas del dominio `dominio` y un diff que crea `openspec/specs/otro/glosario.md`
- **CUANDO** se ejecuta la verificación
- **ENTONCES** falla nombrando el fichero y la comprobación de alcance
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:CTX:1
    definitive: RF-CTX-22
    capability: project-technical-context
    requirement: La Verificación Admite la Spec Viva de los Dominios del Cambio (RF-CTX-22)
```
