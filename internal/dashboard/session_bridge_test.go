package dashboard

import (
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Sin t.Parallel: fijan AXIOM_STATE_DIR.

// El servidor solo lee el secreto: con el fichero ausente o corrupto, el reto responde 503, las
// credenciales fallan cerradas y nada se crea ni se regenera.
func TestServerNeverCreatesOrRegeneratesTheSecret(t *testing.T) {
	s := NewServer(NewService(t.TempDir()))
	path := filepath.Join(t.TempDir(), "panel-secret")
	s.secrets = newSecretStore(func() (string, error) { return path, nil })
	h := s.handler()
	nonce := strings.Repeat("ab", probeNonceBytes)

	// Ausente.
	if rr := do(h, http.MethodGet, "/api/session/challenge?nonce="+nonce, nil); rr.Code != http.StatusServiceUnavailable {
		t.Errorf("reto sin secreto = %d, se esperaba 503", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/projects", bearer("cualquiera")); rr.Code != http.StatusServiceUnavailable {
		t.Errorf("API sin secreto = %d, se esperaba 503 (falla cerrado)", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/auth?code=x", nil); rr.Code != http.StatusUnauthorized || rr.Header().Get("Set-Cookie") != "" {
		t.Errorf("/auth sin secreto = %d con cookie %q", rr.Code, rr.Header().Get("Set-Cookie"))
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("el servidor creó el secreto")
	}

	// Corrupto.
	if err := os.WriteFile(path, []byte("basura"), 0o600); err != nil {
		t.Fatal(err)
	}
	if rr := do(h, http.MethodGet, "/api/session/challenge?nonce="+nonce, nil); rr.Code != http.StatusServiceUnavailable {
		t.Errorf("reto con secreto corrupto = %d, se esperaba 503", rr.Code)
	}
	if got, _ := os.ReadFile(path); string(got) != "basura" {
		t.Errorf("el servidor regeneró el secreto corrupto: %q", got)
	}
}

func TestAuthAcceptsTopLevelNavigationWithoutOrigin(t *testing.T) {
	_, h, secret := sessionTarget(t)
	code := localCode(t, secret, 0, time.Now())
	rr := do(h, http.MethodGet, "/auth?code="+code, func(r *http.Request) {
		r.Header.Set("Sec-Fetch-Site", "none")
		r.Header.Set("Sec-Fetch-Mode", "navigate")
	})
	if rr.Code != http.StatusSeeOther {
		t.Errorf("navegación de primer nivel (sin Origin, como desde file://) = %d, se esperaba 303", rr.Code)
	}
}

func TestOpenBridgeHoldsTheURLWithMode0600(t *testing.T) {
	t.Setenv("AXIOM_STATE_DIR", t.TempDir())
	// Un código con caracteres hostiles se escapa en el atributo y en el literal de JS.
	path, err := WriteOpenBridge(47700, `a"b<c>&d`)
	if err != nil {
		t.Fatalf("WriteOpenBridge: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	page := string(data)
	for _, want := range []string{"http://127.0.0.1:47700/auth?code=", `http-equiv="refresh"`, "location.replace(", "pulsa aquí"} {
		if !strings.Contains(page, want) {
			t.Errorf("la página no contiene %q:\n%s", want, page)
		}
	}
	if strings.Contains(page, `a"b<c>`) {
		t.Errorf("el código sin escapar aparece en la página:\n%s", page)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("permisos de la página = %o, se esperaba 600", perm)
		}
	}
	// Se sobrescribe en cada apertura.
	again, err := WriteOpenBridge(47700, "segundo")
	if err != nil || again != path {
		t.Fatalf("segunda escritura: %q, %v", again, err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "a%22b") || !strings.Contains(string(data), "segundo") {
		t.Errorf("la página no se sobrescribió:\n%s", data)
	}
}
