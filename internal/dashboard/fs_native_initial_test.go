package dashboard

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// F0-2: al selector nativo solo llega una carpeta absoluta que existe; lo demás se descarta.
func TestNativePickerInitialOnlyAcceptsExistingAbsoluteFolders(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		dir:                               filepath.Clean(dir),
		dir + string(filepath.Separator):  filepath.Clean(dir),
		"":                                "",
		"relativa":                        "",
		filepath.Join(dir, "no-existe"):   "",
		filepath.Join(dir, "x’; calc; ‘"): "",
	}
	for input, want := range cases {
		if got := nativePickerInitial(input); got != want {
			t.Errorf("nativePickerInitial(%q) = %q; quería %q", input, got, want)
		}
	}
}

// F0-2: un JSON mal formado responde 400 en vez de abrir el selector sin más.
func TestNativePickerRejectsMalformedJSON(t *testing.T) {
	server := NewServer(NewService(t.TempDir()))
	rec := httptest.NewRecorder()
	server.handleFSNativePicker(rec, httptest.NewRequest(http.MethodPost, "/api/fs/native-picker", strings.NewReader("{")))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("JSON mal formado = %d; quería 400", rec.Code)
	}
}
