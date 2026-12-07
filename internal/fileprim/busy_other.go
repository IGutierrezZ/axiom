//go:build !windows

package fileprim

// TransientBusy es siempre falso fuera de Windows: allí un renombrado no choca con
// los lectores abiertos, así que ningún fallo se trata como pasajero.
func TransientBusy(error) bool { return false }
