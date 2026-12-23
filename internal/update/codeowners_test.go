package update

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// codeownersRule is one non-comment line of .github/CODEOWNERS.
type codeownersRule struct {
	pattern string
	owners  []string
}

func parseCodeowners(t *testing.T, content string) []codeownersRule {
	t.Helper()
	var rules []codeownersRule
	for number, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Errorf("CODEOWNERS line %d has no owner: %q", number+1, line)
			continue
		}
		// The matcher below only understands anchored patterns, so every rule
		// must be one: an unanchored pattern would match differently on GitHub.
		if !strings.HasPrefix(fields[0], "/") || strings.Contains(fields[0], "**") {
			t.Errorf("CODEOWNERS line %d must use an anchored pattern without **: %q", number+1, fields[0])
			continue
		}
		rules = append(rules, codeownersRule{pattern: strings.TrimPrefix(fields[0], "/"), owners: fields[1:]})
	}
	return rules
}

// codeownersMatch applies the subset of CODEOWNERS syntax the file uses: an
// anchored directory (`/dir/`) owns everything beneath it, and any other
// pattern is a path glob that also owns the directory it names.
func codeownersMatch(pattern, file string) bool {
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(file, pattern)
	}
	if ok, err := path.Match(pattern, file); err == nil && ok {
		return true
	}
	return strings.HasPrefix(file, pattern+"/")
}

// codeownersOwners returns the owners of file: GitHub applies the last
// matching rule.
func codeownersOwners(rules []codeownersRule, file string) []string {
	var owners []string
	for _, rule := range rules {
		if codeownersMatch(rule.pattern, file) {
			owners = rule.owners
		}
	}
	return owners
}

// The critical paths of the F1-9 audit action must stay owned. Each one is
// checked on a file that really exists, so a moved or renamed path fails here
// instead of silently losing its owner.
func TestCodeownersCoverCriticalPaths(t *testing.T) {
	rules := parseCodeowners(t, readRepositoryFile(t, ".github", "CODEOWNERS"))
	root := filepath.Join("..", "..")
	for _, file := range []string{
		"internal/update/check.go",
		"internal/update/upgrade/executor.go",
		"internal/releasepolicy/policy.go",
		".github/workflows/release.yml",
		".github/workflows/ci.yml",
		"scripts/install.sh",
		"scripts/install.ps1",
		"scripts/install-syft.sh",
		"scripts/verify-release-assets.sh",
		".goreleaser.yaml",
		".gitlab-ci.yml",
		"scripts/gitlab-release.sh",
		"internal/components/permissions/inject.go",
		".github/CODEOWNERS",
		"SECURITY.md",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err != nil {
			t.Errorf("critical path %s does not exist: %v", file, err)
			continue
		}
		owners := codeownersOwners(rules, file)
		if len(owners) == 0 {
			t.Errorf("critical path %s has no code owner", file)
			continue
		}
		for _, owner := range owners {
			if !strings.HasPrefix(owner, "@") {
				t.Errorf("critical path %s has an owner that is not a GitHub handle: %q", file, owner)
			}
		}
	}
}

// The matcher is what makes the coverage test meaningful, so its edges are
// pinned: a directory rule does not own a sibling with the same prefix, and the
// last matching rule wins.
func TestCodeownersMatcher(t *testing.T) {
	rules := []codeownersRule{
		{pattern: "internal/update/", owners: []string{"@a"}},
		{pattern: "scripts/install*", owners: []string{"@b"}},
		{pattern: ".goreleaser.yaml", owners: []string{"@c"}},
		{pattern: "internal/update/github.go", owners: []string{"@d"}},
	}
	for file, want := range map[string]string{
		"internal/update/check.go":            "@a",
		"internal/update/upgrade/strategy.go": "@a",
		"internal/updates/other.go":           "",
		"scripts/install.sh":                  "@b",
		"scripts/uninstall.sh":                "",
		".goreleaser.yaml":                    "@c",
		".goreleaser.yml":                     "",
		"internal/update/github.go":           "@d",
	} {
		got := strings.Join(codeownersOwners(rules, file), " ")
		if got != want {
			t.Errorf("owners of %s = %q, want %q", file, got, want)
		}
	}
}
