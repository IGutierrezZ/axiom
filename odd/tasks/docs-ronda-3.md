# ODD: documentación de la ronda 3 de correcciones (S39)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/docs-ronda-3.md`, en la rama `inc/docs-ronda-3` (worktree `C:\repos\axiom-wt\docs-ronda-3\axiom`, creado desde `origin/main` `5ba2ff43a` el 2026-12-11).
> Espejo de recuperación en Engram: topic `odd/docs-ronda-3/tasks`, proyecto `axiom`.
> Sesión hija S39 de la ronda 3 de correcciones tras la prueba de migración. Hallazgos: H-137, H-131, H-130, H-117, H-139 y la nota de versión de H-94.

## Objetivo

Alinear la spec viva y la documentación con el comportamiento actual de `main` tras S28–S38, y dar un sitio en el repositorio a las notas de cambios de comportamiento.

## Problema y porqué

- La spec viva de `sdd-archive-lifecycle` sigue exigiendo un verify «favorable» para archivar fuera de ISO, en contra de RF-ARC-10 y de la doctrina (H-137, P2).
- RF-ORQ-19 describe una guía de adopción más pobre que la que se distribuye: no recoge el alcance por sección con el ancla ni `adopt status` (H-131).
- Las tablas «Requerimientos de un vistazo» de varias specs no listan los requisitos añadidos después (H-130).
- El manual no avisa de que `info/exclude` es común a todos los checkouts y de que `uninstall` en un worktree retira líneas que usan los demás (H-117).
- `docs/releases/` solo admite notas de retirada: la nota de H-94 no tiene dónde ir (H-139).

## Alcance autorizado

- Spec viva (solo por la integración de cierre): RF-ARC-01 y RF-ARC-07 de `sdd-archive-lifecycle`, RF-ORQ-19 de `sdd-orchestrator-assets`.
- Preámbulo (tablas y títulos, nunca los requisitos) de `change-branch-lifecycle`, `odd-living-spec-integration`, `planning-home-resolution`, `project-technical-context`, `sdd-iso-evidence` y `openspec-adoption`.
- `docs/usage.md`, `docs/versionado.md`, `docs/releases/` y una prueba de texto en `internal/assets`.
- Este documento.
- Fuera de alcance: código de producción y los ficheros de la carpeta de la migración.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. RED y GREEN se ven en la CI de la PR.
- Ningún dato real del proyecto migrado.
- Un commit por tarea, Conventional Commits, sin atribución de IA.
- No citar identificadores heredados numéricos nuevos (`TestRepositoryLegacyIDResidues`).

## Modo de trabajo

- TDD: desactivado (fuente: cambio de documentación y spec; sin ejecutor local por la regla del EDR). Comprobaciones: relectura estructural, `gofmt -l`, `bash scripts/deadcode-ratchet.sh` y la CI de la PR.
- Rutas: T1, T2, T4, T5 y T6 en línea (unidades de menos de 100 líneas). T3 delegada en un escritor acotado (`odd-worker`, sonnet) por **contexto**: redactar ~40 filas exige leer los requisitos RF-BRA-26 a RF-BRA-49 de una spec de 3300 líneas y otros 15 requisitos, muy por encima del presupuesto de evidencia del padre.
- Entrega: `single-pr`. Previsión ~350 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración

Base: `origin/main` `5ba2ff43a` (S28–S38 fusionadas).

- **H-137 sigue.** `openspec/specs/sdd-archive-lifecycle/spec.md:209` pone «veredicto favorable de verificación» en la precondición de RF-ARC-07, y los escenarios de `:21`, `:26` (RF-ARC-01) y `:213`, `:220`, `:226`, `:266` (RF-ARC-07) parten de un verify favorable. RF-ARC-10 (`:393`, escenario `:453`) dice que fuera de ISO un verify ausente, libre o fallido no bloquea. `:17` («aunque `verify-report.md` tenga veredicto favorable») es correcto: dice que un verify favorable no basta. ¿Dónde más? `grep favorable` en `openspec/specs`, `docs/*.md` e `internal/assets/skills` no da más casos (la skill la corrigió S27, H-71). El código ya cumple: la regla de archivo solo bloquea por la matriz en ISO (`internal/sddstatus/iso_matrix_test.go:47`). Decisión del triaje válida: corregir solo la spec.
- **H-131 sigue.** RF-ORQ-19 (`openspec/specs/sdd-orchestrator-assets/spec.md:500-530`) no cita `--source` con ancla, `#:preambulo` ni `adopt status`, que la guía distribuida sí describe (`internal/assets/skills/sdd-spec/references/openspec-adoption.md:7`, `:12`). Además nombra `Descartado:`, y la guía y RF-ADP-03 usan la sección `## Descartado` de `adoption.md` (`openspec-adoption.md:21-22`). No hay prueba que fije la lista del escenario «La guía de adopción describe el flujo completo»: la única de RF-ORQ-19 es la de paridad (`internal/components/sdd/inject_test.go:7809`).
- **H-130 sigue, y en más sitios.** Comparando los ID de cada tabla «Requerimientos de un vistazo» con los `### Requirement:` vigentes: `change-branch-lifecycle` (faltan RF-BRA-26 a RF-BRA-49), `odd-living-spec-integration` (faltan RF-OLS-09 y RF-OLS-10; el título dice «RF-OLS-01 a RF-OLS-08»), `planning-home-resolution` (falta RF-PLH-13), `project-technical-context` (faltan RF-CTX-13 a RF-CTX-21) y, fuera de la ficha, `openspec-adoption` (faltan RF-ADP-09 y RF-ADP-10). `sdd-iso-evidence` (quinta spec de HALLAZGOS) tiene todos los ID, pero la fila RF-ISO-03 habla de `REQ-<n>.<m>` cuando el requisito ya es «según el patrón declarado». `spec-baseline-integration` tiene una tabla de una capacidad retirada (candidato C1). Precedente de edición directa del preámbulo de una spec viva: `3e25b05f6`.
- **H-117 sigue.** `uninstall` retira de `info/exclude` del common dir las líneas del proyecto (`internal/state/project_ignore.go:165`), y ese fichero es el que leen todos los checkouts (`project_ignore.go:25`, `:43`, `:60`, `:138-146`). El manual (`docs/usage.md:159`) dice qué retira, pero no que el fichero es común: en un worktree enlazado retira líneas que el checkout principal y los demás worktrees siguen usando.
- **H-139 sigue.** `docs/versionado.md:39-44` solo define notas de retirada (`docs/releases/notas-retirada-<tema>.md`), y las notas de release salen de los asuntos de los commits (`docs/versionado.md:22-33`). El texto de H-94 está en `odd/tasks/docs-ronda-2.md:50-52` y el comportamiento en `docs/manual-de-inicio.md:585`. La última versión publicada es v4.1.0, que no contiene #475.

## Tareas

- [x] **T1 · H-137.** Delta MODIFIED de RF-ARC-01 y RF-ARC-07 en `## Spec viva`: el verify no forma parte de la precondición fuera de ISO; los escenarios dejan de partir de un verify favorable. Evidencia: commit de T1; `axiom archive integrate --odd docs-ronda-3 --check` compone `sdd-archive-lifecycle`. RED no aplica: el código ya cumple RF-ARC-10 (`internal/sddstatus/iso_matrix_test.go:47`); el cambio es del texto normativo.
- [x] **T2 · H-131.** Delta MODIFIED de RF-ORQ-19 (ancla de `--source`, `#:preambulo`, `adopt status`, `## Descartado`) y prueba de texto que fija la lista del escenario 1. Evidencia: commit de T2; `TestOpenSpecAdoptionGuideDescribesTheWholeFlow` (`internal/assets/openspec_adoption_guide_test.go`); `integrate --check` compone `sdd-orchestrator-assets`. RED no aplica: la guía ya lo dice; la prueba fija el escenario 1, que no tenía guarda. GREEN, en la CI.
- [x] **T3 · H-130.** Tablas de resumen y títulos de las seis specs al día con sus requisitos. Evidencia: commit de T3 (delegada, `odd-worker` sonnet, por contexto). Filas añadidas: RF-BRA-26 a RF-BRA-49, RF-OLS-09 y 10, RF-PLH-13, RF-CTX-13 a RF-CTX-21, RF-ADP-09 y 10; corregidas: RF-BRA-01 (cinco verbos), RF-OLS-04, RF-CTX-02, RF-ISO-03 y el término «Baseline» de `sdd-iso-evidence`; títulos H1 de `odd-living-spec-integration` y `openspec-adoption`. Comprobación: los ID de cada tabla coinciden con los `### Requirement:` vigentes (0 diferencias en las seis); todos los cambios caen antes del primer requisito. Se conserva la cita heredada de RF-CTX-02 (`residues.yaml`).
- [x] **T4 · H-117.** `docs/usage.md`: `info/exclude` es común a todos los checkouts; efecto de `uninstall` en un worktree. Evidencia: commit de T4; viñeta «Un solo `info/exclude` para todos los checkouts» en `docs/usage.md` (sección del estado del proyecto); las escrituras que la reponen: `internal/state/store.go:124`, `internal/changestart/staging.go:58`, `internal/kickoff/ledger.go:103`.
- [x] **T5 · H-139 y H-94.** Notas de cambio de comportamiento en `docs/releases/` (convención, plantilla y tabla en `docs/versionado.md`) y la primera nota, la de H-94. Evidencia: commit de T5; sección «Notas de cambio de comportamiento» en `docs/versionado.md`, plantilla `docs/releases/plantilla-notas-cambio.md` y nota de H-94 `docs/releases/notas-cambio-archivo-integraciones.md` (texto de `odd/tasks/docs-ronda-2.md:52`, versión pendiente: posterior a v4.1.0).
- [x] **T6 · Cierre.** `axiom archive integrate --odd docs-ronda-3` y comprobaciones de entrega. Evidencia: commit de cierre; la integración compone RF-ARC-01, RF-ARC-07 y RF-ORQ-19 en la spec viva (sin provisionales); `gofmt -l` limpio y `bash scripts/deadcode-ratchet.sh` antes de subir la rama.

## Criterios de aceptación

- La spec viva de `sdd-archive-lifecycle` no exige un verify favorable para archivar fuera de ISO, en la precondición ni en los escenarios.
- RF-ORQ-19 describe la guía que se distribuye, y una prueba lo fija.
- Ninguna de las seis tablas omite un requisito vigente ni contradice su texto.
- El manual explica el efecto de `uninstall` sobre el `info/exclude` común.
- Existe un sitio y una plantilla para las notas de cambio de comportamiento, con la nota de H-94.


## Spec viva

RF-ARC-01 y RF-ARC-07 dejan de exigir un verify favorable fuera de ISO (H-137); RF-ORQ-19 recoge el ancla de `--source`, `#:preambulo`, `adopt status` y la sección `## Descartado` (H-131).

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Precondición de Integración o Despliegue para Ejecutar `archive` (RF-ARC-01)

La fase `archive` NO DEBE ejecutarse como un paso inmediato tras la finalización de las pruebas locales de desarrollo, aunque `verify-report.md` (o el consolidado de RF-RCL-03) tenga veredicto favorable. `archive` SOLO DEBE ejecutarse cuando exista evidencia de que el incremento se ha integrado o desplegado hacia un entorno preproductivo o productivo, mediante un PR formal fusionado hacia la rama de integración (`git.integration_branch`) u otro evento de despliegue equivalente ya configurado para el proyecto. Si se solicita `archive` sin esa evidencia, el orquestador DEBE rechazar la operación de forma explícita, indicando la precondición concreta que falta, y el cambio DEBE permanecer sin mover a `openspec/changes/archive/`. En la topología `multirepo`, la evidencia `pr_merged` se verifica contra el grafo git del repositorio de especificaciones (`workspaceRoot`); la integración de un repositorio de código se acredita con las evidencias `deployment` o `attestation`. El veredicto de verify no forma parte de esta precondición: fuera de un cambio ISO, un verify ausente, libre o fallido NO DEBE bloquear el archivado por sí mismo; en un cambio ISO se suma la matriz de verify válida y con éxito de RF-ARC-10.
(Previously: los escenarios partían de un `verify-report.md` con veredicto favorable, como si el verify fuera parte de la precondición también fuera de ISO; antes, el escenario de rechazo citaba también los documentos de la baseline del proyecto, que se retira)

#### Scenario: PR fusionado habilita el archivado
- **DADO** un cambio no ISO con un PR fusionado hacia la rama de integración que integra ese incremento, con o sin `verify-report.md`
- **CUANDO** se solicita `archive` para ese cambio
- **ENTONCES** la fase `archive` procede

#### Scenario: Archive solicitado sin integración ni despliegue se rechaza explícitamente
- **DADO** un cambio sin ningún PR fusionado ni evidencia de despliegue hacia preproducción o producción
- **CUANDO** se solicita `archive` para ese cambio
- **ENTONCES** el orquestador rechaza la operación de forma explícita, señalando la ausencia de integración o despliegue como motivo
- **Y** el cambio permanece en `openspec/changes/<cambio>/` sin moverse a `openspec/changes/archive/`
- **Y** no se actualiza ninguna especificación viva de `openspec/specs/`
- **Y** no se modifica ningún documento del contexto técnico

#### Scenario: La evidencia pr_merged en multirepo se verifica contra el repositorio de especificaciones
- **DADO** el workspace canónico, un commit fusionado en la rama de integración de `repo-specs` y un commit presente solo en `repo-backend`
- **CUANDO** se registra la evidencia `pr_merged` con el commit de `repo-specs`
- **ENTONCES** la evidencia se acepta
- **Y** registrada con el commit presente solo en `repo-backend`, se rechaza por no figurar en el grafo del repositorio de especificaciones

### Requirement: En Monorepo el Archive se Ejecuta en la Rama de Archivado y se Entrega en un PR Documental Aparte (RF-ARC-07)

En los repositorios con rama de cambio (`monorepo-embedded`), `archive` DEBE ejecutarse en la rama de archivado `<prefijo>/<cambio>-archive` (RF-BRA-13 de `change-branch-lifecycle`), que se crea con `axiom branch ensure --change <c> --archive` **después** de fusionar en la rama de integración el PR del cambio, y su resultado DEBE entregarse en un PR documental aparte contra la rama de integración. La precondición de `archive` es la de RF-ARC-01, sin excepción: evidencia `pr_merged` del PR del cambio (verificada contra el grafo git del repositorio del planning home) y compuertas aprobadas; el verify solo condiciona el archivado de un cambio ISO (RF-ARC-10). Archivar en cualquier otra rama (la del cambio, la de integración o una ajena; en `monorepo-embedded` no existen ramas de rol porque el único rol es `fullstack`) DEBE rechazarse: `axiom sdd status` proyecta `blocked(wrong_branch)` en la fase archive con la continuación exacta `axiom branch ensure --cwd <ruta> --change <c> --archive` (RF-CLI-05 de `axiom-sdd-cli-integration`) y el escritor de archive se niega con `wrong_branch` (RF-BRA-20), nombrando la rama esperada y sin mover el cambio. El PR documental contiene solo documentación: el movimiento del cambio a `openspec/changes/archive/`, la integración en `openspec/specs/` y los índices. Mientras el cambio no se haya archivado, el cambio fusionado figura como pendiente de archivar (RF-BRA-21) sin bloquear nada. Tras fusionar el PR documental, `axiom branch done` elimina la rama de archivado (RF-BRA-17 y RF-BRA-18). En el repositorio de specs de un `multirepo` NO existe rama de archivado: `archive` se ejecuta in situ en la rama de integración, conserva la precondición de RF-ARC-01 (evidencia `pr_merged` contra el repositorio de especificaciones, `deployment` o `attestation`) y no crea ramas ni worktrees (RF-BRA-05). La skill `sdd-archive` DEBE indicar este orden y la rama.
(Previously: la precondición y los escenarios exigían una verificación favorable también fuera de ISO, en contra de RF-ARC-10; antes, el PR documental contenía la integración «en la baseline declarada»; la baseline ajena se retira; la rama de rol deja de ser un caso de monorepo porque el único rol es `fullstack`, y el escenario de archivado en una rama de rol pasa a una rama ajena)

#### Scenario: Archive en la rama de archivado con la evidencia del PR del cambio
- **DADO** un monorepo con el cambio `x` fusionado en la rama de integración, evidencia `pr_merged` del PR del cambio, compuertas aprobadas y el repositorio desplegado en `feat/x-archive`
- **CUANDO** se ejecuta `archive`
- **ENTONCES** `openspec/changes/archive/<fecha>-x/` existe en la rama `feat/x-archive` y `openspec/changes/x/` ya no existe en ella
- **Y** la integración en `openspec/specs/` y los índices se actualizan en esa rama
- **Y** ningún fichero de código fuente cambia respecto de la rama de integración

#### Scenario: Sin la evidencia del PR del cambio el archive se rechaza aunque la rama sea la de archivado
- **DADO** un monorepo con el repositorio desplegado en `feat/x-archive` y compuertas aprobadas, pero sin evidencia `pr_merged` del PR del cambio
- **CUANDO** se solicita `archive`
- **ENTONCES** se rechaza explícitamente señalando la ausencia de la evidencia de integración, conforme a RF-ARC-01
- **Y** el cambio permanece en `openspec/changes/x/`

#### Scenario: Archivar en la rama del cambio se rechaza
- **DADO** un monorepo con el cambio `x` fusionado, evidencia `pr_merged` y compuertas aprobadas, y el repositorio desplegado en `feat/x`
- **CUANDO** se solicita `archive`
- **ENTONCES** se rechaza con `blocked(wrong_branch)` y la continuación exacta `axiom branch ensure --cwd <ruta> --change x --archive`
- **Y** el cambio permanece en `openspec/changes/x/`

#### Scenario: Archivar en la rama de integración se rechaza
- **DADO** el mismo cambio y el repositorio desplegado en la rama de integración
- **CUANDO** se solicita `archive`
- **ENTONCES** se rechaza con `blocked(wrong_branch)` y la continuación exacta `axiom branch ensure --cwd <ruta> --change x --archive`
- **Y** el cambio no se mueve

#### Scenario: Archivar en una rama ajena se rechaza
- **DADO** un monorepo con el cambio `x` y el rol único `fullstack`, fusionado, y el repositorio desplegado en una rama ajena `feat/otra`
- **CUANDO** se solicita `archive`
- **ENTONCES** se rechaza con `blocked(wrong_branch)` nombrando `feat/x-archive` como rama esperada y la continuación exacta de `ensure --archive`

#### Scenario: Status proyecta el bloqueo de rama en la fase archive
- **DADO** un monorepo con el cambio `x` en la fase archive y el repositorio desplegado en `feat/x`
- **CUANDO** se ejecuta `axiom sdd status x --json`
- **ENTONCES** se proyecta `blocked(wrong_branch)` con la continuación exacta de `axiom branch ensure --change x --archive`

#### Scenario: Mientras no se archiva, el cambio fusionado figura como pendiente
- **DADO** un monorepo con el cambio `x` fusionado en la rama de integración y sin archivar
- **CUANDO** se ejecuta `axiom branch status --json`
- **ENTONCES** `x` figura entre los cambios pendientes de archivar
- **Y** ninguna orden se bloquea por ello

#### Scenario: Un PR documental rechazado deja el cambio pendiente de archivar
- **DADO** un monorepo con el cambio `x` archivado en `feat/x-archive` y su PR documental rechazado, sin fusionar
- **CUANDO** la persona descarta la rama de archivado
- **ENTONCES** la rama de integración sigue conteniendo `openspec/changes/x/` sin archivar
- **Y** `x` sigue figurando como pendiente de archivar y puede volver a archivarse con `axiom branch ensure --change x --archive`

#### Scenario: Multirepo archiva in situ y conserva la precondición
- **DADO** un multirepo con el repositorio de specs en su rama de integración y evidencia `pr_merged`, `deployment` o `attestation` aceptada
- **CUANDO** se ejecuta `archive`
- **ENTONCES** el archive se completa en la rama de integración del repositorio de specs
- **Y** no se crea ninguna rama ni worktree

#### Scenario: Multirepo sin evidencia sigue rechazando el archive
- **DADO** un multirepo con compuertas aprobadas, sin evidencia `pr_merged`, `deployment` ni `attestation`
- **CUANDO** se solicita `archive`
- **ENTONCES** se rechaza explícitamente señalando la evidencia que falta
- **Y** el cambio permanece en `openspec/changes/<cambio>/`

#### Scenario: Multirepo no tiene rama de archivado
- **DADO** un multirepo con el repositorio de specs en su rama de integración
- **CUANDO** se ejecuta `ensure --change x --archive`
- **ENTONCES** se rechaza con `archive_branch_not_applicable`

#### Scenario: La skill de archive indica rama y orden
- **DADO** el texto de `sdd-archive/SKILL.md`
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** indica crear la rama de archivado con `axiom branch ensure --change <c> --archive` tras fusionar el PR del cambio, ejecutar allí el archive y entregarlo en un PR documental aparte
```

### Capacidad: sdd-orchestrator-assets

```openspec
## MODIFIED Requirements

### Requirement: Skill o Referencia de Adopción de OpenSpec (RF-ORQ-19)

Axiom DEBE distribuir una skill o una referencia compartida de adopción que describa, en un texto idéntico para todos los runtimes, el flujo de migración a OpenSpec: ejecutar `axiom archive adopt scan --change <cambio>`, acotado con `--source <documento|carpeta|documento#ancla>` cuando el cambio adopta un área (el ancla es la del encabezado y limita el inventario a esa sección y sus subsecciones; `documento#:preambulo` adopta el preámbulo del documento); revisar el patrón de identificadores propuesto y sus conflictos y declararlo la persona en `sdd.id_pattern` de `axiom.yaml` (el escáner no lo escribe) antes de `adopt check` y de archivar; redactar la delta de adopción con solo `## ADDED Requirements`, al menos un escenario y una línea `Origen:` por requisito, y en cada título el identificador del cliente conservado (que debe coincidir con el `<ID original>` de su `Origen:`) o, cuando la unidad no trae identificador, un provisional `prov:<series>:<ordinal>` cuyo número se asigna al archivar; listar con motivo las unidades descartadas en la sección `## Descartado` de `adoption.md`; normalizar a mano las mezclas de identificadores que el escáner informa como conflicto; ejecutar `axiom archive adopt check --change <cambio>` hasta que no reporte fallos (incluida la regla `pattern_undeclared`); consultar con `axiom archive adopt status`, de solo lectura, el avance de la adopción por documento; someter la compuerta `spec` a la aprobación humana; y archivar con `axiom sdd archive-integrate`. El texto NO DEBE afirmar que Go juzga la fidelidad semántica de la migración, NO DEBE exigir «un `(REQ-n.m)` de una serie nueva», NO DEBE contener la excepción «hasta C-03-c» y NO DEBE ordenar `archive-compose --canonical --delta` para la adopción.
(Previously: el texto no recogía el alcance por sección con el ancla de `--source` ni `axiom archive adopt status`, que la guía ya describía, y nombraba `Descartado:` en lugar de la sección `## Descartado` de `adoption.md`; antes, la delta se redactaba con «un identificador `(REQ-n.m)` de una serie nueva» y el texto no mencionaba el patrón del cliente, los provisionales ni `archive-integrate`.)

#### Scenario: La guía de adopción describe el flujo completo
- **DADO** el texto de la skill o referencia de adopción
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** cita `adopt scan`, `adopt check`, `adopt status`, `--source`, `#:preambulo`, `Origen:`, `## Descartado`, `sdd.id_pattern`, `pattern_undeclared`, `prov:<series>:<ordinal>`, `archive-integrate` y la compuerta `spec`

#### Scenario: La guía conserva los identificadores del cliente
- **DADO** el mismo texto
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** indica que el identificador del cliente se conserva en el título y coincide con el `<ID original>` de `Origen:`
- **Y** indica que la declaración del patrón la hace la persona y que `scan` no escribe `axiom.yaml`
- **Y** indica que las mezclas de esquemas se normalizan a mano

#### Scenario: La guía ya no fija una serie nueva ni la excepción temporal
- **DADO** el mismo texto, y el resto de skills que mencionen la adopción
- **CUANDO** se inspeccionan (pin de texto)
- **ENTONCES** ninguno contiene «una serie nueva» como exigencia del título ni «hasta C-03-c»

#### Scenario: La guía no atribuye a Go la fidelidad semántica
- **DADO** el mismo texto
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** indica que la fidelidad la aprueba un humano en la compuerta `spec`

#### Scenario: Paridad entre runtimes
- **DADO** dos runtimes soportados
- **CUANDO** se renderiza la guía de adopción
- **ENTONCES** el contenido normativo es idéntico entre ambos
```

## Candidatos a hallazgo

- **C1 · `spec-baseline-integration` es un resto de la baseline ajena retirada.** Su preámbulo y su tabla describen una veintena de requisitos con identificadores heredados que ya no existen como requisitos; solo queda RF-BAS-01. No se toca aquí: los identificadores heredados están declarados en `internal/idmigration/residues.yaml` y retirar la capacidad o reescribirla es una decisión aparte.

## Progreso

- 2026-12-11: exploración y documento creados.
- 2026-12-11: T1 a T5 cerradas con un commit cada una; T6 integra la spec viva. Pendiente: PR, CI (`wait`), merge y `done`.

## Siguiente paso

Abrir la PR a mano, esperar la CI con `wait`, fusionar con merge commit y ejecutar `done`.
