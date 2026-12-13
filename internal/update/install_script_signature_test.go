package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The binary install of install.sh (F1-5) authenticates checksums.txt with
// minisign and the pinned release keys, requires the trusted comment of the
// release and matches the archive's checksum exactly. These tests run the real
// install_binary against a fake release served by a fake curl, with a fake
// minisign. Both are bash scripts, so nothing is compiled.

const (
	fakeReleaseTag     = "v1.2.3"
	fakeReleaseArchive = "axiom_1.2.3_linux_amd64.tar.gz"
	fakeKeyOne         = "RWQKEYONEKEYONEKEYONEKEYONEKEYONEKEYONEKEYONEKEYONEKEYONE"
	fakeKeyTwo         = "RWQKEYTWOKEYTWOKEYTWOKEYTWOKEYTWOKEYTWOKEYTWOKEYTWOKEYTWO"
	fakeKeyOther       = "RWQOTHEROTHEROTHEROTHEROTHEROTHEROTHEROTHEROTHEROTHEROTHER"
)

// fakeCurl serves the release API and the assets of $FAKE_RELEASE/assets by
// the last segment of the URL, and logs every URL it is asked for.
const fakeCurl = `#!/usr/bin/env bash
out=""; url=""
while [ $# -gt 0 ]; do
    case "$1" in
        -o|-w) [ "$1" = "-o" ] && out="$2"; shift 2 ;;
        -*) shift ;;
        *) url="$1"; shift ;;
    esac
done
echo "$url" >> "$FAKE_RELEASE/curl.log"
if [ -z "$out" ]; then
    printf '{"tag_name": "%s"}\n200' "$(cat "$FAKE_RELEASE/tag")"
    exit 0
fi
src="$FAKE_RELEASE/assets/${url##*/}"
[ -f "$src" ] || exit 22
cp -- "$src" "$out"
`

// fakeMinisign behaves like `minisign -V -Q`: it verifies only with the key
// held in $FAKE_RELEASE/signer and then prints the trusted comment held in
// $FAKE_RELEASE/comment.
const fakeMinisign = `#!/usr/bin/env bash
key=""; m=""; x=""
while [ $# -gt 0 ]; do
    case "$1" in
        -P) key="$2"; shift 2 ;;
        -m) m="$2"; shift 2 ;;
        -x) x="$2"; shift 2 ;;
        *) shift ;;
    esac
done
echo "$key" >> "$FAKE_RELEASE/minisign.log"
[ -f "$m" ] && [ -f "$x" ] || exit 2
if [ "$key" != "$(cat "$FAKE_RELEASE/signer")" ]; then
    echo "Signature verification failed" >&2
    exit 1
fi
cat "$FAKE_RELEASE/comment"
`

type fakeRelease struct {
	t                         *testing.T
	bash, dir, lib, installed string
	digest                    string
}

func newFakeRelease(t *testing.T) *fakeRelease {
	t.Helper()
	bash, err := workingBash()
	if err != nil {
		t.Skipf("working bash shell required: %v", err)
	}
	r := &fakeRelease{t: t, bash: bash, dir: t.TempDir()}
	r.installed = filepath.Join(r.dir, "install")

	// install.sh without its final `main "$@"`, so its functions can be
	// sourced and called one by one.
	script := strings.ReplaceAll(readInstallSh(t), "\r\n", "\n")
	trimmed := strings.TrimSuffix(strings.TrimRight(script, "\n"), `main "$@"`)
	if trimmed == strings.TrimRight(script, "\n") {
		t.Fatal(`scripts/install.sh must end with main "$@"`)
	}
	r.lib = r.write("install-lib.sh", trimmed, 0o644)
	r.write(filepath.Join("bin", "curl"), fakeCurl, 0o755)
	r.write(filepath.Join("signbin", "minisign"), fakeMinisign, 0o755)

	archive := fakeArchive(t)
	sum := sha256.Sum256(archive)
	r.digest = hex.EncodeToString(sum[:])
	r.write(filepath.Join("assets", fakeReleaseArchive), string(archive), 0o644)
	r.write(filepath.Join("assets", "checksums.txt.minisig"), "untrusted comment: fake\nsignature\n", 0o644)
	r.setChecksums(r.digest + "  " + fakeReleaseArchive + "\n" +
		strings.Repeat("ef", 32) + "  axiom_1.2.3_darwin_arm64.tar.gz\n")
	r.write("tag", fakeReleaseTag, 0o644)
	r.write("signer", fakeKeyOne, 0o644)
	r.write("comment", "repo=IGutierrezZ/axiom;tag="+fakeReleaseTag, 0o644)
	return r
}

// fakeArchive is a tar.gz holding a text `axiom` and enough random bytes to
// pass the script's minimum size check.
func fakeArchive(t *testing.T) []byte {
	t.Helper()
	padding := make([]byte, 4096)
	if _, err := rand.Read(padding); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range map[string][]byte{
		"axiom":       []byte("#!/bin/sh\necho fake-axiom\n"),
		"padding.bin": padding,
	} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func (r *fakeRelease) write(name, content string, mode os.FileMode) string {
	r.t.Helper()
	path := filepath.Join(r.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		r.t.Fatal(err)
	}
	return path
}

func (r *fakeRelease) setChecksums(content string) {
	r.write(filepath.Join("assets", "checksums.txt"), content, 0o644)
}

func (r *fakeRelease) read(name string) string {
	r.t.Helper()
	raw, err := os.ReadFile(filepath.Join(r.dir, name))
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		r.t.Fatal(err)
	}
	return string(raw)
}

// run sources install.sh with the fake keys and runs body. withMinisign puts
// the fake minisign on PATH.
//
// The fake directories go in front of PATH inside bash, not only in the
// environment: on Windows workingBash picks Git for Windows' bin/bash.exe, a
// launcher that puts mingw64/bin and usr/bin in front of the PATH it inherits,
// so the real curl would shadow the fake one and the script would download the
// real release (H-189). cygpath turns the Windows paths into the POSIX ones
// that PATH needs there.
func (r *fakeRelease) run(body string, withMinisign bool) (string, int) {
	r.t.Helper()
	prepend := `PATH="$(fake_dir "$FAKE_RELEASE/bin"):$PATH"` + "\n"
	if withMinisign {
		prepend += `PATH="$(fake_dir "$FAKE_RELEASE/signbin"):$PATH"` + "\n"
	}
	harness := `set -euo pipefail
fake_dir() { if command -v cygpath >/dev/null 2>&1; then cygpath -u "$1"; else printf '%s' "$1"; fi; }
` + prepend + `export PATH
source "$1"
setup_colors
RELEASE_MINISIGN_PUBLIC_KEYS="` + fakeKeyOne + "," + fakeKeyTwo + `"
GORELEASER_OS=linux
ARCH=amd64
INSTALL_DIR="$2"
` + body + "\n"
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.bash, "-c", harness, "_", filepath.ToSlash(r.lib), filepath.ToSlash(r.installed))
	cmd.Env = append(os.Environ(),
		"FAKE_RELEASE="+filepath.ToSlash(r.dir),
		"HOME="+filepath.ToSlash(filepath.Join(r.dir, "home")),
		"AXIOM_NO_PERSISTENT_PATH=1",
	)
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			r.t.Fatalf("bash: %v\n%s", err, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

func (r *fakeRelease) assertInstalled(out string, code int) {
	r.t.Helper()
	if code != 0 {
		r.t.Fatalf("install_binary exited %d\n%s", code, out)
	}
	content, err := os.ReadFile(filepath.Join(r.installed, "axiom"))
	if err != nil || !strings.Contains(string(content), "fake-axiom") {
		r.t.Fatalf("axiom was not installed (%v)\n%s", err, out)
	}
}

func (r *fakeRelease) assertRefused(out string, code int, message string) {
	r.t.Helper()
	if code == 0 {
		r.t.Fatalf("install_binary succeeded, want a refusal containing %q\n%s", message, out)
	}
	if !strings.Contains(out, message) {
		r.t.Errorf("output does not contain %q\n%s", message, out)
	}
	if _, err := os.Stat(filepath.Join(r.installed, "axiom")); err == nil {
		r.t.Errorf("axiom was installed despite the refusal\n%s", out)
	}
}

func TestInstallScriptVerifiesTheReleaseSignature(t *testing.T) {
	t.Run("firma correcta", func(t *testing.T) {
		r := newFakeRelease(t)
		out, code := r.run("install_binary", true)
		r.assertInstalled(out, code)
		if !strings.Contains(r.read("curl.log"), "/"+fakeReleaseTag+"/checksums.txt.minisig") {
			t.Errorf("checksums.txt.minisig was not downloaded\n%s", r.read("curl.log"))
		}
		if !strings.Contains(out, "Signature of checksums.txt verified with minisign") {
			t.Errorf("missing the signature confirmation\n%s", out)
		}
	})
	t.Run("segunda clave de la rotación", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("signer", fakeKeyTwo, 0o644)
		out, code := r.run("install_binary", true)
		r.assertInstalled(out, code)
		if keys := strings.Fields(r.read("minisign.log")); len(keys) != 2 || keys[0] != fakeKeyOne || keys[1] != fakeKeyTwo {
			t.Errorf("minisign keys tried = %v, want both pinned keys in order", keys)
		}
	})
	t.Run("firma de otra clave", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("signer", fakeKeyOther, 0o644)
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "does not verify with the pinned release keys")
	})
	t.Run("comentario de otra etiqueta", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("comment", "repo=IGutierrezZ/axiom;tag=v9.9.9", 0o644)
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "belongs to another release")
	})
	t.Run("comentario de otro repositorio", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("comment", "repo=someone/axiom;tag="+fakeReleaseTag, 0o644)
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "belongs to another release")
	})
	t.Run("sin checksums.txt.minisig", func(t *testing.T) {
		r := newFakeRelease(t)
		if err := os.Remove(filepath.Join(r.dir, "assets", "checksums.txt.minisig")); err != nil {
			t.Fatal(err)
		}
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "Could not download checksums.txt.minisig")
	})
	t.Run("etiqueta no estable", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("tag", "v1.2.3-rc.1", 0o644)
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "is not an exact stable version")
	})
	t.Run("falta minisign", func(t *testing.T) {
		r := newFakeRelease(t)
		if out, _ := r.run("command -v minisign && exit 3 || exit 0", false); strings.TrimSpace(out) != "" {
			t.Skipf("a real minisign is on PATH: %s", out)
		}
		out, code := r.run("install_binary", false)
		r.assertRefused(out, code, "minisign is required")
		for _, hint := range []string{"brew install minisign", "apt install minisign"} {
			if !strings.Contains(out, hint) {
				t.Errorf("missing install hint %q\n%s", hint, out)
			}
		}
		if log := r.read("curl.log"); log != "" {
			t.Errorf("downloaded before checking for minisign:\n%s", log)
		}
	})
	t.Run("--insecure sin efecto sobre la firma", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("signer", fakeKeyOther, 0o644)
		out, code := r.run("main --method binary --insecure", true)
		r.assertRefused(out, code, "--insecure was removed")
		if log := r.read("curl.log"); log != "" {
			t.Errorf("--insecure still reached the download:\n%s", log)
		}
	})
}

func TestInstallScriptMatchesTheChecksumExactly(t *testing.T) {
	other := strings.Repeat("cd", 32)
	t.Run("subcadena antes de la entrada exacta", func(t *testing.T) {
		r := newFakeRelease(t)
		r.setChecksums(other + "  " + fakeReleaseArchive + ".extra\n" +
			other + "  x" + fakeReleaseArchive + "\n" +
			strings.ToUpper(r.digest) + "  " + fakeReleaseArchive + "\n")
		out, code := r.run("install_binary", true)
		r.assertInstalled(out, code)
	})
	t.Run("checksum ambiguo por subcadena", func(t *testing.T) {
		r := newFakeRelease(t)
		r.setChecksums(r.digest + "  " + fakeReleaseArchive + ".extra\n" +
			r.digest + "  " + strings.Replace(fakeReleaseArchive, ".tar", "Xtar", 1) + "\n")
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "lists 0 entries for "+fakeReleaseArchive)
	})
	t.Run("entrada duplicada", func(t *testing.T) {
		r := newFakeRelease(t)
		r.setChecksums(r.digest + "  " + fakeReleaseArchive + "\n" + r.digest + "  " + fakeReleaseArchive + "\n")
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "lists 2 entries for "+fakeReleaseArchive)
	})
	t.Run("entrada mal formada", func(t *testing.T) {
		r := newFakeRelease(t)
		r.setChecksums(r.digest[:63] + "  " + fakeReleaseArchive + "\n")
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "malformed entry for "+fakeReleaseArchive)
	})
	t.Run("checksum distinto", func(t *testing.T) {
		r := newFakeRelease(t)
		r.setChecksums(other + "  " + fakeReleaseArchive + "\n")
		out, code := r.run("install_binary", true)
		r.assertRefused(out, code, "Checksum mismatch")
	})
}
