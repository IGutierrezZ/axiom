package toolpins

import (
	"encoding/base64"
	"regexp"
	"strings"
	"testing"
)

var (
	semverPin = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	hex64     = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func TestEngramPinIsWellFormed(t *testing.T) {
	if !semverPin.MatchString(Engram.Version) {
		t.Fatalf("versión de Engram %q no es X.Y.Z", Engram.Version)
	}
	for _, platform := range []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64"} {
		goos, goarch, _ := strings.Cut(platform, "/")
		digest, ok := Engram.Digest(goos, goarch)
		if !ok || !hex64.MatchString(digest) {
			t.Errorf("%s: huella ausente o mal formada: %q", platform, digest)
		}
	}
	if _, ok := Engram.Digest("plan9", "amd64"); ok {
		t.Error("una plataforma sin entrada no debe tener huella")
	}
}

func TestCodeGraphPinIsWellFormed(t *testing.T) {
	if !semverPin.MatchString(CodeGraph.Version) {
		t.Fatalf("versión de CodeGraph %q no es X.Y.Z", CodeGraph.Version)
	}
	const prefix = "sha512-"
	if len(CodeGraph.Integrity) <= len(prefix) || CodeGraph.Integrity[:len(prefix)] != prefix {
		t.Fatalf("integridad %q no está en formato SRI sha512", CodeGraph.Integrity)
	}
	raw, err := base64.StdEncoding.DecodeString(CodeGraph.Integrity[len(prefix):])
	if err != nil || len(raw) != 64 {
		t.Fatalf("la integridad debe ser un sha512 en base64 (64 bytes): len=%d err=%v", len(raw), err)
	}
	if got, want := CodeGraph.Spec(), "@colbymchenry/codegraph@"+CodeGraph.Version; got != want {
		t.Errorf("Spec() = %q, quiero %q", got, want)
	}
}
