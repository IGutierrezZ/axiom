package gitcommon

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrIndexUnsupported lo devuelve TrackedFromFiles cuando el índice usa algo que esta lectura no
// interpreta (un índice dividido, una versión desconocida, otro formato de objetos): quien llama
// no debe deducir nada y, si lo necesita, pregunta a git.
var ErrIndexUnsupported = errors.New("índice de git no interpretable sin git")

// ErrNoIndex lo devuelve TrackedFromFiles cuando el repositorio aún no tiene índice (nada se ha
// preparado nunca, o el git dir es incompleto): no hay seguimiento que leer.
var ErrNoIndex = errors.New("el repositorio git no tiene índice todavía")

// Tamaños del formato del índice de git (Documentation/gitformat-index.txt).
const (
	indexHeaderSize   = 12
	indexStatSize     = 40 // ctime, mtime, dev, ino, mode, uid, gid y size: diez enteros de 32 bits
	indexSHA1Size     = 20
	indexFlagsSize    = 2
	indexExtendedFlag = 0x4000
	indexNameMask     = 0x0fff
)

// TrackedFromFiles dice si rel (relativa a gitRoot, con `/`) tiene entrada en el índice del
// repositorio cuya raíz es gitRoot: es decir, si git la sigue. Lee el fichero `index` del git dir
// sin lanzar procesos, para los verbos que no deben depender de un binario git, como el status.
// Sin índice todavía (recién creado, sin nada preparado) devuelve ErrNoIndex. Interpreta
// las versiones 2, 3 y 4 con SHA-1; con un índice dividido u otro formato devuelve
// ErrIndexUnsupported.
func TrackedFromFiles(gitRoot, rel string) (bool, error) {
	data, err := readIndexFile(gitRoot)
	if err != nil {
		return false, err
	}
	return indexHasPath(data, strings.TrimPrefix(filepath.ToSlash(rel), "./"))
}

// TrackedPathsFromFiles devuelve todas las rutas que sigue git en el repositorio cuya raíz es
// gitRoot (relativas a ella, con `/`). Lee el índice como TrackedFromFiles y devuelve sus mismos
// errores: sirve para preguntar de una vez por muchas rutas o por lo que hay bajo una carpeta.
func TrackedPathsFromFiles(gitRoot string) ([]string, error) {
	data, err := readIndexFile(gitRoot)
	if err != nil {
		return nil, err
	}
	var paths []string
	if err := walkIndexNames(data, func(name []byte) bool {
		paths = append(paths, string(name))
		return true
	}); err != nil {
		return nil, err
	}
	return paths, nil
}

// readIndexFile lee el fichero `index` del git dir de gitRoot. Sin índice devuelve ErrNoIndex y,
// en un repositorio SHA-256, ErrIndexUnsupported.
func readIndexFile(gitRoot string) ([]byte, error) {
	gitDir, err := GitDirFromFiles(gitRoot)
	if err != nil {
		return nil, err
	}
	if commonDir, err := CommonDirFromFiles(gitRoot); err == nil && sha256Repository(commonDir) {
		return nil, fmt.Errorf("%w: repositorio SHA-256", ErrIndexUnsupported)
	}
	data, err := os.ReadFile(filepath.Join(gitDir, "index"))
	if os.IsNotExist(err) {
		return nil, ErrNoIndex
	}
	return data, err
}

// indexHasPath recorre las entradas del índice data buscando la ruta exacta want.
func indexHasPath(data []byte, want string) (bool, error) {
	found := false
	err := walkIndexNames(data, func(name []byte) bool {
		found = string(name) == want
		return !found
	})
	if found {
		return true, nil
	}
	return false, err
}

// walkIndexNames pasa a visit el nombre de cada entrada del índice data, en orden, hasta que visit
// devuelve false. Si llega al final, comprueba que las extensiones no esconden más rutas.
func walkIndexNames(data []byte, visit func(name []byte) bool) error {
	if len(data) < indexHeaderSize || string(data[:4]) != "DIRC" {
		return fmt.Errorf("%w: cabecera inválida", ErrIndexUnsupported)
	}
	version := binary.BigEndian.Uint32(data[4:8])
	if version < 2 || version > 4 {
		return fmt.Errorf("%w: versión %d", ErrIndexUnsupported, version)
	}
	count := binary.BigEndian.Uint32(data[8:12])
	offset := indexHeaderSize
	var previous []byte
	for i := uint32(0); i < count; i++ {
		start := offset
		fixed := indexStatSize + indexSHA1Size + indexFlagsSize
		if offset+fixed > len(data) {
			return fmt.Errorf("%w: entrada truncada", ErrIndexUnsupported)
		}
		flags := binary.BigEndian.Uint16(data[offset+indexStatSize+indexSHA1Size:])
		offset += fixed
		if version >= 3 && flags&indexExtendedFlag != 0 {
			offset += 2
		}
		var name []byte
		if version == 4 {
			strip, n := binary.Uvarint(data[offset:])
			if n <= 0 || int(strip) > len(previous) {
				return fmt.Errorf("%w: prefijo inválido", ErrIndexUnsupported)
			}
			offset += n
			end := bytes.IndexByte(data[offset:], 0)
			if end < 0 {
				return fmt.Errorf("%w: nombre sin terminar", ErrIndexUnsupported)
			}
			name = append(append([]byte{}, previous[:len(previous)-int(strip)]...), data[offset:offset+end]...)
			if length := int(flags & indexNameMask); length != indexNameMask && length != len(name) {
				return fmt.Errorf("%w: longitud de nombre incoherente", ErrIndexUnsupported)
			}
			offset += end + 1
		} else {
			end := bytes.IndexByte(data[offset:], 0)
			if end < 0 {
				return fmt.Errorf("%w: nombre sin terminar", ErrIndexUnsupported)
			}
			if length := int(flags & indexNameMask); length != indexNameMask && length != end {
				return fmt.Errorf("%w: longitud de nombre incoherente", ErrIndexUnsupported)
			}
			name = data[offset : offset+end]
			// Las entradas de las versiones 2 y 3 se rellenan con NUL hasta un múltiplo de 8.
			offset = start + (offset+end+1-start+7)/8*8
		}
		if !visit(name) {
			return nil
		}
		previous = name
	}
	return indexExtensionsReadable(data, offset)
}

// indexExtensionsReadable recorre las extensiones que siguen a las entradas (firma de 4 bytes y
// tamaño de 32 bits) hasta el hash final. Un índice dividido (`link`) o disperso (`sdir`) guarda
// rutas fuera de las entradas leídas: sin interpretarlo, una ausencia no prueba nada.
func indexExtensionsReadable(data []byte, offset int) error {
	end := len(data) - indexSHA1Size
	for offset+8 <= end {
		signature := string(data[offset : offset+4])
		size := int(binary.BigEndian.Uint32(data[offset+4 : offset+8]))
		if signature == "link" || signature == "sdir" {
			return fmt.Errorf("%w: extensión %s", ErrIndexUnsupported, signature)
		}
		offset += 8 + size
	}
	return nil
}

// sha256Repository dice si el repositorio de commonDir usa SHA-256 (`extensions.objectformat`),
// cuyo índice tiene hashes de 32 bytes que esta lectura no interpreta.
func sha256Repository(commonDir string) bool {
	data, err := os.ReadFile(filepath.Join(commonDir, "config"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(strings.ToLower(string(data)), "\n") {
		key, value, found := strings.Cut(line, "=")
		if found && strings.TrimSpace(key) == "objectformat" && strings.TrimSpace(value) == "sha256" {
			return true
		}
	}
	return false
}
