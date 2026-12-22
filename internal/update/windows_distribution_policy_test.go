package update

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/testenv"
	"gopkg.in/yaml.v3"
)

// The official release publishes Windows as an unsigned zip (F1-10), covered
// by the same minisign-signed checksum manifest as every other target. Scoop
// stays out: nothing publishes or maintains a bucket.
func TestOfficialReleasePublishesWindowsZipUnderTheSignedManifest(t *testing.T) {
	config := readRepositoryFile(t, ".goreleaser.yaml")
	if regexp.MustCompile(`(?mi)^\s*scoops\s*:`).MatchString(config) {
		t.Error("GoReleaser config enables a Scoop bucket that nothing maintains")
	}
	for _, required := range []string{"- linux", "- darwin", "- windows", "format_overrides:", "goos: windows", "- zip", "artifacts: checksum"} {
		if !strings.Contains(config, required) {
			t.Errorf("GoReleaser config lost release behavior %q", required)
		}
	}

	workflow := readRepositoryFile(t, ".github", "workflows", "release.yml")
	if regexp.MustCompile(`(?i)mock[^\n]*sign`).MatchString(workflow) {
		t.Fatal("release workflow contains mock signing")
	}
	ci := readRepositoryFile(t, ".github", "workflows", "ci.yml")
	for _, required := range []string{"windows-runtime:", "runs-on: windows-latest", "go build -trimpath", "go list ./..."} {
		if !strings.Contains(ci, required) {
			t.Errorf("Windows source-compatibility CI is missing %q", required)
		}
	}

	verify := readRepositoryFile(t, "scripts", "verify-release-assets.sh")
	for _, required := range []string{"_linux_amd64.tar.gz", "_linux_arm64.tar.gz", "_darwin_amd64.tar.gz", "_darwin_arm64.tar.gz", "_windows_amd64.zip", "_windows_arm64.zip"} {
		if !strings.Contains(verify, required) {
			t.Errorf("remote release verifier lost %q", required)
		}
	}

	if !strings.Contains(workflow, "Resolve release distribution plan without publishing") ||
		!strings.Contains(workflow, "./scripts/verify-release-distribution-policy.sh") {
		t.Fatal("release workflow does not resolve and validate the distribution plan before publication")
	}
}

// Security reviews the Windows zip before it is published: a manual workflow
// builds it as a snapshot and uploads it as a run artifact. It must stay
// read-only, never sign, and never publish.
func TestWindowsArtifactWorkflowBuildsWithoutPublishing(t *testing.T) {
	workflow := readRepositoryFile(t, ".github", "workflows", "windows-artifact.yml")
	for _, required := range []string{
		"workflow_dispatch:",
		"contents: read",
		"goreleaser release --snapshot --clean --skip=sign,publish",
		"./scripts/verify-release-distribution-policy.sh",
		"_windows_amd64.zip",
		"_windows_arm64.zip",
		"actions/upload-artifact@",
	} {
		if !strings.Contains(workflow, required) {
			t.Errorf("Windows artifact workflow is missing %q", required)
		}
	}
	for _, forbidden := range []string{"contents: write", "secrets.", "MINISIGN_SECRET", "gh release", "push:", "pull_request"} {
		if strings.Contains(workflow, forbidden) {
			t.Errorf("Windows artifact workflow must not contain %q", forbidden)
		}
	}
	for _, line := range strings.Split(workflow, "\n") {
		if uses := strings.TrimSpace(line); strings.HasPrefix(uses, "uses:") && !regexp.MustCompile(`@[0-9a-f]{40}\b`).MatchString(uses) {
			t.Errorf("Windows artifact workflow action is not pinned to a full commit SHA: %s", uses)
		}
	}
}

func TestReleaseDistributionPolicyAssertionFailsClosed(t *testing.T) {
	root := newReleasePolicyFixture(t)
	if output, err := runReleasePolicy(root); err != nil {
		t.Fatalf("policy rejected the approved release plan: %v\n%s", err, output)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*testing.T, string)
	}{
		{
			name: "omitted goos uses unsafe GoReleaser defaults",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "    goos:\n      - linux\n      - darwin\n      - windows\n", "")
			},
		},
		{
			name: "extra build target",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "      - windows\n    goarch:", "      - windows\n      - freebsd\n    goarch:")
			},
		},
		{
			name: "Windows dropped from the build matrix",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "      - darwin\n      - windows\n", "      - darwin\n")
			},
		},
		{
			name: "Windows archive format override removed",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "        formats:\n          - zip\n", "        formats:\n          - tar.gz\n")
			},
		},
		{
			name: "resolved Windows archive shipped as tar.gz",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"),
					`{"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.zip","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.zip","goos":"windows","goarch":"amd64","target":"windows_amd64_v1","type":"Archive","extra":{"Binaries":["axiom.exe"],"Format":"zip","ID":"default"}}`,
					`{"name":"axiom_0.0.0-SNAPSHOT_windows_amd64.tar.gz","path":"dist/axiom_0.0.0-SNAPSHOT_windows_amd64.tar.gz","goos":"windows","goarch":"amd64","target":"windows_amd64_v1","type":"Archive","extra":{"Binaries":["axiom.exe"],"Format":"tar.gz","ID":"default"}}`)
			},
		},
		{
			name: "resolved Windows binary without its .exe name",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"),
					`{"name":"axiom.exe","path":"dist/axiom_windows_arm64_v8.0/axiom.exe"`,
					`{"name":"axiom","path":"dist/axiom_windows_arm64_v8.0/axiom"`)
			},
		},
		{
			name: "extra archive format",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "      - tar.gz\n", "      - tar.gz\n      - zip\n")
			},
		},
		{
			name: "missing release provenance archive",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"), "  {\"name\":\"axiom-release-provenance-v1.tar.gz\",\"path\":\"dist/axiom-release-provenance-v1.tar.gz\",\"type\":\"Archive\",\"extra\":{\"Binaries\":[],\"Format\":\"tar.gz\",\"ID\":\"release-provenance\"}},\n", "")
			},
		},
		{
			name: "extra release provenance archive",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"), "\n]", ",\n  {\"name\":\"axiom-release-provenance-v1-copy.tar.gz\",\"path\":\"dist/axiom-release-provenance-v1-copy.tar.gz\",\"type\":\"Archive\",\"extra\":{\"Binaries\":[],\"Format\":\"tar.gz\",\"ID\":\"release-provenance\"}}\n]")
			},
		},
		{
			name: "SBOM generated by another tool",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "      - default\n    cmd: syft\n", "      - default\n    cmd: cyclonedx-gomod\n")
			},
		},
		{
			name: "resolved SBOM missing",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"), "  {\"name\":\"axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz.sbom.json\",\"path\":\"dist/axiom_0.0.0-SNAPSHOT_linux_arm64.tar.gz.sbom.json\",\"type\":\"SBOM\",\"extra\":{\"ID\":\"archives\"}},\n", "")
			},
		},
		{
			name: "executable checksums left out of the signed manifest",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "  extra_files:\n    - glob: ./dist/executable-checksums.txt\n\nrelease:\n", "\nrelease:\n")
			},
		},
		{
			name: "executable checksum hook removed",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, ".goreleaser.yaml", "        - ./scripts/release-executable-checksum.sh ", "        - true ")
			},
		},
		{
			name: "executable checksum differs from the resolved binary",
			mutate: func(t *testing.T, root string) {
				output := filepath.Join(root, "dist", "axiom_windows_amd64_v1", "axiom.exe")
				if err := os.WriteFile(output, []byte("binary changed after hashing\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "build provenance attestation removed",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Attest build provenance\n        uses: actions/attest-build-provenance@4d101475d8b20a2381f78447822ac1eab6504dd8 # v4.2.2\n        with:\n          subject-checksums: ./dist/checksums.txt\n",
					"")
			},
		},
		{
			name: "OIDC token granted to the whole workflow",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"permissions:\n  contents: read\n\nconcurrency:",
					"permissions:\n  contents: read\n  id-token: write\n\nconcurrency:")
			},
		},
		{
			name: "alternate publication config",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"), "args: release --clean", "args: release --clean --config .goreleaser-alternate.yaml")
			},
		},
		{
			name: "separate workflow upload action",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"), "      - name: Verify published assets from GitHub\n", "      - name: Upload release asset separately\n        uses: actions/upload-artifact@v4\n\n      - name: Verify published assets from GitHub\n")
			},
		},
		{
			name: "renamed canonical config",
			mutate: func(t *testing.T, root string) {
				if err := os.Rename(filepath.Join(root, ".goreleaser.yaml"), filepath.Join(root, ".goreleaser-renamed.yaml")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "unexpected resolved 32-bit Windows artifact",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"), "\n]", ",\n  {"+`"name":"axiom.exe","path":"dist/axiom_windows_386_sse2/axiom.exe","goos":"windows","goarch":"386","target":"windows_386_sse2","type":"Binary","extra":{"Binary":"axiom","ID":"axiom"}`+"}\n]")
			},
		},
		{
			name: "stale metadata with absent outputs",
			mutate: func(t *testing.T, root string) {
				removeReleasePolicyOutputs(t, root)
			},
		},
		{
			name: "stale existing outputs from an earlier run",
			mutate: func(t *testing.T, root string) {
				marker, err := os.Stat(releasePolicyMarkerPath(root))
				if err != nil {
					t.Fatal(err)
				}
				setReleasePolicyOutputsMTime(t, root, marker.ModTime().Add(-time.Minute))
			},
		},
		{
			name: "snapshot metadata predates current run",
			mutate: func(t *testing.T, root string) {
				marker, err := os.Stat(releasePolicyMarkerPath(root))
				if err != nil {
					t.Fatal(err)
				}
				stamp := marker.ModTime().Add(-time.Minute)
				if err := os.Chtimes(filepath.Join(root, "dist", "artifacts.json"), stamp, stamp); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "snapshot marker belongs to another run",
			mutate: func(t *testing.T, root string) {
				if err := os.WriteFile(releasePolicyMarkerPath(root), []byte("earlier-run\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "artifact path escapes snapshot directory",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join("dist", "artifacts.json"),
					`"path":"dist/axiom_linux_amd64_v1/axiom"`,
					`"path":"dist/../outside/axiom"`)
				outside := filepath.Join(root, "outside", "axiom")
				if err := os.MkdirAll(filepath.Dir(outside), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(outside, []byte("escaped output"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "artifact path resolves through symlink",
			mutate: func(t *testing.T, root string) {
				output := filepath.Join(root, "dist", "axiom_linux_amd64_v1", "axiom")
				if err := os.Remove(output); err != nil {
					t.Fatal(err)
				}
				outside := filepath.Join(root, "outside-binary")
				if err := os.WriteFile(outside, []byte("stale external binary"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(outside, output); err != nil {
					if runtime.GOOS == "windows" {
						t.Skipf("Windows runner cannot create symlink fixture: %v", err)
					}
					t.Fatal(err)
				}
			},
		},
		{
			name: "snapshot can continue after failure",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"          MINISIGN_PUBLIC_KEYS_CANONICAL: release-policy-validation-only\n",
					"          MINISIGN_PUBLIC_KEYS_CANONICAL: release-policy-validation-only\n        continue-on-error: true\n")
			},
		},
		{
			name: "preflight can continue after failure",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Verify tag, main, trust anchors, and module immutability\n        run: ./scripts/release-preflight.sh\n",
					"      - name: Verify tag, main, trust anchors, and module immutability\n        run: ./scripts/release-preflight.sh\n        continue-on-error: true\n")
			},
		},
		{
			name: "publication can continue after failure",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Run GoReleaser\n        uses:",
					"      - name: Run GoReleaser\n        continue-on-error: true\n        uses:")
			},
		},
		{
			name: "post-publication verifier loses release dependency",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"  verify:\n    needs: release\n",
					"  verify:\n")
			},
		},
		{
			name: "post-publication verifier gains write permission",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"  verify:\n    needs: release\n    runs-on: ubuntu-24.04\n    timeout-minutes: 15\n    permissions:\n      contents: read\n",
					"  verify:\n    needs: release\n    runs-on: ubuntu-24.04\n    timeout-minutes: 15\n    permissions:\n      contents: write\n")
			},
		},
		{
			name: "post-publication verifier receives secret token",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"          GH_TOKEN: ${{ github.token }}\n",
					"          GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}\n")
			},
		},
		{
			name: "release job executes post-publication verifier",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Remove signing material\n",
					"      - name: Verify published assets with write authority\n        env:\n          GH_TOKEN: ${{ github.token }}\n          MINISIGN_PUBLIC_KEYS: ${{ vars.MINISIGN_PUBLIC_KEYS }}\n        run: ./scripts/verify-release-assets.sh\n\n      - name: Remove signing material\n")
			},
		},
		{
			name: "post-publication verifier job contains extra step",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Verify published assets from GitHub\n",
					"      - name: Inspect release outside the approved verifier\n        env:\n          GH_TOKEN: ${{ github.token }}\n        run: gh release view \"$GITHUB_REF_NAME\" --repo \"$GITHUB_REPOSITORY\"\n\n      - name: Verify published assets from GitHub\n")
			},
		},
		{
			name: "prepublication script receives write-scoped job token",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Recheck immutable release provenance\n        env:\n          MINISIGN_PUBLIC_KEYS: ${{ vars.MINISIGN_PUBLIC_KEYS }}\n",
					"      - name: Recheck immutable release provenance\n        env:\n          MINISIGN_PUBLIC_KEYS: ${{ vars.MINISIGN_PUBLIC_KEYS }}\n          GITHUB_TOKEN: ${{ github.token }}\n")
			},
		},
		{
			name: "direct GitHub API release creation",
			mutate: func(t *testing.T, root string) {
				replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
					"      - name: Verify published assets from GitHub\n",
					"      - name: Create release through GitHub API\n        run: gh api --method POST repos/IGutierrezZ/axiom/releases\n\n      - name: Verify published assets from GitHub\n")
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newReleasePolicyFixture(t)
			tc.mutate(t, root)
			if output, err := runReleasePolicy(root); err == nil {
				t.Fatalf("policy accepted a release-plan bypass:\n%s", output)
			}
		})
	}
}

func TestReleaseDistributionPolicyAcceptsSemanticYAMLFormatting(t *testing.T) {
	root := newReleasePolicyFixture(t)
	replaceReleasePolicyFile(t, root, ".goreleaser.yaml",
		"version: 2\n\nproject_name: axiom\n",
		"# Top-level key order and formatting are not release semantics.\nproject_name: axiom\n\nversion: 2\n")
	replaceReleasePolicyFile(t, root, filepath.Join(".github", "workflows", "release.yml"),
		"permissions:\n  contents: read\n\nconcurrency:\n  group: release-${{ github.ref }}\n  cancel-in-progress: false\n",
		"concurrency:\n  group: release-${{ github.ref }}\n  cancel-in-progress: false\n\n# Mapping order is intentionally non-semantic.\npermissions:\n  contents: read\n")
	if output, err := runReleasePolicy(root); err != nil {
		t.Fatalf("policy rejected a semantically identical YAML reordering: %v\n%s", err, output)
	}
}

func TestModifiedReleaseVerifierCannotGainWriteAuthority(t *testing.T) {
	root := newReleasePolicyFixture(t)
	verifier := filepath.Join(root, "scripts", "verify-release-assets.sh")
	file, err := os.OpenFile(verifier, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.WriteString("\ngh api --method POST repos/IGutierrezZ/axiom/releases\n"); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if output, err := runReleasePolicy(root); err != nil {
		t.Fatalf("opaque verifier content should be contained by workflow privilege, not source parsing: %v\n%s", err, output)
	}

	workflowBytes, err := os.ReadFile(filepath.Join(root, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Needs       string            `yaml:"needs"`
			Permissions map[string]string `yaml:"permissions"`
			Steps       []struct {
				Name string            `yaml:"name"`
				Uses string            `yaml:"uses"`
				Run  string            `yaml:"run"`
				Env  map[string]string `yaml:"env"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(workflowBytes, &workflow); err != nil {
		t.Fatal(err)
	}
	owner := ""
	var tokenEnv map[string]string
	for jobName, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if step.Run == "./scripts/verify-release-assets.sh" {
				if owner != "" {
					t.Fatal("release verifier is executed by more than one job")
				}
				owner = jobName
				tokenEnv = step.Env
			}
		}
	}
	job, ok := workflow.Jobs[owner]
	if !ok || owner != "verify" || job.Needs != "release" || job.Permissions["contents"] != "read" {
		t.Fatalf("modified verifier is not contained by a dependent contents-read job: owner=%q needs=%q permissions=%v", owner, job.Needs, job.Permissions)
	}
	if len(tokenEnv) != 2 || tokenEnv["GH_TOKEN"] != "${{ github.token }}" || tokenEnv["MINISIGN_PUBLIC_KEYS"] != "${{ vars.MINISIGN_PUBLIC_KEYS }}" {
		t.Fatalf("release verifier receives more than the read-scoped job token: %v", tokenEnv)
	}

	release := workflow.Jobs["release"]
	writeTokenRecipients := 0
	for _, step := range release.Steps {
		for key, value := range step.Env {
			if key != "GH_TOKEN" && key != "GITHUB_TOKEN" {
				continue
			}
			writeTokenRecipients++
			if step.Name != "Run GoReleaser" || step.Run != "" || step.Uses == "" || key != "GITHUB_TOKEN" || value != "${{ github.token }}" {
				t.Fatalf("write-scoped repository token escapes the sole publisher: step=%q run=%q uses=%q env=%v", step.Name, step.Run, step.Uses, step.Env)
			}
		}
	}
	if writeTokenRecipients != 1 {
		t.Fatalf("write-scoped release job exposes %d repository tokens, want only GoReleaser", writeTokenRecipients)
	}
}

func newReleasePolicyFixture(t *testing.T) string {
	t.Helper()
	// Every policy run is `go run ./internal/releasepolicycmd`: it compiles with
	// the Go toolchain, so the whole family stays behind the CI gate.
	testenv.RequireGoToolchain(t)
	root := t.TempDir()
	marker := releasePolicyMarkerPath(root)
	if err := os.WriteFile(marker, []byte(releasePolicyRunID+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	markerTime := time.Now().Add(-time.Minute)
	if err := os.Chtimes(marker, markerTime, markerTime); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		".goreleaser.yaml": readRepositoryFile(t, ".goreleaser.yaml"),
		"go.mod":           readRepositoryFile(t, "go.mod"),
		"go.sum":           readRepositoryFile(t, "go.sum"),
		filepath.Join(".github", "workflows", "release.yml"):              readRepositoryFile(t, ".github", "workflows", "release.yml"),
		filepath.Join("internal", "releasepolicycmd", "main.go"):          readRepositoryFile(t, "internal", "releasepolicycmd", "main.go"),
		filepath.Join("scripts", "verify-release-assets.sh"):              readRepositoryFile(t, "scripts", "verify-release-assets.sh"),
		filepath.Join("scripts", "verify-release-distribution-policy.sh"): readRepositoryFile(t, "scripts", "verify-release-distribution-policy.sh"),
		filepath.Join("dist", "artifacts.json"):                           releasePolicyArtifacts(t),
		filepath.Join("dist", "executable-checksums.txt"):                 releasePolicyExecutableChecksums(t),
	}
	for _, name := range []string{"policy.go", "goreleaser_plan.go", "executables.go"} {
		files[filepath.Join("internal", "releasepolicy", name)] = readRepositoryFile(t, "internal", "releasepolicy", name)
	}
	for path, content := range files {
		fullPath := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range releasePolicyOutputPaths(t) {
		fullPath := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(releasePolicyOutput), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func workingBash() (string, error) {
	var candidates []string
	if gitPath, err := exec.LookPath("git"); err == nil {
		candidates = append(candidates,
			filepath.Join(filepath.Dir(gitPath), "..", "bin", "bash.exe"),
			filepath.Join(filepath.Dir(gitPath), "..", "usr", "bin", "bash.exe"),
		)
	}
	if bashPath, err := exec.LookPath("bash"); err == nil {
		candidates = append(candidates, bashPath)
	}
	for _, shell := range candidates {
		if _, err := os.Stat(shell); err != nil {
			continue
		}
		if err := exec.Command(shell, "-c", "exit 0").Run(); err == nil {
			return shell, nil
		}
	}
	return "", errors.New("no working POSIX bash shell found")
}

func runReleasePolicy(root string) ([]byte, error) {
	bash, err := workingBash()
	if err != nil {
		return nil, err
	}
	command := exec.Command(bash, filepath.Join("scripts", "verify-release-distribution-policy.sh"))
	command.Dir = root
	command.Env = append(os.Environ(),
		"RELEASE_POLICY_SNAPSHOT_MARKER="+releasePolicyMarkerPath(root),
		"RELEASE_POLICY_SNAPSHOT_RUN_ID="+releasePolicyRunID,
	)
	return command.CombinedOutput()
}

func releasePolicyMarkerPath(root string) string {
	return filepath.Join(root, "release-policy-snapshot-start")
}

func releasePolicyOutputPaths(t *testing.T) []string {
	t.Helper()
	var artifacts []struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(releasePolicyArtifacts(t)), &artifacts); err != nil {
		t.Fatal(err)
	}
	paths := make([]string, 0, len(artifacts))
	for _, artifact := range artifacts {
		paths = append(paths, artifact.Path)
	}
	return paths
}

func removeReleasePolicyOutputs(t *testing.T, root string) {
	t.Helper()
	for _, path := range releasePolicyOutputPaths(t) {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(path))); err != nil {
			t.Fatal(err)
		}
	}
}

func setReleasePolicyOutputsMTime(t *testing.T, root string, stamp time.Time) {
	t.Helper()
	for _, path := range releasePolicyOutputPaths(t) {
		if err := os.Chtimes(filepath.Join(root, filepath.FromSlash(path)), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
}

func replaceReleasePolicyFile(t *testing.T, root, path, old, replacement string) {
	t.Helper()
	fullPath := filepath.Join(root, path)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), old) {
		t.Fatalf("fixture %s does not contain mutation target %q", path, old)
	}
	updated := strings.Replace(string(content), old, replacement, 1)
	if err := os.WriteFile(fullPath, []byte(updated), 0o600); err != nil {
		t.Fatal(err)
	}
}

// releasePolicyExecutableChecksums returns the executable-checksums.txt of the
// fixture, where every resolved binary holds releasePolicyOutput.
func releasePolicyExecutableChecksums(t *testing.T) string {
	t.Helper()
	var content strings.Builder
	for _, published := range []string{
		"linux_amd64/axiom", "linux_arm64/axiom", "darwin_amd64/axiom", "darwin_arm64/axiom", "windows_amd64/axiom.exe", "windows_arm64/axiom.exe",
	} {
		fmt.Fprintf(&content, "%x  axiom_0.0.0-SNAPSHOT_%s\n", sha256.Sum256([]byte(releasePolicyOutput)), published)
	}
	return content.String()
}

func releasePolicyArtifacts(t *testing.T) string {
	t.Helper()
	return releasePolicyArtifactsFixture
}

const releasePolicyArtifactsFixture = `[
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

const releasePolicyOutput = "current snapshot output\n"

const releasePolicyRunID = "release-policy-test-run"

// The unsigned Windows distribution (F1-10) must say what protects it, how it
// is reviewed before publication and what each install path verifies.
func TestUnsignedWindowsDistributionIsDocumented(t *testing.T) {
	docs := readRepositoryFile(t, "README.md") + readRepositoryFile(t, "docs", "release-signing.md")
	for _, required := range []string{
		"### Windows distribution (unsigned binary)",
		"**not Authenticode-signed**",
		"axiom_X.Y.Z_windows_amd64.zip",
		"repo=IGutierrezZ/axiom;tag=vX.Y.Z",
		".github/workflows/windows-artifact.yml",
		"$RELEASE_MINISIGN_PUBLIC_KEYS",
		"remains a later improvement, not a precondition",
		"#windows-distribution-unsigned-binary",
	} {
		if !strings.Contains(docs, required) {
			t.Errorf("Windows distribution documentation is missing %q", required)
		}
	}
	for _, stale := range []string{"restoration gate", "temporarily omitted", "binario oficial sigue retenido"} {
		if strings.Contains(docs, stale) {
			t.Errorf("Windows distribution documentation still describes the hold: %q", stale)
		}
	}
}
