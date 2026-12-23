package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
)

// La ayuda dice de dónde toma sus versiones el binario: la pipeline corporativa lo comprueba ahí.
func TestHelpShowsTheReleaseOrigin(t *testing.T) {
	original := releaseorigin.GitLabProject
	t.Cleanup(func() { releaseorigin.GitLabProject = original })
	for project, want := range map[string]string{
		"":                               "\nDocumentation: https://github.com/IGutierrezZ/axiom\n",
		"gitlab.example.com/grupo/axiom": "\nDocumentation: https://gitlab.example.com/grupo/axiom\n",
	} {
		releaseorigin.GitLabProject = project
		var buf bytes.Buffer
		printHelp(&buf, "v1.2.3")
		if !strings.Contains(buf.String(), want) {
			t.Errorf("con origen %q la ayuda no contiene %q", project, want)
		}
	}
}

func TestHelpContainsAllCommands(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.0.0-test")
	output := buf.String()

	commands := []string{"install", "uninstall", "sync", "sdd-status", "sdd-continue", "sdd-attempt", "update", "upgrade", "restore", "version"}
	for _, cmd := range commands {
		if !strings.Contains(output, cmd) {
			t.Errorf("help output missing command %q", cmd)
		}
	}
}

func TestHelpContainsVersion(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.2.3")
	if !strings.Contains(buf.String(), "v1.2.3") {
		t.Error("help output should contain the version string")
	}
}

func TestHelpCommandsHeadingIsAligned(t *testing.T) {
	var buf bytes.Buffer
	printHelp(&buf, "v1.2.3")
	if !strings.Contains(buf.String(), "\nCOMMANDS\n  install") {
		t.Fatalf("help output has inconsistent command indentation:\n%s", buf.String())
	}
}
