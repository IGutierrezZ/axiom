---
name: axiom-branch-pr
description: "Create Axiom pull requests. Trigger: creating, opening, or preparing PRs for review."
license: Apache-2.0
metadata:
  author: gentleman-programming
  version: "3.0"
---

# Axiom — Ramas y PRs

## Cuándo usarla

Al preparar la rama de un cambio, abrir una PR en [IGutierrezZ/axiom](https://github.com/IGutierrezZ/axiom) o comprobar si una PR está lista. Es el resumen operativo; las reglas completas están en `AGENTS.md` (sección ODD-5) y en `CLAUDE.md`.

## Reglas

1. **Rama y worktree, solo con el envoltorio.** Los envoltorios (`axiom-worktree.ps1` y `axiom-worktree.sh`) viven en la carpeta `scripts` de la raíz del repositorio, no en esta skill. `new <slug> [-Lane odd] [-Prefix feat|inc|fix|refactor]` llama a `axiom branch ensure` y deja el worktree en `C:\repos\axiom-wt\<slug>\axiom`. El checkout principal está siempre en `main`: ahí nunca `git checkout -b`, `git switch -c`, commits ni ediciones. Nunca `EnterWorktree` / `ExitWorktree`.
2. **Commits.** Conventional Commits, uno por unidad de trabajo, con sus pruebas y su documentación. Sin `Co-Authored-By` ni atribución de IA.
3. **Pruebas locales.** Solo los paquetes tocados (`go test <paquetes> -count=1`, acotado con `-run`). La suite completa la pasa la CI de la PR.
4. **Abrir la PR.** `pr <slug> [-Lane odd]` del mismo envoltorio exige el worktree limpio, ejecuta `pre-pr-check.sh` (también en la carpeta `scripts` de la raíz; gofmt, guardas transversales y deadcode; si falla, no sube nada), sube la rama y crea la PR con `gh pr create --fill` hacia el `prTarget` de `axiom branch status --json`. La PR va sin etiquetas.
5. **`gh` siempre con `--repo IGutierrezZ/axiom`.** GitHub marca el repositorio como fork y `gh` no debe caer en otro.
6. **Decisiones de la persona.** Subir código, abrir la PR y fusionar. Nunca force-push a `main`.

## Cuándo está lista

- Solo deciden los checks obligatorios del ruleset de `main`. La fuente de verdad es GitHub, no una lista copiada:

  ```bash
  gh pr checks <n> --repo IGutierrezZ/axiom --required --watch
  ```

- El resto de checks es informativo: uno cancelado o fallido que no sea obligatorio no bloquea la fusión ni el auto-merge, y no se reejecuta.
- Si falla `Verify PR Origin & Authority`, la PR es de un autor que no está en la lista de confianza de `.github/workflows/pr-check.yml`. Solo el propietario, tras revisarla, le pone la etiqueta `safe:external`; un agente nunca la pone.

## Después de fusionar

La fusión es con merge commit, sin squash. Luego:

```bash
# desde la raíz del repositorio
scripts/axiom-worktree.ps1 done <slug> [-Lane odd]   # Windows
./scripts/axiom-worktree.sh done <slug> [--lane odd]  # bash
```

`done` confirma la fusión, retira el worktree y la rama local, y avanza `main` por fast-forward. Tras la PR de archivo de un cambio SDD se repite con el mismo `<slug>`.
