package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
)

// `axiom branch` (INC-25, D-02): la familia de verbos que planifica, crea y consulta las
// ramas y worktrees de un cambio. Trae `status`, `ensure`, `scope`, `done` y `guard` sobre el motor
// internal/branch/engine (planificador puro, operaciones de git y resultado
// `axiom.branch-result/v1`, o `axiom.branch-scope/v1` en `scope`); la ayuda lista los cinco verbos de RF-BRA-01. `guard` es el hook de
// los runtimes con hooks (branch_guard.go). Ningún verbo ejecuta `push` ni
// abre un PR, y ninguno hace operaciones remotas salvo `ensure --fetch` y `done --fetch`, que
// ejecutan `git fetch origin` (RF-BRA-01, RF-BRA-10). `ensure --archive` crea la rama de archivado de un
// cambio ya fusionado (RF-BRA-13) y `done` elimina las ramas y los worktrees de un cambio fusionado
// (RF-BRA-17, RF-BRA-18; branch_done.go).

const branchHelp = `Uso: axiom branch <subcomando> [argumentos]

Subcomandos:
  ensure   Crea la rama de un cambio y su worktree si faltan (idempotente)
  status   Estado de las ramas y los worktrees de un cambio (solo lectura)
  scope    Alcance conjunto de un cambio: commits propios por repositorio y oferta de verificación (solo lectura)
  done     Elimina el worktree y la rama local de un cambio ya fusionado
  guard    Hook de los runtimes: bloquea los documentos de Axiom en la rama equivocada

Ejecuta ` + "`axiom branch <subcomando> --help`" + ` para ver las banderas de cada subcomando.
`

const branchStatusHelp = `Uso: axiom branch status [--change <nombre>] [--lane sdd|odd] [--cwd <ruta>] [--json]

Con --change, muestra, solo con lecturas, el estado de las ramas y los worktrees de un
cambio: por repositorio, su papel, la rama actual, la rama de integración que resuelve la
política de ramas de axiom.yaml (bloques git: y repositories:; sin ellos, main) y la
base; por rama, si existe, su worktree, si tiene cambios sin confirmar, los commits de
adelanto y de atraso respecto de su base (solo con referencias locales) y la rama destino
propuesta para su PR. Un cambio sin ramas creadas se informa como «no iniciado», con
código de salida 0. En multirepo, el repositorio de specs se informa in situ, sin ramas
ni worktrees. Si el cambio tiene registro local (en el git common dir), informa también
del modo de trabajo materializado y de los worktrees registrados; sin él, indica que no
lo tiene. Indica además si el cambio está pendiente de archivar (pendingArchive) y, si
lo está, la orden para archivarlo. Rechaza con plan_conflict o path_too_long un plan cuyos
worktrees se solaparían con otro árbol de trabajo o superarían el límite de Windows.

Sin --change, lista los cambios registrados del carril (modo de trabajo y worktrees) y
los cambios pendientes de archivar del proyecto: los que ya están en el árbol de la rama
de integración local (origin/<integración> si existe en local y, si no, la local) y
siguen sin archivar, cada uno con la orden axiom branch ensure --change <c> --archive.
Es información, no una comprobación: nunca produce un código de fallo ni bloquea nada, y
si no existe la rama de integración la lista se omite con un aviso. En multirepo, el
repositorio de specs no tiene pendientes.

No ejecuta fetch, pull, push ni ls-remote ni escribe ningún fichero.

Banderas:
  --change <nombre>   Nombre del cambio (opcional)
  --lane sdd|odd      Carril del cambio y de los registros que se listan (por defecto, sdd)
  --cwd <ruta>        Directorio de partida (por defecto, el directorio de trabajo del proceso)
  --json              Imprime el resultado como axiom.branch-result/v1
`

const branchEnsureHelp = `Uso: axiom branch ensure --change <nombre> [--lane sdd|odd] [--mode worktree|in_place] [--prefix <prefijo>] [--branch <rama>|<repo>=<rama>]... [--base <ref>] [--kind feature|fix] [--repo <ruta>]... [--promotion <modo>]... [--archive] [--role <rol>] [--fetch] [--cwd <ruta>] [--json]

Crea lo que falta de las ramas de un cambio y de sus worktrees. En cada repositorio del
plan crea la rama del cambio (<prefijo>/<cambio>; con dos o más roles sobre el mismo
repositorio es la rama de seguimiento y cada rol saca <prefijo>/<cambio>-<rol> desde ella)
y, en modo worktree, un worktree por rama en la raíz de worktrees:
<carpeta del proyecto>-wt/<cambio>/<repositorio>, fuera de cualquier repositorio del plan
(el sufijo del rol va en la carpeta del cambio: <cambio>-<rol>). El prefijo y la rama de
integración salen de los bloques git: y repositories: de axiom.yaml (sin ellos, feat y
main). Antes del sellado del kickoff solo se crea la rama del cambio del repositorio del
proyecto; una ejecución posterior completa las ramas de rol y los repositorios de código.

La base es origin/<integración> si esa referencia ya existe en local y, si no, la rama
local de integración. Antes de crear nada comprueba todos los repositorios del plan: sin
base (base_not_found), con una rama desplegada en un worktree desconocido
(branch_checked_out_elsewhere) o con una ruta planificada ocupada (plan_conflict) rechaza
sin dejar efectos.

Crea solo lo que falta: una rama que ya existe se reutiliza sin moverla ni reiniciarla y
un worktree que ya está en su ruta se devuelve tal cual. El checkout principal no se toca
(ni su HEAD, ni su índice, ni su árbol de trabajo). El resultado describe el estado final
y la orden es idempotente: repetirla con el mismo estado da el mismo resultado byte a
byte y no cambia ni ramas ni worktrees. Si git falla a medias (git_failed), repetir la
orden completa lo que falte.

--branch <rama> adopta una rama de código que ya existe: si no está en local pero sí
origin/<rama>, se crea con seguimiento desde ella, sin aplicar --base. Con un único rol en
el repositorio no lleva sufijo de rol, también junto a --role. Pásala antes de sellar el
kickoff para que su instantánea la lleve; después, ensure avisa de que solo cambia en este
checkout. --branch <repo>=<rama> (repetible, como --promotion) la nombra en un solo
repositorio del plan y gana al --branch sin cualificar en él; <repo> es el nombre base de la
ruta declarada en axiom.yaml (repo-backend para apps/repo-backend), no la ruta. Antes de
sellar vale para cualquier repositorio de código que declaren los roles; un repositorio que
no es del plan (ni, antes de sellar, de ningún rol) es invalid_name sin tocar nada. En un
repositorio con dos o más roles, <rama> es su rama de seguimiento y las de rol derivan como
<rama>-<rol>: no hay --branch por rol. ensure y status muestran las excepciones registradas
(Excepciones registradas en el texto, exceptions en --json), también las de un repositorio que
aún no está en el plan, que entra al sellar el kickoff.

El modo de trabajo sale de tus preferencias personales del hub (~/.axiom/workspaces.json,
nunca de axiom.yaml) y, sin ellas, es worktree; la raíz de worktrees también puede venir de
ahí. --mode worktree|in_place lo fija para el cambio y se registra con su origen. El registro
del cambio manda sobre --mode y sobre el hub, y un --mode distinto del ya materializado es
plan_conflict. Con el modo ask y sin respuesta registrada, ensure devuelve decision_required
(código de salida 1) con la pregunta y las dos órdenes posibles, sin crear nada (tampoco el
registro) y sin leer la entrada estándar: ensure no espera entrada, quien invoca presenta la
pregunta y repite la orden con --mode. La respuesta se registra por cambio y no modifica tus
preferencias.

En modo in_place no hay worktrees: ensure crea las ramas igual y despliega la del cambio
(la de seguimiento, si hay ramas de rol) con git switch en el propio repositorio. Antes de
cambiar de rama exige el árbol limpio, sin cambios con stage, sin stage ni ficheros sin
seguimiento (los ignorados cuentan como limpios): si no, rechaza con dirty_worktree sin
modificar nada y nombra los ficheros. Si el repositorio ya está en la rama del cambio no
cambia de rama y no mira la suciedad.

--prefix, --branch y --base son excepciones por cambio a la política del proyecto: --prefix
sustituye el prefijo, --branch el nombre completo de la rama del cambio (con ramas de rol,
la de seguimiento; las de rol salen como <rama>-<rol>) y --base la referencia de la que
salen las ramas. Se registran con el cambio: repetirlas idénticas es idempotente, una que
contradice lo ya materializado es plan_conflict sin tocar nada y un --prefix, --branch o
--base inválidos son invalid_name sin efectos. --repo <ruta> (repetible) acota a los
indicados los repositorios de código del plan en el carril sdd y, en el carril odd, los
incluye.

--kind feature|fix es otra excepción por cambio: da el valor de {kind} de branch_template
cuando el cambio no tiene work item de origen (sin él, {kind} vale feature, también para un
bug). Pásala en el primer ensure, antes de sellar el kickoff: se registra con el cambio y la
instantánea la congela. Con work item, {kind} sale de su tipo (fix si es un bug) y un --kind
que lo contradice es plan_conflict sin tocar nada. Sin plantilla con {kind}, no cambia
ningún nombre. Otro valor es un error de uso.

Con git.main_branch declarada y distinta de la rama de integración, el repositorio tiene dos
etapas y el modo de promoción decide de dónde sale la rama del cambio: branch, desde
origin/<principal> (su primera PR va a la integración y la segunda a la principal), o release,
desde la integración (el paso a la principal es la release). El modo sale de git.promotion o de
repositories[].promotion (por defecto, branch); con ask y sin respuesta, ensure devuelve
decision_required por repositorio, sin crear nada, y repite la orden con --promotion.
--promotion branch|release|<repo>=branch|release (repetible) fija el modo del cambio y se registra
con su origen; <repo> admite los mismos nombres que --branch <repo>=<rama>. Antes de sellar, un
repositorio de código que aún no está en el plan se acepta pero no tiene efecto todavía (el modo
se registra con su rama): ensure lo avisa y hay que repetirlo tras sellar. El modo registrado
manda y un --promotion distinto es plan_conflict. No se admite con --archive. Sin main_branch no
tiene efecto y ensure lo avisa.

En un multirepo el repositorio de specs se trabaja in situ en su rama de integración:
ensure nunca crea en él ramas, worktrees ni checkout, y si está en otra rama (o con HEAD
desacoplado) rechaza con specs_repo_not_on_integration; status --change aplica la misma
comprobación. Si esa rama no existe en el repositorio de specs, se fija en Ajustes del panel
(repositories[<ruta>].integration_branch). Cada repositorio de código con un
rol recibe <prefijo>/<cambio> desde su propia integración, con el worktree fuera de la
carpeta maestra.

El carril odd (--lane odd) aplica la misma política sin roles, sin kickoff y sin rama de
archivado: en un monorepo prepara <prefijo>/<cambio> y su worktree; en un multirepo trabaja
in situ en el repositorio de specs y solo incluye los repositorios que pidas con --repo,
cada uno con solo esa rama. El documento ODD es <raíz del proyecto>/odd/tasks/<cambio>.md,
y el resultado indica su ruta en oddDocument.

--archive crea, en lugar de las ramas del cambio, la rama de archivado <prefijo>/<cambio>-archive
(o <rama del cambio registrada>-archive si el cambio se materializó con --branch) del repositorio
del proyecto, desde la rama de integración, una vez fusionado el PR del cambio, y, según el modo de
trabajo del cambio, su worktree (<carpeta del proyecto>-wt/<cambio>-archive/<repositorio>) o su
checkout con git switch (en in_place exige el árbol limpio). Solo admite --prefix (que fija el
prefijo de la rama de archivado sin tocar el del cambio), --mode, --fetch, --cwd y --json:
--branch y --base son plan_conflict y --repo, un error de uso. Si la base evaluada
(origin/<integración> si existe en local y, si no, la local) no contiene la carpeta
openspec/changes/<cambio>/, rechaza con change_not_integrated sin crear nada, nombra la base y
sugiere --fetch; si en su lugar contiene changes/archive/<fecha>-<cambio>/, el cambio ya está
archivado y no hay nada que archivar. En un multirepo, donde el archive se hace in situ en el
repositorio de specs, y en el carril odd, que no archiva, rechaza con archive_branch_not_applicable.
No toca las ramas del cambio ni las de rol, reutiliza el modo registrado del cambio (también la
respuesta a ask) y es idempotente; registra la rama con tipo archive y nunca la publica.

--role <rol> arranca un rol del roster sellado del cambio: se valida antes de crear nada y, si el rol
no es válido, rechaza sin efectos con plan_conflict (con --archive), role_not_applicable (carril odd),
kickoff_not_sealed (sin kickoff.yaml sellado) o role_not_in_roster (rol fuera del roster, que
lista). Con un tracker activo (plugin con items.create) y el work item del cambio vinculado, el rol
necesita su Task: sin ella rechaza con task_not_bound (resuélvelo con axiom integrations tasks
create o tasks bind) y, si integrations.yaml no se puede leer, con integrations_links_invalid. Con
un ensure listo registra started_at en la Task del rol la primera vez (si falla, avisa con
started_at_not_recorded) y emite el evento role.start a los plugins de integración configurados
(axiom.yaml, bloque integrations:); si la entrega falla, ensure sale igual con su resultado de
siempre y avisa por stderr. role.start puede escribir el estado de la Task del rol
(task_state_start): cada entrega correcta sale por stderr en una línea «Integraciones: entregado
role.start del rol <rol> al plugin <id> (clave …)», y el texto y --json de ensure no cambian. El
efecto en la Task se ensaya con axiom integrations emit --change <cambio> --event role.start
--role <rol> --dry-run (task_state_kept si la Task ya está en ese estado) o se ve en el tracker. Con una plantilla de rama con {task_ref}, --role crea además las ramas
pendientes de ese rol (con su base, destino y promoción resueltos entonces); sin ella, ensure no las
crea y las lista como pendingBranches. Sin plantilla, nada cambia, y el JSON es idéntico con y sin la
bandera.

Guarda el plan en un registro local por cambio, dentro del git common dir del repositorio
del proyecto (<git common dir>/axiom/branch/v1/<carril>/<cambio>.json), que solo se
reescribe si cambia su contenido: es estado local derivado y no se versiona. Si lo borras,
el repositorio no sufre y la siguiente ejecución lo reconstruye desde las ramas y los
worktrees existentes. Un bloqueo por cambio impide dos ejecuciones a la vez (plan_conflict).

Ninguna orden hace red sin --fetch: con él, ensure ejecuta git fetch origin una vez en cada
repositorio del plan que tiene ramas, antes de resolver la base, y el resultado marca
base.fetched; si el fetch falla (fetch_failed) no crea ninguna rama, worktree ni registro.
Sin --fetch trabaja solo con las referencias que ya hay en local. Nunca ejecuta push, pull
ni ls-remote ni abre ningún PR.

Banderas:
  --change <nombre>   Nombre del cambio (obligatorio)
  --lane sdd|odd      Carril del cambio (por defecto, sdd)
  --mode worktree|in_place
                      Modo de trabajo del cambio; es la respuesta a decision_required (por defecto, el de tus preferencias)
  --prefix <prefijo>  Prefijo de la rama del cambio, solo para este cambio
  --branch <rama>|<repo>=<rama>
                      Nombre completo de la rama del cambio, solo para este cambio; <repo>=<rama> la fija en un solo repositorio; repetible
  --base <ref>        Referencia de la que salen las ramas, solo para este cambio
  --repo <ruta>       Repositorio que se incluye (odd) o al que se acota el plan (sdd); repetible
  --promotion branch|release|<repo>=branch|release
                      Modo de promoción de un repositorio de dos etapas; es la respuesta a decision_required; repetible
  --archive           Crea la rama de archivado del cambio ya fusionado; solo admite --prefix, --mode, --fetch, --cwd y --json
  --role <rol>        Rol del roster sellado que arranca: tras un ensure listo emite role.start a las integraciones configuradas
  --fetch           Ejecuta git fetch origin en cada repositorio del plan antes de resolver la base
  --cwd <ruta>        Directorio de partida (por defecto, el directorio de trabajo del proceso)
  --json              Imprime el resultado como axiom.branch-result/v1

Código de salida: 0 si el cambio queda preparado, 1 ante un rechazo o un error de git,
2 ante un error de uso.
`

// RunBranch ejecuta `axiom branch <subcomando>` y devuelve el código de salida.
func RunBranch(args []string, stdout, stderr io.Writer) int {
	return runBranch(args, os.Stdin, stdout, stderr)
}

// runBranch es RunBranch con la entrada estándar inyectada: solo `guard` la lee (la carga del hook).
func runBranch(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, branchHelp)
		return branch.ExitUsage
	}
	switch subcommand, rest := args[0], args[1:]; subcommand {
	case "--help", "-h", "help":
		fmt.Fprint(stdout, branchHelp)
		return branch.ExitReady
	case "ensure":
		return runBranchEnsure(rest, stdout, stderr)
	case "status":
		return runBranchStatus(rest, stdout, stderr)
	case "scope":
		return runBranchScope(rest, stdout, stderr)
	case "done":
		return runBranchDone(rest, stdout, stderr)
	case "guard":
		return runBranchGuard(rest, stdin, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "Error: subcomando '%s' no reconocido para branch; los disponibles son ensure, status, scope, done y guard. Ejecuta `axiom branch --help`.\n", subcommand)
		return branch.ExitUsage
	}
}

// runBranchEnsure ejecuta `axiom branch ensure`: --change es obligatorio y no puede
// estar en blanco; --lane solo admite sdd u odd.
func runBranchEnsure(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("branch ensure", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	change := flags.String("change", "", "nombre del cambio")
	lane := flags.String("lane", string(branch.LaneSDD), "carril del cambio: sdd u odd")
	mode := flags.String("mode", "", "modo de trabajo del cambio: worktree o in_place")
	fetch := flags.Bool("fetch", false, "ejecuta git fetch origin en cada repositorio del plan antes de resolver la base")
	prefix := flags.String("prefix", "", "prefijo de la rama del cambio, solo para este cambio")
	var branchValues branchRepeatedFlag
	flags.Var(&branchValues, "branch", "nombre de la rama del cambio, solo para este cambio: <rama> o <repo>=<rama>; repetible")
	base := flags.String("base", "", "referencia de la que salen las ramas del cambio, solo para este cambio")
	kind := flags.String("kind", "", "valor de {kind} de la plantilla sin work item: feature o fix, solo para este cambio")
	var repos branchRepeatedFlag
	flags.Var(&repos, "repo", "repositorio que se incluye (ODD) o al que se acota el plan (SDD); repetible")
	var promotionValues branchRepeatedFlag
	flags.Var(&promotionValues, "promotion", "modo de promoción: branch, release, <repo>=branch o <repo>=release; repetible")
	archive := flags.Bool("archive", false, "crea la rama de archivado del cambio ya fusionado")
	role := flags.String("role", "", "rol del roster sellado que arranca: emite role.start a las integraciones")
	cwd := flags.String("cwd", ".", "directorio de partida")
	asJSON := flags.Bool("json", false, "imprime el resultado como axiom.branch-result/v1")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, branchEnsureHelp)
			return branch.ExitReady
		}
		fmt.Fprintf(stderr, "Error: %v. Ejecuta `axiom branch ensure --help`.\n", err)
		return branch.ExitUsage
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "Error: argumento inesperado '%s' para branch ensure. Ejecuta `axiom branch ensure --help`.\n", flags.Arg(0))
		return branch.ExitUsage
	}
	if strings.TrimSpace(*change) == "" {
		fmt.Fprintln(stderr, "Error: falta --change: indica el nombre del cambio, por ejemplo `axiom branch ensure --change <nombre>`. Ejecuta `axiom branch ensure --help`.")
		return branch.ExitUsage
	}
	if *lane != string(branch.LaneSDD) && *lane != string(branch.LaneODD) {
		fmt.Fprintf(stderr, "Error: --lane '%s' no es válido: usa sdd u odd. Ejecuta `axiom branch ensure --help`.\n", *lane)
		return branch.ExitUsage
	}
	// Una bandera presente pero en blanco (casi siempre una variable de entorno vacía) no se
	// confunde con su ausencia: ask no es una respuesta y vacío tampoco.
	modeGiven, kindGiven := false, false
	flags.Visit(func(given *flag.Flag) {
		modeGiven = modeGiven || given.Name == "mode"
		kindGiven = kindGiven || given.Name == "kind"
	})
	if modeGiven && *mode != string(branch.ModeWorktree) && *mode != string(branch.ModeInPlace) {
		fmt.Fprintf(stderr, "Error: --mode '%s' no es válido: usa worktree o in_place (ask es una preferencia del hub, no una respuesta). Ejecuta `axiom branch ensure --help`.\n", *mode)
		return branch.ExitUsage
	}
	// `{kind}` solo admite los dos valores que conoce la plantilla (RF-BRA-42); `bug` es el perfil
	// del work item, no un valor de `{kind}`.
	if kindGiven && *kind != "feature" && *kind != "fix" {
		fmt.Fprintf(stderr, "Error: --kind '%s' no es válido: usa feature o fix (un bug es fix). Ejecuta `axiom branch ensure --help`.\n", *kind)
		return branch.ExitUsage
	}
	if blank := branchBlankFlag(flags, "prefix", "branch", "base", "repo", "role"); blank != "" {
		fmt.Fprintf(stderr, "Error: --%s no puede estar vacío: indica un valor o quita la bandera. Ejecuta `axiom branch ensure --help`.\n", blank)
		return branch.ExitUsage
	}
	// Con --archive el plan es el de la rama de archivado, que solo planifica el repositorio del
	// proyecto: no hay repositorios que incluir ni que acotar (RF-BRA-12).
	if *archive && len(repos) > 0 {
		fmt.Fprintln(stderr, "Error: --repo no se admite con --archive: la rama de archivado solo se crea en el repositorio del proyecto y solo admite --prefix, --mode, --fetch, --cwd y --json. Repite `axiom branch ensure --change <nombre> --archive` sin --repo o ejecuta `axiom branch ensure --help`.")
		return branch.ExitUsage
	}
	// Con --archive tampoco hay modo de promoción que fijar: la rama de archivado sale de la
	// integración y conserva el modo ya registrado.
	if *archive && len(promotionValues) > 0 {
		fmt.Fprintln(stderr, "Error: --promotion no se admite con --archive: la rama de archivado sale de la rama de integración y conserva el modo de promoción registrado, y solo admite --prefix, --mode, --fetch, --cwd y --json. Repite `axiom branch ensure --change <nombre> --archive` sin --promotion o ejecuta `axiom branch ensure --help`.")
		return branch.ExitUsage
	}
	branchName, branchByRepo, err := branch.ParseBranchRequests(branchValues)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v. Ejecuta `axiom branch ensure --help`.\n", err)
		return branch.ExitUsage
	}
	promotions, err := branch.ParsePromotionRequests(promotionValues)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v. Ejecuta `axiom branch ensure --help`.\n", err)
		return branch.ExitUsage
	}
	dir, err := filepath.Abs(*cwd)
	if err != nil {
		fmt.Fprintf(stderr, "Error: no se pudo resolver --cwd '%s' (%v). Indica una ruta absoluta con `axiom branch ensure --change <nombre> --cwd <ruta>`.\n", *cwd, err)
		return branch.ExitUsage
	}
	roleGiven := strings.TrimSpace(*role) != ""
	if roleGiven {
		*role = canonicalEnsureRole(*role)
		// Rechazo tipado y sin efectos, antes de llamar al motor (RF-BRA-33, D-13).
		if refusal := validateEnsureRole(dir, *change, branch.Lane(*lane), *archive, *role); refusal != nil {
			return writeBranchResult(branch.NewResult("ensure").Refused(refusal), *asJSON, stdout, stderr)
		}
	}
	result := engine.Default().Ensure(context.Background(), engine.EnsureRequest{
		CWD: dir, Change: *change, Lane: branch.Lane(*lane), Fetch: *fetch, Mode: branch.Mode(*mode),
		Exceptions: branch.Exceptions{Prefix: *prefix, Branch: branchName, Branches: branchByRepo, Base: *base, Kind: *kind}, Repos: repos, Archive: *archive,
		Promotions: promotions, Role: *role,
	})
	code := writeBranchResult(result, *asJSON, stdout, stderr)
	if roleGiven {
		recordEnsureRoleStarted(dir, result, *change, *role)
		emitEnsureRoleStart(dir, result, *change, *role)
	}
	return code
}

func runBranchStatus(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("branch status", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	change := flags.String("change", "", "nombre del cambio")
	lane := flags.String("lane", string(branch.LaneSDD), "carril del cambio: sdd u odd")
	cwd := flags.String("cwd", ".", "directorio de partida")
	asJSON := flags.Bool("json", false, "imprime el resultado como axiom.branch-result/v1")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, branchStatusHelp)
			return branch.ExitReady
		}
		fmt.Fprintf(stderr, "Error: %v. Ejecuta `axiom branch status --help`.\n", err)
		return branch.ExitUsage
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(stderr, "Error: argumento inesperado '%s' para branch status. Ejecuta `axiom branch status --help`.\n", flags.Arg(0))
		return branch.ExitUsage
	}
	// Sin la bandera, `status` lista los registrados y los pendientes; una bandera presente
	// pero en blanco (casi siempre una variable de entorno vacía) no se confunde con su
	// ausencia, para no listar lo que el usuario no pidió.
	changeGiven := false
	flags.Visit(func(given *flag.Flag) {
		if given.Name == "change" {
			changeGiven = true
		}
	})
	if changeGiven && strings.TrimSpace(*change) == "" {
		fmt.Fprintln(stderr, "Error: --change no puede estar vacío: indica el nombre del cambio o quita la bandera para listar los registrados y los pendientes de archivar. Ejecuta `axiom branch status --help`.")
		return branch.ExitUsage
	}
	if *lane != string(branch.LaneSDD) && *lane != string(branch.LaneODD) {
		fmt.Fprintf(stderr, "Error: --lane '%s' no es válido: usa sdd u odd. Ejecuta `axiom branch status --help`.\n", *lane)
		return branch.ExitUsage
	}
	dir, err := filepath.Abs(*cwd)
	if err != nil {
		fmt.Fprintf(stderr, "Error: no se pudo resolver --cwd '%s' (%v). Indica una ruta absoluta con `axiom branch status --cwd <ruta>`.\n", *cwd, err)
		return branch.ExitUsage
	}
	return writeBranchResult(engine.Default().Status(context.Background(), dir, *change, branch.Lane(*lane)), *asJSON, stdout, stderr)
}

// writeBranchResult imprime el resultado, como JSON o como texto en castellano, y
// devuelve el código de salida: 0 solo cuando el estado pedido se alcanzó.
func writeBranchResult(result branch.Result, asJSON bool, stdout, stderr io.Writer) int {
	if asJSON {
		if err := result.WriteJSON(stdout); err != nil {
			fmt.Fprintf(stderr, "Error: no se pudo escribir el resultado: %v. Repite `axiom branch %s --json`.\n", err, result.Operation)
			return branch.ExitRefused
		}
		return result.ExitCode()
	}
	result.WriteText(stdout, stderr)
	return result.ExitCode()
}
