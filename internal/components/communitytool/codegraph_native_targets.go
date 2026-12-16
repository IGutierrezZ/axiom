package communitytool

import (
	"fmt"
	"os"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/agents"
)

// NativeTargetsResult es el resultado de ReconcileNativeCodeGraphTargets: los
// ficheros que el instalador de CodeGraph cambió y un aviso por cada destino
// que siguió sin cablear.
type NativeTargetsResult struct {
	GuidanceInjectionResult
	Notes []string
}

// ReconcileNativeCodeGraphTargets registra el servidor MCP de CodeGraph en cada
// agente detectado cuyo destino es nativo y que todavía no lo tiene. Cubre al
// agente detectado después de instalar CodeGraph y al destino que añade una
// versión nueva de Axiom (Kiro, 25f06b063): sin esto, solo `axiom install` lo
// registraba y los agentes pedían un servidor inexistente.
//
// Lanza una orden por destino, porque CodeGraph rechaza la lista entera si no
// reconoce uno de sus destinos. Un fallo no es un error: CodeGraph es opcional,
// así que el destino queda con un aviso que da la orden para repararlo.
func ReconcileNativeCodeGraphTargets(homeDir string, runner Runner) (NativeTargetsResult, error) {
	result := NativeTargetsResult{}
	reg, err := agents.NewDefaultRegistry()
	if err != nil {
		return result, nil
	}
	paths := CodeGraphManagedPaths(homeDir)
	before := readCodeGraphManagedFiles(paths)
	for _, installed := range agents.DiscoverSelected(reg, homeDir) {
		compatibility, ok := codeGraphCompatibilityFor(installed.ID)
		if !ok || compatibility.Strategy != codeGraphNative || compatibility.Target == "" {
			continue
		}
		adapter, ok := reg.Get(installed.ID)
		if !ok {
			continue
		}
		if _, wired := hasCodeGraphToolWiring(homeDir, adapter); wired {
			continue
		}
		command := []string{"codegraph", "install", "--target", compatibility.Target, "--location", "global", "--yes"}
		manual := "`" + strings.Join(command, " ") + "`"
		if err := runner.Run(command[0], command[1:]...); err != nil {
			result.Notes = append(result.Notes, fmt.Sprintf("No se pudo registrar CodeGraph en %s (%v). Ejecuta %s.", agentDisplayName(installed.ID), err, manual))
			continue
		}
		if _, wired := hasCodeGraphToolWiring(homeDir, adapter); !wired {
			result.Notes = append(result.Notes, fmt.Sprintf("El instalador de CodeGraph no registró el servidor en %s. Ejecuta %s.", agentDisplayName(installed.ID), manual))
		}
	}
	for _, path := range paths {
		after, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return result, fmt.Errorf("read reconciled CodeGraph file %q: %w", path, err)
		}
		if string(after) != before[path] {
			result.Changed = true
			result.Files = append(result.Files, path)
		}
	}
	return result, nil
}
