package releasepolicy

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// executableSnapshot escribe el plan de seis destinos con un binario distinto en
// cada uno y devuelve las líneas correctas de executable-checksums.txt. Los
// nombres publicados van escritos a mano: son el contrato con quien los lee.
func executableSnapshot(t *testing.T) (string, time.Time, []string) {
	t.Helper()
	root, marker := sixTargetSnapshot(t, sixTargetArtifacts)
	var lines []string
	for _, executable := range []struct{ path, published string }{
		{"dist/axiom_windows_arm64_v8.0/axiom.exe", "axiom_0.0.0-SNAPSHOT_windows_arm64/axiom.exe"},
		{"dist/axiom_windows_amd64_v1/axiom.exe", "axiom_0.0.0-SNAPSHOT_windows_amd64/axiom.exe"},
		{"dist/axiom_linux_amd64_v1/axiom", "axiom_0.0.0-SNAPSHOT_linux_amd64/axiom"},
		{"dist/axiom_linux_arm64_v8.0/axiom", "axiom_0.0.0-SNAPSHOT_linux_arm64/axiom"},
		{"dist/axiom_darwin_amd64_v1/axiom", "axiom_0.0.0-SNAPSHOT_darwin_amd64/axiom"},
		{"dist/axiom_darwin_arm64_v8.0/axiom", "axiom_0.0.0-SNAPSHOT_darwin_arm64/axiom"},
	} {
		content := []byte("ejecutable " + executable.path + "\n")
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(executable.path)), content, 0o600); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, fmt.Sprintf("%x  %s", sha256.Sum256(content), executable.published))
	}
	return root, marker, lines
}

func writeExecutableChecksums(t *testing.T, root string, lines []string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(executableChecksumsPath))
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestValidateExecutableChecksumsAcceptsTheArchivedBinariesInAnyOrder(t *testing.T) {
	root, marker, lines := executableSnapshot(t)
	writeExecutableChecksums(t, root, lines)
	if err := validateExecutableChecksums(root, []byte(sixTargetArtifacts), marker); err != nil {
		t.Fatalf("la política rechazó las huellas correctas: %v", err)
	}
}

func TestValidateExecutableChecksumsRejectsDeviations(t *testing.T) {
	for name, mutate := range map[string]func([]string) []string{
		"falta un ejecutable": func(lines []string) []string { return lines[1:] },
		"línea repetida":      func(lines []string) []string { return append(lines, lines[0]) },
		"línea de más": func(lines []string) []string {
			return append(lines, strings.Repeat("0", 64)+"  axiom_0.0.0-SNAPSHOT_windows_386/axiom.exe")
		},
		"huella de otro binario": func(lines []string) []string {
			lines[0] = strings.Repeat("0", 64) + lines[0][64:]
			return lines
		},
		"huellas de Windows intercambiadas": func(lines []string) []string {
			lines[0], lines[1] = lines[1][:64]+lines[0][64:], lines[0][:64]+lines[1][64:]
			return lines
		},
		"nombre sin arquitectura": func(lines []string) []string {
			lines[0] = lines[0][:64] + "  axiom.exe"
			return lines
		},
		"fichero vacío": func([]string) []string { return nil },
	} {
		t.Run(name, func(t *testing.T) {
			root, marker, lines := executableSnapshot(t)
			writeExecutableChecksums(t, root, mutate(lines))
			if err := validateExecutableChecksums(root, []byte(sixTargetArtifacts), marker); err == nil {
				t.Fatal("la política aceptó unas huellas que no corresponden a los ejecutables")
			}
		})
	}
}

func TestValidateExecutableChecksumsRequiresAFreshFile(t *testing.T) {
	root, marker, lines := executableSnapshot(t)
	if err := validateExecutableChecksums(root, []byte(sixTargetArtifacts), marker); err == nil {
		t.Fatal("la política aceptó un snapshot sin executable-checksums.txt")
	}
	writeExecutableChecksums(t, root, lines)
	stale := marker.Add(-time.Minute)
	if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(executableChecksumsPath)), stale, stale); err != nil {
		t.Fatal(err)
	}
	if err := validateExecutableChecksums(root, []byte(sixTargetArtifacts), marker); err == nil {
		t.Fatal("la política aceptó un executable-checksums.txt de una ejecución anterior")
	}
}
