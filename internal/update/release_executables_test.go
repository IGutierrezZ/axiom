package update

import (
	"crypto/sha256"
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
