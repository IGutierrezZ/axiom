//go:build windows

package dashboard

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// F0-2: la carpeta inicial viaja por el entorno tal cual, comillas tipográficas incluidas, y el
// script de PowerShell es constante: nunca contiene la ruta.
func TestNativePickerCommandKeepsThePathOutOfTheScript(t *testing.T) {
	initial := `C:\repos\x’; Start-Process calc; ‘`
	cmd := nativePickerCommand(context.Background(), initial)

	script := cmd.Args[len(cmd.Args)-1]
	if script != nativePickerScript || strings.Contains(script, "repos") {
		t.Fatalf("el script debía ser la constante sin la ruta: %q", script)
	}
	if !slices.Contains(cmd.Env, pickerInitialEnv+"="+initial) {
		t.Errorf("el entorno debía llevar %s con la ruta intacta", pickerInitialEnv)
	}
}
