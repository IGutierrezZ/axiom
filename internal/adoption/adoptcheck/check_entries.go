package adoptcheck

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/openspecdoc"
)

// checkEntryTitles aplica la unicidad de los títulos de entrada (Decisión 3): dentro de la
// delta de un mismo documento tipado no se repite un título, y un título ADDED no existe ya
// en el documento de la spec viva, de modo que el archivo no encuentra después un
// `entry_diverged` o un `already_integrated` inesperado. Un documento vivo ausente no es un
// fallo; uno que existe y no se lee es un error de la orden.
func (c *checker) checkEntryTitles() error {
	type group struct{ capability, document string }
	seen := map[group]map[string]addedEntry{}
	var order []group
	for _, e := range c.entries {
		g := group{e.capability, e.document}
		if seen[g] == nil {
			seen[g] = map[string]addedEntry{}
			order = append(order, g)
		}
		if first, dup := seen[g][e.entry.Name]; dup {
			c.fail(RuleUniqueness, e.entry.Name, "la entrada (%s) se repite en el cambio: líneas %d y %d de %s; usa un título distinto o fusiónalas", e.document, first.entry.Line, e.entry.Line, e.file)
			continue
		}
		seen[g][e.entry.Name] = e
	}
	for _, g := range order {
		live := filepath.Join(c.loc.PlanningHome, "specs", g.capability, g.document+".md")
		data, err := os.ReadFile(live)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("no se puede leer %s: %w; comprueba los permisos del fichero", live, err)
		}
		existing := map[string]bool{}
		for _, entry := range openspecdoc.ParseEntries(string(data)) {
			existing[entry.Name] = true
		}
		for _, e := range c.entries {
			if e.capability == g.capability && e.document == g.document && existing[e.entry.Name] {
				c.fail(RuleUniqueness, e.entry.Name, "la entrada de `%s` (%s, línea %d) ya existe en la spec viva (openspec/specs/%s/%s.md); un cambio de adopción solo añade entradas nuevas: usa otro título o retírala", e.document, e.file, e.entry.Line, g.capability, g.document)
			}
		}
	}
	return nil
}
