package dashboard

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
)

// openBridgeFileName es la página puente que abre el navegador en vez de la URL con el código.
const openBridgeFileName = "ui-open.html"

// openBridgeCleanupGrace es el margen tras la vigencia del código para borrar la página puente.
const openBridgeCleanupGrace = 5 * time.Second

// openBridgePath es la ruta de la página puente, junto al secreto del usuario.
func openBridgePath() (string, error) {
	secret, err := defaultSecretPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(secret), openBridgeFileName), nil
}

// bridgePage es la página que redirige a la URL de canje. La URL sale de valores propios (puerto
// y código acuñado aquí), pero se escapa igualmente: en atributo HTML y como literal de JS.
func bridgePage(target string) []byte {
	attr := html.EscapeString(target)
	literal, _ := json.Marshal(target) // json.Marshal escapa <, > y & dentro del literal
	return []byte(`<!doctype html>
<html lang="es"><head><meta charset="utf-8">
<meta http-equiv="refresh" content="0;url=` + attr + `">
<title>Abriendo el panel de Axiom</title></head>
<body><p>Abriendo el panel de Axiom… Si no se abre, <a href="` + attr + `">pulsa aquí</a>.</p>
<script>location.replace(` + string(literal) + `)</script>
</body></html>
`)
}

// WriteOpenBridge escribe la página puente que lleva al enlace de entrada del panel y devuelve su
// ruta. El navegador se abre con esa ruta, no con la URL: así el código de un solo uso no aparece
// en los argumentos de ningún proceso (`/proc/<pid>/cmdline` lo lee cualquier usuario del equipo).
// Vive en el directorio de estado del usuario, con las mismas comprobaciones de propietario y
// permisos que el secreto, modo 0600 y escritura atómica; se sobrescribe cada vez.
func WriteOpenBridge(port int, code string) (string, error) {
	path, err := openBridgePath()
	if err != nil {
		return "", err
	}
	if err := checkSecretPerms(path); err != nil {
		return "", fmt.Errorf("no se pudo preparar la página de entrada del panel: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", fmt.Errorf("no se pudo preparar la página de entrada del panel: %w", err)
	}
	if _, err := filemerge.WriteFileAtomicMode(path, bridgePage(AuthURL(port, code)), 0o600); err != nil {
		return "", fmt.Errorf("no se pudo escribir la página de entrada del panel: %w", err)
	}
	return path, nil
}

// ScheduleOpenBridgeCleanup borra la página puente cuando el código ya ha caducado. Solo sirve a
// un proceso que siga vivo (el servidor en primer plano); los que salen enseguida la dejan, porque
// caduca sola: pasados 60 s su código no se canjea.
func ScheduleOpenBridgeCleanup() {
	time.AfterFunc(sessionCodeTTL+openBridgeCleanupGrace, func() {
		if path, err := openBridgePath(); err == nil {
			_ = os.Remove(path)
		}
	})
}
