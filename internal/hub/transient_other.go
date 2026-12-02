//go:build !windows

package hub

// transientFileError: en POSIX el reemplazo atómico no choca con los lectores abiertos, así que
// ningún fallo se trata como pasajero.
func transientFileError(error) bool { return false }
