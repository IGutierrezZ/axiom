# Contribuir a Axiom

Gracias por tu interés. Esta guía resume las reglas de [`AGENTS.md`](AGENTS.md), que es la referencia completa y manda si hay diferencias.

## Idioma

Los documentos de trabajo (`odd/tasks/*.md`, artefactos de `openspec/`), los mensajes de commit y la documentación nueva se escriben en **castellano**. Los identificadores de código (paquetes, tipos, funciones, variables) van en inglés.

## Flujo de trabajo: ODD y SDD

- **ODD** (Organic Driven Development) es el flujo cotidiano: un documento vivo en `odd/tasks/<slug>.md` con el objetivo, el alcance, las tareas y la evidencia de cada una.
- **SDD** (Spec-Driven Development) es el carril formal (`proposal.md`, `spec.md`, `design.md`, `tasks.md` en `openspec/changes/<cambio>/`). Se usa cuando se pide expresamente.

Si el cambio modifica un comportamiento documentado en `openspec/specs/`, el documento ODD incluye su delta en la sección `## Spec viva`.

## Ramas y worktrees

`main` solo recibe fusiones de PR. Todo cambio nace en un worktree propio, que prepara `axiom branch` (necesitas un `axiom` con `axiom branch` en el `PATH`: `go install ./cmd/axiom`):

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 new <slug> -Lane odd
```

En Linux y macOS, `scripts/axiom-worktree.sh` ofrece los mismos verbos. El worktree queda en `../axiom-wt/<slug>/axiom`, sobre la rama `inc/<slug>` creada desde `origin/main`. No ramifiques ni hagas commits en el checkout principal.

## Commits

- **Un commit por tarea**: cada tarea del documento ODD se cierra con al menos un commit que incluye el código, sus pruebas y su documentación.
- Mensajes en formato [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `test:`, `refactor:`, `ci:`…).
- Sin líneas de atribución a herramientas de IA.

## Pruebas

- En local, prueba solo los paquetes que tocas, acotando con `-run`: `go test ./internal/<paquete>/ -run '<Prueba>' -count=1`. La suite completa la ejecuta la CI de la PR.
- `internal/branch/engine` entero puede pasar de los 10 minutos que `go test` da por defecto cuando la máquina está cargada (varias de sus pruebas usan git real) y acaba con `panic: test timed out`. Acótalo con `-run` o súbele el límite: `go test ./internal/branch/engine/ -count=1 -timeout 30m`. La CI lo ejecuta en un grupo aparte, junto a `internal/components/sdd`.
- En Windows con EDR, no actives `AXIOM_TEST_BUILD_BINARIES=1`: sin esa variable se omiten las pruebas que compilan binarios, y la CI las ejecuta. Detalle en [`docs/testing/windows-tests.md`](docs/testing/windows-tests.md).
- Código muerto: una función de producción nueva entra con un llamante de producción; lo que solo usan las pruebas va en un `_test.go`. El ratchet usa `deadcode` (`go install golang.org/x/tools/cmd/deadcode@v0.49.0`).

## Pull requests

1. Abre la PR con el envoltorio, que antes ejecuta `scripts/pre-pr-check.sh` (gofmt, las guardas de `scripts/pre-pr-guards.txt` y el ratchet de código muerto) y no sube nada si falla:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 pr <slug> -Lane odd
   ```

   En Windows, `scripts/pre-pr-check.sh` y `scripts/deadcode-ratchet.sh` necesitan Git Bash (Git for Windows) con `go` en su `PATH`. El envoltorio ya elige Git Bash; si los lanzas a mano, usa `& "C:\Program Files\Git\bin\bash.exe" scripts/pre-pr-check.sh`: el `bash` del `PATH` puede ser el de WSL, donde lo normal es que no haya `go`.

2. La PR está lista cuando GitHub la deja fusionar (`mergeStateStatus` `CLEAN` o `UNSTABLE`). Espérala con el envoltorio, que falla ante conflictos o un check obligatorio fallido:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 wait <slug> -Lane odd
   ```

   No basta con `gh pr checks <n> --required --watch`: el check obligatorio `Unit Tests` no existe hasta que terminan los jobs de pruebas, así que la espera puede acabar en verde antes de tiempo. Los checks que no son obligatorios son informativos.
3. Se fusiona con **merge commit**, sin squash, para conservar un commit por tarea.
4. Tras la fusión, retira el worktree y avanza `main`:

   ```powershell
   powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 done <slug> -Lane odd
   ```

   Si `done` falla porque una sesión o un editor tiene el worktree como directorio actual, el envoltorio poda los worktrees de git y lo repite una vez; si aún falla, cierra lo que lo tiene abierto y repite `done`.

   Un cambio SDD se archiva después en su propia rama: `new <slug> -Archive`, `pr <slug> -Archive` y `wait <slug> -Archive` (carril `sdd`), y de nuevo `done <slug>` con el mismo `<slug>`.

Rellena la plantilla de la PR, incluida la declaración de asistencia de IA.

## Propietarios y seguridad

- Las rutas críticas (actualizador, política de release, flujos de CI, instaladores y permisos) tienen propietario en [`.github/CODEOWNERS`](.github/CODEOWNERS).
- Las vulnerabilidades se comunican en privado, nunca en un issue: [`SECURITY.md`](SECURITY.md).

## Licencia

Al contribuir aceptas que tu aportación se publique bajo la [licencia MIT](LICENSE) del proyecto. Las atribuciones están en [`NOTICE`](NOTICE) y [`CONTRIBUTORS.md`](CONTRIBUTORS.md).
