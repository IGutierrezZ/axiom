package diagnostics

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/workspace"
)

const (
	// uiLogTailLines son las líneas de ui.log que entran en el paquete.
	uiLogTailLines = 200
	// uiLogTailBytes acota lo que se lee del final de ui.log.
	uiLogTailBytes = 256 << 10
)

// Bundle es lo que necesita WriteBundle para armar el paquete de diagnóstico.
type Bundle struct {
	// Report es el informe del doctor (sin anonimizar: WriteBundle lo anonimiza).
	Report Report
	// Version es la versión de Axiom que genera el paquete.
	Version string
	// Home es el directorio del usuario: en el paquete aparece como `~`.
	Home string
	// Root es la raíz del proyecto; "" sin proyecto. De ella sale el axiom.yaml.
	Root string
	// UILog es la ruta de ui.log; "" o un fichero que no existe lo dejan fuera.
	UILog string
	// Now es la fecha de generación.
	Now time.Time
}

// environment es environment.json: con qué se generó el paquete y qué falta.
type environment struct {
	Version     string   `json:"version"`
	OS          string   `json:"os"`
	Arch        string   `json:"arch"`
	GoVersion   string   `json:"go_version"`
	GeneratedAt string   `json:"generated_at"`
	Notes       []string `json:"notes,omitempty"`
}

// WriteBundle escribe en w el paquete de diagnóstico, un zip con doctor.json,
// environment.json y, si existen, el axiom.yaml del proyecto y las últimas líneas de
// ui.log. Todo va anonimizado: el HOME pasa a `~` y los secretos a [redactado]. No
// escribe nada en disco: la CLI guarda el resultado y el panel lo envía.
func WriteBundle(w io.Writer, b Bundle) error {
	red := newRedactor(b.Home)
	env := environment{
		Version:     b.Version,
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		GoVersion:   runtime.Version(),
		GeneratedAt: b.Now.UTC().Format(time.RFC3339),
	}
	files := map[string][]byte{}

	config, note := projectConfig(b.Root, red)
	if config != nil {
		files["axiom.yaml"] = config
	}
	if note != "" {
		env.Notes = append(env.Notes, note)
	}
	logTail, note := uiLogTail(b.UILog)
	if logTail != "" {
		files["ui.log"] = []byte(red.text(logTail))
	}
	if note != "" {
		env.Notes = append(env.Notes, red.text(note))
	}

	var err error
	if files["doctor.json"], err = json.MarshalIndent(red.report(b.Report), "", "  "); err != nil {
		return fmt.Errorf("serializar el informe: %w", err)
	}
	if files["environment.json"], err = json.MarshalIndent(env, "", "  "); err != nil {
		return fmt.Errorf("serializar el entorno: %w", err)
	}

	zw := zip.NewWriter(w)
	for _, name := range []string{"doctor.json", "environment.json", "axiom.yaml", "ui.log"} {
		data, ok := files[name]
		if !ok {
			continue
		}
		f, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: b.Now})
		if err != nil {
			return fmt.Errorf("añadir %s al paquete: %w", name, err)
		}
		if _, err := f.Write(data); err != nil {
			return fmt.Errorf("añadir %s al paquete: %w", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("cerrar el paquete: %w", err)
	}
	return nil
}

// projectConfig devuelve el axiom.yaml efectivo del proyecto, anonimizado, o una
// nota que explica por qué no entra.
func projectConfig(root string, red redactor) ([]byte, string) {
	if root == "" {
		return nil, "sin proyecto: no se incluye axiom.yaml"
	}
	loc, err := workspace.Locate(root)
	if err != nil || loc.ConfigPath == "" {
		return nil, "el proyecto no tiene axiom.yaml"
	}
	data, err := os.ReadFile(loc.ConfigPath)
	if err != nil {
		return nil, "no se pudo leer axiom.yaml: no se incluye"
	}
	out, ok := red.config(data)
	if !ok {
		return nil, "axiom.yaml no se pudo analizar: no se incluye"
	}
	return out, ""
}

// uiLogTail devuelve las últimas líneas de ui.log, o una nota si no hay.
func uiLogTail(path string) (string, string) {
	if path == "" || path == os.DevNull {
		return "", "sin ui.log"
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", "sin ui.log"
	}
	if err != nil {
		return "", "no se pudo leer ui.log"
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", "no se pudo leer ui.log"
	}
	start := info.Size() - uiLogTailBytes
	if start < 0 {
		start = 0
	}
	data, err := io.ReadAll(io.NewSectionReader(f, start, info.Size()-start))
	if err != nil {
		return "", "no se pudo leer ui.log"
	}
	lines := strings.Split(strings.TrimRight(string(bytes.ToValidUTF8(data, []byte("?"))), "\n"), "\n")
	if start > 0 && len(lines) > 1 {
		lines = lines[1:] // la primera línea leída puede estar cortada
	}
	if len(lines) > uiLogTailLines {
		lines = lines[len(lines)-uiLogTailLines:]
	}
	return strings.Join(lines, "\n") + "\n", ""
}

// UILogPath es la ruta de ui.log, el registro del panel, en el directorio de caché
// del usuario. No crea nada.
func UILogPath() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "axiom", "ui.log"), nil
}
