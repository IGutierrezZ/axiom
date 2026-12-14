package sddstatus

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// MissingContextDelta devuelve la ruta de context-impact.md cuando el contexto
// técnico mantenido lo exige y todavía no existe (RF-CTX-11): con
// `technical_context.maintained` declarado y válido y un almacén de ficheros.
// Con `engram` o `none` declarados no hay delta posible, y esa causa la informa
// declarationCauses. La ruta es la de un texto para la persona: relativa a la
// carpeta maestra si está dentro de ella (H-203).
func MissingContextDelta(location workspace.Location, changeRoot string) (string, bool) {
	projected := projectTechnicalContext(location)
	if projected == nil || projected.Maintained == nil {
		return "", false
	}
	if store, declared := workspace.DeclaredArtifactStore(location.WorkspaceRoot); declared && (store == string(ArtifactStoreEngram) || store == string(ArtifactStoreNone)) {
		return "", false
	}
	delta, missing := contextDeltaMissing(changeRoot)
	return displayPaths(location.Master, []string{delta})[0], missing
}

// contextDeltaMissing devuelve la ruta del delta de contexto del cambio y si falta.
func contextDeltaMissing(changeRoot string) (string, bool) {
	delta := filepath.Join(changeRoot, contextImpactFile)
	_, err := os.Stat(delta)
	return delta, errors.Is(err, os.ErrNotExist)
}

// designGateContextNote es el aviso de RF-GAT-36: mientras la parada abierta
// es `design` y falta el delta de contexto que el contexto mantenido exige,
// notes lo nombra junto a la compuerta que lo juzga (RF-GAT-03), en lugar de
// dejarlo solo como causa de archivo. Es informativo: no toca la ruta.
func designGateContextNote(status *Status, location workspace.Location) (string, bool) {
	if status.ChangeRoot == nil || status.Archived != nil {
		return "", false
	}
	gate, ok := firstOpenGate(status.Governance)
	if !ok || gate.Key != kickoff.GateDesign {
		return "", false
	}
	delta, missing := MissingContextDelta(location, *status.ChangeRoot)
	if !missing {
		return "", false
	}
	return fmt.Sprintf("La compuerta design juzga también el delta de contexto %s, que todavía no existe: regístralo con el impacto previsto o «Sin impacto: <motivo>» antes de decidirla; el archivo lo exigirá (RF-CTX-11).",
		pathquote.Quote(delta)), true
}
