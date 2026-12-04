package diagnostics

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Valores sembrados que el paquete nunca debe contener.
const (
	plantedToken  = "tok-SEMBRADO-9f8e7d6c"
	plantedSecret = "sec-SEMBRADO-1a2b3c4d"
	plantedBearer = "bearerSEMBRADO0123456789"
	plantedGitHub = "ghp_SEMBRADOabcdefghijklmnopqrstuvwxyz0123"
)

// readBundle devuelve el contenido de cada fichero del zip.
func readBundle(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("el paquete no es un zip: %v", err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = string(b)
	}
	return files
}

// seedSupportFixture crea un proyecto con un axiom.yaml y un ui.log que llevan el
// HOME y secretos. Devuelve la raíz del proyecto y la ruta de ui.log.
func seedSupportFixture(t *testing.T, home string) (string, string) {
	t.Helper()
	root := filepath.Join(home, "proyectos", "demo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "workspace:\n  name: demo\n  topology: monorepo-embedded\n" +
		"integrations:\n  azure-devops:\n    organization: contoso\n    token: " + plantedToken + "\n" +
		"    secrets:\n      pat: " + plantedSecret + "\n" +
		"notes: \"ruta " + filepath.ToSlash(home) + "/datos\"\n"
	if err := os.WriteFile(filepath.Join(root, "axiom.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	uiLog := filepath.Join(t.TempDir(), "ui.log")
	var lines []string
	for i := 0; i < 250; i++ {
		lines = append(lines, "línea antigua "+string(rune('a'+i%26)))
	}
	lines = append(lines,
		"2026-12-04T10:00:00Z [panel] error interno ref=abcd1234 code=x: open "+filepath.Join(home, ".axiom", "state.json")+": acceso denegado",
		"petición con Authorization: Bearer "+plantedBearer,
		"GET /auth?code=0123456789abcdef&port=1 token="+plantedToken,
		"clonando con "+plantedGitHub,
		`{"path":"`+strings.ReplaceAll(home, `\`, `\\`)+`\\proyecto"}`,
	)
	if err := os.WriteFile(uiLog, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root, uiLog
}

// assertAnonymous comprueba que ningún fichero del paquete contiene el HOME real
// ni un valor sembrado.
func assertAnonymous(t *testing.T, files map[string]string, home string) {
	t.Helper()
	forms := []string{home, filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\\`)}
	for name, content := range files {
		lower := strings.ToLower(content)
		for _, form := range forms {
			if strings.Contains(lower, strings.ToLower(form)) {
				t.Errorf("%s contiene el HOME real %q:\n%s", name, form, content)
			}
		}
		for _, secret := range []string{plantedToken, plantedSecret, plantedBearer, plantedGitHub, "0123456789abcdef"} {
			if strings.Contains(content, secret) {
				t.Errorf("%s contiene el secreto %q:\n%s", name, secret, content)
			}
		}
	}
}

func TestWriteBundleIsCompleteAndAnonymous(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	root, uiLog := seedSupportFixture(t, home)
	report := Report{Project: root, Healthy: false, Checks: []Check{
		{Name: "state:json", Category: "global", Status: "error", Details: "no se pudo leer " + filepath.Join(home, ".axiom", "state.json"), Recommendation: "revisa " + home},
	}}

	var buf bytes.Buffer
	if err := WriteBundle(&buf, Bundle{Report: report, Version: "v9.9.9", Home: home, Root: root, UILog: uiLog, Now: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	files := readBundle(t, buf.Bytes())
	for _, name := range []string{"doctor.json", "environment.json", "axiom.yaml", "ui.log"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("falta %s en el paquete (hay %v)", name, keys(files))
		}
	}
	assertAnonymous(t, files, home)

	var got Report
	if err := json.Unmarshal([]byte(files["doctor.json"]), &got); err != nil {
		t.Fatalf("doctor.json no es JSON: %v", err)
	}
	if got.Project != filepath.Join("~", "proyectos", "demo") && got.Project != "~/proyectos/demo" {
		t.Errorf("project = %q, se esperaba bajo ~", got.Project)
	}
	var env environment
	if err := json.Unmarshal([]byte(files["environment.json"]), &env); err != nil || env.Version != "v9.9.9" || env.OS == "" || env.Arch == "" {
		t.Errorf("environment.json = %s (%v)", files["environment.json"], err)
	}
	if !strings.Contains(files["axiom.yaml"], "organization: contoso") || !strings.Contains(files["axiom.yaml"], redacted) {
		t.Errorf("axiom.yaml debe conservar lo no secreto y redactar lo secreto:\n%s", files["axiom.yaml"])
	}
	logLines := strings.Split(strings.TrimRight(files["ui.log"], "\n"), "\n")
	if len(logLines) != uiLogTailLines || !strings.Contains(files["ui.log"], "ref=abcd1234") {
		t.Errorf("ui.log tiene %d líneas, se esperaban las %d últimas", len(logLines), uiLogTailLines)
	}
}

func TestWriteBundleLeavesOutUnparsableConfigAndMissingLog(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	root := filepath.Join(home, "p")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "axiom.yaml"), []byte("token: \""+plantedToken+"\n  : [roto"), 0o644); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := WriteBundle(&buf, Bundle{Home: home, Root: root, UILog: filepath.Join(home, "no-existe.log"), Now: time.Now()}); err != nil {
		t.Fatal(err)
	}
	files := readBundle(t, buf.Bytes())
	if _, ok := files["axiom.yaml"]; ok {
		t.Error("un axiom.yaml que no se puede analizar no debe incluirse")
	}
	if _, ok := files["ui.log"]; ok {
		t.Error("sin ui.log no debe haber ui.log en el paquete")
	}
	if !strings.Contains(files["environment.json"], "no se pudo analizar") || !strings.Contains(files["environment.json"], "sin ui.log") {
		t.Errorf("environment.json sin las notas: %s", files["environment.json"])
	}
	assertAnonymous(t, files, home)
}

func TestRedactorKeepsOtherFoldersAndNonSecretKeys(t *testing.T) {
	t.Parallel()
	red := newRedactor(filepath.Join(string(filepath.Separator)+"home", "ana"))
	in := filepath.Join(string(filepath.Separator)+"home", "anabel", "x") + " max_path: 3"
	if got := red.text(in); got != in {
		t.Errorf("text(%q) = %q: no debe tocar otra carpeta ni una clave no secreta", in, got)
	}
	for key, want := range map[string]bool{"token": true, "accessToken": true, "client_secret": true, "pat": true, "path": false, "patterns": false, "name": false, "api_key": true} {
		if sensitiveKey(key) != want {
			t.Errorf("sensitiveKey(%q) = %v, want %v", key, !want, want)
		}
	}
	if len(newRedactor(string(filepath.Separator)).home) != 0 {
		t.Error("la raíz del sistema no debe tratarse como HOME")
	}
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
