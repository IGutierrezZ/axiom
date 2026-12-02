package dashboard

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// doctorProbe sustituye el doctor real por uno que cuenta sus ejecuciones, con un reloj manual.
type doctorProbe struct {
	runs int
	now  time.Time
	// during, si no es nil, se ejecuta dentro del diagnóstico (una operación concurrente).
	during func()
}

func newDoctorProbe(svc *Service) *doctorProbe {
	probe := &doctorProbe{now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	svc.doctorNow = func() time.Time { return probe.now }
	svc.doctorRun = func(root string) (*DoctorReport, error) {
		probe.runs++
		if probe.during != nil {
			probe.during()
		}
		return &DoctorReport{Project: root, Healthy: true}, nil
	}
	return probe
}

func (p *doctorProbe) wantRuns(t *testing.T, want int, why string) {
	t.Helper()
	if p.runs != want {
		t.Errorf("%s: el doctor se ejecutó %d veces, se esperaban %d", why, p.runs, want)
	}
}

// F1-2: el doctor no se repite antes de 5 minutos salvo que se fuerce; pasado el plazo, al cambiar de
// proyecto o tras una operación que vacía la caché, vuelve a ejecutarse.
func TestDoctorIsReusedForFiveMinutesUnlessForced(t *testing.T) {
	t.Parallel()
	svc := NewService(t.TempDir())
	probe := newDoctorProbe(svc)
	diagnose := func(force bool) {
		t.Helper()
		if _, err := svc.GetDoctorDiagnostics(force); err != nil {
			t.Fatal(err)
		}
	}

	diagnose(false)
	diagnose(false)
	probe.wantRuns(t, 1, "dos peticiones seguidas")
	probe.now = probe.now.Add(doctorCacheTTL - time.Second)
	diagnose(false)
	probe.wantRuns(t, 1, "antes de 5 minutos")

	diagnose(true)
	probe.wantRuns(t, 2, "forzado")
	probe.now = probe.now.Add(doctorCacheTTL - time.Second)
	diagnose(false)
	probe.wantRuns(t, 2, "el forzado renueva el plazo")
	probe.now = probe.now.Add(time.Second)
	diagnose(false)
	probe.wantRuns(t, 3, "pasados 5 minutos")

	svc.doctorCache.clear()
	diagnose(false)
	probe.wantRuns(t, 4, "tras vaciar la caché")

	svc.mu.Lock()
	svc.rootPath = t.TempDir()
	svc.mu.Unlock()
	diagnose(false)
	probe.wantRuns(t, 5, "otro proyecto")
}

// Una operación que vacía la caché mientras el diagnóstico está en curso impide que ese diagnóstico,
// hecho con el estado anterior, se guarde como vigente.
func TestDoctorRunOverlappingAClearIsNotKept(t *testing.T) {
	t.Parallel()
	svc := NewService(t.TempDir())
	probe := newDoctorProbe(svc)
	probe.during = func() { svc.doctorCache.clear() }
	if _, err := svc.GetDoctorDiagnostics(false); err != nil {
		t.Fatal(err)
	}
	probe.during = nil
	if _, err := svc.GetDoctorDiagnostics(false); err != nil {
		t.Fatal(err)
	}
	probe.wantRuns(t, 2, "el diagnóstico solapado no debía reutilizarse")
}

// La ruta HTTP reutiliza el diagnóstico y `force=1` se lo salta.
func TestDoctorRouteHonoursForce(t *testing.T) {
	t.Parallel()
	svc := NewService(t.TempDir())
	probe := newDoctorProbe(svc)
	router := NewServer(svc).Router()
	for _, target := range []string{"/api/ecosystem/doctor", "/api/ecosystem/doctor", "/api/ecosystem/doctor?force=1"} {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, target, nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s = %d: %s", target, rr.Code, rr.Body.String())
		}
	}
	probe.wantRuns(t, 2, "dos sin forzar y una forzada")
}
