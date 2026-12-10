package cli

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// legacyRequirementIDs lee los identificadores de los requisitos del legado aún no adoptado
// que declara `sdd.legacy_sources` (H-24), para que la numeración de `archive integrate` y
// `sdd archive-integrate` los salte. Sin la clave no lee nada. Un origen que no existe o no
// se puede recorrer falla cerrado: ignorarlo volvería a repetir los números del legado. Lee
// el legado entero (sin tope de ficheros ni filtro de nombre), sin las rutas de
// technical_context; devuelve además los avisos de lo que no se pudo leer.
func legacyRequirementIDs(loc workspace.Location, pattern reqid.Pattern) ([]string, []string, error) {
	if loc.Declarations.SDD == nil || len(loc.Declarations.SDD.LegacySources) == 0 {
		return nil, nil, nil
	}
	read, err := adoption.LegacyIDs(loc.WorkspaceRoot, loc.Declarations.SDD.LegacySources, loc.Declarations.TechnicalContext.DeclaredPaths(), pattern)
	if err != nil {
		return nil, nil, fmt.Errorf("los requisitos del legado declarados en sdd.legacy_sources (axiom.yaml) no se pueden leer: %w; corrige esa ruta en sdd.legacy_sources, o retírala de la lista si esa área ya se adoptó", err)
	}
	return read.IDs, read.Warnings, nil
}

// writeLegacyWarnings escribe los avisos de la lectura del legado, uno por línea con el prefijo
// `Aviso: `: por stdout en texto y por stderr con `--json`, para que el JSON de stdout siga
// siendo válido. Nunca bloquea el archivo (RF-RID-18).
func writeLegacyWarnings(stdout, stderr io.Writer, asJSON bool, warnings []string) {
	target := stdout
	if asJSON {
		target = stderr
	}
	for _, warning := range warnings {
		_, _ = fmt.Fprintln(target, "Aviso: "+warning)
	}
}

// LegacySourceWarnings audita `sdd.legacy_sources` sin leer contenido y devuelve los avisos de
// `workspace validate`: rutas ausentes, carpeta de más de 2000 ficheros y binarios (H-96). Sin
// la clave devuelve nil. Nunca es un fallo: `archive-integrate` lee el legado entero.
func LegacySourceWarnings(loc workspace.Location) []string {
	return LegacySourceAudit(loc).Warnings()
}

// LegacySourceAudit audita `sdd.legacy_sources` sin leer contenido y separa los problemas de la
// declaración de las notas informativas (H-149). Sin la clave no hay nada que auditar.
func LegacySourceAudit(loc workspace.Location) adoption.LegacyAudit {
	if loc.Declarations.SDD == nil || len(loc.Declarations.SDD.LegacySources) == 0 {
		return adoption.LegacyAudit{}
	}
	return adoption.AuditLegacy(loc.WorkspaceRoot, loc.Declarations.SDD.LegacySources, loc.Declarations.TechnicalContext.DeclaredPaths())
}
