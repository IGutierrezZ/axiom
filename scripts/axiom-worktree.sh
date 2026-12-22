#!/usr/bin/env bash
# scripts/axiom-worktree.sh — Envoltorio local de `axiom branch` para desarrollar Axiom.
#
# Una sola implementación de ramas y worktrees: la del producto (`axiom branch`). Este script
# aporta la costumbre local y el verbo `pr`, que el producto deja fuera (la publicación es una
# decisión de la persona):
#
#   new  <slug> [prefijo] [--lane l] [--force]  axiom branch ensure --cwd <checkout principal> --change <slug> --lane l [--prefix p] --json.
#                          Con --lane odd, si odd/tasks/<slug>.md ya existe en la base (origin/main), para con
#                          error: es el documento de otra feature. --force solo avisa y sigue
#   pr   <slug> [--lane l]            push de la rama del cambio y PR hacia el prTarget de axiom branch status --lane l --json.
#                          Antes de subir la rama ejecuta el scripts/pre-pr-check.sh del worktree (gofmt,
#                          guardas transversales y deadcode); si falla, no sube la rama ni crea la PR
#   wait <slug> [--lane l]            espera a que GitHub deje fusionar la PR de la rama del cambio
#                          (`mergeStateStatus` CLEAN, UNSTABLE o HAS_HOOKS) o la PR ya está fusionada. Con
#                          UNSTABLE nombra los checks fallidos o cancelados, que no la bloquean. Termina
#                          con error si la PR tiene conflictos, está desfasada, es borrador o está cerrada, si
#                          falla un check obligatorio o si se agotan las consultas (una cada
#                          AXIOM_WORKTREE_POLL_SECONDS, 30 por defecto; AXIOM_WORKTREE_WAIT_LIMIT consultas, 180
#                          por defecto). `gh pr checks --required --watch` no basta: un check obligatorio
#                          agregado (`Unit Tests`) no existe hasta que terminan los jobs de los que depende.
#                          Si gh dice que no hay PR, termina con error; cualquier otro fallo de gh (un error
#                          del servidor) se reintenta hasta AXIOM_WORKTREE_ERROR_LIMIT fallos seguidos (5)
#   --archive             en new, pr y wait: la rama de archivado de un cambio SDD ya fusionado en lugar de la
#                          del cambio (`axiom branch ensure --archive` y la rama `kind: archive` de
#                          `axiom branch status`). Solo en el carril sdd; done no la necesita: con el mismo
#                          <slug> procesa la rama de archivado que guarda el registro
#   done <slug> [--lane l] [--force]  axiom branch done --cwd <checkout principal> --change <slug> --lane l --fetch y,
#                          después, el avance rápido de main. `--fetch` trae origin antes de confirmar
#                          la fusión: sin él, un squash recién fusionado no se ve y da merge_not_confirmed. La rama sale del registro local que escribe
#                          `ensure` (con su prefijo); `done` no admite prefijo. Si no ve ninguna
#                          rama del cambio, lo avisa en lugar de dar el cambio por desmantelado
#
# El registro local de ramas es por carril (<git common dir>/axiom/branch/v1/<carril>/<cambio>.json) y la
# guarda `axiom branch guard` clasifica `odd/tasks/*.md` como carril `odd`. Por eso un cambio ODD (su
# documento es `odd/tasks/<slug>.md`) debe usar `--lane odd` en los cuatro verbos (new, pr, wait y done); sin él,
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
FORCE=0
ARCHIVE=0

usage() {
    echo "Uso: $0 {new|pr|wait|done} <slug> [feat|inc|fix|refactor] [--lane sdd|odd] [--archive] [--force]"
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
        --archive) ARCHIVE=1 ;;
        --lane)
            if [ $((i + 1)) -ge ${#ARGS[@]} ]; then
                echo "ERROR: --lane necesita un valor (sdd u odd)." >&2
                exit 1
            fi
            LANE="${ARGS[$((i + 1))]}"
            i=$((i + 1))
            ;;
        --lane=*) LANE="${ARGS[$i]#--lane=}" ;;
    esac
done

if ! [[ "$LANE" =~ ^(sdd|odd)$ ]]; then
    echo "ERROR: Carril inválido '$LANE'. Usa sdd u odd." >&2
    exit 1
fi

case "$VERB" in
    new|pr|wait|done) ;;
    *) echo "ERROR: Verbo desconocido '$VERB'. Usa 'new', 'pr', 'wait' o 'done'." >&2; exit 1 ;;
esac

# El carril odd no archiva: su rama de archivado no existe (`archive_branch_not_applicable`).
if [ "$ARCHIVE" -eq 1 ] && [ "$LANE" != "sdd" ]; then
    echo "ERROR: --archive solo vale en el carril sdd: un cambio ODD no tiene rama de archivado." >&2
    exit 1
fi
if [ "$ARCHIVE" -eq 1 ] && [ "$VERB" = "done" ]; then
    echo "[AVISO] --archive no se aplica a done: con el mismo <slug> procesa la rama de archivado que guarda el registro."
fi
# Banderas que repiten los avisos para la siguiente orden del mismo cambio.
LANE_FLAGS="--lane $LANE"
if [ "$ARCHIVE" -eq 1 ]; then
    LANE_FLAGS="$LANE_FLAGS --archive"
fi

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

# Rama del cambio según el plan del producto (`axiom branch status`): imprime nombre, worktree
# y base del PR (`prTarget`) separados por \001, o termina con error si no la encuentra. Con
# --archive, la rama de archivado (`kind: archive`), que `status` lista junto a la del cambio.
change_branch() {
    local status found want="change"
    if [ "$ARCHIVE" -eq 1 ]; then
        want="archive"
    fi
    status="$(axiom branch status --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --json)"
    found="$(printf '%s\n' "$status" | awk -v want="$want" '
        /^          "name": "/    { name=$0; sub(/^ *"name": "/, "", name); sub(/",?$/, "", name); kind=""; wt="" }
        /^          "kind": "/    { kind=$0; sub(/^ *"kind": "/, "", kind); sub(/",?$/, "", kind) }
        /^          "worktree": "/ { wt=$0; sub(/^ *"worktree": "/, "", wt); sub(/",?$/, "", wt); gsub(/\\\\/, "\\", wt) }
        /^          "prTarget": "/ {
            target=$0; sub(/^ *"prTarget": "/, "", target); sub(/",?$/, "", target)
            if (kind == want) { print name "\001" wt "\001" target; exit }
        }')"
    if [ -z "$found" ] && [ "$ARCHIVE" -eq 1 ]; then
        echo "ERROR: axiom branch status no encontró la rama de archivado del cambio '$SLUG'. Créala con: scripts/axiom-worktree.sh new $SLUG --archive" >&2
        exit 1
    fi
    if [ -z "$found" ]; then
        echo "ERROR: axiom branch status no encontró la rama del cambio '$SLUG'. Créala con: scripts/axiom-worktree.sh new $SLUG --lane $LANE" >&2
        exit 1
    fi
    printf '%s\n' "$found"
}

# Nombra los checks fallidos o cancelados de una PR `UNSTABLE` (H-238). Es informativo: si la
# consulta falla, avisa y `wait` termina igual. La expresión de `--jq` es la del .ps1, que no
# puede llevar comillas. $3 es un fichero temporal para el error de gh.
show_failed_checks() {
    local checks failed
    if ! checks="$(gh pr checks "$1" --repo "$2" --json name,bucket --jq '.[] | [.bucket, .name] | @tsv' 2>"$3")"; then
        echo "[AVISO] No he podido consultar los checks de la PR de $1: $(tr -s '[:space:]' ' ' < "$3" | sed 's/ *$//')"
        return 0
    fi
    failed="$(printf '%s\n' "$checks" | awk -F '\t' '
        $1 == "fail" { print "  - " $2 " (fallido)" }
        $1 == "cancel" { print "  - " $2 " (cancelado)" }')"
    if [ -z "$failed" ]; then
        echo "[INFO] Ningún check figura como fallido ni cancelado: puede quedar alguno informativo sin terminar."
        return 0
    fi
    echo "[AVISO] Checks fallidos o cancelados de la PR de $1:"
    printf '%s\n' "$failed"
}

# HOST/OWNER/REPO de origin (https o ssh) para no depender de 'gh repo set-default'.
gh_repo() {
    git -C "$1" remote get-url origin | sed 's/\.git$//' |
        sed -E 's#^([a-zA-Z][a-zA-Z0-9+.-]*://)?([^@/]+@)?([^/:]+)[:/]#\3/#'
}

# `axiom branch done` del cambio: confirma la fusión y desmonta el worktree y la rama local del plan.
# `--fetch` trae origin antes de evaluar: una PR fusionada con squash solo se confirma por árbol
# equivalente contra un origin/main que ya contenga ese commit.
branch_done() {
    axiom branch done --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --fetch ${FORCE_ARGS[@]+"${FORCE_ARGS[@]}"}
}

# Retira la carpeta de cada worktree del cambio (una por línea) que `done` dejó vacía, y la del
# cambio en `-wt` si también queda vacía. Una carpeta con contenido no se toca; una vacía que no se
# puede borrar (abierta como directorio actual de otro proceso) se avisa.
remove_empty_worktree_dirs() {
    local path
    while IFS= read -r path; do
        if [ -z "$path" ] || [ ! -d "$path" ] || [ -n "$(ls -A "$path" 2>/dev/null)" ]; then
            continue
        fi
        if rmdir "$path" 2>/dev/null; then
            rmdir "$(dirname "$path")" 2>/dev/null || true
        else
            echo "[AVISO] Queda la carpeta vacía $path: la tiene abierta otro proceso (una sesión o un editor con ella como directorio actual). Ciérralo y bórrala."
        fi
    done <<< "$1"
}

case "$VERB" in
    new)
        PREFIX_ARGS=()
        if [ -n "$PREFIX" ]; then
            PREFIX_ARGS=(--prefix "$PREFIX")
        fi
        # La rama de archivado sale de la integración, que ya contiene el cambio fusionado.
        if [ "$ARCHIVE" -eq 1 ]; then
            PREFIX_ARGS+=(--archive)
        fi

        # Un documento ODD con este slug que ya está en la base es de otra feature: reutilizar el
        # slug lo pisaría (H-170). --force solo avisa, para retomar a propósito la misma feature.
        if [ "$LANE" = "odd" ]; then
            BASE="origin/main"
            if ! git -C "$MAIN_ROOT" rev-parse --verify --quiet "$BASE^{commit}" >/dev/null; then
                BASE="main"
            fi
            if git -C "$MAIN_ROOT" cat-file -e "$BASE:odd/tasks/$SLUG.md" 2>/dev/null; then
                if [ "$FORCE" -ne 1 ]; then
                    echo "ERROR: odd/tasks/$SLUG.md ya existe en $BASE: es el documento de otra feature. Elige otro slug o, si retomas esa misma feature, repite con --force." >&2
                    exit 1
                fi
                echo "[AVISO] odd/tasks/$SLUG.md ya existe en $BASE; --force: se reutiliza el slug y su documento."
            fi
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
        echo "[INFO] Al verificar, ejecuta: scripts/axiom-worktree.sh pr $SLUG $LANE_FLAGS"
        ;;

    pr)
        CHANGE_BRANCH="$(change_branch)"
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
                echo "ERROR: La comprobación previa falló: no se ha subido la rama ni creado el PR. Corrige lo anterior, haz commit y repite: scripts/axiom-worktree.sh pr $SLUG $LANE_FLAGS" >&2
                exit 1
            fi
        else
            echo "[AVISO] La rama no trae scripts/pre-pr-check.sh: se omite la comprobación previa."
        fi

        echo "[INFO] Subiendo $BRANCH a origin..."
        git -C "$WT_PATH" push -u origin "$BRANCH"

        REMOTE_URL="$(git -C "$WT_PATH" remote get-url origin | sed 's/\.git$//')"
        COMPARE_URL="$REMOTE_URL/compare/$PR_TARGET...$BRANCH?expand=1"
        GH_REPO="$(gh_repo "$WT_PATH")"

        if command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1; then
            echo "[INFO] Creando Pull Request mediante gh CLI (base: $PR_TARGET)..."
            (cd "$WT_PATH" && gh pr create --repo "$GH_REPO" --base "$PR_TARGET" --head "$BRANCH" --fill)
            echo "[OK] Pull Request creado exitosamente."
            echo "[INFO] Para esperar a que se pueda fusionar: scripts/axiom-worktree.sh wait $SLUG $LANE_FLAGS"
        else
            echo "[AVISO] gh CLI no disponible o no autenticado. Abre el PR manualmente en GitHub:"
            echo "$COMPARE_URL"
        fi
        ;;

    wait)
        # La PR está lista cuando GitHub la deja fusionar (`mergeStateStatus`), no cuando pasan
        # los checks obligatorios que ya existen: un job agregado como `Unit Tests` no existe
        # hasta que terminan los jobs de los que depende, y `gh pr checks --required --watch`
        # puede terminar antes.
        CHANGE_BRANCH="$(change_branch)"
        BRANCH="${CHANGE_BRANCH%%$'\001'*}"
        GH_REPO="$(gh_repo "$MAIN_ROOT")"
        if ! command -v gh >/dev/null 2>&1; then
            echo "ERROR: gh CLI no está disponible: no puedo consultar el estado de la PR de $BRANCH." >&2
            exit 1
        fi
        POLL="${AXIOM_WORKTREE_POLL_SECONDS:-30}"
        LIMIT="${AXIOM_WORKTREE_WAIT_LIMIT:-180}"
        ERROR_LIMIT="${AXIOM_WORKTREE_ERROR_LIMIT:-5}"
        STATE=""
        ERRORS=0
        VIEW_ERR="$(mktemp)"
        trap 'rm -f "$VIEW_ERR"' EXIT
        echo "[INFO] Esperando a que la PR de $BRANCH se pueda fusionar (consulta cada $POLL s)..."
        for ((i = 1; i <= LIMIT; i++)); do
            # `state` distingue una PR abierta de una fusionada o cerrada, cuyo `mergeStateStatus`
            # nunca llega a CLEAN: sin él, `wait` agotaba las consultas sin decir nada.
            if ! VIEW="$(gh pr view "$BRANCH" --repo "$GH_REPO" --json mergeStateStatus,state --jq '.mergeStateStatus, .state' 2>"$VIEW_ERR")"; then
                # H-136: solo «no hay PR» es definitivo. Cualquier otro fallo de gh (un 503, un corte
                # de red) se reintenta en la consulta siguiente, hasta ERROR_LIMIT fallos seguidos.
                REASON="$(tr -s '[:space:]' ' ' < "$VIEW_ERR" | sed 's/ *$//')"
                if grep -qE 'no pull requests found|Could not resolve to a PullRequest' "$VIEW_ERR"; then
                    echo "ERROR: No existe ninguna PR de $BRANCH en $GH_REPO. Créala con: scripts/axiom-worktree.sh pr $SLUG $LANE_FLAGS" >&2
                    exit 1
                fi
                ERRORS=$((ERRORS + 1))
                if [ "$ERRORS" -ge "$ERROR_LIMIT" ]; then
                    echo "ERROR: gh falló $ERRORS veces seguidas al consultar la PR de $BRANCH en $GH_REPO: $REASON" >&2
                    exit 1
                fi
                echo "[AVISO] gh falló al consultar la PR de $BRANCH ($ERRORS de $ERROR_LIMIT fallos seguidos): $REASON. Se reintenta."
                if [ "$i" -lt "$LIMIT" ]; then sleep "$POLL"; fi
                continue
            fi
            ERRORS=0
            PREVIOUS="$STATE"
            read -r STATE PR_STATE _ <<< "$(printf '%s' "$VIEW" | tr -s '[:space:]' ' ')" || true
            PR_STATE="${PR_STATE:-OPEN}"
            case "$PR_STATE" in
                MERGED)
                    echo "[OK] La PR de $BRANCH ya está fusionada. Sigue con: scripts/axiom-worktree.sh done $SLUG --lane $LANE"
                    exit 0
                    ;;
                CLOSED)
                    echo "ERROR: La PR de $BRANCH está cerrada sin fusionar: reábrela o crea otra con: scripts/axiom-worktree.sh pr $SLUG $LANE_FLAGS" >&2
                    exit 1
                    ;;
            esac
            if [ "$STATE" != "$PREVIOUS" ]; then
                echo "[INFO] Consulta $i de $LIMIT: mergeStateStatus $STATE."
            fi
            case "$STATE" in
                CLEAN|UNSTABLE|HAS_HOOKS)
                    if [ "$STATE" = "UNSTABLE" ]; then show_failed_checks "$BRANCH" "$GH_REPO" "$VIEW_ERR"; fi
                    echo "[OK] La PR de $BRANCH se puede fusionar (mergeStateStatus: $STATE). Un check informativo fallido no la bloquea."
                    exit 0
                    ;;
                DIRTY) echo "ERROR: La PR de $BRANCH tiene conflictos con su base: resuélvelos y vuelve a esperar." >&2; exit 1 ;;
                BEHIND) echo "ERROR: La PR de $BRANCH está desfasada de su base y la política exige actualizarla." >&2; exit 1 ;;
                DRAFT) echo "ERROR: La PR de $BRANCH es un borrador: márcala como lista para revisión." >&2; exit 1 ;;
            esac
            FAILED="$(gh pr checks "$BRANCH" --repo "$GH_REPO" --required --json name,bucket \
                --jq '.[] | select(.bucket == "fail" or .bucket == "cancel") | .name' 2>/dev/null || true)"
            if [ -n "$(printf '%s' "$FAILED" | tr -d '[:space:]')" ]; then
                echo "ERROR: Falló un check obligatorio de la PR de $BRANCH: $(printf '%s' "$FAILED" | paste -sd, - | sed 's/,/, /g')." >&2
                exit 1
            fi
            if [ "$i" -lt "$LIMIT" ]; then sleep "$POLL"; fi
        done
        echo "ERROR: La PR de $BRANCH sigue sin poder fusionarse tras $LIMIT consultas (mergeStateStatus: ${STATE:-desconocido})." >&2
        exit 1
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
        WORKTREES=""
        INTEGRATION="main"
        if STATUS="$(axiom branch status --cwd "$MAIN_ROOT" --change "$SLUG" --lane "$LANE" --json 2>/dev/null)"; then
            EXISTING="$(printf '%s\n' "$STATUS" | grep -c '^ *"exists": true' || true)"
            WORKTREES="$(printf '%s\n' "$STATUS" | json_paths worktree || true)"
            # La rama de integración sale del plan del producto; sin ella rige main.
            INTEGRATION="$(printf '%s\n' "$STATUS" | json_paths integrationBranch | head -n 1)"
            INTEGRATION="${INTEGRATION:-main}"
        else
            echo "[AVISO] axiom branch status falló; no se puede comprobar qué ramas existen."
        fi

        # `axiom branch done` confirma la fusión y desmonta el worktree y la rama local del plan.
        # `--fetch` trae origin antes de evaluar: una PR fusionada con squash solo se confirma
        # por árbol equivalente contra un origin/main que ya contenga ese commit.
        if ! branch_done; then
            # H-125: si otra sesión o un editor tiene el worktree como directorio actual, `git worktree
            # remove` vacía la carpeta pero no puede borrarla («Permission denied») y deja su registro
            # huérfano. Podarlo y repetir `done` una vez completa el desmontaje.
            echo "[AVISO] axiom branch done falló: se podan los worktrees de git y se repite una vez."
            git -C "$MAIN_ROOT" worktree prune
            if ! branch_done; then
                remove_empty_worktree_dirs "$WORKTREES"
                echo "ERROR: axiom branch done no desmanteló por completo el cambio '$SLUG' ni tras podar los worktrees (revisa el mensaje anterior). Si una sesión o un editor tiene abierto el worktree, ciérralo y repite: scripts/axiom-worktree.sh done $SLUG --lane $LANE" >&2
                exit 1
            fi
        fi

        CURRENT_BRANCH="$(git -C "$MAIN_ROOT" rev-parse --abbrev-ref HEAD)"
        if [ "$CURRENT_BRANCH" = "$INTEGRATION" ]; then
            echo "[INFO] Actualizando $INTEGRATION local con origin/$INTEGRATION..."
            git -C "$MAIN_ROOT" fetch origin "$INTEGRATION" 2>/dev/null || true
            git -C "$MAIN_ROOT" merge --ff-only "origin/$INTEGRATION" 2>/dev/null || echo "[AVISO] No se pudo hacer ff-only en $INTEGRATION."
        fi

        git -C "$MAIN_ROOT" worktree prune
        remove_empty_worktree_dirs "$WORKTREES"
        if [ "$EXISTING" = "0" ]; then
            echo "[AVISO] axiom branch done no encontró ninguna rama del cambio '$SLUG': no había nada que desmantelar."
            echo "[AVISO] Si la rama se creó fuera de 'ensure' (sin registro local), retira a mano con git su worktree y su rama local."
            exit 0
        fi
        echo "[OK] Ciclo de trabajo '$SLUG' desmantelado y entorno limpio."
        ;;
esac
