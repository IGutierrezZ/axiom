package releasepolicy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// executableChecksumsPath es el fichero que publica el SHA-256 de cada
// ejecutable sin comprimir. checksums.txt lo incluye, así que la firma minisign
// lo cubre.
const executableChecksumsPath = "dist/executable-checksums.txt"

// validateExecutableChecksums exige que el snapshot lleve exactamente una línea
// por ejecutable, con el SHA-256 del binario que GoReleaser ha archivado y la
// ruta que tiene al descomprimir su archivo. payload ya ha pasado por
// validateArtifacts, que fija los seis destinos y sus nombres.
func validateExecutableChecksums(root string, payload []byte, markerTime time.Time) error {
	if err := validateSnapshotFile(root, executableChecksumsPath, markerTime); err != nil {
		return fmt.Errorf("huellas de los ejecutables: %w", err)
	}
	content, err := readRegularFile(filepath.Join(root, filepath.FromSlash(executableChecksumsPath)))
	if err != nil {
		return fmt.Errorf("leer las huellas de los ejecutables: %w", err)
	}
	var artifacts []artifact
	if err := json.Unmarshal(payload, &artifacts); err != nil {
		return fmt.Errorf("leer los artefactos del snapshot: %w", err)
	}

	folders := make(map[string]string)
	for _, item := range artifacts {
		if item.Type == "Archive" {
			folders[item.GOOS+"/"+item.GOARCH] = strings.TrimSuffix(item.Name, "."+platformArchiveFormat(item.GOOS))
		}
	}
	var expected []string
	for _, item := range artifacts {
		if item.Type != "Binary" {
			continue
		}
		binary, err := readRegularFile(filepath.Join(root, filepath.FromSlash(item.Path)))
		if err != nil {
			return fmt.Errorf("leer el ejecutable %q: %w", item.Path, err)
		}
		digest := sha256.Sum256(binary)
		expected = append(expected, fmt.Sprintf("%s  %s/%s", hex.EncodeToString(digest[:]), folders[item.GOOS+"/"+item.GOARCH], item.Name))
	}

	// Los destinos se compilan en paralelo, así que el orden de las líneas varía.
	actual := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	slices.Sort(actual)
	slices.Sort(expected)
	if !slices.Equal(actual, expected) {
		return fmt.Errorf("%s no coincide con los ejecutables del snapshot: contiene %q y se esperaba %q", executableChecksumsPath, actual, expected)
	}
	return nil
}
