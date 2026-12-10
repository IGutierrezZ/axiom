# ODD: `sdd publish` distingue los documentos de otro cambio del código (publish-documentos-ajenos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/publish-documentos-ajenos.md`. Espejo Engram: `odd/publish-documentos-ajenos/tasks`.
> Rama: `fix/publish-documentos-ajenos` · worktree `C:\repos\axiom-wt\publish-documentos-ajenos\axiom` · base `origin/main` `efbc3f6c9`.
> Sesión S17 de la ronda 2 (H-106, H-67). No toca `internal/branch` salvo `publication.go`.

Tipo: bug

## Objetivo

1. **H-106.** Con documentos sin subir de otro cambio (o de `axiom.yaml`) en la rama publicada, `axiom sdd publish` se niega con `code_commits_unpublished` y da como salida `git push origin main:main`, que sube lo ajeno y salta su guarda. Debe clasificarlos como «documento ajeno», negarse con un código propio y nombrar el cambio que falta publicar. Nunca publica lo ajeno ni relaja la guarda.
2. **H-67.** `publish --only` (marcas de pruebas) solo mira el repositorio de specs: debe avisar, sin bloquear, del código del rol sin subir.

## Exploración (en `efbc3f6c9`)

### H-106

- Causa confirmada: `codeTouching` (`internal/sddpublish/publish_code.go:16-36`) marca como código todo commit sin subir con una ruta que `docpaths.Set.Contains` rechaza (`publish_code.go:24`). `Set.Root` (`internal/docpaths/docpaths.go:119-140`) solo reconoce `<p>/changes/<x>/`, la carpeta archivada de `<x>`, `<p>/specs` y las rutas mantenidas: `changes/<otro>/` y `axiom.yaml` caen en «código». La negativa (`internal/sddpublish/publish.go:337-353`) da como continuación `git push origin <rama>:<rama>`.
- Orden: el commit de los documentos (paso 7, `publish.go:194-218`) precede a la comprobación de commits sin subir (paso 8, `publish.go:220-239`). En F7 cada intento de US-6780 dejó un commit propio en `main`; con la clasificación nueva eso provocaría un bloqueo mutuo (el otro cambio vería los documentos de US-6780 como ajenos). Por eso la comprobación de lo ajeno va **antes** del commit: un cambio bloqueado por lo ajeno no deja commits que bloqueen a otros.
- ¿Dónde más pasa esto?
  - `publish --only` (`internal/sddpublish/only.go:113-128`): los commits que tocan algo más que las marcas dan `other_commits_unpublished`, cuya continuación propone `publish --change <este cambio>` o el push de la rama. Con documentos ajenos, ninguna de las dos es correcta: se aplica la misma negativa de lo ajeno.
  - `sdd status` (`internal/branch/engine/publication_state.go:117`) usa el mismo `Set.Contains` y cuenta esos commits como `CodeCommits` (`publication.state: code_unpublished` con la orden de push). Fuera de la superficie de S17 (`internal/branch/engine`): candidato a hallazgo. `Set.Contains` no cambia, así que el status no cambia.
  - Las ramas de código de un multirepo (`publish_code.go:50-87`) cuentan todo commit como código: correcto, no son documentos.
- RED: `TestPublishRefusesForeignChangeDocsWithoutCommitting`, `TestPublishRefusesUnpublishedConfigAsForeign`, `TestOnlyRefusesForeignChangeDocs` y `TestForeign*` de `docpaths` (ver Tareas).
- Decisión del triaje: sigue siendo válida. Se añade, con la misma regla, el orden previo al commit (necesario para que «tras publicarlo, publica» se cumpla en F7.2).

### H-67

- Confirmado: `runOnly` (`internal/sddpublish/only.go:66-177`) no llama a `codeBranchesRefusal`; la negativa H-40 del camino normal (`publish.go:240-247`) no tiene equivalente en el acotado.
- Camino del aviso: `sddpublish.Result` → `cli.MarksPublisher.PublishMarks` (`internal/cli/sdd_publish.go:266-289`) → `marks.MarksPublishResult` (`internal/acceptancetests/marks/publish.go:25`) → `dashboard.MarksPublished` (`internal/dashboard/service_marks.go:127-136`, `:540-545`) → `detalle-pruebas.js:166`, que ya muestra `uncommittedDocs` como avisos.
- ¿Dónde más? El publicador de compuertas usa el camino normal, que ya se niega (H-40). Nada más publica en modo acotado.

## Decisiones

- **`docpaths.Set.Foreign(rel) (change string, ok bool)`**: `<p>/changes/<otro>/…` (otro ≠ el cambio y ≠ `archive`) y `<p>/changes/archive/AAAA-MM-DD-<otro>/…` dan el nombre del otro cambio; `<ws>/axiom.yaml` da `("", true)` (configuración). Lo de `technical_context.reference` nunca es ajeno. `Contains` no cambia: `sdd status` y `publish --only` siguen con la misma lista cerrada.
- **Código `foreign_docs_unpublished`** («documentos de otro cambio sin subir»): se comprueba antes del commit (tras el paso 5) en `publish` y antes del examen de `others` en `publish --only`. Nombra los commits, los cambios ajenos y las rutas; no confirma nada. Continuación: con cambios ajenos, `axiom sdd publish --change <otro>` y repetir; con solo configuración, revisar los commits (`git log <base>..HEAD --stat`) y subirlos la persona tras revisarlos. Nunca da la orden de push de la rama. Precede a `code_commits_unpublished`: lo ajeno se resuelve primero.
- **Aviso H-67**: `Result.Warnings` (`warnings` en el JSON), con el mismo código `code_commits_unpublished`, el mensaje de las ramas de código y su push. Solo en el modo acotado y cuando la publicación no se niega; nunca bloquea. Viaja a `MarksPublishResult.Warnings` y al panel como avisos.

## Alcance autorizado

- `internal/docpaths/docpaths.go` y sus pruebas.
- `internal/sddpublish/{publish.go,publish_code.go,only.go,result.go}` y sus pruebas.
- `internal/cli/sdd_publish.go` (propagar el aviso), `internal/acceptancetests/marks/publish.go`, `internal/dashboard/service_marks.go` y `assets/js/screens/detalle-pruebas.js`.
- Spec viva: `sdd-docs-publication` (RF-PUB-04 y RF-PUB-13 MODIFIED).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión; se observa RED antes de cada arreglo. Ejecutor: `go test ./internal/docpaths/ ./internal/sddpublish/ -run '<pruebas>'`, y `./internal/cli/ ./internal/dashboard/ -run '<pruebas>'` para la propagación. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

Ruta: directa en línea para las tres (unidades pequeñas y entendidas; sin escritor delegado). Previsión: ~450 líneas.

- [x] **T1 · H-106** `Set.Foreign` (`internal/docpaths/docpaths.go`) y negativa `foreign_docs_unpublished` (`internal/sddpublish/publish_foreign.go`), comprobada en el paso 5b de `Run`, antes del commit y antes de bifurcar al modo acotado, así que cubre `publish` y `publish --only`. Manual (`docs/manual-de-inicio.md`) actualizado. RED observado: `TestForeign*` (no compilaba) y, con el código ya declarado, `TestPublishRefusesForeignChangeDocsWithoutCommitting` y `TestPublishRefusesUnpublishedConfigAsForeign` daban `code_commits_unpublished` con `push origin main:main` (el mensaje exacto de F7), y `TestOnlyRefusesForeignChangeDocs` daba `other_commits_unpublished`. GREEN: `go test ./internal/docpaths/ ./internal/sddpublish/` completos y `./internal/cli/ ./internal/dashboard/ -run 'Publish|Marks'` en verde. Commit: ver Progreso.
- [x] **T2 · H-67** `Result.Warnings` (`warnings`): `withRoleCodeWarning` (`internal/sddpublish/only.go`) reutiliza `codeBranchesRefusal` con la voz de las marcas (`codeVoice`, `publish_code.go`), solo en el modo acotado y sin negativa; un fallo de git al leer las ramas de código también es aviso. Viaja por `marksPublishResult` (`internal/cli/sdd_publish.go`), `marks.MarksPublishWarning`, `dashboard.MarksWarningDTO` y `detalle-pruebas.js` (aviso en pantalla). RED observado: `TestOnlyWarnsAboutRoleCodeWithoutBlocking` («se esperaba un aviso, hay []»). GREEN: `go test ./internal/sddpublish/` completo, `./internal/cli/ -run TestMarksPublish` y `./internal/dashboard/ -run Marks` en verde. Commit: ver Progreso.
- [ ] **T3 · Cierre** `axiom archive integrate --odd publish-documentos-ajenos`.

## Criterios de aceptación

- Con un commit sin subir que solo toca `openspec/changes/otro/…`, `publish --change x` se niega con `foreign_docs_unpublished`, nombra `otro` y `axiom sdd publish --change otro`, no crea commit y no sube nada.
- Tras publicar `otro`, `publish --change x` publica.
- Un commit sin subir que toca `axiom.yaml` da la misma negativa, sin nombrar cambio.
- Un commit de código real sigue dando `code_commits_unpublished` (sin cambios).
- `publish --only` con código del rol sin subir publica las marcas y devuelve un aviso con el repositorio, la rama, el commit y su push.

## Spec viva

(T3)

## Verificación en F7

- F7.2: con documentos de otro cambio en `main` del repositorio de specs, la publicación nombra el cambio; tras publicarlo, publica sin subir `main` a mano.
- Estado heredado de F7: si `main` ya tiene commits de documentos de **los dos** cambios intercalados (creados antes de esta corrección), cada uno nombrará al otro. Ese estado lo crearon versiones anteriores; con la corrección no se forma, porque el cambio bloqueado no confirma. Resolverlo exige revisar y subir a mano esos commits (decisión de la persona).

## Candidatos a hallazgo

- (pendiente)

## Progreso

- Exploración hecha; siguiente: T1.
