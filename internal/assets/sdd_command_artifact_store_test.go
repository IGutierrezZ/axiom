package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// fixedArtifactStore detecta un almacén fijado en el texto («Artifact store
// mode: engram»), tanto en CONTEXT como en el título de un bloque.
var fixedArtifactStore = regexp.MustCompile("(?i)artifact store(?: mode)?:\\s*[`\"*]*(?:engram|openspec|hybrid|none)\\b")

// Las fases SDD usan el almacén que devuelve `axiom sdd status` (RF-PRE-12):
// ningún comando puede fijar otro (H-246).
func TestSDDCommandsDoNotFixAnArtifactStore(t *testing.T) {
	for _, dir := range []string{"claude/commands", "opencode/commands"} {
		entries, err := FS.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s) error = %v", dir, err)
		}
		checked := 0
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "sdd-") {
				continue
			}
			checked++
			path := dir + "/" + entry.Name()
			if match := fixedArtifactStore.FindString(MustRead(path)); match != "" {
				t.Errorf("%s fija un almacén: %q", path, match)
			}
		}
		if checked == 0 {
			t.Errorf("%s no contiene comandos SDD", dir)
		}
	}
}

// Los comandos de Claude que guardan resultados remiten al estado nativo y al
// contrato de persistencia, y conservan las instrucciones de la copia de Engram.
func TestClaudePersistingSDDCommandsFollowTheReportedStore(t *testing.T) {
	for _, name := range []string{"init", "apply", "archive", "explore", "onboard", "verify"} {
		t.Run(name, func(t *testing.T) {
			content := MustRead("claude/commands/sdd-" + name + ".md")
			for _, required := range []string{
				"`artifactStore`",
				"axiom sdd status",
				"{{AXIOM_SKILLS_DIR}}/_shared/persistence-contract.md",
				"With `hybrid`, write BOTH copies",
				"topic_key:",
				"capture_prompt: false",
			} {
				if !strings.Contains(content, required) {
					t.Errorf("falta %q", required)
				}
			}
		})
	}
}

// El almacén no es una preferencia de la persona: ningún agente `sdd-init`,
// de ningún runtime, puede presentarlo así (H-246).
func TestSDDInitAgentsDoNotTreatTheStoreAsAPreference(t *testing.T) {
	checked := 0
	err := fs.WalkDir(FS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.Contains(path, "/agents/") || !strings.HasPrefix(entry.Name(), "sdd-init.") {
			return nil
		}
		checked++
		if strings.Contains(MustRead(path), "user preference") {
			t.Errorf("%s presenta el almacén como preferencia de la persona", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir error = %v", err)
	}
	if checked == 0 {
		t.Error("no se encontró ningún agente sdd-init")
	}
}
