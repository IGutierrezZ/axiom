package multirole

import "testing"

// H-45: una tarea con casilla sin marcar y la etiqueta [diferida: <motivo>] (o [deferred: <motivo>])
// es diferida; sin motivo, o sin casilla, no lo es.
func TestDeferredReason(t *testing.T) {
	cases := []struct {
		line       string
		wantReason string
		wantOK     bool
	}{
		{"- [ ] QA-08 E2E contra pre [diferida: despliegue]", "despliegue", true},
		{"  * [ ] 3.1 Smoke [Diferida:  entorno de pre ]", "entorno de pre", true},
		{"1. [ ] 2.2 Carga [deferred: staging deploy]", "staging deploy", true},
		{"- [ ] QA-08 [diferida:]", "", false},
		{"- [ ] QA-08 [diferida:   ]", "", false},
		{"- [x] QA-08 [diferida: despliegue]", "", false},
		{"QA-08 [diferida: despliegue]", "", false},
		{"- [ ] QA-08 pendiente", "", false},
	}
	for _, tc := range cases {
		reason, ok := DeferredReason(tc.line)
		if reason != tc.wantReason || ok != tc.wantOK {
			t.Errorf("DeferredReason(%q) = (%q, %v), want (%q, %v)", tc.line, reason, ok, tc.wantReason, tc.wantOK)
		}
	}
}

// H-45: CountTasks deja la diferida en el total, fuera de las pendientes y en su propio recuento.
func TestCountTasksSeparatesDeferredTasks(t *testing.T) {
	prog := CountTasks("- [x] 1.1 Hecha\n- [ ] 1.2 Pendiente\n- [ ] QA-08 E2E [diferida: despliegue]\n- [x] QA-09 [diferida: despliegue]\n")
	if prog.Total != 4 || prog.Completed != 2 || prog.Pending != 1 || prog.Deferred != 1 {
		t.Fatalf("CountTasks = %+v, want Total 4, Completed 2, Pending 1, Deferred 1", prog)
	}
}
