package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

// GoReleaser ejecuta el hook de cada destino en paralelo: ninguna huella puede
// perderse ni mezclarse con otra.
func TestReleaseExecutableChecksumScriptRecordsEveryParallelTarget(t *testing.T) {
	bash, err := workingBash()
	if err != nil {
		t.Skipf("working bash shell required: %v", err)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", "release-executable-checksum.sh"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "dist"), 0o755); err != nil {
		t.Fatal(err)
	}

	var want []string
	var running sync.WaitGroup
	for index := range 6 {
		content := fmt.Appendf(nil, "binario %d\n", index)
		binary := filepath.Join(root, "dist", fmt.Sprintf("con espacio %d.exe", index))
		if err := os.WriteFile(binary, content, 0o600); err != nil {
			t.Fatal(err)
		}
		published := fmt.Sprintf("axiom_1.2.3_destino%d/axiom.exe", index)
		want = append(want, fmt.Sprintf("%x  %s", sha256.Sum256(content), published))
		running.Go(func() {
			command := exec.Command(bash, filepath.ToSlash(script), filepath.ToSlash(binary), published)
			command.Dir = root
			if output, err := command.CombinedOutput(); err != nil {
				t.Errorf("destino %d: %v\n%s", index, err, output)
			}
		})
	}
	running.Wait()

	content, err := os.ReadFile(filepath.Join(root, "dist", "executable-checksums.txt"))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("huellas = %q, se esperaba %q", got, want)
	}

	command := exec.Command(bash, filepath.ToSlash(script), filepath.ToSlash(filepath.Join(root, "no-existe")), "axiom/axiom")
	command.Dir = root
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatalf("el script aceptó un binario que no existe:\n%s", output)
	}
	if after, err := os.ReadFile(filepath.Join(root, "dist", "executable-checksums.txt")); err != nil || string(after) != string(content) {
		t.Fatalf("un fallo cambió executable-checksums.txt: %v\n%s", err, after)
	}
}

// writeReleaseAssets deja en una carpeta los activos de una release v1.2.3 tal
// como se descargan: seis archivos reales con un ejecutable distinto en cada uno,
// sus SBOM, la procedencia, las huellas de los ejecutables y el manifiesto.
// mutate altera las líneas de executable-checksums.txt antes de calcular el
// manifiesto, así que la única discrepancia es la de los ejecutables.
func writeReleaseAssets(t *testing.T, mutate func([]string) []string) string {
	t.Helper()
	dir := t.TempDir()
	var manifest strings.Builder
	write := func(name string, content []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(name, "checksums.txt") {
			fmt.Fprintf(&manifest, "%x  %s\n", sha256.Sum256(content), name)
		}
	}

	var lines []string
	for _, platform := range []string{"darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64", "windows_amd64", "windows_arm64"} {
		executable, extension, pack := "axiom", ".tar.gz", tarGzArchive
		if strings.HasPrefix(platform, "windows_") {
			executable, extension, pack = "axiom.exe", ".zip", zipArchive
		}
		content := []byte("ejecutable " + platform + "\n")
		folder := "axiom_1.2.3_" + platform
		lines = append(lines, fmt.Sprintf("%x  %s/%s", sha256.Sum256(content), folder, executable))
		write(folder+extension, pack(t, executable, content))
		write(folder+extension+".sbom.json", []byte(`{"spdxVersion":"SPDX-2.3"}`))
	}
	if mutate != nil {
		lines = mutate(lines)
	}
	write("axiom-release-provenance-v1.tar.gz", []byte("release provenance\n"))
	write("executable-checksums.txt", []byte(strings.Join(lines, "\n")+"\n"))
	write("checksums.txt", []byte(manifest.String()))
	write("checksums.txt.minisig", []byte("test signature\n"))
	return dir
}

func tarGzArchive(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(compressed)
	if err := archive.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := archive.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(archive.Close(), compressed.Close()); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func zipArchive(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	entry, err := archive.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
