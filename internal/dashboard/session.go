package dashboard

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// Sesión del panel (F0-7). El servidor escucha en el bucle local, que comparten todos los procesos
// y todos los usuarios de la máquina: Host y Origin frenan al navegador, pero no a otro proceso
// local. Por eso toda la API exige una credencial: un secreto por usuario (fichero 0600 en el
// directorio de estado de Axiom) que solo conoce la CLI, y una cookie de sesión firmada con él que
// el navegador recibe al canjear un código de un solo uso.
const (
	// sessionCookieName es la cookie de sesión del navegador. Es HttpOnly: el JS nunca la ve.
	sessionCookieName = "axiom_session"
	// sessionCookieTTL es la vigencia de la cookie, y de la firma que lleva.
	sessionCookieTTL = 30 * 24 * time.Hour
	// sessionCodeTTL es la vigencia del código de un solo uso de /auth.
	sessionCodeTTL = 60 * time.Second
	// maxPendingCodes acota los códigos sin canjear en memoria.
	maxPendingCodes = 64

	secretFileName = "panel-secret"
	secretBytes    = 32

	// maxUsedCodes acota los códigos canjeados que se recuerdan hasta que caducan.
	maxUsedCodes = 4096
	// probeNonceBytes es el tamaño del reto de identidad de la CLI.
	probeNonceBytes = 32

	// pathChallenge es el reto de identidad; pathAuth, el canje del código.
	pathChallenge = "/api/session/challenge"
	pathAuth      = "/auth"
	pathHealth    = "/api/health"
)

// errSessionSecretMissing la devuelve el almacén cuando no puede cargar ni crear el secreto.
var errSessionSecretMissing = errors.New("no se pudo cargar el secreto de sesión del panel")

// secretStore lee y crea el secreto por usuario. Vuelve a leer el fichero cuando cambia (fecha o
// tamaño), de modo que una rotación hecha por otro proceso (`axiom ui --rotate-secret`) surte
// efecto en un servidor ya en marcha sin reiniciarlo.
type secretStore struct {
	pathFn func() (string, error)

	mu     sync.Mutex
	path   string
	value  string
	mtime  time.Time
	size   int64
	loaded bool
}

func newSecretStore(pathFn func() (string, error)) *secretStore {
	return &secretStore{pathFn: pathFn}
}

// defaultSecretPath es el fichero del secreto: bajo el directorio de estado de Axiom del usuario
// (AXIOM_STATE_DIR, o ~/.axiom).
func defaultSecretPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo determinar el directorio del usuario: %w", err)
	}
	return filepath.Join(system.AxiomDir(home), secretFileName), nil
}

// errSecretUnreadable indica que el fichero del secreto no existe o no es válido.
var errSecretUnreadable = errors.New("el secreto del panel no existe o no es válido")

// read devuelve el secreto del fichero sin escribir nada, con la caché por fecha y tamaño.
// existed dice si había fichero (aunque no fuera válido). Con st.mu tomado.
func (st *secretStore) read(path string) (value string, existed bool, err error) {
	if err := checkSecretPerms(path); err != nil {
		return "", false, fmt.Errorf("%w: %v", errSessionSecretMissing, err)
	}
	info, statErr := os.Stat(path)
	if statErr != nil {
		return "", false, errSecretUnreadable
	}
	if st.loaded && st.path == path && st.size == info.Size() && st.mtime.Equal(info.ModTime()) {
		return st.value, true, nil
	}
	if data, readErr := os.ReadFile(path); readErr == nil {
		if v := strings.TrimSpace(string(data)); validSecret(v) {
			st.remember(path, v)
			return v, true, nil
		}
	}
	return "", true, errSecretUnreadable
}

// load es la lectura de solo lectura del servidor: valida credenciales y responde al reto, pero
// nunca crea ni regenera el secreto. Sin secreto válido falla cerrado.
func (st *secretStore) load() (string, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	path, err := st.pathFn()
	if err != nil {
		return "", err
	}
	v, _, err := st.read(path)
	return v, err
}

// get devuelve el secreto vigente, creándolo si no existe o si el fichero es ilegible. Solo lo
// llama la CLI al arrancar `axiom ui` (y las pruebas): el servidor usa load.
func (st *secretStore) get() (string, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	path, err := st.pathFn()
	if err != nil {
		return "", err
	}
	v, existed, err := st.read(path)
	if err == nil {
		return v, nil
	}
	if !errors.Is(err, errSecretUnreadable) {
		return "", err
	}
	if existed {
		fmt.Fprintf(os.Stderr, "Aviso: el secreto del panel (%s) era ilegible o no válido: se regenera y las sesiones abiertas dejan de valer.\n", path)
	}
	return st.create(path)
}

// rotate genera un secreto nuevo y lo escribe de forma atómica; invalida toda sesión anterior.
func (st *secretStore) rotate() (string, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	path, err := st.pathFn()
	if err != nil {
		return "", err
	}
	if err := checkSecretPerms(path); err != nil {
		return "", fmt.Errorf("%w: %v", errSessionSecretMissing, err)
	}
	return st.create(path)
}

func (st *secretStore) create(path string) (string, error) {
	raw := make([]byte, secretBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("%w: %v", errSessionSecretMissing, err)
	}
	value := hex.EncodeToString(raw)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("%w: %v", errSessionSecretMissing, err)
	}
	if _, err := filemerge.WriteFileAtomicMode(path, []byte(value+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("%w: %v", errSessionSecretMissing, err)
	}
	st.remember(path, value)
	return value, nil
}

func (st *secretStore) remember(path, value string) {
	st.path, st.value, st.loaded = path, value, true
	if info, err := os.Stat(path); err == nil {
		st.mtime, st.size = info.ModTime(), info.Size()
	} else {
		st.loaded = false
	}
}

func validSecret(v string) bool {
	raw, err := hex.DecodeString(v)
	return err == nil && len(raw) == secretBytes
}

// LoadSessionSecret devuelve el secreto del panel del usuario, creándolo la primera vez.
func LoadSessionSecret() (string, error) {
	return newSecretStore(defaultSecretPath).get()
}

// RotateSessionSecret regenera el secreto del panel: todas las sesiones abiertas dejan de valer.
func RotateSessionSecret() (string, error) {
	return newSecretStore(defaultSecretPath).rotate()
}

// signSession firma el instante de emisión con el secreto.
func signSession(secret string, issuedAt int64) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("axiom-session:" + strconv.FormatInt(issuedAt, 10)))
	return strconv.FormatInt(issuedAt, 10) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// validSession comprueba firma y vigencia de una cookie: ni caducada ni con fecha futura.
func validSession(secret, value string, now time.Time) bool {
	stamp, _, ok := strings.Cut(value, ".")
	if !ok {
		return false
	}
	issued, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return false
	}
	if issued > now.Unix() || now.Sub(time.Unix(issued, 0)) > sessionCookieTTL {
		return false
	}
	return hmac.Equal([]byte(value), []byte(signSession(secret, issued)))
}

// codeBook recuerda los códigos de un solo uso ya canjeados hasta que caducan, para que ninguno
// valga dos veces. Los códigos no se guardan al acuñarlos: los acuña la CLI con el secreto.
type codeBook struct {
	mu   sync.Mutex
	used map[string]time.Time
}

// NewSessionCode acuña un código de un solo uso para entrar al panel que escucha en port:
// «<emitido>.<aleatorio>.<HMAC(secreto, "axiom-code:"+puerto+":"+emitido+":"+aleatorio)>». Lo
// acuña la CLI en local, sin HTTP: el secreto no sale del proceso. Va ligado al puerto, así que
// un servidor de otro puerto no puede canjearlo.
func NewSessionCode(secret string, port int, now time.Time) (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return codeFor(secret, port, now.Unix(), hex.EncodeToString(raw)), nil
}

func codeFor(secret string, port int, issued int64, nonce string) string {
	stamp := strconv.FormatInt(issued, 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("axiom-code:" + strconv.Itoa(port) + ":" + stamp + ":" + nonce))
	return stamp + "." + nonce + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// redeem valida y consume el código: firma con este puerto, dentro de su vigencia, sin fecha
// futura y no canjeado antes.
func (b *codeBook) redeem(secret string, port int, code string, now time.Time) bool {
	parts := strings.Split(code, ".")
	if len(parts) != 3 || len(parts[1]) != 32 {
		return false
	}
	issued, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || issued > now.Unix() || now.Sub(time.Unix(issued, 0)) > sessionCodeTTL {
		return false
	}
	if !hmac.Equal([]byte(code), []byte(codeFor(secret, port, issued, parts[1]))) {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used == nil {
		b.used = map[string]time.Time{}
	}
	for c, exp := range b.used {
		if !now.Before(exp) {
			delete(b.used, c)
		}
	}
	if _, seen := b.used[code]; seen || len(b.used) >= maxUsedCodes {
		return false
	}
	b.used[code] = time.Unix(issued, 0).Add(sessionCodeTTL)
	return true
}

func (s *Server) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// listenPort es el puerto en el que escucha este servidor: el enlazado o, sin servidor propio
// (pruebas con httptest), el de la conexión de la petición.
func (s *Server) listenPort(r *http.Request) int {
	if s.port != 0 {
		return s.port
	}
	if addr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
		if tcp, ok := addr.(*net.TCPAddr); ok {
			return tcp.Port
		}
	}
	return 0
}

// bearerToken extrae el token de «Authorization: Bearer <token>».
func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) < 7 || !strings.EqualFold(h[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(h[7:])
}

// hasSecret dice si la petición trae el propio secreto como Bearer. Es para automatización y
// pruebas: ningún cliente de Axiom lo envía.
func hasSecret(r *http.Request, secret string) bool {
	tok := bearerToken(r)
	return tok != "" && subtle.ConstantTimeCompare([]byte(tok), []byte(secret)) == 1
}

// authenticated dice si la petición trae una credencial válida: el Bearer o la cookie de sesión.
func (s *Server) authenticated(r *http.Request, secret string) bool {
	if hasSecret(r, secret) {
		return true
	}
	c, err := r.Cookie(sessionCookieName)
	return err == nil && validSession(secret, c.Value, s.clock())
}

// inAPISpace dice si la ruta, tal cual llega o ya normalizada, cae en /api o bajo /api/.
func inAPISpace(p string) bool {
	for _, candidate := range []string{p, path.Clean(p)} {
		if candidate == "/api" || strings.HasPrefix(candidate, "/api/") {
			return true
		}
	}
	return false
}

// needsSession niega por defecto: toda ruta de la API exige credencial salvo la lista blanca
// explícita (GET de la comprobación de vida y del reto de identidad), y solo si la ruta ya viene
// normalizada. Los assets estáticos y /auth son públicos.
func needsSession(r *http.Request) bool {
	p := r.URL.Path
	if !inAPISpace(p) {
		return false
	}
	if r.Method == http.MethodGet && (p == pathHealth || p == pathChallenge) {
		return false
	}
	return true
}

// requireSession aplica la credencial; devuelve false si ya respondió con el rechazo.
func (s *Server) requireSession(w http.ResponseWriter, r *http.Request) bool {
	if !needsSession(r) {
		return true
	}
	secret, err := s.secrets.load()
	if err != nil {
		s.respondSessionUnavailable(w)
		return false
	}
	if s.authenticated(r, secret) {
		return true
	}
	s.respondJSON(w, http.StatusUnauthorized, map[string]string{
		"code":  "session_required",
		"error": "La sesión del panel no es válida o ha caducado: ábrelo con `axiom ui`",
	})
	return false
}

func (s *Server) respondSessionUnavailable(w http.ResponseWriter) {
	s.respondJSON(w, http.StatusServiceUnavailable, map[string]string{
		"code":  "session_unavailable",
		"error": "No se pudo cargar el secreto de sesión del panel",
	})
}

// probeProof es la respuesta al reto: HMAC(secreto, "axiom-probe:"+puerto+":"+nonce), en hex.
// Va ligada al puerto en que escucha el servidor.
func probeProof(secret string, port int, nonce string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("axiom-probe:" + strconv.Itoa(port) + ":" + nonce))
	return hex.EncodeToString(mac.Sum(nil))
}

// validNonce exige hex de longitud fija (32 bytes).
func validNonce(n string) bool {
	if len(n) != 2*probeNonceBytes {
		return false
	}
	_, err := hex.DecodeString(n)
	return err == nil
}

// handleChallenge demuestra que este servidor conoce el secreto sin revelarlo: firma el reto de la
// CLI junto con su propio puerto. Es público (pasa la guarda Host/Origin, no la de sesión).
func (s *Server) handleChallenge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	nonce := r.URL.Query().Get("nonce")
	if !validNonce(nonce) {
		s.respondJSON(w, http.StatusBadRequest, map[string]string{"code": "bad_nonce", "error": "nonce inválido"})
		return
	}
	secret, err := s.secrets.load()
	if err != nil {
		s.respondSessionUnavailable(w)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	s.respondJSON(w, http.StatusOK, map[string]string{"proof": probeProof(secret, s.listenPort(r), nonce)})
}

// authRejectedPage es lo que ve el navegador con un enlace de sesión inválido, caducado o ya usado.
// Sin estilos ni scripts en línea: la CSP general no los admite.
const authRejectedPage = `<!doctype html>
<html lang="es"><head><meta charset="utf-8"><title>Enlace de sesión no válido</title></head>
<body><h1>Enlace de sesión no válido</h1>
<p>El enlace de sesión ha caducado o ya se usó. Abre el panel de nuevo con <code>axiom ui</code>.</p>
</body></html>
`

// handleAuth canjea el código de un solo uso: fija la cookie de sesión y redirige a la raíz.
func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	now := s.clock()
	secret, err := s.secrets.load()
	code := r.URL.Query().Get("code")
	if err != nil || code == "" || !s.codes.redeem(secret, s.listenPort(r), code, now) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(authRejectedPage))
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    signSession(secret, now.Unix()),
		Path:     "/",
		MaxAge:   int(sessionCookieTTL / time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// AuthURL es el enlace de entrada al panel con su código de un solo uso.
func AuthURL(port int, code string) string {
	return fmt.Sprintf("http://127.0.0.1:%d%s?code=%s", port, pathAuth, url.QueryEscape(code))
}
