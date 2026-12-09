package sddstatus

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

func inferEngramProject(workspaceRoot string) string {
	if project := strings.TrimSpace(os.Getenv("ENGRAM_PROJECT")); project != "" {
		return strings.ToLower(project)
	}
	// RF-ENG-08: en un multirepo, el proyecto que fija la maestra es el que recibe la
	// entrada MCP con `--project`, y gana al remoto del repositorio o del worktree.
	if project := workspace.EngramProjectName(workspaceRoot); project != "" {
		return strings.ToLower(project)
	}
	if path := gitConfigPathFor(workspaceRoot); path != "" {
		config, err := os.ReadFile(path)
		if err == nil {
			if project := projectFromGitConfig(string(config)); project != "" {
				return project
			}
		}
	}
	return strings.ToLower(filepath.Base(workspaceRoot))
}

// gitConfigPathFor resolves the `config` file that governs workspaceRoot. The
// `.git` entry is a directory for an ordinary checkout but a file holding a
// `gitdir:` pointer for a linked worktree, and a linked worktree keeps `config`
// in the shared common dir rather than under its own gitdir. Reading
// `<root>/.git/config` blindly therefore fails for every worktree. An empty
// result means workspaceRoot has no readable Git configuration.
func gitConfigPathFor(workspaceRoot string) string {
	gitEntry := filepath.Join(workspaceRoot, ".git")
	info, err := os.Stat(gitEntry)
	if err != nil {
		return ""
	}
	if info.IsDir() {
		return filepath.Join(gitEntry, "config")
	}

	pointer, err := os.ReadFile(gitEntry)
	if err != nil {
		return ""
	}
	gitDir := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(pointer)), "gitdir:"))
	if gitDir == "" {
		return ""
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(workspaceRoot, gitDir)
	}

	// A linked worktree records the shared directory in `commondir`, relative
	// to its own gitdir. Without it the gitdir already is the common dir.
	commonDir := gitDir
	if content, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		if trimmed := strings.TrimSpace(string(content)); trimmed != "" {
			commonDir = trimmed
			if !filepath.IsAbs(commonDir) {
				commonDir = filepath.Join(gitDir, commonDir)
			}
		}
	}
	return filepath.Join(commonDir, "config")
}

func projectFromGitConfig(content string) string {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "url =") {
			continue
		}
		url := strings.TrimSpace(strings.TrimPrefix(line, "url ="))
		url = strings.TrimSuffix(url, ".git")
		if idx := strings.LastIndexAny(url, "/:"); idx >= 0 && idx+1 < len(url) {
			return strings.ToLower(url[idx+1:])
		}
	}
	return ""
}
