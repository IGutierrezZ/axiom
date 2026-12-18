package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/livespec"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// specIDsSchema es el esquema del informe JSON de `axiom archive check-ids`.
const specIDsSchema = "axiom.spec-ids/v1"

// specIDsReport es el informe de `axiom archive check-ids`: los identificadores de requisito
// repetidos en la spec viva, con los ficheros donde aparece cada uno.
type specIDsReport struct {
	Schema       string             `json:"schema"`
	PlanningHome string             `json:"planningHome"`
	OK           bool               `json:"ok"`
	Duplicates   []specIDsDuplicate `json:"duplicates"`
}

// specIDsDuplicate es un identificador que aparece más de una vez. Files lleva una entrada por
// aparición, de modo que un mismo fichero figura dos veces si repite el identificador.
type specIDsDuplicate struct {
	ID    string   `json:"id"`
	Files []string `json:"files"`
}

// RunArchiveCheckIDs es el punto de entrada de `axiom archive check-ids`. Solo lee: recorre
// <planning home>/specs/*/spec.md con el patrón de identificadores del proyecto y falla si un
// identificador de requisito aparece más de una vez. Detecta el duplicado que dejan dos ramas
// que integran a la vez y que git fusiona sin conflicto, para que falle en la PR.
func RunArchiveCheckIDs(args []string, stdout io.Writer) error {
	if hasGovernanceHelpFlag(args) {
		return renderArchiveCheckIDsHelp(stdout)
	}
	flags := flag.NewFlagSet("archive check-ids", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("path", ".", "")
	flags.StringVar(path, "cwd", ".", "")
	asJSON := flags.Bool("json", false, "")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("archive check-ids: %w; ejecuta `axiom archive check-ids --help`", err)
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("archive check-ids: argumento inesperado %q; ejecuta `axiom archive check-ids --help`", flags.Arg(0))
	}

	loc, err := workspace.Locate(*path)
	if err != nil {
		return err
	}
	pattern, err := projectIDPattern("archive check-ids", loc)
	if err != nil {
		return err
	}
	registry, err := livespec.LoadRegistry(loc.PlanningHome, livespec.RegistryOptions{SpecsOnly: true, Pattern: pattern})
	if err != nil {
		return fmt.Errorf("archive check-ids: %w; comprueba los permisos de %s y vuelve a ejecutar `axiom archive check-ids`", err, filepath.Join(loc.PlanningHome, "specs"))
	}

	report := specIDsReport{Schema: specIDsSchema, PlanningHome: loc.PlanningHome, Duplicates: []specIDsDuplicate{}}
	for _, d := range livespec.SpecDuplicates(registry) {
		entry := specIDsDuplicate{ID: d.ID}
		for _, capability := range d.Capabilities {
			entry.Files = append(entry.Files, specFileOf(loc, capability))
		}
		report.Duplicates = append(report.Duplicates, entry)
	}
	report.OK = len(report.Duplicates) == 0

	if *asJSON {
		if err := encodeJSON(stdout, report); err != nil {
			return err
		}
	} else if report.OK {
		if _, err := fmt.Fprintf(stdout, "Sin identificadores de requisito duplicados en %s.\n", archiveDisplayPath(loc.Master, filepath.Join(loc.PlanningHome, "specs"))); err != nil {
			return err
		}
	}
	if report.OK {
		return nil
	}
	lines := make([]string, 0, len(report.Duplicates))
	for _, d := range report.Duplicates {
		lines = append(lines, fmt.Sprintf("  %s aparece %d veces: %s", d.ID, len(d.Files), strings.Join(d.Files, ", ")))
	}
	return fmt.Errorf("archive check-ids: %d identificadores de requisito duplicados en la spec viva:\n%s\nrenumera cada repetición con el siguiente número libre de su serie, o restaura la spec desde la base y vuelve a integrar, y ejecuta de nuevo `axiom archive check-ids`",
		len(report.Duplicates), strings.Join(lines, "\n"))
}

// specFileOf devuelve la spec viva de una capacidad relativa a la raíz del workspace y con
// barras, o la ruta absoluta si no cuelga de ella.
func specFileOf(loc workspace.Location, capability string) string {
	return archiveDisplayPath(loc.WorkspaceRoot, filepath.Join(loc.PlanningHome, "specs", capability, "spec.md"))
}

func archiveDisplayPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return path
}

func renderArchiveCheckIDsHelp(stdout io.Writer) error {
	lines := []string{
		"Uso: axiom archive check-ids [--path <ruta>] [--json]",
		"  Comprueba que ningún identificador de requisito se repite en la spec viva (openspec/specs/*/spec.md), con el patrón de identificadores del proyecto.",
		"  Solo lee. Sale con código distinto de cero y nombra cada identificador repetido y sus ficheros; pensada para la CI de cada PR,",
		"  donde detecta el duplicado que dejan dos ramas que integran a la vez y que git fusiona sin conflicto.",
		"  --path <ruta>  Directorio desde el que resolver el workspace (por defecto, el directorio actual). --cwd es un alias.",
		"  --json         Emite el informe " + specIDsSchema + " (ok y duplicates con id y files).",
	}
	_, err := io.WriteString(stdout, strings.Join(lines, "\n")+"\n")
	return err
}
