package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/autoskill"
)

// setRegistryMode fija el modo del registro como lo haría el enlazador y lo restaura al acabar.
func setRegistryMode(t *testing.T, mode string) {
	t.Helper()
	original := autoskill.RegistryMode
	autoskill.RegistryMode = mode
	t.Cleanup(func() { autoskill.RegistryMode = original })
}

func TestSkillScanConAutoskillsEncendido(t *testing.T) {
	workspace := t.TempDir()
	var stdout, stderr bytes.Buffer
	// Con --offline no sale a la red: sin caché, el escaneo termina sin propuestas.
	if code := runSkillGroup([]string{"scan", "--offline", "--path", workspace}, &stdout, &stderr); code != 0 {
		t.Fatalf("skill scan = %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Total en Buzón Transitorio: 0") {
		t.Errorf("falta el informe del escaneo:\n%s", stdout.String())
	}
	if !strings.Contains(axiomHelpText(), "skill scan           Detecta el stack") || !strings.Contains(emptyInboxHint(), "axiom skill scan") {
		t.Error("la ayuda debe ofrecer el escaneo con autoskills encendido")
	}
}

func TestSkillScanConAutoskillsApagado(t *testing.T) {
	setRegistryMode(t, "disabled")
	for _, extra := range [][]string{nil, {"--offline"}, {"--role", "core"}} {
		workspace := t.TempDir()
		var stdout, stderr bytes.Buffer
		args := append([]string{"scan", "--path", workspace}, extra...)
		if code := runSkillGroup(args, &stdout, &stderr); code != 1 {
			t.Errorf("skill %v = %d, want 1", args, code)
		}
		if stdout.Len() != 0 {
			t.Errorf("skill %v no debe anunciar un escaneo: %q", args, stdout.String())
		}
		for _, want := range []string{"autoskills está desactivado en esta versión de Axiom", "`axiom skill list`"} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("skill %v: el error no contiene %q: %q", args, want, stderr.String())
			}
		}
		if _, err := os.Stat(filepath.Join(workspace, ".axiom")); !os.IsNotExist(err) {
			t.Errorf("skill %v no debe crear .axiom (stat err = %v)", args, err)
		}
	}
	if help := axiomHelpText(); !strings.Contains(help, "autoskills desactivado") || strings.Contains(help, "Detecta el stack de todos los repositorios") {
		t.Error("la ayuda global debe decir que skill scan no está disponible")
	}
	if strings.Contains(emptyInboxHint(), "axiom skill scan") {
		t.Error("el buzón vacío no debe recomendar una orden que siempre falla")
	}
}

// approve no usa el registro: una propuesta que ya estaba en el buzón se instala igual.
func TestSkillApproveFuncionaConAutoskillsApagado(t *testing.T) {
	setRegistryMode(t, "disabled")
	workspace, _ := makeSkillIndexProject(t)
	inbox := filepath.Join(workspace, ".axiom", "skills", "inbox", "previa")
	if err := os.MkdirAll(inbox, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\nname: previa\ndescription: \"Trigger: prueba.\"\n---\n\nCuerpo.\n"
	if err := os.WriteFile(filepath.Join(inbox, "SKILL.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if code := runSkillGroup([]string{"approve", "previa", "--path", workspace}, &stdout, &stderr); code != 0 {
		t.Fatalf("skill approve = %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(workspace, "skills", "previa", "SKILL.md")); err != nil {
		t.Errorf("la skill aprobada debe estar en skills/: %v", err)
	}
}
