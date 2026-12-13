package dashboard

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/docs/manual"
)

// Sin t.Parallel: estas pruebas fijan AXIOM_STATE_DIR y sustituyen el manifiesto del proceso.

func TestManualPageIsServedWithItsOwnCSP(t *testing.T) {
	_, h := securityTarget(t)
	for _, target := range []string{"/manual/", "/manual/index.html"} {
		rr := requestFrom(h, http.MethodGet, target, "", "127.0.0.1", "")
		if rr.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", target, rr.Code)
		}
		body := rr.Body.String()
		if !strings.Contains(rr.Header().Get("Content-Type"), "text/html") {
			t.Errorf("%s: Content-Type = %q", target, rr.Header().Get("Content-Type"))
		}
		csp := rr.Header().Values("Content-Security-Policy")
		if len(csp) != 1 {
			t.Fatalf("%s: se esperaba una sola CSP, hay %v", target, csp)
		}
		open := strings.Index(body, "<script>") + len("<script>")
		end := strings.Index(body[open:], "</script>")
		if open < len("<script>") || end < 0 {
			t.Fatalf("%s: no se encontró el script en línea", target)
		}
		sum := sha256.Sum256([]byte(body[open : open+end]))
		for _, want := range []string{
			"default-src 'self'",
			"script-src 'self' 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'",
			"style-src 'self' 'unsafe-inline'",
			"img-src 'self' data:",
			"font-src 'self'",
			"media-src 'self'",
			"connect-src 'self'",
			"object-src 'none'",
			"base-uri 'none'",
			"form-action 'self'",
			"frame-ancestors 'none'",
		} {
			if !strings.Contains(csp[0], want) {
				t.Errorf("%s: la CSP no contiene %q: %s", target, want, csp[0])
			}
		}
		if !strings.Contains(body, `<meta name="axiom-panel" content="1">`) {
			t.Errorf("%s: falta la marca axiom-panel", target)
		}
		if strings.Contains(body, "../../internal/dashboard/assets/fonts/") || !strings.Contains(body, `url("/fonts/`) {
			t.Errorf("%s: las fuentes no se reescribieron a /fonts/", target)
		}
		if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q", target, got)
		}
	}
}

func TestManualPageRejectsOtherPathsAndMethods(t *testing.T) {
	_, h := securityTarget(t)
	if rr := requestFrom(h, http.MethodGet, "/manual/otra.html", "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
		t.Errorf("GET /manual/otra.html = %d, se esperaba 404", rr.Code)
	}
	if rr := requestFrom(h, http.MethodPost, "/manual/", "", "127.0.0.1", ""); rr.Code != http.StatusMethodNotAllowed && rr.Code != http.StatusForbidden {
		t.Errorf("POST /manual/ = %d, se esperaba 405 o 403", rr.Code)
	}
}

func TestManualPostersComeFromTheBinary(t *testing.T) {
	_, h := securityTarget(t)
	want, err := manual.Files.ReadFile("videos/00-bienvenida.jpg")
	if err != nil {
		t.Fatal(err)
	}
	rr := requestFrom(h, http.MethodGet, "/manual/videos/00-bienvenida.jpg", "", "127.0.0.1", "")
	if rr.Code != http.StatusOK || rr.Header().Get("Content-Type") != "image/jpeg" || rr.Body.Len() != len(want) {
		t.Fatalf("portada: estado %d, tipo %q, %d bytes (esperaba %d)", rr.Code, rr.Header().Get("Content-Type"), rr.Body.Len(), len(want))
	}
	for _, target := range []string{"/manual/videos/no-existe.jpg", "/manual/videos/00-bienvenida.png", "/manual/videos/"} {
		if rr := requestFrom(h, http.MethodGet, target, "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, se esperaba 404", target, rr.Code)
		}
	}
}

func TestManualRef(t *testing.T) {
	for version, want := range map[string]string{
		"v4.12.3":        "v4.12.3",
		"dev":            "main",
		"":               "main",
		"4.12.3":         "main",
		"v4.12.3-rc.1":   "main",
		"main@abc1234":   "main",
		"v4.12.3+dirty":  "main",
		"v4.12.3/../x":   "main",
		"v4.12.3\n/etc/": "main",
	} {
		if got := manualRef(version); got != want {
			t.Errorf("manualRef(%q) = %q, se esperaba %q", version, got, want)
		}
	}
}

// manualFixture deja el manifiesto con un solo vídeo de prueba, el estado en un directorio temporal
// y un servidor cuyo origen de vídeos es origin. Devuelve el servidor, su handler y la carpeta
// de vídeos.
func manualFixture(t *testing.T, video manualVideo, origin http.Handler) (*Server, http.Handler, string) {
	t.Helper()
	state := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", state)

	page := loadManual()
	oldManifest, oldByID := page.manifest, page.byID
	page.manifest = []manualVideo{video}
	page.byID = map[string]manualVideo{video.ID: video}
	t.Cleanup(func() { page.manifest, page.byID = oldManifest, oldByID })

	srv := httptest.NewServer(origin)
	t.Cleanup(srv.Close)
	s := NewServer(NewService(t.TempDir()))
	s.manual.baseURL = srv.URL
	return s, s.authedHandler(), filepath.Join(state, "manual", "videos")
}

func manualPayload(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + 3)
	}
	return b
}

func manualEntry(id string, payload []byte) manualVideo {
	sum := sha256.Sum256(payload)
	return manualVideo{ID: id, Bytes: int64(len(payload)), SHA256: hex.EncodeToString(sum[:])}
}

func manualStatuses(t *testing.T, h http.Handler) ManualVideosResponse {
	t.Helper()
	rr := requestFrom(h, http.MethodGet, "/api/manual/videos", "", "127.0.0.1", "")
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/manual/videos = %d: %s", rr.Code, rr.Body.String())
	}
	var st ManualVideosResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

// waitManual espera a que el vídeo deje de descargarse y devuelve su estado.
func waitManual(t *testing.T, h http.Handler, id string) ManualVideoStatus {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		st := manualStatuses(t, h)
		for _, v := range st.Videos {
			if v.ID == id && v.Status != manualVideoDownloading && !st.Running {
				return v
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("la descarga de %s no terminó a tiempo", id)
	return ManualVideoStatus{}
}

func postManualDownload(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	return requestFrom(h, http.MethodPost, "/api/manual/videos/download", body, "127.0.0.1", "")
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func TestManualVideoDownloadVerifiesAndServes(t *testing.T) {
	payload := manualPayload(4096)
	var gotPath string
	_, h, dir := manualFixture(t, manualEntry("99-prueba", payload), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write(payload)
	}))

	before := manualStatuses(t, h)
	if len(before.Videos) != 1 || before.Videos[0].Status != manualVideoMissing || before.Videos[0].Bytes != int64(len(payload)) {
		t.Fatalf("estado inicial = %+v", before)
	}
	if rr := requestFrom(h, http.MethodGet, "/manual/videos/99-prueba.mp4", "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
		t.Fatalf("un vídeo sin descargar debe dar 404, dio %d", rr.Code)
	}

	rr := postManualDownload(t, h, `{"id":"99-prueba"}`)
	if rr.Code != http.StatusAccepted {
		t.Fatalf("POST download = %d: %s", rr.Code, rr.Body.String())
	}
	if st := waitManual(t, h, "99-prueba"); st.Status != manualVideoPresent || st.Received != int64(len(payload)) {
		t.Fatalf("estado final = %+v", st)
	}
	if gotPath != "/main/docs/manual/videos/99-prueba.mp4" {
		t.Errorf("ruta pedida al origen = %q", gotPath)
	}
	if names := dirEntries(t, dir); len(names) != 1 || names[0] != "99-prueba.mp4" {
		t.Errorf("la carpeta de destino contiene %v, solo debe estar el MP4 final", names)
	}

	full := requestFrom(h, http.MethodGet, "/manual/videos/99-prueba.mp4", "", "127.0.0.1", "")
	if full.Code != http.StatusOK || full.Header().Get("Content-Type") != "video/mp4" || full.Body.Len() != len(payload) {
		t.Fatalf("GET mp4: estado %d, tipo %q, %d bytes", full.Code, full.Header().Get("Content-Type"), full.Body.Len())
	}
	req := httptest.NewRequest(http.MethodGet, "/manual/videos/99-prueba.mp4", nil)
	req.Host = "127.0.0.1"
	req.Header.Set("Range", "bytes=0-3")
	part := httptest.NewRecorder()
	h.ServeHTTP(part, req)
	if part.Code != http.StatusPartialContent || part.Body.Len() != 4 {
		t.Fatalf("GET con rango: estado %d, %d bytes", part.Code, part.Body.Len())
	}
}

func TestManualVideoDownloadRejectsWrongHash(t *testing.T) {
	payload := manualPayload(2048)
	wrong := append([]byte(nil), payload...)
	wrong[10] ^= 0xff
	_, h, dir := manualFixture(t, manualEntry("99-prueba", payload), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(wrong)
	}))
	if rr := postManualDownload(t, h, `{"all":true}`); rr.Code != http.StatusAccepted {
		t.Fatalf("POST download = %d", rr.Code)
	}
	st := waitManual(t, h, "99-prueba")
	if st.Status != manualVideoFailed || !strings.Contains(st.Error, "SHA-256") {
		t.Fatalf("estado = %+v, se esperaba failed por SHA-256", st)
	}
	if names := dirEntries(t, dir); len(names) != 0 {
		t.Errorf("no debe quedar fichero final ni temporal, hay %v", names)
	}
	if rr := requestFrom(h, http.MethodGet, "/manual/videos/99-prueba.mp4", "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
		t.Errorf("GET mp4 tras un hash incorrecto = %d, se esperaba 404", rr.Code)
	}
}

func TestManualVideoDownloadStopsAboveManifestSize(t *testing.T) {
	payload := manualPayload(2048)
	bigger := append(append([]byte(nil), payload...), manualPayload(512)...)
	for name, origin := range map[string]http.HandlerFunc{
		"con Content-Length": func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(bigger) },
		"troceado": func(w http.ResponseWriter, r *http.Request) {
			// Sin Content-Length: el servidor corta por lo recibido, no por la cabecera.
			_, _ = w.Write(bigger[:1024])
			w.(http.Flusher).Flush()
			_, _ = w.Write(bigger[1024:])
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, h, dir := manualFixture(t, manualEntry("99-prueba", payload), origin)
			if rr := postManualDownload(t, h, `{"id":"99-prueba"}`); rr.Code != http.StatusAccepted {
				t.Fatalf("POST download = %d", rr.Code)
			}
			st := waitManual(t, h, "99-prueba")
			if st.Status != manualVideoFailed || !strings.Contains(st.Error, "supera") {
				t.Fatalf("estado = %+v, se esperaba failed por tamaño", st)
			}
			if names := dirEntries(t, dir); len(names) != 0 {
				t.Errorf("no debe quedar fichero, hay %v", names)
			}
		})
	}
}

func TestManualVideoDownloadReportsHTTPFailure(t *testing.T) {
	payload := manualPayload(512)
	_, h, dir := manualFixture(t, manualEntry("99-prueba", payload), http.HandlerFunc(http.NotFound))
	postManualDownload(t, h, `{"id":"99-prueba"}`)
	st := waitManual(t, h, "99-prueba")
	if st.Status != manualVideoFailed || !strings.Contains(st.Error, "404") {
		t.Fatalf("estado = %+v, se esperaba failed con el 404", st)
	}
	if names := dirEntries(t, dir); len(names) != 0 {
		t.Errorf("no debe quedar fichero, hay %v", names)
	}
}

func TestManualVideoDownloadRejectsUnknownOrMalformedRequests(t *testing.T) {
	_, h, dir := manualFixture(t, manualEntry("99-prueba", manualPayload(64)), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("no debía pedirse nada al origen: %s", r.URL.Path)
	}))
	for _, body := range []string{`{"id":"desconocido"}`, `{"id":"../../x"}`, `{"id":"99-prueba.mp4"}`, `{}`, `no es json`, ``} {
		if rr := postManualDownload(t, h, body); rr.Code != http.StatusBadRequest {
			t.Errorf("POST download %q = %d, se esperaba 400", body, rr.Code)
		}
	}
	if rr := requestFrom(h, http.MethodPost, "/api/manual/videos/download", `{"all":true}`, "evil.example", ""); rr.Code != http.StatusForbidden {
		t.Errorf("POST con Host ajeno = %d, se esperaba 403", rr.Code)
	}
	if rr := requestFrom(h, http.MethodGet, "/api/manual/videos/download", "", "127.0.0.1", ""); rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET download = %d, se esperaba 405", rr.Code)
	}
	for _, target := range []string{"/manual/videos/desconocido.mp4", "/manual/videos/99-prueba.mp4/x"} {
		if rr := requestFrom(h, http.MethodGet, target, "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, se esperaba 404", target, rr.Code)
		}
	}
	if names := dirEntries(t, dir); len(names) != 0 {
		t.Errorf("no debe crearse nada, hay %v", names)
	}
}

func TestManualVideoWithWrongSizeCountsAsMissing(t *testing.T) {
	payload := manualPayload(1024)
	_, h, dir := manualFixture(t, manualEntry("99-prueba", payload), http.HandlerFunc(http.NotFound))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "99-prueba.mp4"), payload[:100], 0o644); err != nil {
		t.Fatal(err)
	}
	if st := manualStatuses(t, h); st.Videos[0].Status != manualVideoMissing {
		t.Errorf("un fichero de otro tamaño debe contar como ausente: %+v", st.Videos[0])
	}
	if rr := requestFrom(h, http.MethodGet, "/manual/videos/99-prueba.mp4", "", "127.0.0.1", ""); rr.Code != http.StatusNotFound {
		t.Errorf("GET mp4 truncado = %d, se esperaba 404", rr.Code)
	}
	if err := os.WriteFile(filepath.Join(dir, "99-prueba.mp4"), payload, 0o644); err != nil {
		t.Fatal(err)
	}
	if st := manualStatuses(t, h); st.Videos[0].Status != manualVideoPresent {
		t.Errorf("el fichero íntegro debe contar como presente: %+v", st.Videos[0])
	}
}

// La barra lateral enlaza el manual en una pestaña nueva, al pie de Plataforma.
func TestSidebarLinksToTheManualInANewTab(t *testing.T) {
	raw, err := AssetsFS.ReadFile("assets/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(raw)
	link := `<a class="nav-item" href="/manual/" target="_blank" rel="noopener">`
	at := strings.Index(html, link)
	if at < 0 {
		t.Fatalf("falta el enlace al manual en la barra lateral: %s", link)
	}
	platform := strings.Index(html, `<span class="nav-label">Plataforma</span>`)
	if platform < 0 || at < platform || at > strings.Index(html[platform:], "</nav>")+platform {
		t.Errorf("el enlace al manual debe estar en el grupo Plataforma")
	}
	if !strings.Contains(html[at:at+300], "Manual") {
		t.Errorf("el enlace al manual no lleva el texto «Manual»")
	}
}
