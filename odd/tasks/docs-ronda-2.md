# ODD: documentación de la ronda 2 de correcciones (S27)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/docs-ronda-2.md`, en la rama `inc/docs-ronda-2` (worktree `C:\repos\axiom-wt\docs-ronda-2\axiom`, creado desde `origin/main` `de81f4b0c` el 2026-12-10).
> Espejo de recuperación en Engram: topic `odd/docs-ronda-2/tasks`, proyecto `axiom`.
> Sesión hija S27 de la ronda 2 de correcciones tras la prueba de migración. Hallazgos: H-105, H-103, H-71, H-69, H-70, H-94, H-68 y H-93.

## Objetivo

Cerrar los hallazgos de documentación de la ronda 2 documentando el comportamiento **actual** de `main`, no el que describía el triaje.

## Problema y porqué

La prueba de migración dejó huecos de documentación: una guía que no enseña las claves obligatorias de Azure DevOps, un manual que no explica por qué `integration.yaml` conserva identificadores provisionales, una skill que sugiere un verify obligatorio fuera de ISO, decisiones deliberadas de las compuertas sin documentar, un evento de archivo encolado que se drena con un aviso y una guía de contribución que cita una espera de checks que no basta.

## Alcance autorizado

- `docs/migracion-sdd-propio.md`, `docs/manual-de-inicio.md`, `CONTRIBUTING.md` e `internal/assets/skills/sdd-archive/SKILL.md`.
- Este documento.
- Fuera de alcance: código de producción, specs vivas (salvo la integración de cierre) y cualquier fichero de la carpeta de la migración.

## Restricciones

- Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10, por el EDR). Valen `go vet`, `gofmt` y `deadcode`. La CI valida.
- Ningún dato real del proyecto migrado: los ejemplos usan marcadores (`<organization>`, `<project>`, `<team>`).
- Un commit por tarea, Conventional Commits, sin atribución de IA.

## Modo de trabajo

- TDD: desactivado (fuente: cambio solo de documentación; sin ejecutor local por la regla del EDR). Comprobaciones: relectura estructural, `bash scripts/deadcode-ratchet.sh` y la CI de la PR.
- Ruta: todas las tareas en línea (unidades de menos de 100 líneas, sin disparador de delegación).
- Entrega: `single-pr`.

## Exploración

- **H-105.** La guía no tiene el bloque: solo cita `azure-devops` en `docs/migracion-sdd-propio.md:79`, `:157` y `:166`; el paso de alta es la sección 1 (`docs/migracion-sdd-propio.md:47-63`). El plugin exige `organization`, `project` y `team` (`internal/integrations/azuredevops/plugin.go:65`); con `enabled: false` la clave obligatoria ausente no es error de carga (`docs/manual-de-inicio.md:588`). El manual ya trae el ejemplo (`docs/manual-de-inicio.md:579-586`).
- **H-103.** La integración reescribe los provisionales solo en las deltas, los documentos tipados, los ficheros de tareas (`Cubre:`), `pruebas.md` y la matriz de los informes de verify (`internal/livespec/change.go:183-218`, tipos en `:66-68`). `integration.yaml` lo escribe antes `axiom archive context prepare` (`docs/manual-de-inicio.md:797`), copiando el motivo de cada entrada del delta de contexto (`internal/techcontext/plan.go:233`, campo `Reason` en `internal/techcontext/trace.go:79`); la skill ejecuta `prepare` antes de `archive-integrate` (`internal/assets/skills/sdd-archive/SKILL.md:97`). Por eso `reason` conserva el texto tal como estaba.
- **H-71.** `internal/assets/skills/sdd-archive/SKILL.md:76` dice que la evidencia de `integration` nunca sustituye a un `verify-report.md` favorable. RF-ARC-10 (`openspec/specs/sdd-archive-lifecycle/spec.md:391`) dice que fuera de ISO un verify ausente, libre o fallido no bloquea el archivado, y la compuerta se abre sin verify fuera de ISO (`internal/kickoff/machine.go:281-290`, RF-GAT-35). La misma skill ya dice «verification is optional» (`:67`). Ningún golden de `testdata/golden` contiene la skill `sdd-archive` (búsqueda de «Archive Readiness» sin resultados); las pruebas de `internal/assets/assets_test.go` leen sus bloques de shell, no la frase de `:76`.
- **H-69.** La aprobación es terminal por diseño (D-08): `resolveGateStatus` devuelve `approved` ante cualquier aprobación del historial, con independencia del digest (`internal/kickoff/machine.go:236-268`). La spec ya lo declara (`openspec/specs/sdd-block-review-gates/spec.md:325`, «La aprobación sigue siendo terminal»; `:915`). El manual no lo dice junto a la apertura (`docs/manual-de-inicio.md:877`).
- **H-70.** `LastBlockingRoleClosed` es falso sobre un conjunto vacío de roles `blocking` (`internal/kickoff/machine.go:183-205`), así que con todos los roles `deferred` u `optional` la compuerta `integration` solo se abre con `verify-report.md` (`internal/kickoff/machine.go:281-290`). Solo puede darse en un `multirepo` (en `monorepo-embedded` el único rol es `fullstack`, `blocking`).
- **H-94.** El evento `archive` ya no escribe: devuelve el aviso `archive_close_manual` (`internal/integrations/azuredevops/deliver.go:30-31`, `:120-132`). PR #475 (`80f137437`) no está en ninguna versión publicada (v4.1.0 no la contiene), así que la próxima la incluye. No hay `CHANGELOG.md`: las notas de versión se generan de los asuntos de los commits (`docs/versionado.md:3`, `:22-33`) y `docs/releases/` solo guarda notas de retirada (`docs/versionado.md:39-44`).
- **H-68.** `CONTRIBUTING.md:32` pide acotar con `-run`, pero no avisa del tiempo de `internal/branch/engine`; la CI lo ejecuta en su propio grupo (`.github/workflows/ci.yml:421-444`).
- **H-93.** `CONTRIBUTING.md:46` dice que la PR está lista cuando pasan sus checks (`gh pr checks <n> --required`). El verbo `wait` existe en los dos envoltorios (`scripts/axiom-worktree.ps1:16`, `:266`; `scripts/axiom-worktree.sh:12`) y `AGENTS.md:21` ya explica por qué `--required --watch` no basta.

## Tareas

- [x] **T1 · H-105.** Guía de migración: bloque `integrations.azure-devops` con `organization`, `project` y `team` en el alta, y aviso de que con `enabled: false` `validate` no exige `team`. Evidencia: `b97e0671c`; el mensaje citado es el de `internal/workspace/integrations.go:153` (etiqueta en `:100`); ancla del manual comprobada (`docs/manual-de-inicio.md:29`).
- [x] **T2 · H-103.** Manual de archivo: `reason` de `integration.yaml` es texto libre copiado del delta en `prepare` y conserva los provisionales; la traza del mapa es la fuente del definitivo. Evidencia: `a4d32f2f9`; el mapa se escribe en `ids.yaml` (`internal/livespec/change.go:23`), con el formato provisional del manual (`docs/manual-de-inicio.md:734`).
- [x] **T3 · H-71.** Skill `sdd-archive`: la evidencia de `integration` es una precondición aparte; el verify solo es obligatorio en ISO (RF-ARC-10). Evidencia: commit de T3. Golden: `testdata/golden/sdd-claude-agent-sdd-archive.golden:16` y `sdd-claude-cmd-sdd-archive.golden` solo citan la ruta de la skill, no su texto, así que no hay golden que regenerar; los pines de `internal/assets/sdd_iso_pins_test.go:120-152` y `:334-370` no tocan la frase cambiada.
- [x] **T4 · H-69 y H-70.** Manual de compuertas: la aprobación es terminal y no se reabre al editar (D-08); con un roster sin roles `blocking`, `integration` solo se abre con `verify-report.md`. Evidencia: commit de T4; texto contrastado con `internal/kickoff/machine.go:236-268` (aprobación terminal, primer `approved` cierra) y `:183-205`, `:281-290` (conjunto vacío de roles `blocking`).
- [x] **T5 · H-94.** Manual de integraciones: un `archive` encolado por una versión anterior se drena con el aviso `archive_close_manual`; texto propuesto para las notas de la versión. Evidencia: commit de T5; el evento devuelve solo el aviso (`internal/integrations/azuredevops/deliver.go:30-31`, `:120-132`) y `axiom integrations sync` lo imprime como `Aviso:` (`internal/cli/integrations.go:290-291`). Las notas de versión se generan de los asuntos de los commits y la versión la publica la persona (`docs/versionado.md:3`, `:22-33`): el texto propuesto, para añadirlo a mano a las notas de la primera versión posterior a v4.1.0, es el siguiente:

  > **Integraciones: el archivo ya no cambia estados en el tracker.** El evento `archive` solo avisa (`archive_close_manual`); los estados cambian con `axiom integrations archive close --change <cambio>`, con vista previa `--dry-run`. Un `archive` que quedó encolado con una versión anterior se entrega sin escribir nada y deja ese aviso: revisa esos cambios con `--dry-run` y aplica el cierre si procede.
- [x] **T6 · H-68 y H-93.** `CONTRIBUTING.md`: `-timeout` para `internal/branch/engine` y el verbo `wait` en lugar de `gh pr checks --required`. Evidencia: commit de T6; la CI ejecuta `internal/branch/engine` en un grupo junto a `internal/components/sdd` (`.github/workflows/ci.yml:371`); `wait` en los dos envoltorios (`scripts/axiom-worktree.ps1:266`, `scripts/axiom-worktree.sh:12`); la prueba `TestScriptsAxiomWorktreePrPointsToWait` (`internal/workspace/scripts_axiom_worktree_wait_test.go:85`) solo vigila los scripts, no `CONTRIBUTING.md`.
- [x] **T7 · Cierre.** `axiom archive integrate --odd docs-ronda-2` y comprobaciones de entrega. Evidencia: commit de cierre; la integración no cambia la spec viva y `bash scripts/deadcode-ratchet.sh` se ejecuta antes de subir la rama.

## Criterios de aceptación

- Cada texto nuevo describe el comportamiento de `main` con la evidencia de «Exploración».
- Ningún ejemplo lleva datos reales de la migración.
- `bash scripts/deadcode-ratchet.sh` en verde y la CI de la PR `CLEAN` o `UNSTABLE`.

## Impacto en la spec

Sin impacto en la spec
Motivo: solo documentación y una skill; el comportamiento descrito ya está en la spec viva (RF-ARC-10, RF-GAT-35 y la aprobación terminal de `sdd-block-review-gates`).

## Candidatos a hallazgo

Fuera de alcance: no se corrigen aquí.

- **C1 · La spec de archivo sigue citando el verify favorable como precondición.** `openspec/specs/sdd-archive-lifecycle/spec.md:209` enumera «veredicto favorable de verificación» dentro de la precondición de RF-ARC-01 en `monorepo-embedded`, y los escenarios de RF-ARC-01 (`:17-27`) parten de un `verify-report.md` favorable. Choca con RF-ARC-10 (`:391`), que dice que fuera de ISO un verify ausente o fallido no bloquea el archivado, y con el código (`internal/kickoff/machine.go:281-290`). Es el mismo desajuste que H-71 en la spec viva.
- **C2 · RF-GAT-35 no fija el caso sin roles `blocking`.** `openspec/specs/sdd-block-review-gates/spec.md:1242` abre `integration` «cuando todos los roles `blocking` tienen su `role-apply` aprobado», que sobre un conjunto vacío se cumpliría; el código exige al menos uno (`internal/kickoff/machine.go:183-205`). T4 documenta el comportamiento del código; falta decidir y fijarlo en la spec (H-70 lo dejaba abierto).
- **C3 · Sin sitio para notas de versión que no sean retiradas.** `docs/releases/` solo admite notas de retirada (`docs/versionado.md:39-44`) y las notas generadas solo llevan el asunto de los commits. El aviso de H-94 depende de que quien publique la versión añada a mano el texto de T5.

## Progreso

- 2026-12-10: worktree creado y exploración registrada.
- 2026-12-10: T1–T6 cerradas con un commit cada una (`b97e0671c`, `a4d32f2f9`, `ac8138cb7`, `b21578b88`, `6fc3bb7d6`, `abc95a07e`).
- 2026-12-10: T7, `axiom archive integrate --odd docs-ronda-2 --check`: sin impacto, nada que integrar. Sin `go test` local por la regla del EDR: valida la CI de la PR.

## Siguiente paso

PR, CI y fusión.
