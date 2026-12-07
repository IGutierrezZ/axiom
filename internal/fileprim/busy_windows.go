//go:build windows

package fileprim

import (
	"errors"

	"golang.org/x/sys/windows"
)

// TransientBusy reconoce las violaciones de compartición, de bloqueo y de acceso
// que desaparecen cuando el otro proceso cierra su manejador: un antivirus o el
// indexador que inspecciona un fichero recién escrito, o un lector que lo tiene
// abierto sin compartir el borrado mientras se reemplaza.
func TransientBusy(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED)
}
