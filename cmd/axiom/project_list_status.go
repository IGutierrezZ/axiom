package main

import "github.com/IGutierrezZ/axiom/v4/internal/hub"

// projectConfigStatus es la columna ESTADO de `project list`: una carpeta está configurada si
// tiene axiom.yaml propio o un puntero .axiom-workspace que resuelve a uno, como la carpeta
// maestra de un multirepo (H-98, la misma regla que el hub).
func projectConfigStatus(path string) string {
	if hub.IsConfiguredAt(path) {
		return "CONFIGURADO"
	}
	return "SIN CONFIG"
}
