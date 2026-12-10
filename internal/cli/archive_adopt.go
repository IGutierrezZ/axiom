package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/adoption/adoptcheck"
	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// RunArchiveAdopt es el punto de entrada de la CLI de `axiom archive adopt <scan|check|status>`
// (RF-ADP-01 a RF-ADP-06 y RF-ADP-08). Es un adaptador fino: resuelve el workspaceRoot con
// workspace.Locate (en multirepo, el repositorio de specs, RF-ADP-06) y entrega todo a
// el paquete adoption, que es dueño de cada decisión.
//
// `scan` inventaría los orígenes de requisitos previos y solo escribe con `--change`, y
// entonces únicamente <cambio>/adoption-inventory.yaml, tras consultar la guarda A en el
// contexto ordinario (RF-BRA-20). `check` verifica el cambio de adopción sin escribir ni
// registrar ninguna decisión de compuerta (RF-ADP-05). `status` informa, de solo lectura, el
// avance de la adopción por documento del legado (RF-ADP-08).
func RunArchiveAdopt(args []string, stdout io.Writer) error {
	if hasGovernanceHelpFlag(args) {
		return renderArchiveAdoptHelp(stdout)
	}
	if len(args) == 0 {
		return errors.New("archive adopt requiere un subcomando: scan, check o status; ejecuta `axiom archive adopt --help`")
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "scan":
		return runArchiveAdoptScan(rest, stdout)
	case "check":
		return runArchiveAdoptCheck(rest, stdout)
	case "status":
		return runArchiveAdoptStatus(rest, stdout)
	default:
		return fmt.Errorf("subcomando %q no reconocido para archive adopt; opciones: scan, check, status; ejecuta `axiom archive adopt --help`", sub)
	}
}

func renderArchiveAdoptHelp(stdout io.Writer) error {
	lines := []string{
		"Uso: axiom archive adopt <scan|check|status> [argumentos]",
		"  scan  [--path <ruta>] [--source <documento|carpeta|documento#ancla>]... [--exclude <ruta>]... [--no-default-excludes] [--change <cambio>] [--json]",
		"        Inventaría los orígenes de requisitos previos (ficheros .md, .markdown, .txt, .docx, .xlsx y .pdf fuera de openspec/), sus unidades",
		"        (encabezados H1–H3 con su ancla), los identificadores ajenos (RF-120…) y los candidatos a technical_context,",
		"        y propone el patrón de identificadores (sdd.id_pattern) como lista, una plantilla por esquema, sin escribir axiom.yaml. Solo lee, es determinista y no exige openspec/.",
		"        Propone además un tipo de destino por unidad (`kind`: requisito, glosario, modelo-datos, flujos, interfaz, integraciones o seguridad) según su título, el nombre",
		"        del fichero y sus identificadores; es solo una propuesta y `check` no la impone.",
		"        Con --change escribe únicamente <cambio>/adoption-inventory.yaml, solo en la rama del cambio; sin orígenes informa y sale con 0.",
		"        Adopción por áreas: --source (repetible, relativo al workspaceRoot) limita el inventario a ese documento o carpeta y lo guarda",
		"        como alcance; `check` solo exige entonces la cobertura de ese origen. `documento#ancla` lo acota a una sección: desde ese encabezado",
		"        hasta el siguiente de nivel igual o superior, subsecciones incluidas (un ancla inexistente se rechaza y lista las válidas; el documento",
		"        entero absorbe sus anclas), y la vigencia del inventario se mide por sección. Un documento nombrado es siempre un origen (hasta 32 MiB);",
		"        al recorrer carpetas, un fichero de más de 2 MiB solo se avisa. Por defecto no recorre context/, reports/, informes/, plans/,",
		"        planes/, adr/, adrs/, decisions/ ni las rutas de technical_context; --no-default-excludes las recorre y --exclude añade rutas.",
		"        Más de 2000 ficheros candidatos es un error que no escribe nada: acota con --source o --exclude.",
		"  check --change <cambio> [--path <ruta>] [--json]",
		fmt.Sprintf("        Verifica el cambio de adopción sin escribir ni registrar compuertas: solo ADDED; en cada título, un identificador del patrón declarado (sdd.id_pattern; sin declaración, (%s)) o un provisional (%s);",
			reqid.Default().Compact(), reqid.ProvisionalText("<clave>", "<ordinal>")),
		"        únicos por serie y número, con el ID del cliente conservado (origin_id) y el patrón declarado (pattern_undeclared); escenarios; Origen: que resuelven",
		"        y cobertura del inventario (cada unidad migrada con Origen: o descartada con motivo en `## Descartado` de adoption.md); con un inventario de `scan --source`,",
		"        solo la de ese alcance, y un Origen: fuera del inventario es un fallo `origin`. Una unidad del alcance que otro cambio (activo o archivado) ya cita",
		"        en un Origen: o descarta en su adoption.md, o que la spec viva cita, es un fallo `unit_already_adopted` (el propio cambio se excluye y el inventario",
		"        de otro cambio no reclama nada): acota el alcance a lo pendiente con `scan --source <documento>#<ancla>`. Con un alcance `documento#ancla`, la vigencia del inventario",
		"        se mide por sección (editar otra sección del documento no lo desactualiza; un ancla desaparecida es `inventory_stale`) y un Origen: a otra sección",
		"        del mismo documento, fuera del alcance, es un fallo `origin`. Lista todos los fallos y sale con 1 si hay alguno.",
		"        Documentos tipados: con `sdd.spec_documents` declarado, el cambio puede adoptar secciones del legado como entradas de specs/<capacidad>/<tipo>.md (glosario,",
		"        modelo-datos, flujos, interfaz, integraciones, seguridad), solo con `## ADDED Entries`: cada `### <Título>` lleva su `Origen: <ruta>#<ancla>` y no exige identificador",
		"        ni escenarios; un tipo no activado, un `## MODIFIED Entries` o un título repetido o ya integrado en la spec viva es un fallo, y una unidad que solo migra a entradas no exige sdd.id_pattern.",
		"        La fidelidad semántica de la migración la aprueba un humano en la compuerta `spec`; esta orden no la juzga.",
		"  status [--path <ruta>] [--json]",
		"        Informa el avance de la adopción por documento del legado (los de sdd.legacy_sources y los que citan los inventarios y los Origen: de los cambios archivados):",
		"        cuántas unidades están adoptadas (con su cambio y requisito o entrada de documento tipado), descartadas o pendientes. Solo lee, no escribe nada y sale con 0 aunque haya pendientes: lo",
		"        pendiente es progreso (lo que un cambio activo aún adopta cuenta como pendiente). Un ancla reclamada que ya no existe, un documento ausente o uno de más de 32 MiB",
		"        son avisos. No acepta --change, --source ni --exclude. Con --json emite `axiom.openspec-adoption-status/v1`.",
		"  --path <ruta>  Directorio desde el que resolver el workspaceRoot (por defecto, el directorio actual). --cwd es un alias.",
		"  --json         Emite el informe en JSON.",
		"  En multirepo opera sobre el repositorio de especificaciones; en monorepo-embedded, sobre el repositorio actual.",
	}
	_, err := io.WriteString(stdout, strings.Join(lines, "\n")+"\n")
	return err
}

type adoptArgs struct {
	path   string
	change string
	asJSON bool
	// Solo de `scan`: el alcance y las exclusiones del escaneo.
	sources           []string
	excludes          []string
	noDefaultExcludes bool
}

func adoptCommandLine(verb string) string {
	switch verb {
	case "check":
		return "axiom archive adopt check --change <cambio> --path <ruta>"
	case "status":
		return "axiom archive adopt status --path <ruta>"
	}
	return "axiom archive adopt scan --path <ruta> [--change <cambio>]"
}

func parseAdoptArgs(verb string, args []string) (adoptArgs, error) {
	flags := flag.NewFlagSet("archive adopt "+verb, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	path := flags.String("path", "", "Directorio desde el que resolver el workspaceRoot (por defecto, el directorio actual)")
	cwd := flags.String("cwd", "", "Alias de --path")
	// `status` no registra --change: informa el proyecto entero, sin un cambio.
	change := new(string)
	if verb != "status" {
		change = flags.String("change", "", "Nombre del cambio de adopción")
	}
	asJSON := flags.Bool("json", false, "Emite el informe en JSON")
	var sources, excludes branchRepeatedFlag
	noDefaultExcludes := new(bool)
	if verb == "scan" {
		flags.Var(&sources, "source", "Documento o carpeta, relativo al workspaceRoot, al que se limita el inventario (repetible)")
		flags.Var(&excludes, "exclude", "Ruta, relativa al workspaceRoot, que no se recorre (repetible)")
		noDefaultExcludes = flags.Bool("no-default-excludes", false, "Recorre también context/, informes, planes, ADR y las rutas de technical_context")
	}
	if err := flags.Parse(args); err != nil {
		return adoptArgs{}, fmt.Errorf("archive adopt %s: %w; ejecuta `axiom archive adopt --help`", verb, err)
	}
	if flags.NArg() != 0 {
		return adoptArgs{}, fmt.Errorf("archive adopt %s: argumento inesperado %q; ejecuta `%s` sin argumentos posicionales", verb, flags.Arg(0), adoptCommandLine(verb))
	}
	if verb == "check" && strings.TrimSpace(*change) == "" {
		return adoptArgs{}, fmt.Errorf("archive adopt check requiere --change <cambio>; ejecuta `%s` (`axiom sdd status` lista los cambios activos)", adoptCommandLine(verb))
	}
	if *change != "" {
		if trimmed := strings.TrimSpace(*change); trimmed != *change || *change == "." || *change == ".." || strings.ContainsAny(*change, `/\:`) {
			return adoptArgs{}, fmt.Errorf("archive adopt %s: --change %q no es un nombre de cambio válido (sin rutas ni separadores); indica el nombre de la carpeta de <planning home>/changes y vuelve a ejecutar `%s`", verb, *change, adoptCommandLine(verb))
		}
	}
	parsed := adoptArgs{path: *path, change: *change, asJSON: *asJSON, sources: sources, excludes: excludes, noDefaultExcludes: *noDefaultExcludes}
	switch {
	case *path != "" && *cwd != "" && !sameContextPath(*path, *cwd):
		return adoptArgs{}, fmt.Errorf("archive adopt %s: --path (%s) y --cwd (%s) apuntan a rutas distintas; --cwd es un alias de --path: usa solo --path en `%s`", verb, *path, *cwd, adoptCommandLine(verb))
	case *path == "":
		parsed.path = *cwd
	}
	return parsed, nil
}

// locateAdopt resuelve el workspaceRoot. No exige openspec/ ni axiom.yaml: sin marcador,
// el directorio de partida es la raíz.
func locateAdopt(verb string, parsed adoptArgs) (workspace.Location, error) {
	start := parsed.path
	if strings.TrimSpace(start) == "" {
		start = "."
	}
	loc, err := workspace.Locate(start)
	if err != nil {
		return workspace.Location{}, fmt.Errorf("archive adopt %s: %w; vuelve a ejecutar `%s`", verb, err, adoptCommandLine(verb))
	}
	return loc, nil
}

// adoptScanReport es la salida JSON de `scan`: el inventario y, con --change, el fichero
// escrito.
type adoptScanReport struct {
	adoption.Inventory
	Written string `json:"written,omitempty"`
	// DeclaredIDPattern es el `sdd.id_pattern` de axiom.yaml frente a la propuesta; solo se
	// informa si el proyecto lo declara. DeclaredIDPatternError dice por qué no se puede leer.
	// Ninguno de los dos entra en el inventario escrito (RF-ADP-01).
	DeclaredIDPattern      *adoptDeclaredPattern `json:"declared_id_pattern,omitempty"`
	DeclaredIDPatternError string                `json:"declared_id_pattern_error,omitempty"`
}

// adoptDeclaredPattern compara el patrón declarado con la propuesta del escaneo.
type adoptDeclaredPattern struct {
	// Template es la plantilla canónica; Templates, todas las de la lista, la canónica primero.
	Template        string   `json:"template"`
	Templates       []string `json:"templates"`
	MatchesProposal bool     `json:"matches_proposal"`
	Uncovered       []string `json:"uncovered"`
}

// declaredPatternReport lee el patrón declarado de loc solo para el informe: un patrón
// ilegible no hace que `scan` se niegue, porque su inventario no depende de él.
func declaredPatternReport(loc workspace.Location, inv adoption.Inventory) (*adoptDeclaredPattern, string) {
	pattern, err := loc.Declarations.IDPattern()
	if err != nil {
		root := loc.Master
		if root == "" {
			root = loc.WorkspaceRoot
		}
		return nil, fmt.Sprintf("%v; ejecuta `axiom workspace validate --path %s` y corrígelo", err, pathquote.Quote(root))
	}
	if loc.Declarations.SDD == nil || loc.Declarations.SDD.IDPattern == nil {
		return nil, ""
	}
	declared := &adoptDeclaredPattern{
		Template:        pattern.Template(),
		Templates:       pattern.Templates(),
		MatchesProposal: proposalDeclared(inv.ProposedIDPattern, pattern.Templates()),
		Uncovered:       []string{},
	}
	for _, src := range inv.Sources {
		for _, u := range src.Units {
			for _, id := range adoption.IdentityIDs(u) {
				if !pattern.Valid(id) {
					declared.Uncovered = append(declared.Uncovered, id)
				}
			}
		}
	}
	return declared, ""
}

func runArchiveAdoptScan(args []string, stdout io.Writer) error {
	parsed, err := parseAdoptArgs("scan", args)
	if err != nil {
		return err
	}
	loc, err := locateAdopt("scan", parsed)
	if err != nil {
		return err
	}
	inv, err := adoption.Scan(loc.WorkspaceRoot, adoption.ScanOptions{
		Sources:           parsed.sources,
		Exclude:           parsed.excludes,
		ContextPaths:      technicalContextPaths(loc.Declarations.TechnicalContext),
		NoDefaultExcludes: parsed.noDefaultExcludes,
	})
	var limit *adoption.LimitError
	switch {
	case errors.As(err, &limit):
		return fmt.Errorf("archive adopt scan: %w; no se ha escrito nada; vuelve a ejecutar `axiom archive adopt scan --path %s --source <documento|carpeta>%s`", err, pathquote.Quote(loc.WorkspaceRoot), adoptChangeFlag(parsed.change))
	case err != nil:
		return fmt.Errorf("archive adopt scan: %w; comprueba la ruta y vuelve a ejecutar `axiom archive adopt scan --path %s`", err, pathquote.Quote(loc.WorkspaceRoot))
	}

	written := ""
	if parsed.change != "" && len(inv.Sources) > 0 {
		changeRoot := filepath.Join(loc.PlanningHome, "changes", parsed.change)
		if err := guardChangeWriter(changeRoot, parsed.change, "archive adopt scan", branch.ContextOrdinary); err != nil {
			return err
		}
		data, err := inv.Marshal()
		if err != nil {
			return fmt.Errorf("archive adopt scan: %w; no se ha escrito nada; vuelve a ejecutar `axiom archive adopt scan --path %s%s --change %s`", err, pathquote.Quote(loc.WorkspaceRoot), adoption.SourceFlags(inv.Scope), pathquote.ShellWord(parsed.change))
		}
		target := filepath.Join(changeRoot, adoption.InventoryFileName)
		if err := writeFileAtomic(target, data); err != nil {
			return fmt.Errorf("archive adopt scan: %w; comprueba los permisos y vuelve a ejecutar `axiom archive adopt scan --path %s%s --change %s`", err, pathquote.Quote(loc.WorkspaceRoot), adoption.SourceFlags(inv.Scope), pathquote.ShellWord(parsed.change))
		}
		written = target
	}

	report := adoptScanReport{Inventory: inv, Written: written}
	report.DeclaredIDPattern, report.DeclaredIDPatternError = declaredPatternReport(loc, inv)
	if parsed.asJSON {
		return encodeJSON(stdout, report)
	}
	_, err = io.WriteString(stdout, adoptScanText(loc.WorkspaceRoot, report, parsed.change))
	return err
}

// writeFileAtomic escribe data en target creando la carpeta si falta, con un temporal en
// la misma carpeta y un renombrado: nunca deja un inventario a medias.
func writeFileAtomic(target string, data []byte) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("no se puede crear %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".adoption-inventory-*.tmp")
	if err != nil {
		return fmt.Errorf("no se puede escribir en %s: %w", dir, err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("no se puede escribir %s: %w", target, err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("no se puede escribir %s: %w", target, err)
	}
	if err := os.Rename(tmpName, target); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("no se puede escribir %s: %w", target, err)
	}
	return nil
}

// adoptPatternBlock es el bloque de texto del patrón propuesto y del declarado (D8).
func adoptPatternBlock(b *strings.Builder, report adoptScanReport) {
	if proposal := report.ProposedIDPattern; proposal != nil {
		b.WriteString("\nPatrón de identificadores propuesto (sdd.id_pattern; axiom.yaml no se modifica):\n")
		switch {
		case len(proposal.Templates) > 1:
			fmt.Fprintf(b, "  plantillas: %s\n", strings.Join(proposal.Templates, ", "))
		case proposal.Template != "":
			fmt.Fprintf(b, "  plantilla: %s\n", proposal.Template)
		}
		parts := []string{fmt.Sprintf("%d identificador(es)", proposal.IDs)}
		for _, e := range proposal.Evidence {
			switch {
			case e.Dimension == "prefix":
				parts = append(parts, fmt.Sprintf("prefijo %s ×%d", e.Value, e.Count))
			case e.Dimension == "separator":
				parts = append(parts, fmt.Sprintf("separador «%s» ×%d", e.Value, e.Count))
			case e.Dimension == "domain" && e.Value == "":
				parts = append(parts, fmt.Sprintf("sin dominio ×%d", e.Count))
			case e.Dimension == "domain":
				parts = append(parts, fmt.Sprintf("dominio %s ×%d", e.Value, e.Count))
			default:
				parts = append(parts, fmt.Sprintf("ancho %s ×%d", e.Value, e.Count))
			}
		}
		fmt.Fprintf(b, "  evidencia: %s\n", strings.Join(parts, " · "))
		if proposal.Template != "" {
			value := fmt.Sprintf("%q", proposal.Template)
			if len(proposal.Templates) > 1 {
				quoted := make([]string, len(proposal.Templates))
				for i, template := range proposal.Templates {
					quoted[i] = fmt.Sprintf("%q", template)
				}
				value = "[" + strings.Join(quoted, ", ") + "]"
			}
			fmt.Fprintf(b, "  para declararlo, la persona copia en axiom.yaml (en una lista la primera es la canónica de los identificadores nuevos):\n    sdd:\n      id_pattern: %s\n", value)
		} else {
			b.WriteString("  sin plantilla: normaliza a mano los identificadores del origen; Axiom no los reescribe\n")
		}
		if len(proposal.Conflicts) == 0 {
			b.WriteString("  conflictos: ninguno\n")
		} else {
			b.WriteString("  conflictos:\n")
			for _, c := range proposal.Conflicts {
				fmt.Fprintf(b, "    - [%s] %s\n", c.Code, c.Detail)
			}
		}
	}
	if declared := report.DeclaredIDPattern; declared != nil {
		state := "difiere de la propuesta"
		switch {
		case len(declared.Uncovered) > 0:
			state = fmt.Sprintf("no reconoce %d identificador(es): %s", len(declared.Uncovered), strings.Join(declared.Uncovered, ", "))
		case declared.MatchesProposal:
			state = "coincide con la propuesta"
		}
		fmt.Fprintf(b, "Patrón declarado en axiom.yaml: %s (%s)\n", strings.Join(declared.Templates, ", "), state)
	}
	if report.DeclaredIDPatternError != "" {
		fmt.Fprintf(b, "Patrón declarado en axiom.yaml: no accesible (%s)\n", report.DeclaredIDPatternError)
	}
}

func adoptScanText(root string, report adoptScanReport, change string) string {
	inv, written := report.Inventory, report.Written
	var b strings.Builder
	fmt.Fprintf(&b, "Inventario de adopción de %s\n", root)
	if len(inv.Scope) > 0 {
		fmt.Fprintf(&b, "Alcance: %s (adopción por áreas: `adopt check` solo exige la cobertura de este alcance)\n", strings.Join(inv.Scope, ", "))
	}
	if len(inv.Sources) == 0 {
		b.WriteString("\nNo hay orígenes candidatos de requisitos fuera de openspec/: no hay nada que migrar.\n")
	} else {
		fmt.Fprintf(&b, "\nOrígenes (%d):\n", len(inv.Sources))
		for _, src := range inv.Sources {
			fmt.Fprintf(&b, "  - %s (%s, %d unidad(es))\n", src.Path, src.Kind, len(src.Units))
			for _, unit := range src.Units {
				ref := "(fichero entero)"
				if unit.Anchor != "" {
					ref = "#" + unit.Anchor
				}
				fmt.Fprintf(&b, "      %s  %s", ref, unit.Title)
				if len(unit.ForeignIDs) > 0 {
					fmt.Fprintf(&b, "  [%s]", strings.Join(unit.ForeignIDs, ", "))
				}
				if unit.Kind != "" {
					fmt.Fprintf(&b, "  (tipo propuesto: %s)", unit.Kind)
				}
				b.WriteString("\n")
			}
		}
	}
	if len(inv.ContextCandidates) > 0 {
		b.WriteString("\nCandidatos a technical_context (propuestos; axiom.yaml no se modifica):\n")
		for _, c := range inv.ContextCandidates {
			fmt.Fprintf(&b, "  - %s → %s (%s)\n", c.Path, c.Mode, c.Reason)
		}
	}
	adoptPatternBlock(&b, report)
	if len(inv.Warnings) > 0 {
		b.WriteString("\nAvisos:\n")
		for _, w := range inv.Warnings {
			fmt.Fprintf(&b, "  - %s\n", w)
		}
	}
	switch {
	case written != "":
		fmt.Fprintf(&b, "\nInventario escrito: %s\n", written)
		fmt.Fprintf(&b, "Siguiente paso: redacta la delta de adopción y comprueba el cambio con `axiom archive adopt check --path %s --change %s`\n", pathquote.Quote(root), pathquote.ShellWord(change))
		fmt.Fprintf(&b, "Si un origen cambia, regenera el inventario con `axiom archive adopt scan --path %s%s --change %s`\n", pathquote.Quote(root), adoption.SourceFlags(inv.Scope), pathquote.ShellWord(change))
	case change != "":
		b.WriteString("\nNo se ha escrito ningún fichero: sin orígenes no hay inventario que guardar.\n")
	case len(inv.Sources) > 0:
		fmt.Fprintf(&b, "\nNo se ha escrito ningún fichero. Para guardar el inventario en un cambio: `axiom archive adopt scan --path %s%s --change <cambio>`\n", pathquote.Quote(root), adoption.SourceFlags(inv.Scope))
		if len(inv.Scope) == 0 {
			b.WriteString("Con muchos orígenes, adopta por áreas: un cambio por documento o carpeta con `--source <documento|carpeta>`.\n")
		}
	}
	return b.String()
}

func runArchiveAdoptCheck(args []string, stdout io.Writer) error {
	parsed, err := parseAdoptArgs("check", args)
	if err != nil {
		return err
	}
	loc, err := locateAdopt("check", parsed)
	if err != nil {
		return err
	}
	pattern, err := projectIDPattern("archive adopt check", loc)
	if err != nil {
		return err
	}
	report, err := adoptcheck.Check(loc, parsed.change, pattern)
	if err != nil {
		return fmt.Errorf("archive adopt check: %w; vuelve a ejecutar `axiom archive adopt check --path %s --change %s`", err, pathquote.Quote(loc.WorkspaceRoot), pathquote.ShellWord(parsed.change))
	}
	if parsed.asJSON {
		if err := encodeJSON(stdout, report); err != nil {
			return err
		}
	} else if _, err := io.WriteString(stdout, adoptCheckText(report)); err != nil {
		return err
	}
	if report.Passed {
		return nil
	}
	return fmt.Errorf("archive adopt check: el cambio %q no supera la verificación (%d fallo(s), listados en el informe); corrígelos y vuelve a ejecutar `axiom archive adopt check --path %s --change %s`",
		parsed.change, len(report.Failures), pathquote.Quote(loc.WorkspaceRoot), pathquote.ShellWord(parsed.change))
}

func adoptCheckText(report adoptcheck.CheckReport) string {
	var b strings.Builder
	origin := "por defecto"
	if report.IDPatternDeclared {
		origin = "declarado en axiom.yaml"
	}
	fmt.Fprintf(&b, "Patrón de identificadores: %s (%s)\n", report.IDPattern, origin)
	if len(report.Scope) > 0 {
		fmt.Fprintf(&b, "Alcance: %s (la cobertura solo se exige dentro de este alcance del inventario)\n", strings.Join(report.Scope, ", "))
	}
	if report.Passed {
		fmt.Fprintf(&b, "Verificación de la adopción del cambio %s: superada\n", report.Change)
		b.WriteString("Un humano debe aprobar en la compuerta `spec` la fidelidad de la migración; esta verificación solo comprueba forma y cobertura.\n")
		return b.String()
	}
	fmt.Fprintf(&b, "Verificación de la adopción del cambio %s: no superada (%d fallo(s))\n\nFallos:\n", report.Change, len(report.Failures))
	for _, f := range report.Failures {
		fmt.Fprintf(&b, "  - [%s] %s: %s\n", f.Rule, f.Subject, f.Detail)
	}
	return b.String()
}

// adoptChangeFlag devuelve ` --change <cambio>` para una continuación, o "" sin cambio.
func adoptChangeFlag(change string) string {
	if change == "" {
		return ""
	}
	return " --change " + pathquote.ShellWord(change)
}

// technicalContextPaths devuelve las rutas declaradas en technical_context (sus `paths` y
// su `entry`), que `scan` no recorre por defecto: son contexto, no requisitos.
func technicalContextPaths(ctx *workspace.TechnicalContextConfig) []string {
	if ctx == nil {
		return nil
	}
	var paths []string
	for _, mode := range []*workspace.ContextMode{ctx.Maintained, ctx.Reference} {
		if mode == nil {
			continue
		}
		paths = append(paths, mode.Paths...)
		if mode.Entry != "" {
			paths = append(paths, mode.Entry)
		}
	}
	return paths
}

// proposalDeclared dice si todas las plantillas propuestas por el escaneo están en la lista
// declarada; sin plantillas propuestas no hay coincidencia.
func proposalDeclared(proposal *adoption.PatternProposal, declared []string) bool {
	if proposal == nil || len(proposal.Templates) == 0 {
		return false
	}
	for _, template := range proposal.Templates {
		if !slices.Contains(declared, template) {
			return false
		}
	}
	return true
}
