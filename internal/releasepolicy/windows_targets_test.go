package releasepolicy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The release-policy family in internal/update drives this package through
// `go run`, so it only runs where binary builds are allowed. These tests check
// the same rules in process, which is what runs on a workstation.

func TestRepositoryGoReleaserConfigMatchesTheCanonicalPlan(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "..", ".goreleaser.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateYAMLSemantics("GoReleaser config", config, expectedGoReleaserYAML); err != nil {
		t.Fatalf("repository .goreleaser.yaml differs from the canonical plan: %v", err)
	}
}

func TestRepositoryReleaseWorkflowMatchesTheCanonicalPlan(t *testing.T) {
	workflow, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateYAMLSemantics("release workflow", workflow, expectedReleaseWorkflowYAML); err != nil {
		t.Fatalf("repository release.yml differs from the canonical plan: %v", err)
	}
}

func TestValidateArtifactsAcceptsTheSixTargetPlan(t *testing.T) {
	root, marker := sixTargetSnapshot(t, sixTargetArtifacts)
	if err := validateArtifacts(root, []byte(sixTargetArtifacts), marker); err != nil {
		t.Fatalf("policy rejected the six-target plan: %v", err)
	}
}

func TestValidateArtifactsRejectsWindowsDeviations(t *testing.T) {
	for name, mutate := range map[string]func(string) string{
		"Windows binaries missing": func(payload string) string {
			payload = removeLine(payload, `"path":"dist/axiom_windows_amd64_v1/axiom.exe"`)
			return removeLine(payload, `"path":"dist/axiom_windows_arm64_v8.0/axiom.exe"`)
		},
		"Windows archive as tar.gz": func(payload string) string {
			return strings.Replace(payload,
				`"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.zip","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.zip"`,
				`"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.tar.gz"`, 1)
		},
		"Windows archive declares tar.gz format": func(payload string) string {
			return strings.Replace(payload, `"Binaries":["axiom.exe"],"Format":"zip"`, `"Binaries":["axiom.exe"],"Format":"tar.gz"`, 1)
		},
		"Windows archive packages a bare binary name": func(payload string) string {
			return strings.Replace(payload, `"Binaries":["axiom.exe"]`, `"Binaries":["axiom"]`, 1)
		},
		"Windows binary without .exe": func(payload string) string {
			return strings.Replace(payload,
				`{"name":"axiom.exe","path":"dist/axiom_windows_arm64_v8.0/axiom.exe"`,
				`{"name":"axiom","path":"dist/axiom_windows_arm64_v8.0/axiom"`, 1)
		},
		"Linux archive as zip": func(payload string) string {
			return strings.Replace(payload, `"Binaries":["axiom"],"Format":"tar.gz"`, `"Binaries":["axiom"],"Format":"zip"`, 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			payload := mutate(sixTargetArtifacts)
			if payload == sixTargetArtifacts {
				t.Fatal("mutation did not change the fixture")
			}
			root, marker := sixTargetSnapshot(t, payload)
			if err := validateArtifacts(root, []byte(payload), marker); err == nil {
				t.Fatal("policy accepted a deviating Windows distribution")
			}
		})
	}
}

func removeLine(payload, needle string) string {
	lines := strings.Split(payload, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if !strings.Contains(line, needle) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// sixTargetSnapshot writes every artifact path of payload under a temporary
// dist directory, newer than the returned marker time.
func sixTargetSnapshot(t *testing.T, payload string) (string, time.Time) {
	t.Helper()
	root := t.TempDir()
	marker := time.Now().Add(-time.Minute)
	for _, line := range strings.Split(payload, "\n") {
		start := strings.Index(line, `"path":"`)
		if start < 0 {
			continue
		}
		rest := line[start+len(`"path":"`):]
		path := rest[:strings.Index(rest, `"`)]
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("snapshot output\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root, marker
}

const sixTargetArtifacts = `[
  {"name":"metadata.json","path":"dist/metadata.json","type":"Metadata"},
  {"name":"axiom","path":"dist/axiom_linux_amd64_v1/axiom","goos":"linux","goarch":"amd64","target":"linux_amd64_v1","type":"Binary","extra":{"Binary":"axiom","ID":"axiom"}},
  {"name":"axiom","path":"dist/axiom_linux_arm64_v8.0/axiom","goos":"linux","goarch":"arm64","target":"linux_arm64_v8.0","type":"Binary","extra":{"Binary":"axiom","ID":"axiom"}},
  {"name":"axiom","path":"dist/axiom_darwin_amd64_v1/axiom","goos":"darwin","goarch":"amd64","target":"darwin_amd64_v1","type":"Binary","extra":{"Binary":"axiom","ID":"axiom"}},
  {"name":"axiom","path":"dist/axiom_darwin_arm64_v8.0/axiom","goos":"darwin","goarch":"arm64","target":"darwin_arm64_v8.0","type":"Binary","extra":{"Binary":"axiom","ID":"axiom"}},
  {"name":"axiom.exe","path":"dist/axiom_windows_amd64_v1/axiom.exe","goos":"windows","goarch":"amd64","target":"windows_amd64_v1","type":"Binary","extra":{"Binary":"axiom","Ext":".exe","ID":"axiom"}},
  {"name":"axiom.exe","path":"dist/axiom_windows_arm64_v8.0/axiom.exe","goos":"windows","goarch":"arm64","target":"windows_arm64_v8.0","type":"Binary","extra":{"Binary":"axiom","Ext":".exe","ID":"axiom"}},
  {"name":"axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz","goos":"linux","goarch":"amd64","target":"linux_amd64_v1","type":"Archive","extra":{"Binaries":["axiom"],"Format":"tar.gz","ID":"default"}},
  {"name":"axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz","goos":"linux","goarch":"arm64","target":"linux_arm64_v8.0","type":"Archive","extra":{"Binaries":["axiom"],"Format":"tar.gz","ID":"default"}},
  {"name":"axiom_0.0.0-SNAPSHOT_darwin_amd64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_darwin_amd64.tar.gz","goos":"darwin","goarch":"amd64","target":"darwin_amd64_v1","type":"Archive","extra":{"Binaries":["axiom"],"Format":"tar.gz","ID":"default"}},
  {"name":"axiom_0.0.0-SNAPSHOT_darwin_arm64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_darwin_arm64.tar.gz","goos":"darwin","goarch":"arm64","target":"darwin_arm64_v8.0","type":"Archive","extra":{"Binaries":["axiom"],"Format":"tar.gz","ID":"default"}},
  {"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.zip","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.zip","goos":"windows","goarch":"amd64","target":"windows_amd64_v1","type":"Archive","extra":{"Binaries":["axiom.exe"],"Format":"zip","ID":"default"}},
  {"name":"axiom_0.0.0-SNAPSHOT_windows_arm64.zip","path":"dist/axiom_0.0.0-SNAPSHOT_windows_arm64.zip","goos":"windows","goarch":"arm64","target":"windows_arm64_v8.0","type":"Archive","extra":{"Binaries":["axiom.exe"],"Format":"zip","ID":"default"}},
  {"name":"axiom-release-provenance-v1.tar.gz","path":"dist/axiom-release-provenance-v1.tar.gz","type":"Archive","extra":{"Binaries":[],"Format":"tar.gz","ID":"release-provenance"}},
  {"name":"axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"axiom_0.0.0-SNAPSHOT_darwin_amd64.tar.gz.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_darwin_amd64.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"axiom_0.0.0-SNAPSHOT_darwin_arm64.tar.gz.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_darwin_arm64.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.zip.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.zip.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"axiom_0.0.0-SNAPSHOT_windows_arm64.zip.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_windows_arm64.zip.sbom.json","type":"SBOM","extra":{"ID":"archives"}},
  {"name":"checksums.txt","path":"dist/checksums.txt","type":"Checksum","extra":{}}
]`
