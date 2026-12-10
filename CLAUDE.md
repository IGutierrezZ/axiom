# Axiom — Regla local de worktrees para Claude Code

> **Alcance:** política local para desarrollar *este* repositorio. No describe el comportamiento del producto: en otros proyectos Axiom prepara las ramas y los worktrees con `axiom branch` según la topología y el modo de trabajo personal de cada usuario (en multirepo, el repositorio de specs trabaja en la rama de integración).

## Regla

La topología de este repositorio es `monorepo-embedded` (`axiom.yaml`): `openspec/` comparte repositorio con el código. Por tanto, **todo cambio** (código, artefactos de `openspec/` y documentos `odd/tasks/`) nace **desde la primera escritura** en un worktree propio que prepara `axiom branch ensure`. El envoltorio local lo invoca:

```
powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 new <slug> [-Lane sdd|odd] [-Prefix feat|inc|fix|refactor]
```

- Ejecuta `axiom branch ensure --cwd <checkout principal> --change <slug> --mode worktree --json` y muestra la ruta del worktree: `C:\repos\axiom-wt\<slug>\axiom`, sobre la rama `<prefijo>/<slug>` (el prefijo sale de `git.branch_prefix` en `axiom.yaml`, `inc`, salvo `-Prefix`) desde `origin/main`, sin red.
- Los cambios ODD (su documento está en `odd/tasks/`) usan `-Lane odd` en `new`, `pr`, `wait` y `done`; sin él el registro cae en el carril `sdd` y la guarda espera el prefijo de `axiom.yaml` en lugar del indicado con `-Prefix`.
- PR: `... scripts/axiom-worktree.ps1 pr <slug> [-Lane sdd|odd]` (la base sale de `prTarget` en `axiom branch status --json`). La PR se crea sin etiquetas: `pr-check.yml` solo comprueba el autor. Antes de subir la rama, `pr` ejecuta `scripts/pre-pr-check.sh` (gofmt, las guardas transversales de `scripts/pre-pr-guards.txt` y el deadcode ratchet) y, si falla, no sube nada. La PR está lista cuando GitHub la deja fusionar: `... scripts/axiom-worktree.ps1 wait <slug> [-Lane sdd|odd]` espera a que `mergeStateStatus` sea `CLEAN` o `UNSTABLE` y falla ante conflictos o un check obligatorio fallido. `gh pr checks <n> --required --watch` no basta: el obligatorio `Unit Tests` agrega los jobs de pruebas y no existe hasta que terminan, así que el `--watch` puede acabar antes. El resto es informativo: uno cancelado o fallido que no sea obligatorio no bloquea la fusión ni el auto-merge, y no se reejecuta.
- Código muerto: una función de producción nueva entra con un llamante de producción; lo que solo usan las pruebas va en `_test.go`; no se añaden variantes `XForY` que dejen sin llamantes a la original; al quitar un llamante se borra lo que queda huérfano (detalle en `AGENTS.md`).
- Tras el merge: `... scripts/axiom-worktree.ps1 done <slug>` (`axiom branch done` y avance rápido de `main`). Tras la PR de archivo de un cambio SDD se repite con el mismo `<slug>`, nunca con `<slug>-archive`: `done` procesa la rama de archivado que guarda el registro.
- Archivo de un cambio SDD ya fusionado: `new <slug> -Archive` crea la rama de archivado (`axiom branch ensure --archive`), y `pr <slug> -Archive` y `wait <slug> -Archive` la publican y la esperan; `done` no lleva `-Archive`. `wait` termina con éxito si la PR ya está fusionada y con error si está cerrada.
- Si `done` falla porque una sesión o un editor tiene el worktree como directorio actual («Permission denied»), el envoltorio poda los worktrees de git, lo repite una vez y retira la carpeta que quede vacía; si aún falla, cierra lo que lo tiene abierto y repite `done`.
- Necesita un `axiom` con `axiom branch` en el `PATH` (`go install ./cmd/axiom`) y, para la comprobación previa, un `deadcode` instalado una sola vez (`go install golang.org/x/tools/cmd/deadcode@v0.49.0`), nunca compilado en un directorio temporal.

## Checkout principal `C:\repos\axiom`

- Está **siempre en `main`** y solo recibe fast-forwards.
- **Prohibido** ahí: `git checkout -b`, `git switch -c`, `git checkout <rama>`, hacer commits y editar ficheros versionados.
- El paso de implementación de ODD (`axiom branch ensure --lane odd --change <feature>`) se cumple **creando el worktree** (`--mode worktree`), nunca ramificando en el directorio actual.
- Si la sesión arranca en el checkout principal, crea primero el worktree y trabaja con las rutas absolutas del JSON de `ensure` (`--cwd`, `git -C`).
- `EnterWorktree` / `ExitWorktree` están prohibidos: crean rutas en `.claude/worktrees/`, dejan procesos huérfanos y no son interoperables con otros clientes (véase `AGENTS.md`).

## Guarda mecánica

El hook `scripts/claude-hooks/guard-primary-checkout.ps1` deniega escrituras (`Write|Edit|NotebookEdit`) dentro del checkout principal y avisa si un comando lo deja fuera de `main` o con commits locales no presentes en `origin/main`. Complementa a `axiom branch guard` (el hook del producto que instala `axiom sync` y bloquea los documentos de Axiom en la rama equivocada), que no cubre Bash ni PowerShell. En otra máquina hay que registrarlo en `.claude/settings.json` (local, no versionado); el fragmento exacto está en la cabecera del script.

Reglas completas del ciclo de PRs: `AGENTS.md` (sección ODD-5).
