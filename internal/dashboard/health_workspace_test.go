package dashboard

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

// H-100: GET /api/health dice qué espacio de trabajo sirve el panel (la ruta registrada,
// absoluta), sin nada derivado del secreto, y ServedWorkspace lo lee desde la CLI.
func TestHealthPublishesTheServedWorkspace(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	s := NewServer(NewService(root))
	s.SetVersion("v9.9.9")

	rr := httptest.NewRecorder()
	s.Router().ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body["workspace"] != filepath.Clean(root) {
		t.Errorf("workspace = %q, se esperaba %q", body["workspace"], root)
	}
	if len(body) != 3 {
		t.Errorf("/api/health solo publica service, version y workspace: %v", body)
	}

	srv := httptest.NewServer(s.Router())
	t.Cleanup(srv.Close)
	got, err := ServedWorkspace(context.Background(), srv.Listener.Addr().(*net.TCPAddr).Port)
	if err != nil || got != filepath.Clean(root) {
		t.Errorf("ServedWorkspace = %q, %v; se esperaba %q", got, err, root)
	}
}
