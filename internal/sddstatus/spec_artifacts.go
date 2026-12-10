package sddstatus

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// enabledSpecDocuments devuelve los tipos de documento tipado que el workspace del cambio
// activa en `sdd.spec_documents` (H-143). Es nil sin la clave, con un bloque `sdd:` inválido
// o cuando no se resuelve el workspace: entonces solo `spec.md` cuenta como artefacto de spec.
func enabledSpecDocuments(changeRoot string) map[string]bool {
	location, err := workspace.Locate(changeRoot)
	if err != nil || location.Declarations.SDD == nil || len(location.Declarations.SDD.SpecDocuments) == 0 {
		return nil
	}
	enabled := make(map[string]bool, len(location.Declarations.SDD.SpecDocuments))
	for _, name := range location.Declarations.SDD.SpecDocuments {
		enabled[name] = true
	}
	return enabled
}

// findSpecFiles devuelve, ordenados, los artefactos de spec bajo specsRoot: cada
// `spec.md` y cada documento tipado `<capacidad>/<tipo>.md` de un tipo de documents
// (los activados en `sdd.spec_documents`, H-143). Un tipo no activado no cuenta.
func findSpecFiles(specsRoot string, documents map[string]bool) ([]string, error) {
	var files []string
	err := filepath.WalkDir(specsRoot, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && (entry.Name() == "spec.md" || isTypedSpecDocument(specsRoot, path, documents)) {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// isTypedSpecDocument dice si path es `<specsRoot>/<capacidad>/<tipo>.md` con un tipo
// activado: la misma ruta que lee la integración (livespec.changeDocuments).
func isTypedSpecDocument(specsRoot, path string, documents map[string]bool) bool {
	name := filepath.Base(path)
	if !strings.HasSuffix(name, ".md") || !documents[strings.TrimSuffix(name, ".md")] {
		return false
	}
	return filepath.Clean(filepath.Dir(filepath.Dir(path))) == filepath.Clean(specsRoot)
}

// RequirementDeltaPaths deja, de las rutas de spec de un cambio, solo las deltas de
// requisitos (`spec.md`): un documento tipado lleva entradas, no requisitos, y los
// lectores de requisitos no lo leen.
func RequirementDeltaPaths(specPaths []string) []string {
	var deltas []string
	for _, path := range specPaths {
		if filepath.Base(path) == "spec.md" {
			deltas = append(deltas, path)
		}
	}
	return deltas
}

// SpecGateArtifactPaths devuelve los ficheros que juzga la compuerta `spec`: los artefactos
// de spec del cambio (cada `spec.md` y cada documento tipado activado, o el `spec.md` plano)
// o, en un bug declarado sin delta, `proposal.md` (D20). Es la única regla: la usan el
// estado (governanceArtifactInputs) y la huella de `axiom sdd gate record`.
func SpecGateArtifactPaths(changeRoot string) ([]string, error) {
	paths, err := resolveArtifactPaths(changeRoot)
	if err != nil {
		return nil, err
	}
	return specGatePaths(paths), nil
}

// specGatePaths aplica D20 sobre unas rutas ya resueltas.
func specGatePaths(paths ArtifactPaths) []string {
	if bugDeclaredWithoutDelta(paths.Specs, paths.Proposal) {
		return paths.Proposal
	}
	return paths.Specs
}
