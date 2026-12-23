package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
	"github.com/IGutierrezZ/axiom/v4/internal/components/sdd"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// claudeCommandSkillCollisions lists every file under ~/.claude/commands whose
// basename is also a skill (a directory with SKILL.md) under ~/.claude/skills.
// Claude Code resolves a same-named skill ahead of a command, and every SDD phase
// skill is delegate-only, so such a command never runs when the user types it
// (#2644, #2322, H-259).
func claudeCommandSkillCollisions(t *testing.T, home string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(home, ".claude", "commands"))
	if err != nil {
		t.Fatalf("ReadDir(~/.claude/commands): %v", err)
	}
	var collisions []string
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".md")
		if _, err := os.Stat(filepath.Join(home, ".claude", "skills", name, "SKILL.md")); err == nil {
			collisions = append(collisions, name)
		}
	}
	return collisions
}

func TestRunInstallClaudeCommandsCanonical(t *testing.T) {
	home := installTestHome(t)

	if _, err := RunInstall([]string{"--agents", "claude-code", "--components", "sdd"}, system.DetectionResult{}); err != nil {
		t.Fatalf("RunInstall() error = %v", err)
	}

	if collisions := claudeCommandSkillCollisions(t, home); len(collisions) > 0 {
		t.Fatalf("~/.claude/commands files shadowed by same-named ~/.claude/skills: %v", collisions)
	}
	for _, command := range sdd.OpenCodeCommands() {
		path := filepath.Join(home, ".claude", "commands", command.Name+".md")
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected canonical Claude command %q: %v", path, err)
		}
		legacyPath := filepath.Join(home, ".claude", "commands", "gentle-"+command.Name+".md")
		if _, err := os.Stat(legacyPath); !os.IsNotExist(err) {
			t.Errorf("unexpected legacy Claude command %q still present", legacyPath)
		}
	}
}

func TestRunSyncRetiresPrefixedClaudeCommands(t *testing.T) {
	home := installTestHome(t)
	restoreBackupHome := backup.UserHomeDirFn
	backup.UserHomeDirFn = func() (string, error) { return home, nil }
	t.Cleanup(func() { backup.UserHomeDirFn = restoreBackupHome })
	if err := state.Write(home, state.InstallState{
		InstalledAgents:     []string{string(model.AgentClaudeCode)},
		SelectionConfigured: true,
		Components:          []model.ComponentID{model.ComponentSDD},
	}); err != nil {
		t.Fatalf("state.Write() error = %v", err)
	}
	legacy := filepath.Join(home, ".claude", "commands", "gentle-sdd-init.md")
	mustWriteFile(t, legacy, []byte("# legacy managed command\n"))
	custom := filepath.Join(home, ".claude", "commands", "my-command.md")
	mustWriteFile(t, custom, []byte("keep"))

	result, err := RunSync([]string{"--agents", "claude-code"})
	if err != nil {
		t.Fatalf("RunSync() error = %v", err)
	}

	if _, statErr := os.Stat(legacy); !os.IsNotExist(statErr) {
		t.Fatalf("sync left the retired Claude command %q installed: %v", legacy, statErr)
	}
	if !containsPath(result.ChangedFiles, legacy) {
		t.Errorf("ChangedFiles missing retired command %q\nchanged = %#v", legacy, result.ChangedFiles)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "commands", "sdd-init.md")); err != nil {
		t.Errorf("sync did not write the canonical command: %v", err)
	}
	if _, err := os.Stat(custom); err != nil {
		t.Errorf("sync removed a user-owned command: %v", err)
	}
}

// H-259: una instalación anterior tiene skills/sdd-*/SKILL.md, que tapa el comando del
// mismo nombre. sync lo retira, deja las instrucciones de la fase en PHASE.md y no toca
// los ficheros propios del usuario.
func TestRunSyncUnshadowsClaudeCommandsFromPreviousInstall(t *testing.T) {
	home := installTestHome(t)
	restoreBackupHome := backup.UserHomeDirFn
	backup.UserHomeDirFn = func() (string, error) { return home, nil }
	t.Cleanup(func() { backup.UserHomeDirFn = restoreBackupHome })
	if err := state.Write(home, state.InstallState{
		InstalledAgents:     []string{string(model.AgentClaudeCode)},
		SelectionConfigured: true,
		Components:          []model.ComponentID{model.ComponentSDD},
	}); err != nil {
		t.Fatalf("state.Write() error = %v", err)
	}
	skillsDir := filepath.Join(home, ".claude", "skills")
	former := filepath.Join(skillsDir, "sdd-init", "SKILL.md")
	mustWriteFile(t, former, []byte("---\nname: sdd-init\nuser-invocable: false\n---\n\nversión anterior\n"))
	notes := filepath.Join(skillsDir, "sdd-init", "notas.md")
	mustWriteFile(t, notes, []byte("mías"))
	custom := filepath.Join(skillsDir, "mi-skill", "SKILL.md")
	mustWriteFile(t, custom, []byte("mía"))

	result, err := RunSync([]string{"--agents", "claude-code"})
	if err != nil {
		t.Fatalf("RunSync() error = %v", err)
	}

	if collisions := claudeCommandSkillCollisions(t, home); len(collisions) > 0 {
		t.Fatalf("sync deja comandos tapados por una skill homónima: %v", collisions)
	}
	if !containsPath(result.ChangedFiles, former) {
		t.Errorf("ChangedFiles no incluye el SKILL.md retirado %q\nchanged = %#v", former, result.ChangedFiles)
	}
	for _, kept := range []string{filepath.Join(skillsDir, "sdd-init", "PHASE.md"), notes, custom} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("falta %q después de sync: %v", kept, err)
		}
	}
}
