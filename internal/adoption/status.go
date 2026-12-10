package adoption

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// StatusSchema identifica el formato de la salida `--json` de `axiom archive adopt status`.
const StatusSchema = "axiom.openspec-adoption-status/v1"

// Estados de una unidad del legado.
const (
	StateAdopted   = "adopted"
	StateDiscarded = "discarded"
	StatePending   = "pending"
)

// Status es el avance de la adopción: un informe por documento y los avisos. Lo pendiente es
// progreso, nunca un fallo (RF-ADP-08).
type Status struct {
	Schema    string           `json:"schema"`
	Documents []DocumentStatus `json:"documents"`
	Warnings  []string         `json:"warnings"`
}

// DocumentStatus cuenta las unidades de un documento del legado. Path va relativo al
// workspaceRoot y con `/`. Un documento que ya no existe (Exists false) lista solo las
// unidades que alguien reclama, sin título.
type DocumentStatus struct {
	Path      string       `json:"path"`
	Exists    bool         `json:"exists"`
	Adopted   int          `json:"adopted"`
	Discarded int          `json:"discarded"`
	Pending   int          `json:"pending"`
	Units     []UnitStatus `json:"units"`
}

// UnitStatus es el estado de una unidad: su ancla (vacía en un fichero entero), su título,
// quién la adopta o descarta y su estado.
type UnitStatus struct {
	Anchor    string         `json:"anchor"`
	Title     string         `json:"title"`
	State     string         `json:"state"`
	Adoptions []UnitAdoption `json:"adoptions,omitempty"`
	Discard   *UnitDiscard   `json:"discard,omitempty"`
}

// UnitAdoption es un requisito, o una entrada de un documento tipado (Document), que cita la unidad en un `Origen:`. Change va vacío si lo cita
// la spec viva.
type UnitAdoption struct {
	Change      string `json:"change,omitempty"`
	Capability  string `json:"capability"`
	Document    string `json:"document,omitempty"`
	Requirement string `json:"requirement"`
}

// UnitDiscard es el descarte de la unidad en el `## Descartado` de un cambio archivado.
type UnitDiscard struct {
	Change string `json:"change"`
	Reason string `json:"reason,omitempty"`
}

// StatusOptions son las entradas de la declaración del proyecto que lee AdoptionStatus.
type StatusOptions struct {
	// LegacySources es `sdd.legacy_sources`; ContextPaths, las rutas de technical_context que
	// el recorrido del legado no visita.
	LegacySources, ContextPaths []string
}

// AdoptionStatus cruza los documentos del legado con las unidades que los cambios archivados
// y la spec viva de planningHome reclaman (RF-ADP-08). Los documentos son los del recorrido
// de `sdd.legacy_sources`, los de los inventarios archivados y los que citan las
// reclamaciones. Las unidades son las del fichero actual: adoptada si la cita un `Origen:`
// archivado o de la spec viva, descartada si la descarta un archivado, pendiente en otro
// caso; un cambio activo no cuenta. Un ancla reclamada que ya no existe, un documento
// ausente, un fichero de más de 32 MiB, un error de `sdd.legacy_sources` y una ruta fuera del
// workspace son avisos, nunca fallos. Solo lee. La salida es ordenada y determinista.
func AdoptionStatus(root, planningHome string, opts StatusOptions) (Status, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return Status{}, fmt.Errorf("la ruta %q no es válida: %w", root, err)
	}
	realRoot, err := filepath.EvalSymlinks(absRoot)
	if err != nil {
		return Status{}, fmt.Errorf("no se puede resolver el directorio %s: %w", absRoot, err)
	}
	claims, err := ReadClaims(planningHome, ClaimOptions{})
	if err != nil {
		return Status{}, err
	}
	st := Status{Schema: StatusSchema, Documents: []DocumentStatus{}, Warnings: []string{}}
	warn := map[string]bool{}
	addWarning := func(format string, args ...any) {
		if w := fmt.Sprintf(format, args...); !warn[w] {
			warn[w] = true
			st.Warnings = append(st.Warnings, w)
		}
	}

	// reads: documento → ruta que se lee ("" si no se pudo resolver, con su estado en missing).
	reads := map[string]string{}
	if len(opts.LegacySources) > 0 {
		if err := walkLegacy(root, opts.LegacySources, opts.ContextPaths, func(f legacyFile) { reads[f.Rel] = f.Read }); err != nil {
			addWarning("%s: %v", LegacySourcesKey, err)
		}
	}
	candidates := map[string]bool{}
	for rel := range reads {
		candidates[rel] = true
	}
	for _, rel := range archivedInventoryPaths(planningHome, addWarning) {
		candidates[rel] = true
	}
	byUnit := map[string][]Claim{}
	for _, c := range claims {
		candidates[c.Path] = true
		key := statusUnitKey(c.Path, c.Anchor)
		byUnit[key] = append(byUnit[key], c)
	}

	paths := make([]string, 0, len(candidates))
	for rel := range candidates {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	for _, rel := range paths {
		read, ok := reads[rel]
		if !ok {
			switch loc := locateInside(absRoot, realRoot, rel); loc.state {
			case locOutside:
				addWarning("`%s` queda fuera del workspace (o sale de él por un enlace simbólico): se omite y no se lee", rel)
				continue
			case locFound:
				read, ok = loc.read, true
			}
		}
		doc := DocumentStatus{Path: rel, Exists: ok, Units: []UnitStatus{}}
		var units []Unit
		switch {
		case !ok:
			addWarning("`%s` ya no existe en el workspace: lista solo las unidades que otros cambios reclaman", rel)
			units = claimedUnits(rel, claims)
		default:
			units = readStatusUnits(rel, read, addWarning)
			known := map[string]bool{}
			for _, u := range units {
				known[u.Anchor] = true
			}
			for _, c := range claims {
				if c.Path == rel && c.Anchor != "" && !known[c.Anchor] {
					addWarning("`%s#%s` está reclamada por %s pero ya no existe en el documento actual (un encabezado renombrado o desplazado)", rel, c.Anchor, claimOwner(c))
				}
			}
			warnAnchorless(rel, units, claims, addWarning)
		}
		for _, u := range units {
			doc.Units = append(doc.Units, unitState(u, byUnit[statusUnitKey(rel, u.Anchor)]))
		}
		for _, u := range doc.Units {
			switch u.State {
			case StateAdopted:
				doc.Adopted++
			case StateDiscarded:
				doc.Discarded++
			default:
				doc.Pending++
			}
		}
		st.Documents = append(st.Documents, doc)
	}
	sort.Strings(st.Warnings)
	return st, nil
}

func statusUnitKey(rel, anchor string) string { return rel + "#" + anchor }

// claimOwner nombra a quien reclama: el cambio archivado o la spec viva.
func claimOwner(c Claim) string {
	if c.Change == "" {
		return "la spec viva"
	}
	return "el cambio archivado " + c.Change
}

// warnAnchorless avisa de cada reclamación sin ancla (`Origen: <doc>` o `- <doc>: <motivo>`)
// de un documento con secciones (H-127): sin ancla solo se reclama la unidad de fichero
// entero, que un documento con encabezados H1–H3 no tiene, así que sus secciones siguen
// pendientes aunque el documento parezca citado.
func warnAnchorless(rel string, units []Unit, claims []Claim, addWarning func(string, ...any)) {
	if len(units) == 0 || units[0].Anchor == "" {
		return
	}
	for _, c := range claims {
		if c.Path != rel || c.Anchor != "" {
			continue
		}
		how := "un `Origen:`"
		if c.Kind == ClaimDiscard {
			how = "un descarte"
		}
		addWarning("`%s` se cita sin ancla en %s de %s: sin ancla solo se reclama un fichero entero, y el documento tiene %d secciones (encabezados H1–H3) que siguen pendientes hasta que cada una se cite como `%s#<ancla>` en un `Origen:` o en `## Descartado`",
			rel, how, claimOwner(c), len(units), rel)
	}
}

// unitState calcula el estado de una unidad a partir de sus reclamaciones: adoptada si alguna
// es un `Origen:`, descartada si hay un descarte, pendiente en otro caso.
func unitState(u Unit, claimed []Claim) UnitStatus {
	out := UnitStatus{Anchor: u.Anchor, Title: u.Title, State: StatePending}
	for _, c := range claimed {
		switch c.Kind {
		case ClaimOrigin:
			out.Adoptions = append(out.Adoptions, UnitAdoption{Change: c.Change, Capability: c.Capability, Document: c.Document, Requirement: c.Requirement})
		case ClaimDiscard:
			if out.Discard == nil {
				out.Discard = &UnitDiscard{Change: c.Change, Reason: c.Reason}
			}
		}
	}
	switch {
	case len(out.Adoptions) > 0:
		out.State = StateAdopted
		out.Discard = nil
	case out.Discard != nil:
		out.State = StateDiscarded
	}
	return out
}

// claimedUnits son las unidades que las reclamaciones citan de un documento ausente, en el
// orden de las reclamaciones y sin título.
func claimedUnits(rel string, claims []Claim) []Unit {
	var units []Unit
	seen := map[string]bool{}
	for _, c := range claims {
		if c.Path == rel && !seen[c.Anchor] {
			seen[c.Anchor] = true
			units = append(units, Unit{Anchor: c.Anchor})
		}
	}
	return units
}

// readStatusUnits devuelve las unidades del fichero actual: una de fichero entero para un
// binario, las de Units para el resto. Un fichero ilegible o de más de 32 MiB avisa y no
// aporta unidades.
func readStatusUnits(rel, read string, addWarning func(string, ...any)) []Unit {
	name := path.Base(rel)
	if _, binary := candidateKind(name); binary {
		return []Unit{{Anchor: "", Title: name, Line: 1}}
	}
	stat, err := os.Stat(read)
	if err != nil {
		addWarning("`%s` no se pudo leer (%v) y no se cuentan sus unidades", rel, err)
		return nil
	}
	if stat.Size() > maxSourceFileSize {
		addWarning("`%s` supera 32 MiB y no se lee: no se cuentan sus unidades; divídelo en documentos menores", rel)
		return nil
	}
	data, err := os.ReadFile(read)
	if err != nil {
		addWarning("`%s` no se pudo leer (%v) y no se cuentan sus unidades", rel, err)
		return nil
	}
	return Units(string(data), name)
}

// archivedInventoryPaths devuelve las rutas de los orígenes de los inventarios de los cambios
// archivados. Un inventario ilegible es un aviso: la reclamación sigue contando por sus
// `Origen:` y descartes.
func archivedInventoryPaths(planningHome string, addWarning func(string, ...any)) []string {
	archiveDir := filepath.Join(planningHome, "changes", "archive")
	entries, err := readDirIfExists(archiveDir)
	if err != nil {
		addWarning("%v", err)
		return nil
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() || archivedChangeName.FindStringSubmatch(entry.Name()) == nil {
			continue
		}
		inv, err := ReadInventory(filepath.Join(archiveDir, entry.Name()))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			addWarning("%v", err)
			continue
		}
		for _, src := range inv.Sources {
			paths = append(paths, normalizeClaimPath(src.Path))
		}
	}
	return paths
}

// Resultado de locateInside.
const (
	locFound = iota
	locMissing
	locOutside
)

type located struct {
	state int
	read  string
}

// locateInside resuelve un documento citado por un inventario o un `Origen:` sin salir del
// workspace: una ruta absoluta o con `..` que sale, o un enlace simbólico cuyo destino queda
// fuera, es locOutside y nunca se lee; una ruta inexistente o que no es un fichero regular
// es locMissing.
func locateInside(absRoot, realRoot, rel string) located {
	if rel == ".." || strings.HasPrefix(rel, "../") || path.IsAbs(rel) || filepath.IsAbs(filepath.FromSlash(rel)) || filepath.VolumeName(filepath.FromSlash(rel)) != "" {
		return located{state: locOutside}
	}
	full := filepath.Join(absRoot, filepath.FromSlash(rel))
	if _, err := filepath.EvalSymlinks(full); err != nil {
		return located{state: locMissing}
	}
	target, ok := ResolveInside(realRoot, full)
	if !ok {
		return located{state: locOutside}
	}
	if stat, err := os.Stat(target); err != nil || !stat.Mode().IsRegular() {
		return located{state: locMissing}
	}
	return located{state: locFound, read: target}
}
