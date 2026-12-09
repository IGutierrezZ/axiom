package adoption

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// LegacyIDs devuelve, ordenados y sin repetir, los identificadores válidos para pattern que
// aparecen en los orígenes de texto de sources (`sdd.legacy_sources`: documentos o carpetas
// relativos a root con requisitos del legado aún no adoptados). Los orígenes se resuelven y
// recorren con las reglas de `adopt scan --source` (mismas exclusiones, tope y extensiones);
// los binarios (.docx, .xlsx, .pdf) no aportan identificadores. A diferencia de los IDs
// ajenos del inventario, se reconocen con el patrón del proyecto (todas sus plantillas), de
// modo que `RF-5008-01` cuenta entero. Un origen inválido o el tope de ficheros dan error.
func LegacyIDs(root string, sources []string, pattern reqid.Pattern) ([]string, error) {
	inv, err := Scan(root, ScanOptions{Sources: sources})
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var ids []string
	for _, src := range inv.Sources {
		if src.Kind != KindMarkdown {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(src.Path)))
		if err != nil {
			return nil, fmt.Errorf("no se puede leer %s: %w", src.Path, err)
		}
		valid, _ := pattern.Scan(string(data))
		for _, id := range valid {
			if !seen[id] {
				seen[id] = true
				ids = append(ids, id)
			}
		}
	}
	sort.Strings(ids)
	return ids, nil
}
