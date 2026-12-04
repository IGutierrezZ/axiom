package dashboard

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Referencia externa de los cambios que nacen de un work item (`external_ref: <alias>:<id>`). El listado
// de incrementos la incluye para que la pantalla de Incrementos busque también por ella. Es informativa:
// si no se puede leer, el cambio se lista sin ella.

// withExternalRef completa el resumen de un cambio SDD con la referencia externa de su
// context/work-item.json, que escribe `axiom change start --adopt`. Sin fichero o con uno ilegible, el
// resumen queda sin ella.
func withExternalRef(summary IncrementSummaryDTO, changeDir string) IncrementSummaryDTO {
	data, err := os.ReadFile(filepath.Join(changeDir, "context", "work-item.json"))
	if err != nil {
		return summary
	}
	var doc struct {
		ExternalRef string `json:"external_ref"`
	}
	if json.Unmarshal(data, &doc) == nil {
		summary.ExternalRef = strings.TrimSpace(doc.ExternalRef)
	}
	return summary
}

// oddExternalRefLine reconoce la línea `external_ref: <alias>:<id>` de la cabecera de un documento ODD,
// donde la escribe el orquestador, también como elemento de lista y con negrita o comillas de código.
var oddExternalRefLine = regexp.MustCompile("^(?:[-*]\\s+)?[*_]*`?external_ref`?[*_]*\\s*:\\s*[*_]*\\s*`?([^\\s`*_]+)")

// oddHeaderExternalRef devuelve la referencia externa de una línea de la cabecera de un documento ODD,
// o "" si la línea no la declara.
func oddHeaderExternalRef(line string) string {
	if match := oddExternalRefLine.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
		return match[1]
	}
	return ""
}
