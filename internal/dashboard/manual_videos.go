package dashboard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/httpdownload"
	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// Estados de un vídeo del manual en GET /api/manual/videos.
const (
	manualVideoPresent     = "present"
	manualVideoMissing     = "missing"
	manualVideoDownloading = "downloading"
	manualVideoFailed      = "failed"
)

// manualRawBase es el origen de los vídeos en la versión pública: el repositorio de GitHub, a
// una etiqueta o a main. Con un proyecto de GitLab fijado al compilar salen de él.
const manualRawBase = "https://raw.githubusercontent.com/IGutierrezZ/axiom"

// manualVideoTimeout es el plazo de la descarga de un vídeo, cuerpo incluido.
const manualVideoTimeout = 10 * time.Minute

var manualReleaseRef = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// ManualVideoStatus es el estado de un vídeo del manual.
type ManualVideoStatus struct {
	ID       string `json:"id"`
	Bytes    int64  `json:"bytes"`
	Status   string `json:"status"`
	Received int64  `json:"received"`
	Error    string `json:"error,omitempty"`
}

// ManualVideosResponse es la respuesta de GET y POST /api/manual/videos[/download].
type ManualVideosResponse struct {
	Running bool                `json:"running"`
	Videos  []ManualVideoStatus `json:"videos"`
}

// manualDownloads es el único trabajo de descarga de vídeos del proceso. Vive en el servicio y
// no en la petición: descargar tarda más que el WriteTimeout del servidor.
type manualDownloads struct {
	mu      sync.Mutex
	running bool
	// progress guarda, por id, el estado transitorio (downloading o failed); un vídeo sin entrada
	// se deduce del disco.
	progress map[string]ManualVideoStatus

	// baseURL y client los sustituyen las pruebas; vacío y nil usan el origen de esta versión y el
	// cliente por defecto.
	baseURL string
	client  *http.Client
}

// manualVideosDir es la carpeta de los vídeos descargados: <AxiomDir>/manual/videos.
func manualVideosDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil && system.Getenv("AXIOM_STATE_DIR") == "" {
		return "", err
	}
	return filepath.Join(system.AxiomDir(home), "manual", "videos"), nil
}

// manualRef es la etiqueta de la que se descarga: la versión si es exactamente vX.Y.Z; si no, main.
func manualRef(version string) string {
	if manualReleaseRef.MatchString(version) {
		return version
	}
	return "main"
}

// manualPresent dice si el MP4 existe con el tamaño del manifiesto.
func manualPresent(dir string, v manualVideo) bool {
	info, err := os.Stat(filepath.Join(dir, v.ID+".mp4"))
	return err == nil && info.Mode().IsRegular() && info.Size() == v.Bytes
}

// manualVideos devuelve el estado de cada vídeo del manifiesto.
func (s *Server) manualVideos() (ManualVideosResponse, error) {
	page := loadManual()
	if page.err != nil {
		return ManualVideosResponse{}, page.err
	}
	dir, err := manualVideosDir()
	if err != nil {
		return ManualVideosResponse{}, err
	}
	d := &s.manual
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.snapshotLocked(page.manifest, dir), nil
}

func (d *manualDownloads) snapshotLocked(manifest []manualVideo, dir string) ManualVideosResponse {
	out := ManualVideosResponse{Running: d.running, Videos: make([]ManualVideoStatus, 0, len(manifest))}
	for _, v := range manifest {
		if st, ok := d.progress[v.ID]; ok {
			out.Videos = append(out.Videos, st)
			continue
		}
		st := ManualVideoStatus{ID: v.ID, Bytes: v.Bytes, Status: manualVideoMissing}
		if manualPresent(dir, v) {
			st.Status = manualVideoPresent
			st.Received = v.Bytes
		}
		out.Videos = append(out.Videos, st)
	}
	return out
}

// ErrManualUnknownVideo indica que el id pedido no está en el manifiesto.
var ErrManualUnknownVideo = errors.New("vídeo desconocido")

// startManualDownload lanza la descarga de un vídeo o de todos los que faltan. Solo corre una a la
// vez: con una en curso devuelve su estado sin lanzar otra. Los ids se validan contra el manifiesto.
func (s *Server) startManualDownload(id string, all bool) (ManualVideosResponse, error) {
	page := loadManual()
	if page.err != nil {
		return ManualVideosResponse{}, page.err
	}
	var pending []manualVideo
	if all {
		pending = page.manifest
	} else {
		v, ok := page.byID[id]
		if !ok {
			return ManualVideosResponse{}, fmt.Errorf("%w: %q", ErrManualUnknownVideo, id)
		}
		pending = []manualVideo{v}
	}
	dir, err := manualVideosDir()
	if err != nil {
		return ManualVideosResponse{}, err
	}
	d := &s.manual
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.running {
		return d.snapshotLocked(page.manifest, dir), nil
	}
	var todo []manualVideo
	for _, v := range pending {
		if manualPresent(dir, v) {
			delete(d.progress, v.ID)
			continue
		}
		todo = append(todo, v)
	}
	if len(todo) == 0 {
		return d.snapshotLocked(page.manifest, dir), nil
	}
	if d.progress == nil {
		d.progress = map[string]ManualVideoStatus{}
	}
	for _, v := range todo {
		d.progress[v.ID] = ManualVideoStatus{ID: v.ID, Bytes: v.Bytes, Status: manualVideoDownloading}
	}
	d.running = true
	ref := manualRef(s.service.binaryVersion())
	go d.run(todo, dir, ref)
	return d.snapshotLocked(page.manifest, dir), nil
}

// run descarga uno tras otro los vídeos pendientes y deja en progress solo los fallos.
func (d *manualDownloads) run(todo []manualVideo, dir, ref string) {
	for _, v := range todo {
		err := d.fetch(v, dir, ref)
		d.mu.Lock()
		if err != nil {
			d.progress[v.ID] = ManualVideoStatus{ID: v.ID, Bytes: v.Bytes, Status: manualVideoFailed, Error: err.Error()}
		} else {
			delete(d.progress, v.ID)
		}
		d.mu.Unlock()
	}
	d.mu.Lock()
	d.running = false
	d.mu.Unlock()
}

func (d *manualDownloads) setReceived(id string, n int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if st, ok := d.progress[id]; ok && st.Status == manualVideoDownloading {
		st.Received = n
		d.progress[id] = st
	}
}

// progressWriter cuenta lo recibido y avisa del avance.
type progressWriter struct {
	n      int64
	onStep func(int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	p.onStep(p.n)
	return len(b), nil
}

// manualVideoURL es la descarga de un vídeo en ref y el nombre de quien la sirve. base es "" en
// producción: el proyecto de GitLab fijado al compilar o, sin él, GitHub.
func manualVideoURL(base, ref, id string) (url, server string, err error) {
	path := "docs/manual/videos/" + id + ".mp4"
	if base == "" {
		project, err := releaseorigin.GitLab()
		if err != nil {
			return "", "", err
		}
		if project != nil {
			return project.RawFileURL(ref, path), project.Host, nil
		}
		base = manualRawBase
	}
	return strings.TrimRight(base, "/") + "/" + ref + "/" + path, "GitHub", nil
}

// fetch descarga un vídeo a un temporal del mismo directorio, comprueba tamaño y SHA-256 y lo
// renombra. Ante cualquier fallo no deja fichero final ni temporal.
func (d *manualDownloads) fetch(v manualVideo, dir, ref string) (err error) {
	url, server, err := manualVideoURL(d.baseURL, ref, v.ID)
	if err != nil {
		return err
	}
	client := d.client
	if client == nil {
		client = &http.Client{Timeout: manualVideoTimeout, CheckRedirect: httpdownload.RefuseDowngrade}
	}

	ctx, cancel := context.WithTimeout(context.Background(), manualVideoTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	releaseorigin.Authorize(req)
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("no se pudo conectar con %s: %w", server, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if hint := releaseorigin.AccessHint(resp.StatusCode); hint != "" {
			return fmt.Errorf("%s respondió %d al pedir %s.mp4: %s", server, resp.StatusCode, v.ID, hint)
		}
		return fmt.Errorf("%s respondió %d al pedir %s.mp4", server, resp.StatusCode, v.ID)
	}
	if resp.ContentLength > v.Bytes {
		return fmt.Errorf("el vídeo %s supera el tamaño esperado (%d bytes)", v.ID, v.Bytes)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, v.ID+".*.part")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	hasher := sha256.New()
	pw := &progressWriter{onStep: func(n int64) { d.setReceived(v.ID, n) }}
	// Se lee un byte más que el manifiesto para distinguir «justo» de «se pasa».
	n, err := io.Copy(io.MultiWriter(tmp, hasher, pw), io.LimitReader(resp.Body, v.Bytes+1))
	if err != nil {
		return fmt.Errorf("la descarga de %s se interrumpió: %w", v.ID, err)
	}
	if n > v.Bytes {
		return fmt.Errorf("el vídeo %s supera el tamaño esperado (%d bytes)", v.ID, v.Bytes)
	}
	if n != v.Bytes {
		return fmt.Errorf("el vídeo %s llegó incompleto (%d de %d bytes)", v.ID, n, v.Bytes)
	}
	if hex.EncodeToString(hasher.Sum(nil)) != v.SHA256 {
		return fmt.Errorf("el vídeo %s no coincide con el SHA-256 del manifiesto", v.ID)
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, filepath.Join(dir, v.ID+".mp4"))
}

// serveManualVideo sirve con rangos un MP4 del manifiesto ya descargado; 404 si no está.
func (s *Server) serveManualVideo(w http.ResponseWriter, r *http.Request, v manualVideo) {
	dir, err := manualVideosDir()
	if err != nil || !manualPresent(dir, v) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(filepath.Join(dir, v.ID+".mp4"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(w, r, v.ID+".mp4", info.ModTime(), f)
}

// handleManualVideos responde GET /api/manual/videos: el estado de cada vídeo del manual.
func (s *Server) handleManualVideos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	st, err := s.manualVideos()
	if err != nil {
		s.respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "No se pudo leer el estado de los vídeos del manual"})
		return
	}
	s.respondJSON(w, http.StatusOK, st)
}

// handleManualVideosDownload responde POST /api/manual/videos/download con {"id":"…"} o
// {"all":true}: lanza el trabajo de fondo y contesta 202 con el estado.
func (s *Server) handleManualVideosDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if !s.isLocalRequest(r) {
		s.respondJSON(w, http.StatusForbidden, map[string]string{"error": "Petición rechazada: solo se admiten peticiones del propio dashboard"})
		return
	}
	var req struct {
		ID  string `json:"id"`
		All bool   `json:"all"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil || (req.ID == "" && !req.All) {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": `Cuerpo inválido: se esperaba {"id":"…"} o {"all":true}`})
		return
	}
	st, err := s.startManualDownload(req.ID, req.All)
	switch {
	case errors.Is(err, ErrManualUnknownVideo):
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": "Vídeo desconocido"})
		return
	case err != nil:
		s.respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "No se pudo iniciar la descarga"})
		return
	}
	s.respondJSON(w, http.StatusAccepted, st)
}
