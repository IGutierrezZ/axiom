package kickoff

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestAppendGateExcludesTheLockFromGit comprueba H-22: registrar una compuerta en un cambio dentro de
// un repositorio git deja `.gates.lock` en `info/exclude`, de modo que `git status` no lo ofrece.
func TestAppendGateExcludesTheLockFromGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git no está disponible")
	}
	repo := t.TempDir()
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	changeRoot := filepath.Join(repo, "openspec", "changes", "demo")
	if err := os.MkdirAll(changeRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := AppendGate(changeRoot, GateRecord{Gate: GateSpec, Decision: DecisionApproved, Actor: "maintainer"}); err != nil {
		t.Fatalf("AppendGate() error = %v", err)
	}

	exclude, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatalf("leer info/exclude: %v", err)
	}
	if !strings.Contains(string(exclude), "\n"+GatesLockFileName+"\n") {
		t.Fatalf("info/exclude no excluye %s:\n%s", GatesLockFileName, exclude)
	}
	out, err := exec.Command("git", "-C", repo, "status", "--porcelain", "--untracked-files=all").CombinedOutput()
	if err != nil {
		t.Fatalf("git status: %v: %s", err, out)
	}
	if strings.Contains(string(out), GatesLockFileName) {
		t.Fatalf("git status ofrece el cerrojo:\n%s", out)
	}

	// Idempotente: un segundo registro no duplica la entrada.
	if err := AppendGate(changeRoot, GateRecord{Gate: GateDesign, Decision: DecisionApproved, Actor: "maintainer"}); err != nil {
		t.Fatalf("segundo AppendGate() error = %v", err)
	}
	again, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(again), "\n"+GatesLockFileName+"\n"); n != 1 {
		t.Fatalf("la entrada aparece %d veces:\n%s", n, again)
	}
}

// TestAppendGateOutsideGitWritesNoExclude comprueba que fuera de git no se crea nada más que el ledger.
func TestAppendGateOutsideGitWritesNoExclude(t *testing.T) {
	changeRoot := t.TempDir()
	if err := AppendGate(changeRoot, GateRecord{Gate: GateSpec, Decision: DecisionApproved, Actor: "maintainer"}); err != nil {
		t.Fatalf("AppendGate() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(changeRoot, ".git")); !os.IsNotExist(err) {
		t.Fatalf("se esperaba que no hubiera .git: %v", err)
	}
}
