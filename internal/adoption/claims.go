package adoption

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Tipos de reclamación: una unidad se reclama con un `Origen:` de una delta o de la spec
// viva, o con una viñeta de `## Descartado` de adoption.md.
const (
	ClaimOrigin  = "origin"
	ClaimDiscard = "discard"
)

// Claim es una unidad de un documento de origen (`<ruta>#<ancla>`) que un cambio, o la spec
// viva, da por cubierta. «Cubre» se lee de forma literal: el inventario de un cambio nunca
// reclama nada.
type Claim struct {
	Path, Anchor string // normalizados, con `/`
	Kind         string // ClaimOrigin | ClaimDiscard
	Change       string // "" si sale de la spec viva
	Archived     bool
	Capability   string
	// Document es el tipo del documento tipado (`glosario`…) cuya entrada reclama la unidad;
	// "" en un requisito de spec.md y en un descarte.
	Document string
	// Requirement es el título del requisito o de la entrada; "" en un descarte.
	Requirement string
	Reason      string // motivo del descarte
}

// ClaimOptions elige qué cambios se leen además de los archivados y la spec viva.
type ClaimOptions struct {
	// IncludeActive añade los cambios activos (`changes/<c>/`).
	IncludeActive bool
	// ExcludeChange es un cambio, activo o archivado, que no se lee: el que se comprueba.
	ExcludeChange string
}

var archivedChangeName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-(.+)$`)

// ReadClaims recoge las unidades reclamadas por los cambios archivados, por los activos (con
// opts.IncludeActive) y por la spec viva de planningHome. De cada cambio lee los `Origen:` de
// los requisitos ADDED y MODIFIED de specs/<capacidad>/spec.md, las entradas ADDED y MODIFIED
// de specs/<capacidad>/<tipo>.md y cada viñeta de `## Descartado` de adoption.md; de la spec
// viva, los `Origen:` de spec.md y de los documentos tipados.
// Un fichero que existe y no se puede leer es un error: ignorarlo dejaría pasar una doble
// adopción. Una carpeta ausente no reclama nada. Si la spec viva y un archivado reclaman la
// misma unidad por el mismo requisito, queda la reclamación que conoce el cambio.
func ReadClaims(planningHome string, opts ClaimOptions) ([]Claim, error) {
	var claims []Claim
	changesDir := filepath.Join(planningHome, "changes")
	entries, err := readDirIfExists(changesDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "archive" || !opts.IncludeActive || entry.Name() == opts.ExcludeChange {
			continue
		}
		got, err := changeClaims(filepath.Join(changesDir, entry.Name()), entry.Name(), false)
		if err != nil {
			return nil, err
		}
		claims = append(claims, got...)
	}
	archiveDir := filepath.Join(changesDir, "archive")
	archived, err := readDirIfExists(archiveDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range archived {
		m := archivedChangeName.FindStringSubmatch(entry.Name())
		if !entry.IsDir() || m == nil || m[1] == opts.ExcludeChange {
			continue
		}
		got, err := changeClaims(filepath.Join(archiveDir, entry.Name()), m[1], true)
		if err != nil {
			return nil, err
		}
		claims = append(claims, got...)
	}
	live, err := specClaims(filepath.Join(planningHome, "specs"), "", false, false)
	if err != nil {
		return nil, err
	}
	claims = append(claims, live...)
	return sortedClaims(claims), nil
}

func readDirIfExists(dir string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no se puede leer %s: %w; comprueba los permisos de la carpeta", dir, err)
	}
	return entries, nil
}

// changeClaims lee las deltas y los descartes de la carpeta de un cambio.
func changeClaims(root, change string, archived bool) ([]Claim, error) {
	claims, err := specClaims(filepath.Join(root, "specs"), change, archived, true)
	if err != nil {
		return nil, err
	}
	discards, err := ReadDiscards(root)
	if err != nil {
		return nil, err
	}
	for _, d := range discards {
		claims = append(claims, Claim{
			Path: normalizeClaimPath(d.Path), Anchor: d.Anchor, Kind: ClaimDiscard,
			Change: change, Archived: archived, Reason: d.Reason,
		})
	}
	return claims, nil
}

// specClaims lee los `Origen:` de specs/<capacidad>/spec.md y de los documentos tipados
// specs/<capacidad>/<tipo>.md (la lista cerrada de workspace.SpecDocumentTypes, sin mirar
// `sdd.spec_documents`: una entrada adoptada sigue reclamando aunque el tipo se desactive
// después): de una delta (ADDED y MODIFIED) o de la spec canónica.
func specClaims(specsDir, change string, archived, delta bool) ([]Claim, error) {
	entries, err := readDirIfExists(specsDir)
	if err != nil {
		return nil, err
	}
	files := []string{""}
	for _, d := range workspace.SpecDocumentTypes() {
		files = append(files, d.Name)
	}
	var claims []Claim
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for _, document := range files {
			name := "spec.md"
			if document != "" {
				name = document + ".md"
			}
			file := filepath.Join(specsDir, entry.Name(), name)
			data, err := os.ReadFile(file)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("no se puede leer %s: %w; comprueba los permisos del fichero", file, err)
			}
			for _, req := range claimBlocks(string(data), document, delta) {
				for _, o := range ParseOrigins(req.Body) {
					claims = append(claims, Claim{
						Path: normalizeClaimPath(o.Path), Anchor: o.Anchor, Kind: ClaimOrigin,
						Change: change, Archived: archived, Capability: entry.Name(), Document: document, Requirement: req.Name,
					})
				}
			}
		}
	}
	return claims, nil
}

// claimBlocks devuelve los bloques que pueden llevar un `Origen:`: los requisitos de
// spec.md (document vacío) o las entradas de un documento tipado; de una delta, los ADDED
// y MODIFIED.
func claimBlocks(text, document string, delta bool) []openspecdoc.Requirement {
	switch {
	case document == "" && delta:
		d := openspecdoc.ParseDelta(text)
		return append(append([]openspecdoc.Requirement{}, d.Added...), d.Modified...)
	case document == "":
		return openspecdoc.ParseCanonical(text)
	case delta:
		d := openspecdoc.ParseEntryDelta(text)
		return append(append([]openspecdoc.Requirement{}, d.Added...), d.Modified...)
	}
	return openspecdoc.ParseEntries(text)
}

func normalizeClaimPath(p string) string {
	return filepath.ToSlash(filepath.Clean(filepath.FromSlash(strings.TrimSpace(p))))
}

// sortedClaims deduplica por (unidad, tipo, capacidad, documento, requisito) prefiriendo la reclamación
// con cambio y devuelve el resultado en orden estable: unidad, cambio, capacidad, documento, requisito.
func sortedClaims(claims []Claim) []Claim {
	type key struct{ path, anchor, kind, capability, document, requirement string }
	best := map[key]int{}
	var out []Claim
	for _, c := range claims {
		k := key{c.Path, c.Anchor, c.Kind, c.Capability, c.Document, c.Requirement}
		if c.Kind == ClaimOrigin {
			if i, ok := best[k]; ok {
				if out[i].Change == "" && c.Change != "" {
					out[i] = c
				}
				continue
			}
		}
		best[k] = len(out)
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		switch {
		case a.Path != b.Path:
			return a.Path < b.Path
		case a.Anchor != b.Anchor:
			return a.Anchor < b.Anchor
		case a.Change != b.Change:
			return a.Change < b.Change
		case a.Capability != b.Capability:
			return a.Capability < b.Capability
		case a.Document != b.Document:
			return a.Document < b.Document
		case a.Kind != b.Kind:
			return a.Kind < b.Kind
		}
		return a.Requirement < b.Requirement
	})
	return out
}
