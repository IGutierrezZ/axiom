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
	Requirement  string // título del requisito; "" en un descarte
	Reason       string // motivo del descarte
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
// los requisitos ADDED y MODIFIED de specs/<capacidad>/spec.md y cada viñeta de
// `## Descartado` de adoption.md; de la spec viva, los `Origen:` de specs/<capacidad>/spec.md.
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

// specClaims lee los `Origen:` de specs/<capacidad>/spec.md: de una delta (ADDED y MODIFIED)
// o de la spec canónica.
func specClaims(specsDir, change string, archived, delta bool) ([]Claim, error) {
	entries, err := readDirIfExists(specsDir)
	if err != nil {
		return nil, err
	}
	var claims []Claim
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		file := filepath.Join(specsDir, entry.Name(), "spec.md")
		data, err := os.ReadFile(file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("no se puede leer %s: %w; comprueba los permisos del fichero", file, err)
		}
		reqs := openspecdoc.ParseCanonical(string(data))
		if delta {
			d := openspecdoc.ParseDelta(string(data))
			reqs = append(append([]openspecdoc.Requirement{}, d.Added...), d.Modified...)
		}
		for _, req := range reqs {
			for _, o := range ParseOrigins(req.Body) {
				claims = append(claims, Claim{
					Path: normalizeClaimPath(o.Path), Anchor: o.Anchor, Kind: ClaimOrigin,
					Change: change, Archived: archived, Capability: entry.Name(), Requirement: req.Name,
				})
			}
		}
	}
	return claims, nil
}

func normalizeClaimPath(p string) string {
	return filepath.ToSlash(filepath.Clean(filepath.FromSlash(strings.TrimSpace(p))))
}

// sortedClaims deduplica por (unidad, tipo, capacidad, requisito) prefiriendo la reclamación
// con cambio y devuelve el resultado en orden estable: unidad, cambio, capacidad, requisito.
func sortedClaims(claims []Claim) []Claim {
	type key struct{ path, anchor, kind, capability, requirement string }
	best := map[key]int{}
	var out []Claim
	for _, c := range claims {
		k := key{c.Path, c.Anchor, c.Kind, c.Capability, c.Requirement}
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
		case a.Kind != b.Kind:
			return a.Kind < b.Kind
		}
		return a.Requirement < b.Requirement
	})
	return out
}
