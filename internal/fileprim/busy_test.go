package fileprim

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

var errBusyForTest = errors.New("ocupado")

func busyPolicyForTest(sleeps *[]time.Duration) BusyPolicy {
	return BusyPolicy{
		Delays:    BusyDelays,
		Sleep:     func(delay time.Duration) { *sleeps = append(*sleeps, delay) },
		Transient: func(err error) bool { return errors.Is(err, errBusyForTest) },
	}
}

func TestBusyPolicyDoSucceedsWhenTheHoldClears(t *testing.T) {
	var sleeps []time.Duration
	calls := 0
	err := busyPolicyForTest(&sleeps).Do("C:/destino", func() error {
		calls++
		if calls <= 3 {
			return errBusyForTest
		}
		return nil
	})
	if err != nil || calls != 4 {
		t.Fatalf("err = %v, calls = %d; want nil y 4", err, calls)
	}
	if len(sleeps) != 3 || sleeps[0] != BusyDelays[0] || sleeps[2] != BusyDelays[2] {
		t.Fatalf("sleeps = %v; want los tres primeros retardos de BusyDelays", sleeps)
	}
}

func TestBusyPolicyDoNamesThePathWhenTheHoldPersists(t *testing.T) {
	var sleeps []time.Duration
	calls := 0
	err := busyPolicyForTest(&sleeps).Do("C:/destino/axiom.exe", func() error { calls++; return errBusyForTest })
	if !errors.Is(err, errBusyForTest) {
		t.Fatalf("err = %v; debe conservar la causa original", err)
	}
	if !strings.Contains(err.Error(), "C:/destino/axiom.exe sigue en uso por otro programa") || !strings.Contains(err.Error(), "vuelve a intentarlo") {
		t.Fatalf("err = %q; debe nombrar la ruta y decir qué hacer", err)
	}
	if calls != len(BusyDelays)+1 || len(sleeps) != len(BusyDelays) {
		t.Fatalf("calls = %d, sleeps = %d; want %d y %d", calls, len(sleeps), len(BusyDelays)+1, len(BusyDelays))
	}
}

func TestBusyPolicyDoReturnsOtherErrorsAtOnce(t *testing.T) {
	var sleeps []time.Duration
	calls := 0
	err := busyPolicyForTest(&sleeps).Do("C:/destino", func() error { calls++; return fs.ErrNotExist })
	if err != fs.ErrNotExist || calls != 1 || len(sleeps) != 0 {
		t.Fatalf("err = %v, calls = %d, sleeps = %d; want el error sin cambios en un solo intento", err, calls, len(sleeps))
	}
}

func TestBusyDelaysStayBounded(t *testing.T) {
	var total time.Duration
	for _, delay := range BusyDelays {
		total += delay
	}
	if total != 2600*time.Millisecond {
		t.Fatalf("total = %v; want 2,6 s", total)
	}
}
