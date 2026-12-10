package branch

import (
	"fmt"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/docpaths"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Destino de la publicación de los documentos de un cambio (RF-PUB-03, DD-07). El dominio solo
// calcula y describe: `Engine.PublicationTarget` es una lectura (sin cerrojo, sin registro y sin
// `fetch`) y nunca ejecuta `commit` ni `push`; quien publica es `axiom sdd publish`, en su propio
// paquete (RF-PUB-07, RF-BRA-01).

// PublicationRequest es lo que `Engine.PublicationTarget` necesita de la puerta o de `publish`.
type PublicationRequest struct {
	CWD     string // workspaceRoot resuelto por la CLI, nunca el directorio del proceso
	Change  string
	Archive bool   // plan de archivado (rama `-archive` o integración in situ)
	Branch  string // opcional: la rama que autorizó la persona; si no coincide, wrong_branch
}

// PublicationTarget es el destino de la publicación: el repositorio del planning home, la rama
// que se publica y la rama de integración. Branch es siempre la rama actual del repositorio, y
// solo si el plan la permite.
type PublicationTarget struct {
	Repository        string // nombre del repositorio del planning home
	GitRoot           string // raíz git absoluta del worktree donde vive la carpeta del cambio
	Branch            string // rama que se publica: la actual, que el plan permite
	IntegrationBranch string
	InPlace           bool   // repositorio de specs de un multirepo (también tras archivar)
	PRTarget          string // BranchPlan.PRTarget de Branch, el `prTarget` de `axiom branch status`; vacío si InPlace
	Topology          workspace.TopologyType
	PlanningRel       string // planning home relativo a GitRoot, con «/»; vacío si es la raíz
	// CodeBranches son las ramas que el plan da al cambio en los repositorios de código de un
	// multirepo; solo con InPlace. Sus commits sin subir no van en el push del repositorio de specs,
	// pero los documentos que se publican los dan por hechos (H-40), así que `publish` se niega.
	CodeBranches []PublicationCodeBranch
}

// PublicationCodeBranch es una rama del plan en un repositorio de código de un multirepo, con las
// ramas de las que sale, para medir qué commits suyos faltan por subir.
type PublicationCodeBranch struct {
	Repository        string
	GitRoot           string
	Branch            string
	Roles             []string // roles del cambio que tocan el repositorio
	From              string   // rama de seguimiento de la que sale una rama de rol; vacía en la del cambio
	BaseBranch        string   // base del repositorio de dos etapas; vacía con una sola etapa
	IntegrationBranch string
}

// CodeRange es el rango sin subir de una rama de código: los commits de Head que no alcanza ninguna
// referencia de Exclude. Absent dice que la rama no existe en local (no hay código que mirar) y
// Unknown, que no hay con qué comparar.
type CodeRange struct {
	Head    string
	Exclude []string
	Absent  bool
	Unknown bool
}

// Range calcula el rango sin subir de la rama con exists, que dice si una referencia existe en su
// repositorio. Es la regla de RF-PUB-04 para una rama de código, la única que comparten
// `axiom sdd publish` y el estado de publicación del status: se excluyen las referencias remotas que
// existen de la propia rama, de la que sale, de la base y de la integración; sin ninguna, la
// integración local; y sin ella, el rango es desconocido. Solo lee referencias locales, sin red.
func (b PublicationCodeBranch) Range(exists func(ref string) (bool, error)) (CodeRange, error) {
	head := "refs/heads/" + b.Branch
	found, err := exists(head)
	if err != nil || !found {
		return CodeRange{Head: head, Absent: !found}, err
	}
	r := CodeRange{Head: head}
	var seen []string
	for _, name := range []string{b.Branch, b.From, b.BaseBranch, b.IntegrationBranch} {
		if name == "" || slices.Contains(seen, name) {
			continue
		}
		seen = append(seen, name)
		ref := "refs/remotes/origin/" + name
		if found, err := exists(ref); err != nil {
			return CodeRange{}, err
		} else if found {
			r.Exclude = append(r.Exclude, ref)
		}
	}
	if len(r.Exclude) > 0 {
		return r, nil
	}
	local := "refs/heads/" + b.IntegrationBranch
	if found, err := exists(local); err != nil {
		return CodeRange{}, err
	} else if found {
		r.Exclude = []string{local}
	} else {
		r.Unknown = true
	}
	return r, nil
}

// PublicationDetachedHead es el rechazo `detached_head`: el repositorio no está en ninguna rama y
// no hay rama que publicar. No ha escrito nada.
func PublicationDetachedHead(change, master string, repo RepoPlan) *Refusal {
	return &Refusal{
		Code:         CodeDetachedHead,
		Message:      fmt.Sprintf("%s: el repositorio %s tiene HEAD desacoplado y no hay rama que publicar; no se ha escrito nada", CodeDetachedHead, repo.Name),
		Continuation: fmt.Sprintf("pon el repositorio en la rama que corresponde con `%s` y repite la orden", ensureInvocation("ensure", change, master, LaneSDD, Exceptions{})),
		Details:      map[string]string{"change": change, "repository": repo.GitRoot},
	}
}

// PublicationIntegrationBranch es el rechazo `integration_branch`: la rama actual es la de
// integración de un repositorio que no es el de specs de un multirepo, y ahí la publicación no
// sube nada (S9). No ha escrito nada.
func PublicationIntegrationBranch(change, master string, repo RepoPlan, current string) *Refusal {
	return &Refusal{
		Code: CodeIntegrationBranch,
		Message: fmt.Sprintf("%s: el repositorio %s está en su rama de integración %s y los documentos de un cambio no se publican ahí; no se ha escrito nada",
			CodeIntegrationBranch, repo.Name, current),
		Continuation: fmt.Sprintf("pon el repositorio en la rama del cambio con `%s` y repite la orden", ensureInvocation("ensure", change, master, LaneSDD, Exceptions{})),
		Details:      map[string]string{"change": change, "repository": repo.GitRoot, "integration": current},
	}
}

// PublicationWrongBranch es el rechazo `wrong_branch` de la publicación: la rama actual no es la
// que el plan permite o no es la que autorizó la persona. current vacío significa HEAD desacoplado.
// archive dice si se pidió el plan de archivado, y flagHint nombra el flag `--archive` cuando es lo
// que falta (o sobra) para que la rama actual sea la permitida. No ha escrito nada.
func PublicationWrongBranch(change, master string, repo RepoPlan, current string, expected []string, archive bool, flagHint string) *Refusal {
	shown := current
	if shown == "" {
		shown = "HEAD desacoplado"
	}
	operation := "ensure"
	if archive {
		operation = ensureOperation + " --" + archiveRole
	}
	continuation := fmt.Sprintf("pon el repositorio en la rama que corresponde con `%s` y repite la orden", ensureInvocation(operation, change, master, LaneSDD, Exceptions{}))
	if flagHint != "" {
		continuation = flagHint + "; " + continuation
	}
	return &Refusal{
		Code: CodeWrongBranch,
		Message: fmt.Sprintf("%s: el repositorio %s está en %s y la publicación espera %s; no se ha escrito nada",
			CodeWrongBranch, repo.Name, shown, strings.Join(expected, " o ")),
		Continuation: continuation,
		Details:      map[string]string{"change": change, "repository": repo.GitRoot, "current": current, "expected": strings.Join(expected, ", ")},
	}
}

// DocPaths compone la lista cerrada de documentación del cambio (RF-PUB-01) en el repositorio del
// destino: desempaqueta `technical_context` y `sdd.legacy_sources` (H-144) de las declaraciones de
// axiom.yaml, cuyas rutas son relativas al workspaceRoot, y delega en `docpaths.FromWorkspace`. Es el
// único punto de composición, compartido por `axiom sdd publish` y por el estado de publicación del
// status.
func (t PublicationTarget) DocPaths(declarations workspace.Declarations, change string) (docpaths.Set, error) {
	var declared docpaths.Declared
	if technical := declarations.TechnicalContext; technical != nil {
		if technical.Maintained != nil {
			declared.Maintained = technical.Maintained.Paths
		}
		if technical.Reference != nil {
			declared.Reference = technical.Reference.Paths
		}
	}
	if sdd := declarations.SDD; sdd != nil {
		declared.Legacy = sdd.LegacySources
	}
	return docpaths.FromWorkspace(t.PlanningRel, change, declared)
}

// PublicationCodeRangeUnknown es el código con el que `axiom sdd publish` se niega cuando no existe
// la rama de integración ni en el remoto ni en local y no puede calcular qué commits faltan por
// subir. El estado de publicación del status lo proyecta como `unavailable` con el mismo código.
// Vale lo mismo que `sddpublish.CodeUnpublishedRangeUnknown`; una prueba fija la igualdad.
const PublicationCodeRangeUnknown Code = "unpublished_range_unknown"

// PublicationMaxUnpushed es el máximo de commits sin subir que se examinan uno a uno: por encima, el
// rango es demasiado grande y se deja a la persona. Es el mismo umbral que usa `axiom sdd publish`.
const PublicationMaxUnpushed = 500

// PublicationState son los hechos, de solo lectura y sin red, que dicen si hay algo que
// `axiom sdd publish` haría ahora: documentación sin confirmar o commits sin subir. Lo calcula
// `Engine.PublicationState` con las mismas reglas que `publish` (RF-PUB-01 y RF-PUB-04): la lista
// cerrada de rutas y el mismo rango de exclusiones. No decide qué hacer con ellos: eso es del status.
type PublicationState struct {
	Target        PublicationTarget
	RemoteMissing bool     // origin sin URL: no hay publicación posible
	RangeUnknown  bool     // ni origin/<integración> ni la rama de integración local
	RemoteBranch  bool     // existe refs/remotes/origin/<Branch>
	DirtyDocs     []string // documentación sin confirmar, sin estado local, ordenada
	Unpushed      int      // commits de HEAD fuera de las exclusiones de RF-PUB-04
	CodeCommits   []string // SHA cortos (7) de los commits sin subir que tocan código, del más antiguo al más reciente
	// ForeignCommits son los commits sin subir que tocan documentos ajenos al cambio (H-112, con la
	// regla de `docpaths.Set.Foreign` que aplica `publish`, H-106): de otro cambio o la configuración
	// versionada. Un commit ajeno no cuenta en CodeCommits aunque toque también código. La
	// configuración solo es ajena cuando el rango tiene también documentos de otro cambio.
	ForeignCommits []string
	ForeignChanges []string // los otros cambios, sin repetir y en el orden en que aparecen
	ForeignConfig  string   // la ruta de la configuración, si algún commit ajeno la toca
	// ConfigCommits son los commits sin subir que tocan la configuración versionada cuando el rango no
	// tiene documentos de otro cambio: `publish` los sube con este cambio y avisa (H-152). No son
	// ajenos; uno que toca también código cuenta además en CodeCommits.
	ConfigCommits []string
	RangeTooBig   bool // Unpushed > PublicationMaxUnpushed
	// CodeBranches son las ramas de código de Target.CodeBranches con commits sin subir o con un
	// rango que no se puede examinar; las demás no aparecen.
	CodeBranches []PublicationCodeState
}

// PublicationCodeState es lo que falta por subir de una rama de código de un multirepo.
type PublicationCodeState struct {
	Branch       PublicationCodeBranch
	Commits      []string // SHA cortos (7), del más antiguo al más reciente
	RangeUnknown bool
	RangeTooBig  bool // más de PublicationMaxUnpushed commits
}

// PublishedChangeFile es la versión publicada de un fichero de la carpeta del cambio: su contenido
// en la referencia de seguimiento `refs/remotes/origin/<Target.Branch>`, leída sin red. Sin esa
// referencia, o sin el fichero en ella, la versión publicada es vacía (Exists falso).
type PublishedChangeFile struct {
	Target          PublicationTarget
	RemoteRef       string // refs/remotes/origin/<Target.Branch>
	RemoteRefExists bool
	Exists          bool // el fichero existe en RemoteRef
	Content         []byte
}
