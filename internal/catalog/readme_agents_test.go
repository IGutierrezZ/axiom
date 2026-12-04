package catalog

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// El README anuncia los agentes que se pueden elegir al instalar. Qwen Code es
// conocido pero no seleccionable, y el README lo presenta aparte como «no
// disponible». Las cifras del README (insignia, apartado de agentes, lista de
// integraciones y tabla de documentación) y los enlaces de esa lista deben
// coincidir con SelectableAgents.
func TestReadmeAgentCountMatchesSelectableAgents(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatalf("leer README.md: %v", err)
	}
	readme := string(data)
	want := len(SelectableAgents())

	figures := []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{"insignia", regexp.MustCompile(`badge/agents-(\d+)-`)},
		{"texto alternativo de la insignia", regexp.MustCompile(`alt="(\d+) agents"`)},
		{"apartado de agentes", regexp.MustCompile(`(?m)^### (\d+) agents\b`)},
		{"lista de integraciones", regexp.MustCompile(`(\d+) integraciones`)},
		{"tabla de documentación", regexp.MustCompile(`per-agent notes for all (\d+)`)},
	}
	for _, figure := range figures {
		matches := figure.pattern.FindAllStringSubmatch(readme, -1)
		if len(matches) == 0 {
			t.Errorf("README.md: no encuentro la cifra de la %s (%s)", figure.name, figure.pattern)
			continue
		}
		for _, match := range matches {
			got, _ := strconv.Atoi(match[1])
			if got != want {
				t.Errorf("README.md: la %s dice %d agentes; se pueden elegir %d", figure.name, got, want)
			}
		}
	}

	const start = "COMPATIBLE CON EL AGENTE QUE YA UTILIZAS"
	begin := strings.Index(readme, start)
	end := strings.Index(readme, "integraciones")
	if begin < 0 || end < begin {
		t.Fatalf("README.md: no encuentro la lista de integraciones entre %q y la cifra", start)
	}
	links := regexp.MustCompile(`href="docs/agents\.md#[^"]+"`).FindAllString(readme[begin:end], -1)
	if len(links) != want {
		t.Errorf("README.md: la lista de integraciones enlaza %d agentes; se pueden elegir %d", len(links), want)
	}
}
