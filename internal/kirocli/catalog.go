// Package kirocli lee de Kiro CLI la lista de modelos de la cuenta de la persona.
//
// Kiro no deja ningún fichero local con esa lista: la única fuente es
// `kiro-cli chat --list-models --format json`, que además necesita una sesión iniciada
// con `kiro-cli login`, independiente de la del IDE de Kiro.
package kirocli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	binaryName = "kiro-cli"
	// listTimeout acota la consulta entera: la CLI habla con el servicio de Kiro.
	listTimeout = 20 * time.Second
	// maxOutput acota lo que se lee de cada salida; una lista de modelos es de pocos KiB.
	maxOutput = 1 << 20
	// waitDelay acota cuánto espera Wait a las tuberías si un descendiente las mantiene abiertas.
	waitDelay = 2 * time.Second
)

// Kind clasifica por qué no se pudo leer la lista de modelos de Kiro CLI.
type Kind string

const (
	KindMissingBinary    Kind = "missing_binary"
	KindNotLoggedIn      Kind = "not_logged_in"
	KindTimeout          Kind = "timeout"
	KindCommandFailed    Kind = "command_failed"
	KindOutputTooLarge   Kind = "output_too_large"
	KindUnreadableOutput Kind = "unreadable_output"
	KindEmptyCatalog     Kind = "empty_catalog"
)

// Error expone una categoría y nunca la salida del comando.
type Error struct{ Kind Kind }

func (e *Error) Error() string { return string(e.Kind) }

// Se sustituyen en las pruebas para no ejecutar el binario real.
var (
	lookPath = exec.LookPath
	runList  = runBounded
)

// ListModels devuelve los identificadores de modelo que Kiro CLI ofrece a la cuenta, con el
// modelo por defecto primero si la CLI lo indica. Los fallos son *Error.
func ListModels(ctx context.Context) ([]string, error) {
	path, err := resolveBinary()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()
	stdout, stderr, runErr := runList(ctx, path, []string{"chat", "--list-models", "--format", "json"})
	var kindErr *Error
	switch {
	case errors.As(runErr, &kindErr):
		return nil, kindErr
	case mentionsNotLoggedIn(stdout) || mentionsNotLoggedIn(stderr):
		return nil, &Error{Kind: KindNotLoggedIn}
	case ctx.Err() != nil:
		return nil, &Error{Kind: KindTimeout}
	case runErr != nil:
		return nil, &Error{Kind: KindCommandFailed}
	}
	return parseModels(stdout)
}

// resolveBinary busca kiro-cli en el PATH. En Windows el instalador lo deja en
// %LOCALAPPDATA%\Kiro-Cli y añade esa carpeta al PATH del usuario, pero un proceso que ya
// estaba en marcha (como el panel) no la ve hasta reiniciarse: se prueba también ahí.
func resolveBinary() (string, error) {
	if path, err := lookPath(binaryName); err == nil {
		return path, nil
	}
	if runtime.GOOS == "windows" {
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			candidate := filepath.Join(dir, "Kiro-Cli", binaryName+".exe")
			if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
				return candidate, nil
			}
		}
	}
	return "", &Error{Kind: KindMissingBinary}
}

// mentionsNotLoggedIn reconoce el aviso de Kiro CLI sin sesión («Not logged in. Set the
// KIRO_API_KEY environment variable or run `kiro-cli login` first.»).
func mentionsNotLoggedIn(output []byte) bool {
	return bytes.Contains(bytes.ToLower(output), []byte("not logged in"))
}

// parseModels extrae los identificadores del JSON de `--list-models`. Acepta una lista en
// la raíz o un objeto con la lista en `model_ids`, `models` o `available_models`, y un
// `default_model` que pasa a ser el primero. Cada elemento es el identificador o un objeto
// con `model_id`, `modelId` o `id`.
func parseModels(data []byte) ([]string, error) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, &Error{Kind: KindUnreadableOutput}
	}
	var list []any
	var preferred string
	switch value := root.(type) {
	case []any:
		list = value
	case map[string]any:
		for _, key := range []string{"model_ids", "models", "available_models"} {
			if entries, ok := value[key].([]any); ok {
				list = entries
				break
			}
		}
		for _, key := range []string{"default_model", "defaultModel"} {
			if id, ok := value[key].(string); ok {
				preferred = strings.TrimSpace(id)
				break
			}
		}
	default:
		return nil, &Error{Kind: KindUnreadableOutput}
	}
	if list == nil {
		return nil, &Error{Kind: KindUnreadableOutput}
	}
	ids := []string{}
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" || containsString(ids, id) || strings.ContainsFunc(id, isControl) {
			return
		}
		ids = append(ids, id)
	}
	add(preferred)
	for _, entry := range list {
		switch item := entry.(type) {
		case string:
			add(item)
		case map[string]any:
			for _, key := range []string{"model_id", "modelId", "id"} {
				if id, ok := item[key].(string); ok {
					add(id)
					break
				}
			}
		}
	}
	if len(ids) == 0 {
		return nil, &Error{Kind: KindEmptyCatalog}
	}
	return ids, nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func isControl(r rune) bool { return r < 0x20 || r == 0x7f }

// runBounded ejecuta la CLI sin entrada estándar y con las dos salidas acotadas.
func runBounded(ctx context.Context, path string, args []string) ([]byte, []byte, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = waitDelay
	stdout, stderr := &capBuffer{cancel: cancel}, &capBuffer{cancel: cancel}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	err := cmd.Run()
	if stdout.overflow || stderr.overflow {
		return nil, nil, &Error{Kind: KindOutputTooLarge}
	}
	return stdout.buffer.Bytes(), stderr.buffer.Bytes(), err
}

// capBuffer guarda como mucho maxOutput bytes y cancela el proceso al pasarse.
type capBuffer struct {
	buffer   bytes.Buffer
	overflow bool
	cancel   context.CancelFunc
}

func (b *capBuffer) Write(data []byte) (int, error) {
	if remaining := maxOutput - b.buffer.Len(); len(data) > remaining {
		b.overflow = true
		b.cancel()
		return len(data), nil
	}
	return b.buffer.Write(data)
}
