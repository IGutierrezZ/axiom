package fileprim

import (
	"fmt"
	"time"
)

// BusyDelays es la espera acotada entre intentos de una operación de fichero que
// Windows rechaza un instante porque otro proceso (un antivirus, el indexador de
// búsqueda, un programa en ejecución) retiene el fichero: unos 2,6 s en total.
var BusyDelays = []time.Duration{100 * time.Millisecond, 250 * time.Millisecond, 500 * time.Millisecond, 750 * time.Millisecond, 1000 * time.Millisecond}

// BusyPolicy decide qué errores son pasajeros y cuánto se espera entre intentos.
// El valor cero no sirve: se parte de DefaultBusyPolicy. Sleep y Transient son
// campos para que las pruebas inyecten la espera y la clasificación.
type BusyPolicy struct {
	Delays    []time.Duration
	Sleep     func(time.Duration)
	Transient func(error) bool
}

// DefaultBusyPolicy es la política de producción: solo Windows clasifica errores
// como pasajeros; en el resto de sistemas la operación se ejecuta una sola vez.
var DefaultBusyPolicy = BusyPolicy{Delays: BusyDelays, Sleep: time.Sleep, Transient: TransientBusy}

// Do ejecuta op y la repite, como mucho len(Delays) veces más, mientras falle con
// un error pasajero. Un error que no lo es vuelve al momento y sin cambios. Si
// path sigue retenido tras el último intento, el error conserva la causa para
// errors.Is y nombra path con lo que debe hacer la persona. op debe dejar el
// sistema de ficheros como estaba cuando falla (un renombrado o un borrado).
func (policy BusyPolicy) Do(path string, op func() error) error {
	err := op()
	for _, delay := range policy.Delays {
		if err == nil || !policy.Transient(err) {
			return err
		}
		policy.Sleep(delay)
		err = op()
	}
	if err == nil || !policy.Transient(err) {
		return err
	}
	return fmt.Errorf("%w; %s sigue en uso por otro programa (por ejemplo, un antivirus, el indexador de búsqueda o un editor o una terminal abiertos): ciérralo y vuelve a intentarlo", err, path)
}
