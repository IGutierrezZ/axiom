#!/usr/bin/env bash
# scripts/axiom-worktree.sh — Envoltorio local de `axiom branch` para desarrollar Axiom.
#
# Una sola implementación de ramas y worktrees: la del producto (`axiom branch`). Este script
# aporta la costumbre local y el verbo `pr`, que el producto deja fuera (la publicación es una
# decisión de la persona):
#
#   new  <slug> [prefijo] [--lane l]  axiom branch ensure --cwd <checkout principal> --change <slug> --lane l [--prefix p] --json
#   pr   <slug> --label t [--lane l]  push de la rama del cambio y PR hacia el prTarget de axiom branch status --lane l --json,
#                          creada ya con la etiqueta `type:t`. El check `Check PR Has type:* Label`
#                          (.github/workflows/pr-check.yml) se lanza al abrirse la PR: etiquetarla
#                          después hace que esa primera ejecución falle y GitHub avise por correo.
#                          Antes de subir la rama ejecuta el scripts/pre-pr-check.sh del worktree (gofmt,
#                          guardas transversales y deadcode); si falla, no sube la rama ni crea la PR
#   done <slug> [--lane l] [--force]  axiom branch done --cwd <checkout principal> --change <slug> --lane l --fetch y,
#                          después, el avance rápido de main. `--fetch` trae origin antes de confirmar
#                          la fusión: sin él, un squash recién fusionado no se ve y da merge_not_confirmed. La rama sale del registro local que escribe
#                          `ensure` (con su prefijo); `done` no admite prefijo. Si no ve ninguna
#                          rama del cambio, lo avisa en lugar de dar el cambio por desmantelado
#
# El registro local de ramas es por carril (<git common dir>/axiom/branch/v1/<carril>/<cambio>.json) y la
# guarda `axiom branch guard` clasifica `odd/tasks/*.md` como carril `odd`. Por eso un cambio ODD (su
# documento es `odd/tasks/<slug>.md`) debe usar `--lane odd` en los tres verbos (new, pr y done); sin él,
# el registro cae en `sdd` y la guarda esperaría el prefijo de `axiom.yaml`. El prefijo se registra por
# carril. Sin --lane rige `sdd`, el carril por defecto del producto.
#
# Los worktrees viven en <carpeta del proyecto>-wt/<slug>/<repositorio> (p. ej. axiom-wt/<slug>/axiom).
# Necesita un `axiom` con el verbo `axiom branch` en el PATH (`go install ./cmd/axiom`).
set -euo pipefail

VERB="${1:-}"
SLUG="${2:-}"
PREFIX=""
LANE="sdd"
LABEL=""
FORCE=0

usage() {
    echo "Uso: $0 {new|pr|done} <slug> [feat|inc|fix|refactor] [--label tipo] [--lane sdd|odd] [--force]"
    exit 1
}

if [ -z "$VERB" ] || [ -z "$SLUG" ]; then
    usage
fi

# El tercer argumento posicional, si no es una bandera, es el prefijo de la rama.
if [ -n "${3:-}" ] && [ "${3#-}" = "$3" ]; then
    PREFIX="$3"
fi

# Carril del registro local de ramas: `odd` para cambios con documento en odd/tasks/.
# Sin --lane rige `sdd`, el carril por defecto del producto.
ARGS=("$@")
for ((i = 2; i < ${#ARGS[@]}; i++)); do
    case "${ARGS[$i]}" in
        --force|-f) FORCE=1 ;;
        --lane)
            if [ $((i + 1)) -ge ${#ARGS[@]} ]; then
                echo "ERROR: --lane necesita un valor (sdd u odd)." >&2
                exit 1
            fi
            LANE="${ARGS[$((i + 1))]}"
            i=$((i + 1))
            ;;
        --lane=*) LANE="${ARGS[$i]#--lane=}" ;;
        # Tipo de la PR (`pr`): se crea ya con la etiqueta `type:<tipo>` que exige pr-check.yml.
        --label)
            if [ $((i + 1)) -ge ${#ARGS[@]} ]; then
                echo "ERROR: --label necesita un valor (bug, feature, refactor, docs, chore o breaking-change)." >&2
                exit 1
            fi
            LABEL="${ARGS[$((i + 1))]}"
            i=$((i + 1))
            ;;
        --label=*) LABEL="${ARGS[$i]#--label=}" ;;
    esac
done

if ! [[ "$LANE" =~ ^(sdd|odd)$ ]]; then
    echo "ERROR: Carril inválido '$LANE'. Usa sdd u odd." >&2
    exit 1
fi

case "$VERB" in
    new|pr|done) ;;
    *) echo "ERROR: Verbo desconocido '$VERB'. Usa 'new', 'pr' o 'done'." >&2; exit 1 ;;
esac

if ! [[ "$SLUG" =~ ^[a-z0-9]+(-[a-z0-9]+)*$ ]]; then
    echo "ERROR: Slug inválido '$SLUG'. Usa kebab-case en minúsculas (ej. worktree-and-pr-governance)." >&2
    exit 1
fi

if [ -n "$PREFIX" ] && ! [[ "$PREFIX" =~ ^(feat|inc|fix|refactor)$ ]]; then
    echo "ERROR: Prefijo inválido '$PREFIX'. Usa feat, inc, fix o refactor." >&2
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if ! git -C "$REPO_ROOT" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    echo "ERROR: No es un repositorio git: $REPO_ROOT" >&2
    exit 1
fi

# El checkout principal es el padre del git common dir: desde un worktree, REPO_ROOT ya no lo es.
COMMON_DIR="$(git -C "$REPO_ROOT" rev-parse --path-format=absolute --git-common-dir 2>/dev/null || true)"
if [ -z "$COMMON_DIR" ]; then
    CD_REL="$(git -C "$REPO_ROOT" rev-parse --git-common-dir 2>/dev/null || true)"
    if [ -n "$CD_REL" ]; then
        COMMON_DIR="$(cd "$REPO_ROOT/$CD_REL" && pwd)"
    else
        COMMON_DIR="$REPO_ROOT/.git"
    fi
fi
MAIN_ROOT="$(cd "$COMMON_DIR/.." && pwd)"

# Sin un `axiom` que traiga `axiom branch` no hay nada que envolver.
if ! command -v axiom >/dev/null 2>&1 || ! axiom branch --help >/dev/null 2>&1; then
    printf 'ERROR: instala un `axiom` con `axiom branch` (`go install ./cmd/axiom`).\n' >&2
    exit 1
fi

# Valor de una clave de texto del JSON de axiom (salida con sangría fija), sin los escapes `\\`.
json_paths() {
    sed -n "s/^ *\"$1\": \"\(.*\)\",\{0,1\}\$/\1/p" | sed 's#\\\\#\\#g'
}

case "$VERB" in
    new)
        PREFIX_ARGS=()
        if [ -n "$PREFIX" ]; then
            PREFIX_ARGS=(--prefix "$PREFIX")
        fi

        # `--mode worktree`: la política local exige un worktree propio y un checkout principal
        # siempre en main, sea cual sea la preferencia personal del hub.
        if ! RESULT="$(axiom branch ensure --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --mode worktree ${PREFIX_ARGS[@]+"${PREFIX_ARGS[@]}"} --json)"; then
            echo "$RESULT" >&2
            echo "ERROR: axiom branch ensure rechazó el cambio '$SLUG'." >&2
            exit 1
        fi

        WORKTREES="$(printf '%s\n' "$RESULT" | json_paths worktree)"
        if [ -z "$WORKTREES" ]; then
            echo "ERROR: axiom branch ensure no devolvió ningún worktree para '$SLUG'." >&2
            exit 1
        fi
        while IFS= read -r path; do
            echo "[OK] Worktree: $path"
        done <<< "$WORKTREES"
        echo "[INFO] Trabaja con rutas absolutas dentro de esos directorios (--cwd y git -C)."
        echo "[INFO] Al verificar, ejecuta: scripts/axiom-worktree.sh pr $SLUG --label <tipo> --lane $LANE"
        ;;

    pr)
        # Sin etiqueta al crearla, la primera ejecución de pr-check.yml (evento `opened`) falla.
        if [ -z "$LABEL" ]; then
            echo "ERROR: Falta --label: la PR debe crearse ya con su etiqueta type:*. Valores: bug, feature, refactor, docs, chore, breaking-change." >&2
            exit 1
        fi
        if ! [[ "$LABEL" =~ ^(bug|feature|refactor|docs|chore|breaking-change)$ ]]; then
            echo "ERROR: Etiqueta inválida '$LABEL'. Usa bug, feature, refactor, docs, chore o breaking-change." >&2
            exit 1
        fi
        TYPE_LABEL="type:$LABEL"

        STATUS="$(axiom branch status --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --json)"
        # Rama del cambio, su worktree y la base del PR (`prTarget`) salen del plan del producto.
        CHANGE_BRANCH="$(printf '%s\n' "$STATUS" | awk '
            /^          "name": "/    { name=$0; sub(/^ *"name": "/, "", name); sub(/",?$/, "", name); kind=""; wt="" }
            /^          "kind": "/    { kind=$0; sub(/^ *"kind": "/, "", kind); sub(/",?$/, "", kind) }
            /^          "worktree": "/ { wt=$0; sub(/^ *"worktree": "/, "", wt); sub(/",?$/, "", wt); gsub(/\\\\/, "\\", wt) }
            /^          "prTarget": "/ {
                target=$0; sub(/^ *"prTarget": "/, "", target); sub(/",?$/, "", target)
                if (kind == "change") { print name "\001" wt "\001" target; exit }
            }')"
        if [ -z "$CHANGE_BRANCH" ]; then
            echo "ERROR: axiom branch status no encontró la rama del cambio '$SLUG'. Créala con: scripts/axiom-worktree.sh new $SLUG --lane $LANE" >&2
            exit 1
        fi
        # El separador \001 no es un espacio en blanco de IFS: un worktree vacío no desplaza los campos.
        IFS=$'\001' read -r BRANCH WT_PATH PR_TARGET <<< "$CHANGE_BRANCH"
        if [ -z "$WT_PATH" ] || [ ! -d "$WT_PATH" ]; then
            echo "ERROR: La rama $BRANCH no tiene worktree en este equipo (worktree: '${WT_PATH:-ninguno}')." >&2
            exit 1
        fi
        if [ -z "$PR_TARGET" ]; then
            echo "ERROR: axiom branch status no propuso una rama destino (prTarget) para $BRANCH." >&2
            exit 1
        fi

        DIRTY="$(git -C "$WT_PATH" status --porcelain)"
        if [ -n "$DIRTY" ]; then
            echo "ERROR: El worktree tiene cambios sin commitear. Haz commit de todo antes de crear el PR:" >&2
            echo "$DIRTY" >&2
            exit 1
        fi

        # Comprobación previa: lo que la CI vigila sobre todo el repositorio y las pruebas
        # localizadas no ejecutan. Si falla, no se sube la rama ni se crea el PR.
        PRE_CHECK="$WT_PATH/scripts/pre-pr-check.sh"
        if [ -f "$PRE_CHECK" ]; then
            echo "[INFO] Comprobación previa a la PR (gofmt, guardas transversales y deadcode)..."
            if ! "$BASH" "$PRE_CHECK"; then
                echo "ERROR: La comprobación previa falló: no se ha subido la rama ni creado el PR. Corrige lo anterior, haz commit y repite: scripts/axiom-worktree.sh pr $SLUG --label $LABEL --lane $LANE" >&2
                exit 1
            fi
        else
            echo "[AVISO] La rama no trae scripts/pre-pr-check.sh: se omite la comprobación previa."
        fi

        echo "[INFO] Subiendo $BRANCH a origin..."
        git -C "$WT_PATH" push -u origin "$BRANCH"

        REMOTE_URL="$(git -C "$WT_PATH" remote get-url origin | sed 's/\.git$//')"
        COMPARE_URL="$REMOTE_URL/compare/$PR_TARGET...$BRANCH?expand=1&labels=type%3A$LABEL"
        # HOST/OWNER/REPO de origin (https o ssh) para no depender de 'gh repo set-default'.
        GH_REPO="$(printf '%s' "$REMOTE_URL" | sed -E 's#^([a-zA-Z][a-zA-Z0-9+.-]*://)?([^@/]+@)?([^/:]+)[:/]#\3/#')"

        if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
            echo "[INFO] Creando Pull Request mediante gh CLI (base: $PR_TARGET, etiqueta: $TYPE_LABEL)..."
            (cd "$WT_PATH" && gh pr create --repo "$GH_REPO" --base "$PR_TARGET" --head "$BRANCH" --fill --label "$TYPE_LABEL")
            echo "[OK] Pull Request creado exitosamente."
            echo "[INFO] Estará lista cuando pasen los checks obligatorios (el resto es informativo): gh pr checks $BRANCH --repo $GH_REPO --required --watch"
        else
            echo "[AVISO] gh CLI no disponible o no autenticado. Abre el PR manualmente en GitHub:"
            echo "$COMPARE_URL"
        fi
        ;;

    done)
        FORCE_ARGS=()
        if [ "$FORCE" -eq 1 ]; then
            FORCE_ARGS=(--force)
        fi
        if [ -n "$PREFIX" ]; then
            echo "[AVISO] El prefijo no se aplica a done: el nombre de la rama sale del registro local que escribió 'ensure'."
        fi

        # Antes de desmontar, cuántas ramas del cambio existen según el plan del producto (solo
        # lectura). Una rama creada fuera de `ensure` no está en el registro y `done` no la ve: sin
        # esta comprobación el script daría por desmantelado un cambio que sigue montado.
        EXISTING=""
        INTEGRATION="main"
        if STATUS="$(axiom branch status --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --json 2>/dev/null)"; then
            EXISTING="$(printf '%s\n' "$STATUS" | grep -c '^ *"exists": true' || true)"
            # La rama de integración sale del plan del producto; sin ella rige main.
            INTEGRATION="$(printf '%s\n' "$STATUS" | json_paths integrationBranch | head -n 1)"
            INTEGRATION="${INTEGRATION:-main}"
        else
            echo "[AVISO] axiom branch status falló; no se puede comprobar qué ramas existen."
        fi

        # `axiom branch done` confirma la fusión y desmonta el worktree y la rama local del plan.
        # `--fetch` trae origin antes de evaluar: una PR fusionada con squash solo se confirma
        # por árbol equivalente contra un origin/main que ya contenga ese commit.
        if ! axiom branch done --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --fetch ${FORCE_ARGS[@]+"${FORCE_ARGS[@]}"}; then
            echo "ERROR: axiom branch done no desmanteló por completo el cambio '$SLUG' (revisa el mensaje anterior)." >&2
            exit 1
        fi

        CURRENT_BRANCH="$(git -C "$MAIN_ROOT" rev-parse --abbrev-ref HEAD)"
        if [ "$CURRENT_BRANCH" = "$INTEGRATION" ]; then
            echo "[INFO] Actualizando $INTEGRATION local con origin/$INTEGRATION..."
            git -C "$MAIN_ROOT" fetch origin "$INTEGRATION" 2>/dev/null || true
            git -C "$MAIN_ROOT" merge --ff-only "origin/$INTEGRATION" 2>/dev/null || echo "[AVISO] No se pudo hacer ff-only en $INTEGRATION."
        fi

        git -C "$MAIN_ROOT" worktree prune
        if [ "$EXISTING" = "0" ]; then
            echo "[AVISO] axiom branch done no encontró ninguna rama del cambio '$SLUG': no había nada que desmantelar."
            echo "[AVISO] Si la rama se creó fuera de 'ensure' (sin registro local), retira a mano con git su worktree y su rama local."
            exit 0
        fi
        echo "[OK] Ciclo de trabajo '$SLUG' desmantelado y entorno limpio."
        ;;
esac
