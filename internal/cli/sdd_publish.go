package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/acceptancetests/marks"
	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/branch/engine"
	"github.com/IGutierrezZ/axiom/v4/internal/gitref"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/sddpublish"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// errPublishRefused es lo que devuelve RunSDDPublish cuando la publicación se rechaza: el resultado ya
// está escrito (texto o JSON) y el error lleva la línea resumen para que `axiom sdd` salga con 1.
var errPublishRefused = errors.New("publicación rechazada") // refusal:by-design world-action: the typed refusal (code, label, message and continuation) is already written to the output; this error only carries the exit code 1

const sddPublishHelp = `Uso: axiom sdd publish --cwd <ruta> --change <nombre> [--archive] [--branch <rama>] [--include-change <otro>]... [--json]

Publica los documentos de un cambio SDD: confirma solo las rutas de documentación del cambio
(carpeta del cambio, specs y las rutas de contexto mantenido y de sdd.legacy_sources declaradas en
axiom.yaml) y sube solo la rama del cambio a origin, sin forzar y sin saltarse hooks. No sube código,
no abre PR y no hace fetch: si hay commits de código sin subir, los informa y los sube la persona.
Si la rama tiene commits sin subir de axiom.yaml y ningún documento de otro cambio, los sube con este
cambio y lo avisa (config_commits_included). Si tiene commits sin subir con documentos de otro
cambio, se niega (foreign_docs_unpublished) salvo que nombres ese cambio con --include-change: entonces
sube también esos commits y la salida lista los dos cambios. Sin la bandera nunca publica trabajo ajeno.
En un multirepo, si las tareas del cambio nombran rutas con .. o absolutas, se niega sin escribir nada
(task_paths_not_portable): cada ruta de código empieza por el nombre del repositorio declarado en
axiom.yaml.

No consulta compuertas: publica los documentos tal como están en disco, aprobados o no. La
aprobación de una parada la registra axiom sdd gate record; publish no la exige ni la cambia.

  --cwd <ruta>       directorio de partida (por defecto, el actual)
  --change <nombre>  cambio que se publica (obligatorio)
  --archive          publica el archivado del cambio: obligatorio en la rama de archivado
  --branch <rama>    ata la publicación a la rama que autorizó la persona
  --include-change <otro>
                     publica junto a este cambio los commits de documentos sin subir de <otro>
                     (repetible); sus documentos sin confirmar no se confirman
  --json             imprime el resultado como axiom.sdd-publish/v1, también cuando se rechaza

Salida 0 con published y up_to_date, y 1 con una negativa tipada.
`

// RunSDDPublish es el punto de entrada de `axiom sdd publish` (DD-10): un adaptador de E/S delgado
// sobre sddpublish.Publisher, el único código del producto que confirma y sube (RF-PUB-07). Es el
// único fichero de este paquete que importa sddpublish.
func RunSDDPublish(args []string, stdout io.Writer) error {
	if hasGovernanceHelpFlag(args) {
		_, _ = fmt.Fprint(stdout, sddPublishHelp)
		return nil
	}
	flags := flag.NewFlagSet("sdd publish", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	cwd := flags.String("cwd", ".", "directorio de partida")
	change := flags.String("change", "", "nombre del cambio")
	archive := flags.Bool("archive", false, "publica el archivado del cambio")
	branchName := flags.String("branch", "", "rama autorizada")
	asJSON := flags.Bool("json", false, "imprime el resultado como axiom.sdd-publish/v1")
	var include branchRepeatedFlag
	flags.Var(&include, "include-change", "otro cambio cuyos commits de documentos suben con este")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%v; ejecuta `axiom sdd publish --help`", err)
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("argumento inesperado %q para sdd publish; ejecuta `axiom sdd publish --help`", flags.Arg(0))
	}
	if strings.TrimSpace(*change) == "" {
		return errors.New("falta --change: indica el cambio que se publica, por ejemplo `axiom sdd publish --change <nombre>`; ejecuta `axiom sdd publish --help`")
	}
	if err := gitref.ValidBranchComponent(*change); err != nil {
		return fmt.Errorf("--change %q no es un nombre de cambio válido: %v; usa letras, dígitos, «.», «_» y «-», por ejemplo `axiom sdd publish --change <nombre>`; ejecuta `axiom sdd publish --help`", *change, err)
	}
	blank := false
	flags.Visit(func(given *flag.Flag) {
		if given.Name == "branch" && strings.TrimSpace(*branchName) == "" {
			blank = true
		}
	})
	if blank {
		return errors.New("--branch no puede estar vacío: indica la rama autorizada con `axiom sdd publish --change <nombre> --branch <rama>` o quita la bandera; ejecuta `axiom sdd publish --help`")
	}
	for _, other := range include {
		if err := gitref.ValidBranchComponent(other); err != nil {
			return fmt.Errorf("--include-change %q no es un nombre de cambio válido: %v; nombra el otro cambio como en `axiom sdd publish --change <otro>`; ejecuta `axiom sdd publish --help`", other, err)
		}
	}

	dir, err := filepath.Abs(*cwd)
	if err != nil {
		return fmt.Errorf("no se pudo resolver --cwd %q (%v): indica una ruta absoluta con `axiom sdd publish --change <nombre> --cwd <ruta>`", *cwd, err)
	}
	loc, err := workspace.Locate(dir)
	if err != nil {
		return err
	}

	result, err := publishChangeAt(context.Background(), loc, publishScope{change: *change, archive: *archive, branch: *branchName, include: include}, func(text string) {
		_, _ = fmt.Fprintln(writerBranchWarnings, "Aviso: "+text)
	})
	if err != nil {
		return err
	}

	if *asJSON {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, string(data))
	} else {
		writePublishText(stdout, result)
	}
	// Tras un archivado publicado, el evento archive se encola de forma duradera en la carpeta
	// archivada y se intenta de inmediato; nunca cambia lo que imprime ni el código de salida.
	if *archive && result.Status != sddpublish.StatusRefused {
		if archivedRoot, found := kickoff.ArchivedChangeRoot(loc.WorkspaceRoot, *change); found {
			emitArchiveEvent(loc, archivedRoot)
		}
	}
	if result.Status == sddpublish.StatusRefused {
		return fmt.Errorf("%w: %s (%s)", errPublishRefused, result.Refusal.Label, result.Refusal.Code)
	}
	return nil
}

// publishScope es lo que se publica: el cambio, si es su archivado, la rama autorizada y los otros
// cambios que la persona incluye con `--include-change` (H-164).
type publishScope struct {
	change, branch string
	archive        bool
	include        []string
}

// publishChangeAt es el cuerpo compartido de `axiom sdd publish` y de PublishChange (design D6):
// aplica la guarda A (RF-BRA-20, publicar escribe en la carpeta del cambio, ordinaria o archivada;
// los avisos de la guarda van a warn) y publica con sddpublish. Una negativa de la guarda vuelve
// como error, sin publicar nada; las de sddpublish viajan tipadas en el resultado.
func publishChangeAt(ctx context.Context, loc workspace.Location, scope publishScope, warn func(string)) (sddpublish.Result, error) {
	change, archive := scope.change, scope.archive
	writerContext := branch.ContextOrdinary
	if archive {
		writerContext = branch.ContextArchive
	}
	if changeRoot, found := publishChangeRoot(loc, change); found {
		if err := guardChangeWriterCollect(changeRoot, change, "sdd publish", writerContext, warn); err != nil {
			// Sin `--archive`, la rama de archivado es la equivocada para el contexto ordinario: lo que
			// falta es el flag, y la negativa lo nombra.
			if !archive && guardChangeWriterCollect(changeRoot, change, "sdd publish", branch.ContextArchive, warn) == nil {
				return sddpublish.Result{}, fmt.Errorf("%w; la rama actual es la de archivado: repite la orden con `--archive`", err)
			}
			return sddpublish.Result{}, err
		}
	}
	publisher := &sddpublish.Publisher{Git: sddpublish.NewGit(), Targets: engine.Default()}
	return publisher.Run(ctx, sddpublish.Request{
		CWD: loc.WorkspaceRoot, Change: change, Archive: archive, Branch: scope.branch, IncludeChanges: scope.include,
	}), nil
}

// PublishChange publica los documentos del cambio en su contexto ordinario con la misma guarda A y el
// mismo sddpublish que `axiom sdd publish`: sin `Only` ni `Replay`, sin fetch y sin forzar, y con la
// rama siempre atada. La negativa de la guarda vuelve como *branch.RefusalError en el error.
func PublishChange(ctx context.Context, req sddgate.ChangePublishRequest) (sddgate.ChangePublishResult, error) {
	loc, err := workspace.Locate(req.CWD)
	if err != nil {
		return sddgate.ChangePublishResult{}, err
	}
	var notices []sddgate.GateNotice
	result, err := publishChangeAt(ctx, loc, publishScope{change: req.Change, branch: req.Branch}, func(text string) {
		notices = append(notices, sddgate.GateNotice{Source: "branch_guard", Text: text})
	})
	if err != nil {
		return sddgate.ChangePublishResult{Notices: notices}, err
	}
	// Los avisos de la publicación (H-152: la configuración que subió con el cambio) llegan al panel
	// como avisos de la compuerta.
	for _, warning := range result.Warnings {
		notices = append(notices, sddgate.GateNotice{Source: "publish", Text: warning.Message + "; " + warning.Continuation})
	}
	out := sddgate.ChangePublishResult{
		Status: string(result.Status), Remote: result.Remote, Branch: result.Branch,
		UncommittedDocs: result.UncommittedDocs, Resume: result.Resume, Notices: notices,
	}
	if result.Repository != nil {
		out.GitRoot = result.Repository.GitRoot
	}
	if result.Commit != nil {
		out.Commit = result.Commit.SHA
	}
	if result.Push != nil {
		out.PushedSHA = result.Push.SHA
	}
	if refusal := result.Refusal; refusal != nil {
		out.Refusal = &sddgate.ChangePublishRefusal{
			Code: string(refusal.Code), Label: refusal.Label, Message: refusal.Message,
			Continuation: refusal.Continuation, Details: refusal.Details,
		}
	}
	return out, nil
}

// publishChangeRoot es la carpeta del cambio sobre la que se aplica la guarda: la del planning
// home o, si ya se movió, la archivada. Falso si no existe ninguna: la publicación lo rechaza con
// su propia negativa tipada.
func publishChangeRoot(loc workspace.Location, change string) (string, bool) {
	changeRoot := filepath.Join(loc.PlanningHome, "changes", change)
	if isDirectory(changeRoot) {
		return changeRoot, true
	}
	return kickoff.ArchivedChangeRoot(loc.WorkspaceRoot, change)
}

// writePublishText escribe el resultado en texto, en castellano.
func writePublishText(stdout io.Writer, result sddpublish.Result) {
	subject := result.Change
	if result.Context == sddpublish.ContextArchive {
		subject = "el archivado de " + result.Change
	}
	target := ""
	if result.Branch != "" {
		target = fmt.Sprintf(" en %s/%s", result.Remote, result.Branch)
	}
	repository := ""
	if result.Repository != nil {
		repository = fmt.Sprintf(" (repositorio %s)", result.Repository.Name)
	}

	switch result.Status {
	case sddpublish.StatusRefused:
		_, _ = fmt.Fprintf(stdout, "Publicación de %s rechazada: %s (%s)\n", subject, result.Refusal.Label, result.Refusal.Code)
		_, _ = fmt.Fprintf(stdout, "  %s\n", result.Refusal.Message)
		_, _ = fmt.Fprintf(stdout, "  Continuación: %s\n", result.Refusal.Continuation)
		if result.Commit != nil {
			_, _ = fmt.Fprintf(stdout, "  El commit %s se conserva en local: %s (%d rutas)\n", publishShortSHA(result.Commit.SHA), result.Commit.Message, len(result.Commit.Paths))
		}
		return
	case sddpublish.StatusUpToDate:
		_, _ = fmt.Fprintf(stdout, "Publicación de %s%s%s: nada que publicar, la rama ya está al día.\n", subject, target, repository)
	default:
		_, _ = fmt.Fprintf(stdout, "Publicación de %s%s%s:\n", subject, target, repository)
		if result.Commit != nil {
			_, _ = fmt.Fprintf(stdout, "  Commit %s: %s (%d rutas)\n", publishShortSHA(result.Commit.SHA), result.Commit.Message, len(result.Commit.Paths))
		}
		for _, warning := range result.Warnings {
			_, _ = fmt.Fprintf(stdout, "  Aviso: %s (%s): %s\n", warning.Label, warning.Code, warning.Message)
			_, _ = fmt.Fprintf(stdout, "    %s\n", warning.Continuation)
		}
		if result.Push != nil {
			created := ""
			if result.Push.Created {
				created = " (rama creada)"
			}
			_, _ = fmt.Fprintf(stdout, "  Push: %s -> %s%s\n", result.Push.Refspec, result.Remote, created)
		}
		for _, included := range result.IncludedChanges {
			_, _ = fmt.Fprintf(stdout, "  Con el cambio %s (--include-change): commits %s\n", included.Change, strings.Join(included.Commits, ", "))
		}
	}
	_, _ = fmt.Fprintf(stdout, "Quien siga: `%s` y `%s`.\n", result.Resume[0], result.Resume[1])
}

func publishShortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// MarksPublisher es el publicador de marcas que el dashboard recibe por inyección (C-06-d,
// prov:WEB:3): el dashboard no ejecuta git ni importa sddpublish. Publica solo
// `pruebas-estado.yaml` con la publicación acotada de sddpublish y, ante `push_non_fast_forward`,
// su reproducción única con marks.Merge (prov:PUB:1, prov:PUB:2). Vive en este fichero para que el
// verbo siga siendo el único importador de sddpublish (RF-PUB-07).
type MarksPublisher struct {
	publisher *sddpublish.Publisher
}

// NewMarksPublisher crea el publicador con el puerto git real y el motor de ramas.
func NewMarksPublisher() *MarksPublisher {
	return &MarksPublisher{publisher: &sddpublish.Publisher{Git: sddpublish.NewGit(), Targets: engine.Default()}}
}

// MarksIdentity devuelve el autor `Nombre <email>` de la configuración git de dir o, si falta
// alguna parte, las claves de git que faltan.
func (*MarksPublisher) MarksIdentity(ctx context.Context, dir string) (string, []string) {
	identity := resolveActorIdentity(ctx, dir)
	if actor, ok := identity.Actor(); ok {
		return actor, nil
	}
	return "", identity.Missing()
}

// PublishMarks confirma y sube solo `pruebas-estado.yaml` del cambio. Toda negativa de la
// publicación viaja tipada en Refusal, con su código, etiqueta y continuación.
func (m *MarksPublisher) PublishMarks(ctx context.Context, req marks.MarksPublishRequest) marks.MarksPublishResult {
	result := m.publisher.Run(ctx, sddpublish.Request{
		CWD: req.CWD, Change: req.Change, Branch: req.Branch,
		Only: []string{marks.FileName}, Replay: marks.Merge,
	})
	return marksPublishResult(result)
}

// marksPublishResult traduce el resultado de la publicación acotada al que conoce el panel, con sus
// avisos (H-67) y su negativa tipada.
func marksPublishResult(result sddpublish.Result) marks.MarksPublishResult {
	out := marks.MarksPublishResult{
		Status: string(result.Status), Remote: result.Remote, Branch: result.Branch,
		Replayed: result.Replayed, UncommittedDocs: result.UncommittedDocs,
	}
	if result.Repository != nil {
		out.GitRoot = result.Repository.GitRoot
	}
	if result.Commit != nil {
		out.Commit = result.Commit.SHA
	}
	if result.Push != nil {
		out.PushedSHA = result.Push.SHA
	}
	for _, warning := range result.Warnings {
		out.Warnings = append(out.Warnings, marks.MarksPublishWarning{
			Code: string(warning.Code), Label: warning.Label, Message: warning.Message, Continuation: warning.Continuation,
		})
	}
	if refusal := result.Refusal; refusal != nil {
		out.Refusal = &marks.MarksPublishRefusal{
			Code: string(refusal.Code), Label: refusal.Label, Message: refusal.Message,
			Continuation: refusal.Continuation, Details: refusal.Details,
		}
	}
	return out
}
