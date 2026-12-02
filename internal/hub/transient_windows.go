//go:build windows

package hub

import (
	"errors"

	"golang.org/x/sys/windows"
)

// transientFileError reconoce los fallos pasajeros de Windows cuando otro proceso tiene el
// registro abierto sin compartir el borrado: el reemplazo o la apertura se rechazan un instante.
func transientFileError(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) ||
		errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}
