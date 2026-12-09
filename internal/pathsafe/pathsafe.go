// Package pathsafe valida los nombres que llegan de fuera (peticiones del panel,
// argumentos) antes de unirlos a una ruta de disco: un nombre de cambio, de
// dominio, de rol, de skill o de respaldo es siempre un único componente de ruta
// y la ruta resultante nunca sale de su carpeta base.
package pathsafe

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// MaxComponentLength es la longitud máxima de un componente, la de un nombre de
// fichero en los sistemas de archivos habituales.
const MaxComponentLength = 255

// ErrInvalidComponent es la causa de todo rechazo de Component y de Join.
var ErrInvalidComponent = errors.New("nombre no válido")

// reservedWindowsNames son los nombres de dispositivo que Windows reserva sea cual
// sea su extensión.
var reservedWindowsNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// Component comprueba que name es un único componente de ruta seguro en cualquier
// sistema: no vacío, sin espacios alrededor, sin separadores, ':' ni caracteres de
// control, distinto de "." y "..", sin punto ni espacio final (Windows los
// descarta), que no sea un nombre de dispositivo de Windows y que no supere
// MaxComponentLength bytes. El error envuelve ErrInvalidComponent.
func Component(name string) error {
	reason := componentProblem(name)
	if reason == "" {
		return nil
	}
	return fmt.Errorf("%w %q: %s", ErrInvalidComponent, name, reason)
}

func componentProblem(name string) string {
	switch {
	case name == "":
		return "está vacío"
	case len(name) > MaxComponentLength:
		return fmt.Sprintf("supera %d caracteres", MaxComponentLength)
	case name != strings.TrimSpace(name):
		return "empieza o acaba con espacios"
	case name == "." || name == "..":
		return "es un segmento de navegación"
	case strings.ContainsAny(name, `/\:`):
		return "contiene separadores de ruta o ':'"
	case strings.IndexFunc(name, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0:
		return "contiene caracteres de control"
	case strings.HasSuffix(name, "."):
		return "acaba en punto"
	case filepath.IsAbs(name) || filepath.VolumeName(name) != "":
		return "es una ruta absoluta"
	}
	base := name
	if idx := strings.Index(base, "."); idx >= 0 {
		base = base[:idx]
	}
	if reservedWindowsNames[strings.ToLower(strings.TrimRight(base, " "))] {
		return "es un nombre reservado de Windows"
	}
	return ""
}

// Name valida name con Component y lo devuelve. Es la forma de recoger un nombre
// que llega de fuera (una petición del panel) cuando después se usa para formar
// una ruta: el análisis de CodeQL trata su resultado como saneado
// (.github/codeql/extensions/axiom-pathsafe), cosa que no puede hacer con la
// guarda `Component(name) != nil`. Usa siempre el valor devuelto, no el original.
func Name(name string) (string, error) {
	if err := Component(name); err != nil {
		return "", err
	}
	return name, nil
}

// ErrInvalidLocalPath es la causa de todo rechazo de LocalPath.
var ErrInvalidLocalPath = errors.New("ruta no válida")

// LocalPath valida una ruta de carpeta que elige la persona en el panel local (un
// proyecto, la carpeta del explorador, la carpeta inicial del selector) y la
// devuelve normalizada con filepath.Clean: absoluta y sin caracteres nulos. No
// restringe a qué carpeta apunta, porque elegir cualquier carpeta propia es la
// función del panel; lo que impide que una página ajena llegue aquí es la
// comprobación de Host y Origin del servidor. CodeQL trata su resultado como
// saneado.
func LocalPath(p string) (string, error) {
	switch {
	case strings.TrimSpace(p) == "":
		return "", fmt.Errorf("%w: está vacía", ErrInvalidLocalPath)
	case strings.ContainsRune(p, 0):
		return "", fmt.Errorf("%w %q: contiene caracteres nulos", ErrInvalidLocalPath, p)
	case !filepath.IsAbs(p):
		return "", fmt.Errorf("%w %q: no es absoluta", ErrInvalidLocalPath, p)
	}
	return filepath.Clean(p), nil
}

// Join valida name con Component, lo une a base y comprueba que el resultado queda
// dentro de base. Devuelve la ruta unida.
func Join(base, name string) (string, error) {
	if err := Component(name); err != nil {
		return "", err
	}
	joined := filepath.Join(base, name)
	if !Within(base, joined) {
		return "", fmt.Errorf("%w %q: sale de %s", ErrInvalidComponent, name, base)
	}
	return joined, nil
}

// Within dice si target está dentro de base (o es base), comparando las rutas
// limpias; no resuelve enlaces simbólicos.
func Within(base, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}
