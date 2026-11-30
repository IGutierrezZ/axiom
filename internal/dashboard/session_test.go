package dashboard

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Sin t.Parallel: usan el secreto del HOME aislado del paquete y, algunas, AXIOM_STATE_DIR.

// sessionTarget es un servidor con un secreto en un fichero propio de la prueba. Devuelve la
// cadena de seguridad completa, SIN credencial añadida, y el secreto.
func sessionTarget(t *testing.T) (*Server, http.Handler, string) {
	t.Helper()
	s := NewServer(NewService(t.TempDir()))
	path := filepath.Join(t.TempDir(), "panel-secret")
	s.secrets = newSecretStore(func() (string, error) { return path, nil })
	return s, s.handler(), testSecret(t, s)
}

func do(h http.Handler, method, target string, mutate func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, nil)
	req.Host = "127.0.0.1"
	if mutate != nil {
		mutate(req)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func bearer(secret string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+secret) }
}

func cookie(value string) func(*http.Request) {
	return func(r *http.Request) { r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: value}) }
}

func TestSessionRequiredOnAPI(t *testing.T) {
	_, h, _ := sessionTarget(t)
	for _, c := range []struct{ method, target string }{
		{http.MethodGet, "/api/workspace"},
		{http.MethodGet, "/api/settings"},
		{http.MethodGet, "/api/session"},
		{http.MethodPost, "/api/projects/init"},
		{http.MethodPost, "/api/system/restart"},
		{http.MethodPost, "/api/ecosystem/backups/restore"},
		{http.MethodPost, "/api/integrations/secret"},
	} {
		rr := do(h, c.method, c.target, nil)
		if rr.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sin credencial = %d, se esperaba 401", c.method, c.target, rr.Code)
			continue
		}
		if !strings.Contains(rr.Body.String(), `"session_required"`) {
			t.Errorf("%s %s: cuerpo %q sin el código session_required", c.method, c.target, rr.Body.String())
		}
		assertGeneralHeaders(t, c.method+" "+c.target, rr)
	}
	if rr := do(h, http.MethodGet, "/api/health", nil); rr.Code != http.StatusOK {
		t.Errorf("/api/health sin credencial = %d, se esperaba 200", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/style.css", nil); rr.Code != http.StatusOK {
		t.Errorf("asset estático sin credencial = %d, se esperaba 200", rr.Code)
	}
}

func TestSessionBearer(t *testing.T) {
	_, h, secret := sessionTarget(t)
	if rr := do(h, http.MethodGet, "/api/session", bearer(secret)); rr.Code != http.StatusOK {
		t.Errorf("Bearer válido = %d, se esperaba 200", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/session", bearer(secret+"x")); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer erróneo = %d, se esperaba 401", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/session", bearer("")); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer vacío = %d, se esperaba 401", rr.Code)
	}
}

func TestSessionCookie(t *testing.T) {
	s, h, secret := sessionTarget(t)
	now := time.Now()
	s.now = func() time.Time { return now }

	good := signSession(secret, now.Unix())
	if rr := do(h, http.MethodGet, "/api/session", cookie(good)); rr.Code != http.StatusOK {
		t.Errorf("cookie válida = %d, se esperaba 200", rr.Code)
	}
	mac := strings.SplitN(good, ".", 2)[1]
	bad := map[string]string{
		"manipulada":     good[:len(good)-2] + "AA",
		"sin firma":      "123",
		"caducada":       signSession(secret, now.Add(-sessionCookieTTL-time.Hour).Unix()),
		"fecha futura":   signSession(secret, now.Add(time.Hour).Unix()),
		"firma de otro":  signSession("otro-secreto", now.Unix()),
		"sello alterado": "1." + mac,
		"no numérica":    "abc." + mac,
		"vacía":          "",
		"solo separador": ".",
		"muy antigua":    signSession(secret, 0),
		"fecha negativa": signSession(secret, -5),
	}
	for name, v := range bad {
		if rr := do(h, http.MethodGet, "/api/session", cookie(v)); rr.Code != http.StatusUnauthorized {
			t.Errorf("cookie %s = %d, se esperaba 401", name, rr.Code)
		}
	}
	// Justo dentro de la vigencia sigue valiendo.
	edge := signSession(secret, now.Add(-sessionCookieTTL+time.Minute).Unix())
	if rr := do(h, http.MethodGet, "/api/session", cookie(edge)); rr.Code != http.StatusOK {
		t.Errorf("cookie al borde de la vigencia = %d, se esperaba 200", rr.Code)
	}
}

func TestSessionCookieDiesWithRotation(t *testing.T) {
	s, h, secret := sessionTarget(t)
	old := signSession(secret, time.Now().Unix())
	if _, err := s.secrets.rotate(); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if rr := do(h, http.MethodGet, "/api/session", cookie(old)); rr.Code != http.StatusUnauthorized {
		t.Errorf("cookie firmada con el secreto anterior = %d, se esperaba 401", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/session", bearer(secret)); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer del secreto anterior = %d, se esperaba 401", rr.Code)
	}
}

func TestSessionCodeMintRequiresBearer(t *testing.T) {
	_, h, secret := sessionTarget(t)
	if rr := do(h, http.MethodPost, pathSessionCode, nil); rr.Code != http.StatusUnauthorized {
		t.Errorf("alta de código sin Bearer = %d, se esperaba 401", rr.Code)
	}
	// La cookie sola no basta para emitir códigos.
	if rr := do(h, http.MethodPost, pathSessionCode, cookie(signSession(secret, time.Now().Unix()))); rr.Code != http.StatusUnauthorized {
		t.Errorf("alta de código con cookie = %d, se esperaba 401", rr.Code)
	}
	if rr := do(h, http.MethodGet, pathSessionCode, bearer(secret)); rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET del alta de código = %d, se esperaba 405", rr.Code)
	}
	rr := do(h, http.MethodPost, pathSessionCode, bearer(secret))
	if rr.Code != http.StatusOK || !strings.Contains(rr.Body.String(), `"code":"`) {
		t.Fatalf("alta de código con Bearer = %d %q", rr.Code, rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), secret) {
		t.Error("la respuesta del alta de código no debe contener el secreto")
	}
}

func mintCode(t *testing.T, h http.Handler, secret string) string {
	t.Helper()
	rr := do(h, http.MethodPost, pathSessionCode, bearer(secret))
	body := rr.Body.String()
	marker := `"code":"`
	i := strings.Index(body, marker)
	if rr.Code != http.StatusOK || i < 0 {
		t.Fatalf("alta de código = %d %q", rr.Code, body)
	}
	rest := body[i+len(marker):]
	return rest[:strings.Index(rest, `"`)]
}

func TestAuthCodeSetsCookieAndIsSingleUse(t *testing.T) {
	_, h, secret := sessionTarget(t)
	code := mintCode(t, h, secret)

	rr := do(h, http.MethodGet, "/auth?code="+code, nil)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/" {
		t.Fatalf("/auth con código válido = %d a %q, se esperaba 303 a /", rr.Code, rr.Header().Get("Location"))
	}
	set := rr.Header().Get("Set-Cookie")
	for _, want := range []string{sessionCookieName + "=", "HttpOnly", "SameSite=Strict", "Path=/", "Max-Age=2592000"} {
		if !strings.Contains(set, want) {
			t.Errorf("Set-Cookie %q no contiene %q", set, want)
		}
	}
	if strings.Contains(set, "Secure") {
		t.Errorf("Set-Cookie %q no debe llevar Secure (http en bucle local)", set)
	}
	if strings.Contains(set, secret) {
		t.Error("la cookie no debe contener el secreto")
	}
	assertGeneralHeaders(t, "/auth", rr)

	// La cookie recibida abre la API.
	value := strings.SplitN(strings.SplitN(set, ";", 2)[0], "=", 2)[1]
	if got := do(h, http.MethodGet, "/api/session", cookie(value)); got.Code != http.StatusOK {
		t.Errorf("la cookie emitida por /auth = %d, se esperaba 200", got.Code)
	}

	// Reutilizar el código: página de rechazo y ninguna cookie.
	again := do(h, http.MethodGet, "/auth?code="+code, nil)
	if again.Code != http.StatusUnauthorized || again.Header().Get("Set-Cookie") != "" {
		t.Errorf("código reutilizado = %d con Set-Cookie %q", again.Code, again.Header().Get("Set-Cookie"))
	}
	if !strings.Contains(again.Body.String(), "axiom ui") {
		t.Errorf("la página de rechazo no indica abrir con axiom ui: %q", again.Body.String())
	}
	for _, target := range []string{"/auth", "/auth?code=", "/auth?code=inventado"} {
		if rr := do(h, http.MethodGet, target, nil); rr.Code != http.StatusUnauthorized || rr.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s = %d con Set-Cookie %q", target, rr.Code, rr.Header().Get("Set-Cookie"))
		}
	}
}

func TestAuthCodeExpires(t *testing.T) {
	s, h, secret := sessionTarget(t)
	now := time.Now()
	s.now = func() time.Time { return now }
	code := mintCode(t, h, secret)

	now = now.Add(sessionCodeTTL + time.Second)
	rr := do(h, http.MethodGet, "/auth?code="+code, nil)
	if rr.Code != http.StatusUnauthorized || rr.Header().Get("Set-Cookie") != "" {
		t.Errorf("código caducado = %d con Set-Cookie %q", rr.Code, rr.Header().Get("Set-Cookie"))
	}
}

func TestAuthHostGuard(t *testing.T) {
	_, h, secret := sessionTarget(t)
	code := mintCode(t, h, secret)
	rr := do(h, http.MethodGet, "/auth?code="+code, func(r *http.Request) { r.Host = "evil.example" })
	if rr.Code != http.StatusForbidden {
		t.Errorf("/auth con Host ajeno = %d, se esperaba 403", rr.Code)
	}
}

func TestIssueSessionCodeIsRedeemable(t *testing.T) {
	s, h, _ := sessionTarget(t)
	code, err := s.IssueSessionCode()
	if err != nil {
		t.Fatal(err)
	}
	if rr := do(h, http.MethodGet, "/auth?code="+code, nil); rr.Code != http.StatusSeeOther {
		t.Errorf("código emitido en proceso = %d, se esperaba 303", rr.Code)
	}
}

func TestSecretFileCreatedReusedAndRotated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "panel-secret")
	pathFn := func() (string, error) { return path, nil }
	st := newSecretStore(pathFn)

	first, err := st.get()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !validSecret(first) {
		t.Fatalf("secreto %q no es hex de 32 bytes", first)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Errorf("permisos del secreto = %o, se esperaba 600", perm)
		}
	}
	// Otro almacén (otro proceso) lee el mismo secreto.
	if second, err := newSecretStore(pathFn).get(); err != nil || second != first {
		t.Errorf("segunda carga = %q, %v; se esperaba %q", second, err, first)
	}

	// Un almacén ya en marcha, con el secreto antiguo en memoria, lo relee al rotar otro proceso.
	running := newSecretStore(pathFn)
	if _, err := running.get(); err != nil {
		t.Fatal(err)
	}
	rotated, err := newSecretStore(pathFn).rotate()
	if err != nil || rotated == first || !validSecret(rotated) {
		t.Fatalf("rotate = %q, %v", rotated, err)
	}
	if runtime.GOOS != "windows" {
		if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
			t.Errorf("permisos tras rotar = %o", info.Mode().Perm())
		}
	}
	if got, _ := running.get(); got != rotated {
		t.Errorf("el almacén en marcha no releyó el secreto rotado: %q != %q", got, rotated)
	}

	// Un fichero corrupto se regenera en lugar de aceptarse.
	if err := os.WriteFile(path, []byte("basura"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := running.get(); err != nil || !validSecret(got) {
		t.Errorf("fichero corrupto: %q, %v", got, err)
	}
}

func TestDefaultSecretPathFollowsStateDir(t *testing.T) {
	state := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", state)
	got, err := defaultSecretPath()
	if err != nil || got != filepath.Join(state, secretFileName) {
		t.Errorf("defaultSecretPath = %q, %v", got, err)
	}
}

func TestRequestSessionCodeOverHTTP(t *testing.T) {
	s, _, secret := sessionTarget(t)
	srv := httptest.NewServer(s.handler())
	defer srv.Close()
	p := srv.Listener.Addr().(*net.TCPAddr).Port
	code, err := RequestSessionCode(t.Context(), p, secret)
	if err != nil || code == "" {
		t.Fatalf("RequestSessionCode = %q, %v", code, err)
	}
	if _, err := RequestSessionCode(t.Context(), p, "otro-secreto"); err == nil {
		t.Error("con un secreto ajeno debía fallar")
	}
}

func TestSessionSecretNeverInAnyResponse(t *testing.T) {
	_, h, secret := sessionTarget(t)
	for _, target := range []string{"/api/health", "/api/session", "/auth?code=x", "/"} {
		rr := do(h, http.MethodGet, target, bearer(secret))
		if strings.Contains(rr.Body.String(), secret) || strings.Contains(strings.Join(rr.Header().Values("Set-Cookie"), ";"), secret) {
			t.Errorf("%s devuelve el secreto", target)
		}
	}
}
