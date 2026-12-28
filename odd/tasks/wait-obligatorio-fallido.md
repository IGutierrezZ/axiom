# ODD: `wait` termina con error si falla un check obligatorio (wait-obligatorio-fallido)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/wait-obligatorio-fallido.md`. Espejo Engram: `odd/wait-obligatorio-fallido/tasks`, proyecto `axiom`.
> Rama: `fix/wait-obligatorio-fallido` · worktree `C:\repos\axiom-wt\wait-obligatorio-fallido\axiom`.

Tipo: bug

## Objetivo

Que `scripts/axiom-worktree.ps1 wait` termine con error cuando falla un check obligatorio (H-252) y que la prueba del límite de tiempo del listado no dependa de la carga del equipo (H-253).

## Problema y porqué (verificado en `main` `88602b83a`)

- **H-252.** La consulta de `gh pr checks --required` (`scripts/axiom-worktree.ps1:417`) pasa a `--jq` una expresión con comillas dobles. Windows PowerShell 5.1 las quita al llamar a un ejecutable, `gh` rechaza la expresión y `2>$null` oculta el error. Con un obligatorio fallido, `wait` agota las consultas (90 minutos por defecto) en vez de terminar. Incumple RF-BRA-25.
- La prueba no lo detecta: el `gh` simulado devuelve el nombre del check sin mirar `--jq`. Además es un guion `.ps1`, al que PowerShell sí entrega las comillas.
- **H-253.** `TestIncrementsListingStatusHasATimeBudgetPerRound` fija un límite de 40 ms, que empieza antes de leer las carpetas (`internal/dashboard/service.go:299`). Con el equipo cargado se agota antes de la primera consulta y la prueba, que espera exactamente una, falla.

## Alcance

- `scripts/axiom-worktree.ps1`, verbo `wait`, y sus pruebas en `internal/workspace`.
- `internal/dashboard/increment_budget_test.go`.
- Fuera: `scripts/axiom-worktree.sh`, que ya cumple el requisito porque bash entrega las comillas, y el código de producción de `internal/dashboard`.

## Decisiones

- **Expresión sin comillas**, la misma de `Show-FailedChecks` (`.[] | [.bucket, .name] | @tsv`); `fail` y `cancel` se filtran en PowerShell.
- **Mandan los datos, no el código de salida.** Según el código de `gh` 2.103.0 (`pkg/cmd/pr/checks/checks.go`), con `--json` sale con 0 aunque haya checks fallidos o pendientes. Si no hay ninguno que mostrar, sale con 1 y dice «no checks reported» o «no required checks reported». Ese caso es normal mientras no existe el agregado `Unit Tests`, así que no se avisa.
- **Cualquier otro fallo de la consulta** se avisa con su motivo y `wait` sigue esperando, sin dar el check por fallido. El mismo motivo no se repite en cada consulta.
- **El `gh` simulado mira la expresión**: rechaza la que `gh` no podría leer (en PowerShell, la que lleve comillas dobles) y responde en el formato que pide.

## Impacto en la spec

Sin impacto en la spec
Motivo: restaura lo que ya exige RF-BRA-25 (`wait` falla ante un obligatorio fallido); la prueba de H-253 no cambia ningún comportamiento.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas Go las valida la CI de la PR. En local se ejecuta el propio script con un `gh` simulado, antes y después del cambio, junto con `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea (unidades de unas 100 líneas o menos). Previsión: unas 20 líneas de script y unas 120 de pruebas; una PR.

- [x] **T1.** H-252: `wait` consulta los obligatorios con la expresión sin comillas y avisa si la consulta falla.
- [x] **T2.** H-253: la prueba del límite de tiempo no depende de la carga del equipo.

## Criterios de aceptación

- Con un obligatorio fallido o cancelado, `wait` del `.ps1` termina con código distinto de 0 a la primera consulta y lo nombra.
- Con obligatorios pendientes, o sin ninguno todavía, sigue esperando sin avisos.
- Si la consulta falla, avisa una vez por motivo y sigue esperando.
- La prueba de `wait` falla con el script de `main`.
- La primera ronda del listado hace exactamente una consulta aunque leer las carpetas tarde más de 40 ms.

## Progreso

- 2026-12-28: worktree creado sobre `main` `88602b83a`; documento creado.
- 2026-12-28: T1 (commit `035239898`). Script ejecutado en Windows PowerShell 5.1 con el `gh` simulado de la prueba Go y un obligatorio fallido: el de `main` agota las 3 consultas sin nombrarlo; el corregido termina a la primera con «Falló un check obligatorio de la PR de fix/demo: Unit Tests.». Comprobados también un cancelado, un pendiente, sin obligatorios (sin avisos), un error 503 (un solo aviso en 3 consultas) y `UNSTABLE`; el `.sh` responde bien a los mismos casos. A un ejecutable real le llega `.bucket == fail` con la expresión de `main` y la nueva intacta. `gofmt` y `go vet ./internal/workspace/`, limpios.
- 2026-12-28: T2 (commit que cierra este documento). El límite pasa de 40 ms a 1 s y la consulta simulada espera a que se agote el contexto. La prueba pasará a tardar unos 3 s (cálculo, sin medir), en paralelo con las demás.
- 2026-12-28: cierre. `gofmt`, `go vet` de `internal/workspace` e `internal/dashboard` y `scripts/deadcode-ratchet.sh`, limpios. `axiom archive integrate --odd`: nada que integrar. **Pendiente:** ejecutar las pruebas Go (CI de la PR); en local no se han ejecutado.

## Siguiente paso

Publicar, con autorización del usuario: `scripts/axiom-worktree.ps1 pr wait-obligatorio-fallido -Lane odd`.
