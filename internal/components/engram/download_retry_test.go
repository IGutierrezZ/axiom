package engram

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Las pruebas del paquete no esperan de verdad entre reintentos: un servidor de
// prueba que responde 5xx o corta el cuerpo no debe costar segundos.
func init() { engramDownloadRetry.Backoff = time.Millisecond }

func TestEngramDownloadRetriesATransientServerError(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("engram"))
	}))
	t.Cleanup(server.Close)
	useTestClient(t, server)

	digest, err := engramDownloadToFile(context.Background(), server.URL, filepath.Join(t.TempDir(), "engram.tar.gz"))
	if err != nil || digest == "" || calls.Load() != 2 {
		t.Fatalf("digest = %q, err = %v, calls = %d; want the archive after 2 attempts", digest, err, calls.Load())
	}
}

func TestEngramDownloadDoesNotRetryAMissingAsset(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.NotFound(w, nil)
	}))
	t.Cleanup(server.Close)
	useTestClient(t, server)

	dir := t.TempDir()
	_, err := engramDownloadToFile(context.Background(), server.URL, filepath.Join(dir, "engram.tar.gz"))
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") || calls.Load() != 1 {
		t.Fatalf("err = %v, calls = %d; want the 404 after a single attempt", err, calls.Load())
	}
	assertDirIsEmpty(t, dir)
}
