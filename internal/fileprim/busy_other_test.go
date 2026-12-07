//go:build !windows

package fileprim

import (
	"errors"
	"syscall"
	"testing"
)

func TestTransientBusyIsAlwaysFalseOffWindows(t *testing.T) {
	for _, err := range []error{syscall.EACCES, syscall.EBUSY, errors.New("otro")} {
		if TransientBusy(err) {
			t.Errorf("TransientBusy(%v) = true; fuera de Windows nada es pasajero", err)
		}
	}
}
