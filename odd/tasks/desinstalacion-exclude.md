# ODD: la desinstalación limpia `info/exclude` (desinstalacion-exclude)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/desinstalacion-exclude.md`. Espejo Engram: `odd/desinstalacion-exclude/tasks`.
> Rama: `fix/desinstalacion-exclude` · worktree `C:\repos\axiom-wt\desinstalacion-exclude\axiom` · base `origin/main` `efbc3f6c9`.
> Origen: H-83 (ronda 2 de correcciones tras la prueba KVP25, sesión S22).

Tipo: bug

## Objetivo

`axiom uninstall` en el ámbito workspace, cuando ya no queda ningún agente instalado en el proyecto, debe dejar `.git/info/exclude` como estaba antes de Axiom: además de las líneas del estado del proyecto, también las del contexto importado de work items y la de `.gates.lock`, con sus cabeceras, sin quitar nada que siga usando otro proyecto del mismo repositorio.

## Exploración (en `efbc3f6c9`)

- **Causa confirmada.** Axiom escribe tres grupos de líneas en el `info/exclude` del common dir:
  - estado del proyecto, anclado con el prefijo del workspace, bajo `excludeHeader` (`internal/state/project_ignore.go:28-37`, `:151-153`);
  - contexto importado de work items, cuatro entradas ancladas con el prefijo, bajo `contextExcludeHeader` (`internal/state/project_ignore.go:40`, `:48-54`, `:72-79`), que escribe `axiom change start --adopt` (`internal/changestart/staging.go:58`);
  - `.gates.lock`, patrón **sin anclar** (global al repositorio), bajo `gatesLockExcludeHeader` (`internal/state/project_ignore.go:57`, `:63-69`), que escribe cada `gate record` (`internal/kickoff/ledger.go:103`).
- La única inversa es `RemoveProjectStateIgnored` (`internal/state/project_ignore.go:160-218`), que solo conoce el primer grupo; la llama `updateState` de la desinstalación (`internal/components/uninstall/scope.go:95`). Los otros dos grupos y sus cabeceras se quedan.
- **Cuidado.** Las cabeceras son compartidas por todos los proyectos del repositorio (y por todos sus worktrees, que leen el mismo fichero); la de contexto puede haberla escrito otro workspace. `.gates.lock` no lleva prefijo: lo usa cualquier proyecto del repositorio que registre compuertas.
- **¿Dónde más pasa esto?** No hay más escritores de `info/exclude` en producción (`grep info/exclude`, `ensureExcludeEntries`): `EnsureProjectStateIgnored`, `EnsureChangeContextIgnored` y `EnsureGatesLockIgnored` son todos. Ninguna otra orden deshace exclusiones. La desinstalación global no toca `info/exclude` y no tiene por qué (no conoce proyectos).
- **Autorreparación.** Las tres escrituras son idempotentes y se repiten en cada uso (`ProjectStore.Write`, `change start --adopt`, `gate record`): una línea retirada de más reaparece en el siguiente uso del proyecto que la necesita.
- **Triaje.** Sigue siendo válido («corregir, con cuidado: `.gates.lock` es global al repo»).
- **Documentación.** `docs/usage.md:159` ya promete retirar «las líneas que Axiom añadió»; se precisa cuáles y la regla de `.gates.lock`.
- **Spec viva.** Ningún requisito de `openspec/specs/` regula qué retira la desinstalación de `info/exclude` (`grep -rn desinstal openspec/specs` no lo menciona).

## Decisiones

- Se generaliza la inversa: `RemoveProjectIgnored(root, gatesLockName)` sustituye a `RemoveProjectStateIgnored` (sin variantes que dejen la original sin llamantes).
- Retira las líneas ancladas con el prefijo del proyecto que se desinstala: las dos del estado y las cuatro del contexto.
- Cada cabecera se retira solo si no queda debajo ninguna línea de su grupo (de otro prefijo).
- `.gates.lock` y su cabecera se retiran solo si, tras lo anterior, no queda ninguna línea de estado ni de contexto de otro proyecto del repositorio: es la única señal, leída del propio fichero, de que otro proyecto sigue usando Axiom ahí. Si otro proyecto registra compuertas sin dejar ninguna otra línea, su siguiente `gate record` la vuelve a escribir.
- El nombre del cerrojo lo pasa la desinstalación (`kickoff.GatesLockFileName`), como hace `gate record` con `EnsureGatesLockIgnored`: `state` no importa `kickoff`.

## Impacto en la spec

Sin impacto en la spec
Motivo: ningún requisito de `openspec/specs/` regula qué retira `axiom uninstall` de `.git/info/exclude`; el comportamiento lo documenta `docs/usage.md`.

## TDD

- Modo: activo por la ficha de la ronda (RED antes de corregir). Fuente: instrucciones de la sesión coordinadora. Runner: `go test ./internal/state/ ./internal/components/uninstall/ -run <pruebas>`.

## Tareas

- [x] **T1 · Retirar contexto y `.gates.lock` al desinstalar.** `internal/state/project_ignore.go`, sus pruebas, `internal/components/uninstall/scope.go`, `docs/usage.md`. Ruta: inline (cambio pequeño y entendido). Commit `8b5d98807`.
- [x] **T2 · Cierre.** `axiom archive integrate --odd desinstalacion-exclude` y documento cerrado.

## Criterios de aceptación

- Un proyecto con estado, contexto y `.gates.lock` en un repositorio sin otros proyectos deja `info/exclude` con su contenido previo.
- Con otro proyecto en el mismo repositorio, se quedan sus líneas, las cabeceras que usa y `.gates.lock`.
- Repetir la retirada no cambia nada.

## Verificación en F7

No hace falta (solo pruebas, según la ficha).

## Candidatos a hallazgo

- **H-108 (candidato) · Worktrees y `info/exclude` compartido.** Todos los checkouts de un repositorio leen el mismo `info/exclude` y un proyecto en la raíz usa el prefijo `/` en todos ellos. Desinstalar en un worktree enlazado retira líneas que el checkout principal (u otro worktree) sigue usando. Ya pasaba con las líneas del estado (`RemoveProjectStateIgnored`); ahora alcanza también al contexto y a `.gates.lock`. Lo mitiga que las tres escrituras se repiten en cada uso. Una corrección miraría si otro checkout del common dir tiene `<prefijo>/.axiom/state.json`.
- **H-109 (candidato) · Entradas fuera de su cabecera.** `ensureExcludeEntries` (`internal/state/project_ignore.go:84-120`) añade las entradas que faltan al final del fichero aunque su cabecera esté más arriba: el contexto de un segundo workspace queda debajo de la cabecera de `.gates.lock` (visto en la salida RED de T1). Solo estético; la retirada no depende de la posición.

## Progreso

- Exploración hecha; documento creado.
- T1: RED observado con `go test ./internal/state/ -run TestRemoveProject` (solo se retiraban las dos líneas del estado; en el segundo caso quedaban el contexto y `.gates.lock`). GREEN: `go test ./internal/state/ -run "TestRemoveProject|TestEnsureChangeContext|TestEnsureProjectState"` ok; `go test ./internal/cli/ -run TestUninstallWorkspace` ok (la prueba de extremo a extremo añade contexto y `.gates.lock` antes de desinstalar); `go test ./internal/components/uninstall/` ok; `go vet` y `gofmt` limpios.
- T2: `axiom archive integrate --odd desinstalacion-exclude` → «No había nada que integrar: la spec viva no cambia» (sin impacto en la spec). Siguiente paso: PR, `wait`, merge y `done`.
