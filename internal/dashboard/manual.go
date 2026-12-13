package dashboard

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v4/docs/manual"
)

// manualVideo es una entrada de docs/manual/videos.json: identidad, tamaño y SHA-256 de un MP4.
type manualVideo struct {
	ID     string `json:"id"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// manualPage es el manual ya preparado para servirlo desde el panel.
type manualPage struct {
	html     []byte
	csp      string
	manifest []manualVideo
	byID     map[string]manualVideo
	err      error
}

var (
	manualOnce   sync.Once
	manualCached manualPage
)

// Reescrituras del HTML del manual al servirlo desde el panel.
const (
	manualFontsRelative = "../../internal/dashboard/assets/fonts/"
	manualFontsPanel    = "/fonts/"
	manualPanelMeta     = `<meta name="axiom-panel" content="1">`
)

// loadManual prepara el manual una sola vez: normaliza los saltos de línea (el navegador hace lo
// mismo al calcular el hash del script), reescribe la ruta de las fuentes, marca la página como
// servida por el panel y calcula la CSP con el hash del script en línea.
func loadManual() *manualPage {
	manualOnce.Do(func() {
		manualCached = buildManualPage()
	})
	return &manualCached
}

func buildManualPage() manualPage {
	var p manualPage
	raw, err := manual.Files.ReadFile("index.html")
	if err != nil {
		p.err = err
		return p
	}
	doc := bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n"))
	doc = bytes.ReplaceAll(doc, []byte("\r"), []byte("\n"))
	doc = bytes.ReplaceAll(doc, []byte(manualFontsRelative), []byte(manualFontsPanel))

	head := bytes.Index(doc, []byte("<head>"))
	if head < 0 {
		p.err = errors.New("el manual no tiene <head>")
		return p
	}
	head += len("<head>")
	doc = append(append(append([]byte(nil), doc[:head]...), []byte("\n"+manualPanelMeta)...), doc[head:]...)

	open := bytes.Index(doc, []byte("<script>"))
	if open < 0 {
		p.err = errors.New("el manual no tiene script en línea")
		return p
	}
	open += len("<script>")
	closeAt := bytes.Index(doc[open:], []byte("</script>"))
	if closeAt < 0 {
		p.err = errors.New("el script en línea del manual no se cierra")
		return p
	}
	sum := sha256.Sum256(doc[open : open+closeAt])
	p.csp = "default-src 'self'; script-src 'self' 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'; " +
		"style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; media-src 'self'; " +
		"connect-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	p.html = doc

	manifestRaw, err := manual.Files.ReadFile("videos.json")
	if err != nil {
		p.err = err
		return p
	}
	var m struct {
		Videos []manualVideo `json:"videos"`
	}
	if err := json.Unmarshal(manifestRaw, &m); err != nil {
		p.err = err
		return p
	}
	p.manifest = m.Videos
	p.byID = make(map[string]manualVideo, len(m.Videos))
	for _, v := range m.Videos {
		p.byID[v.ID] = v
	}
	return p
}

// handleManual sirve GET|HEAD /manual/ y /manual/index.html con la CSP propia del manual.
func (s *Server) handleManual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/manual/" && r.URL.Path != "/manual/index.html" {
		http.NotFound(w, r)
		return
	}
	page := loadManual()
	if page.err != nil {
		http.Error(w, "Manual no disponible", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Security-Policy", page.csp)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Length", strconv.Itoa(len(page.html)))
	h.Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(page.html)
	}
}

// handleManualVideoFile sirve GET|HEAD /manual/videos/<id>.jpg (portada embebida) y
// /manual/videos/<id>.mp4 (vídeo descargado, con rangos). El id debe estar en el manifiesto: la
// ruta de disco la construye el servidor con el id del manifiesto, nunca con el texto de la petición.
func (s *Server) handleManualVideoFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	page := loadManual()
	name := strings.TrimPrefix(r.URL.Path, "/manual/videos/")
	ext := path.Ext(name)
	video, known := page.byID[strings.TrimSuffix(name, ext)]
	if page.err != nil || !known || (ext != ".jpg" && ext != ".mp4") || strings.Contains(name, "/") {
		http.NotFound(w, r)
		return
	}
	switch ext {
	case ".jpg":
		data, err := manual.Files.ReadFile("videos/" + video.ID + ".jpg")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write(data)
		}
	case ".mp4":
		s.serveManualVideo(w, r, video)
	}
}

// registerManualRoutes registra el manual embebido y la API de sus vídeos.
func (s *Server) registerManualRoutes() {
	s.mux.HandleFunc("/api/manual/videos", s.handleManualVideos)
	s.mux.HandleFunc("/api/manual/videos/download", s.handleManualVideosDownload)
	s.mux.HandleFunc("/manual/", s.handleManual)
	s.mux.HandleFunc("/manual/videos/", s.handleManualVideoFile)
}
