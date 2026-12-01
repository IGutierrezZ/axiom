//go:build windows

package dashboard

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// pickerInitialEnv es la variable de entorno por la que viaja la carpeta inicial del selector.
// PowerShell la lee como dato ($env:...), nunca la interpreta como código: la ruta no se
// interpola en el script, así que ninguna comilla (tampoco las tipográficas ‘ ’ ‚ ‛, que
// PowerShell acepta como comilla simple) puede cerrar una cadena e inyectar órdenes (F0-2).
const pickerInitialEnv = "AXIOM_PICKER_INITIAL"

// nativePickerScript es constante: no contiene ningún dato de la petición.
const nativePickerScript = `Add-Type -AssemblyName System.Windows.Forms; ` +
	`$d = New-Object System.Windows.Forms.FolderBrowserDialog; ` +
	`$d.Description = 'Selecciona una carpeta para Axiom'; ` +
	`$d.ShowNewFolderButton = $true; ` +
	`if ($env:` + pickerInitialEnv + `) { $d.SelectedPath = $env:` + pickerInitialEnv + ` }; ` +
	`if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { Write-Output $d.SelectedPath }`

func pickFolderNative(ctx context.Context, initialPath string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	out, err := nativePickerCommand(cmdCtx, initialPath).Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// nativePickerCommand construye la orden de PowerShell con el script constante y la carpeta
// inicial en el entorno del proceso hijo.
func nativePickerCommand(ctx context.Context, initialPath string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", nativePickerScript)
	cmd.Env = append(os.Environ(), pickerInitialEnv+"="+initialPath)
	return cmd
}
