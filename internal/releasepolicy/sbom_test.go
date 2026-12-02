package releasepolicy

import (
	"strings"
	"testing"
)

// Every platform archive ships exactly one SBOM named after it, and nothing
// else in the plan may carry or impersonate one.
func TestValidateArtifactsRequiresOneSBOMPerPlatformArchive(t *testing.T) {
	const linuxSBOM = `  {"name":"axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json","path":"dist/axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},`
	if !strings.Contains(sixTargetArtifacts, linuxSBOM) {
		t.Fatal("fixture lost the Linux amd64 SBOM")
	}
	addLine := func(payload, line string) string {
		return strings.Replace(payload, linuxSBOM, linuxSBOM+"\n"+line, 1)
	}
	for name, mutate := range map[string]func(string) string{
		"SBOM missing": func(payload string) string {
			return removeLine(payload, `"name":"axiom_0.0.0-SNAPSHOT_windows_arm64.zip.sbom.json"`)
		},
		"SBOM repeated": func(payload string) string {
			return addLine(payload, linuxSBOM)
		},
		"SBOM for the provenance archive": func(payload string) string {
			return addLine(payload, `  {"name":"axiom-release-provenance-v1.tar.gz.sbom.json","path":"dist/axiom-release-provenance-v1.tar.gz.sbom.json","type":"SBOM","extra":{"ID":"archives"}},`)
		},
		"SBOM that names no archive": func(payload string) string {
			return strings.Replace(payload, "axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json", "axiom_0.0.0-SNAPSHOT_linux_386.tar.gz.sbom.json", 2)
		},
		"SBOM in another format": func(payload string) string {
			return strings.Replace(payload, "axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json", "axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.cdx.json", 2)
		},
		"SBOM outside dist root": func(payload string) string {
			return strings.Replace(payload, `"path":"dist/axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json"`, `"path":"dist/sboms/axiom_0.0.0-SNAPSHOT_linux_amd64.tar.gz.sbom.json"`, 1)
		},
		"SBOM from another config": func(payload string) string {
			return strings.Replace(payload, linuxSBOM, strings.Replace(linuxSBOM, `"ID":"archives"`, `"ID":"default"`, 1), 1)
		},
		"SBOM bound to a platform": func(payload string) string {
			return strings.Replace(payload, linuxSBOM, strings.Replace(linuxSBOM, `"type":"SBOM"`, `"goos":"linux","goarch":"amd64","type":"SBOM"`, 1), 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			payload := mutate(sixTargetArtifacts)
			if payload == sixTargetArtifacts {
				t.Fatal("mutation did not change the fixture")
			}
			root, marker := sixTargetSnapshot(t, payload)
			if err := validateArtifacts(root, []byte(payload), marker); err == nil {
				t.Fatal("policy accepted a deviating SBOM set")
			}
		})
	}
}
