package claude

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
)

// A ~/.claude.json saved with a UTF-8 BOM is merged instead of refused: the
// session keys and the user's keys survive, and the file keeps one BOM.
func TestMergeUserConfigAcceptsUTF8BOM(t *testing.T) {
	const bom = "\xEF\xBB\xBF"
	home := t.TempDir()
	configPath := UserConfigPath(home)
	if err := os.WriteFile(configPath, []byte(bom+`{"oauthAccount":{"emailAddress":"user@example.invalid"},"user":"kept"}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, _, err := MergeUserConfig(home, []byte(`{"mcpServers":{"engram":{"command":"engram"}}}`)); err != nil {
		t.Fatalf("MergeUserConfig() error = %v", err)
	}

	got, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(got, []byte(bom)) || bytes.Count(got, []byte(bom)) != 1 {
		t.Fatalf("~/.claude.json must keep exactly one leading BOM:\n%q", got)
	}
	root, err := filemerge.UnmarshalJSONObject(got)
	if err != nil {
		t.Fatalf("merged file does not parse: %v", err)
	}
	if root["user"] != "kept" || root["oauthAccount"] == nil {
		t.Fatalf("merge lost the user's keys:\n%s", got)
	}
	if !strings.Contains(string(got), `"engram"`) {
		t.Fatalf("merge did not add the overlay:\n%s", got)
	}
}
