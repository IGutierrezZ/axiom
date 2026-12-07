package dashboard

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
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
		{http.MethodGet, "/api/projects"},
		{http.MethodGet, "/api"},
		{http.MethodGet, "//api/x"},
		{http.MethodGet, "/api/../api/x"},
		{http.MethodPost, "/api/health"},
		{http.MethodGet, "/api/session/challenge/"},
		{http.MethodPost, "/api/session/challenge?nonce=00"},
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
	if rr := do(h, http.MethodGet, "/api/projects", bearer(secret)); rr.Code != http.StatusOK {
		t.Errorf("Bearer válido = %d, se esperaba 200", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/projects", bearer(secret+"x")); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer erróneo = %d, se esperaba 401", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/projects", bearer("")); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer vacío = %d, se esperaba 401", rr.Code)
	}
}

func TestSessionCookie(t *testing.T) {
	s, h, secret := sessionTarget(t)
	now := time.Now()
	s.now = func() time.Time { return now }

	good := signSession(secret, now.Unix())
	if rr := do(h, http.MethodGet, "/api/projects", cookie(good)); rr.Code != http.StatusOK {
		t.Errorf("cookie válida = %d, se esperaba 200", rr.Code)
	}
	stamp, mac, _ := strings.Cut(good, ".")
	// La manipulación cambia siempre el primer carácter de la firma: sustituir caracteres fijos
	// dejaba la cookie intacta cuando la firma ya terminaba en ellos.
	flipped := "A"
	if mac[0] == 'A' {
		flipped = "B"
	}
	bad := map[string]string{
		"manipulada":     stamp + "." + flipped + mac[1:],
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
		if rr := do(h, http.MethodGet, "/api/projects", cookie(v)); rr.Code != http.StatusUnauthorized {
			t.Errorf("cookie %s = %d, se esperaba 401", name, rr.Code)
		}
	}
	// Justo dentro de la vigencia sigue valiendo.
	edge := signSession(secret, now.Add(-sessionCookieTTL+time.Minute).Unix())
	if rr := do(h, http.MethodGet, "/api/projects", cookie(edge)); rr.Code != http.StatusOK {
		t.Errorf("cookie al borde de la vigencia = %d, se esperaba 200", rr.Code)
	}
}

func TestSessionCookieDiesWithRotation(t *testing.T) {
	s, h, secret := sessionTarget(t)
	old := signSession(secret, time.Now().Unix())
	if _, err := s.secrets.rotate(); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if rr := do(h, http.MethodGet, "/api/projects", cookie(old)); rr.Code != http.StatusUnauthorized {
		t.Errorf("cookie firmada con el secreto anterior = %d, se esperaba 401", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/api/projects", bearer(secret)); rr.Code != http.StatusUnauthorized {
		t.Errorf("Bearer del secreto anterior = %d, se esperaba 401", rr.Code)
	}
}

func TestAuthCodeSetsCookieAndIsSingleUse(t *testing.T) {
	_, h, secret := sessionTarget(t)
	code := localCode(t, secret, 0, time.Now())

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
	if got := do(h, http.MethodGet, "/api/projects", cookie(value)); got.Code != http.StatusOK {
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
	code := localCode(t, secret, 0, time.Now())

	now = now.Add(sessionCodeTTL + time.Second)
	rr := do(h, http.MethodGet, "/auth?code="+code, nil)
	if rr.Code != http.StatusUnauthorized || rr.Header().Get("Set-Cookie") != "" {
		t.Errorf("código caducado = %d con Set-Cookie %q", rr.Code, rr.Header().Get("Set-Cookie"))
	}
}

func TestAuthHostGuard(t *testing.T) {
	_, h, secret := sessionTarget(t)
	code := localCode(t, secret, 0, time.Now())
	rr := do(h, http.MethodGet, "/auth?code="+code, func(r *http.Request) { r.Host = "evil.example" })
	if rr.Code != http.StatusForbidden {
		t.Errorf("/auth con Host ajeno = %d, se esperaba 403", rr.Code)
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

func TestSessionSecretNeverInAnyResponse(t *testing.T) {
	_, h, secret := sessionTarget(t)
	for _, target := range []string{"/api/health", "/api/health", "/auth?code=x", "/"} {
		rr := do(h, http.MethodGet, target, bearer(secret))
		if strings.Contains(rr.Body.String(), secret) || strings.Contains(strings.Join(rr.Header().Values("Set-Cookie"), ";"), secret) {
			t.Errorf("%s devuelve el secreto", target)
		}
	}
}

// localCode acuña un código como lo hace la CLI y falla la prueba si no puede.
func localCode(t *testing.T, secret string, port int, at time.Time) string {
	t.Helper()
	code, err := NewSessionCode(secret, port, at)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func TestAuthRejectsCodeOfAnotherPortAndTampering(t *testing.T) {
	_, h, secret := sessionTarget(t)
	now := time.Now()
	// El servidor de la prueba valida con el puerto 0: uno acuñado para otro puerto no vale.
	for name, code := range map[string]string{
		"otro puerto":    localCode(t, secret, 47701, now),
		"otro secreto":   localCode(t, "otro-secreto", 0, now),
		"manipulado":     localCode(t, secret, 0, now) + "A",
		"futuro":         localCode(t, secret, 0, now.Add(time.Hour)),
		"sin partes":     "abc",
		"caducado":       localCode(t, secret, 0, now.Add(-sessionCodeTTL-time.Minute)),
		"nonce corto":    "1.ab." + strings.Repeat("A", 43),
		"firma vacía":    strings.Join(strings.Split(localCode(t, secret, 0, now), ".")[:2], ".") + ".",
		"sello alterado": "1" + localCode(t, secret, 0, now),
	} {
		rr := do(h, http.MethodGet, "/auth?code="+code, nil)
		if rr.Code != http.StatusUnauthorized || rr.Header().Get("Set-Cookie") != "" {
			t.Errorf("código %s = %d con Set-Cookie %q", name, rr.Code, rr.Header().Get("Set-Cookie"))
		}
	}
	// Uno válido y recién acuñado entra, una sola vez.
	good := localCode(t, secret, 0, now)
	if rr := do(h, http.MethodGet, "/auth?code="+good, nil); rr.Code != http.StatusSeeOther {
		t.Errorf("código válido = %d", rr.Code)
	}
	if rr := do(h, http.MethodGet, "/auth?code="+good, nil); rr.Code != http.StatusUnauthorized {
		t.Errorf("código reutilizado = %d", rr.Code)
	}
}

func TestAuthCodeBoundToRealListenPort(t *testing.T) {
	s, _, secret := sessionTarget(t)
	srv := httptest.NewServer(s.handler())
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(code string) int {
		resp, err := client.Get(srv.URL + "/auth?code=" + code)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := get(localCode(t, secret, port+1, time.Now())); got != http.StatusUnauthorized {
		t.Errorf("código de otro puerto = %d", got)
	}
	if got := get(localCode(t, secret, port, time.Now())); got != http.StatusSeeOther {
		t.Errorf("código del puerto real = %d", got)
	}
}

func TestChallengeVerifiesAndIsBoundToPort(t *testing.T) {
	_, h, secret := sessionTarget(t)
	nonce := strings.Repeat("ab", probeNonceBytes)
	rr := do(h, http.MethodGet, "/api/session/challenge?nonce="+nonce, nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("reto = %d %q", rr.Code, rr.Body.String())
	}
	if !strings.Contains(rr.Body.String(), probeProof(secret, 0, nonce)) {
		t.Errorf("la prueba no coincide con la esperada: %q", rr.Body.String())
	}
	if strings.Contains(rr.Body.String(), probeProof(secret, 1234, nonce)) || strings.Contains(rr.Body.String(), secret) {
		t.Error("la prueba no puede valer para otro puerto ni contener el secreto")
	}
	for _, bad := range []string{"", "zz", strings.Repeat("g", 2*probeNonceBytes), strings.Repeat("ab", probeNonceBytes+1), "ab"} {
		if got := do(h, http.MethodGet, "/api/session/challenge?nonce="+bad, nil); got.Code != http.StatusBadRequest {
			t.Errorf("nonce %q = %d, se esperaba 400", bad, got.Code)
		}
	}
	if got := do(h, http.MethodGet, "/api/session/challenge?nonce="+nonce, func(r *http.Request) { r.Host = "evil.example" }); got.Code != http.StatusForbidden {
		t.Errorf("reto con Host ajeno = %d, se esperaba 403", got.Code)
	}
}

// Un impostor que ocupa el puerto no recibe nada derivado del secreto: la sonda no envía
// Authorization ni cookies, y todo intento de suplantación se da por ajeno.
func TestProbeNeverSendsCredentialsAndRejectsImpostors(t *testing.T) {
	ctx := t.Context()
	real, _, secret := sessionTarget(t)
	realSrv := httptest.NewServer(real.handler())
	defer realSrv.Close()
	realPort := realSrv.Listener.Addr().(*net.TCPAddr).Port

	var mu sync.Mutex
	var seen []http.Header
	record := func(r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Header.Clone())
		mu.Unlock()
	}
	health := func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"service":"axiom-dashboard"}`)) }
	impostors := map[string]http.HandlerFunc{
		"solo health": func(w http.ResponseWriter, r *http.Request) {
			record(r)
			if r.URL.Path == "/api/health" {
				health(w)
				return
			}
			w.WriteHeader(http.StatusOK)
		},
		"firma incorrecta": func(w http.ResponseWriter, r *http.Request) {
			record(r)
			if r.URL.Path == "/api/health" {
				health(w)
				return
			}
			_, _ = w.Write([]byte(`{"proof":"` + strings.Repeat("0", 64) + `"}`))
		},
		"reenvia el reto al servidor real": func(w http.ResponseWriter, r *http.Request) {
			record(r)
			if r.URL.Path == "/api/health" {
				health(w)
				return
			}
			resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d%s?%s", realPort, r.URL.Path, r.URL.RawQuery))
			if err != nil {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			_, _ = io.Copy(w, resp.Body)
		},
	}
	for name, handler := range impostors {
		srv := httptest.NewServer(handler)
		got, err := ProbeAxiom(ctx, srv.Listener.Addr().(*net.TCPAddr).Port, secret)
		srv.Close()
		if err != nil || got != ProbeForeign {
			t.Errorf("impostor %q = %v, %v; se esperaba ProbeForeign", name, got, err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(seen) == 0 {
		t.Fatal("el impostor no recibió peticiones")
	}
	for _, h := range seen {
		if h.Get("Authorization") != "" || h.Get("Cookie") != "" {
			t.Errorf("la sonda envió credenciales: %v", h)
		}
	}
	// El servidor real, en su propio puerto, sí supera el reto.
	if got, err := ProbeAxiom(ctx, realPort, secret); err != nil || got != ProbeOurs {
		t.Errorf("servidor propio = %v, %v; se esperaba ProbeOurs", got, err)
	}
	if got, _ := ProbeAxiom(ctx, realPort, "otro-secreto"); got != ProbeForeign {
		t.Errorf("servidor con otro secreto = %v; se esperaba ProbeForeign", got)
	}
}

func TestSecretPermissionsRejectedOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("en Windows el fichero hereda la ACL del perfil")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "panel-secret")
	pathFn := func() (string, error) { return path, nil }
	if _, err := newSecretStore(pathFn).get(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := newSecretStore(pathFn).get(); err == nil || !strings.Contains(err.Error(), "permisos") {
		t.Errorf("fichero con permisos abiertos: err = %v", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	if _, err := newSecretStore(pathFn).get(); err == nil {
		t.Error("directorio escribible por otros debía rechazarse")
	}
	_ = os.Chmod(dir, 0o700)
}
