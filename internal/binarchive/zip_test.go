package binarchive

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type zipEntry struct {
	name    string
	content string
	mode    os.FileMode
}

func buildZip(t *testing.T, entries ...zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		mode := entry.mode
		if mode == 0 {
			mode = 0o755
		}
		header.SetMode(mode)
		f, err := w.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(entry.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func extract(t *testing.T, data []byte, name string) (string, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "bin", name)
	return out, ExtractZipBinary(bytes.NewReader(data), int64(len(data)), name, out)
}

func TestExtractZipBinaryWritesTheBinaryFromASubdirectory(t *testing.T) {
	data := buildZip(t,
		zipEntry{name: "README.md", content: "readme", mode: 0o644},
		zipEntry{name: "axiom_1.2.3_windows_amd64/axiom.exe", content: "binary"},
	)
	out, err := extract(t, data, "axiom.exe")
	if err != nil {
		t.Fatalf("ExtractZipBinary: %v", err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "binary" {
		t.Fatalf("extracted %q, want the binary content", got)
	}
}

func TestExtractZipBinaryRejectsAmbiguousOrMissingBinaries(t *testing.T) {
	for name, tc := range map[string]struct {
		entries []zipEntry
		want    string
	}{
		"missing": {
			entries: []zipEntry{{name: "LICENSE", content: "license", mode: 0o644}},
			want:    "not found",
		},
		"duplicate": {
			entries: []zipEntry{{name: "axiom.exe", content: "first"}, {name: "nested/axiom.exe", content: "second"}},
			want:    "more than once",
		},
		"directory only": {
			entries: []zipEntry{{name: "axiom.exe/", mode: os.ModeDir | 0o755}},
			want:    "not found",
		},
		"symlink only": {
			entries: []zipEntry{{name: "axiom.exe", content: "target", mode: os.ModeSymlink | 0o777}},
			want:    "not found",
		},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := extract(t, buildZip(t, tc.entries...), "axiom.exe")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("ExtractZipBinary error = %v, want %q", err, tc.want)
			}
			if _, statErr := os.Stat(out); !os.IsNotExist(statErr) {
				t.Fatalf("a failed extraction left %s behind (stat error %v)", out, statErr)
			}
		})
	}
}

func TestExtractZipBinaryRejectsANonZipPayload(t *testing.T) {
	if _, err := extract(t, []byte("not a zip"), "axiom.exe"); err == nil || !strings.Contains(err.Error(), "open zip") {
		t.Fatalf("ExtractZipBinary error = %v, want an open zip error", err)
	}
}
