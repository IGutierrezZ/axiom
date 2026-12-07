package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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
func init() { downloadRetry.Backoff = time.Millisecond }

func flakyReleaseServer(t *testing.T, failures int32, failStatus int, body string) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) <= failures {
			w.WriteHeader(failStatus)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	original := httpClient
	t.Cleanup(func() { httpClient = original })
	httpClient = server.Client()
	return server, &calls
}

func TestDownloadToFileRetriesATransientServerError(t *testing.T) {
	server, calls := flakyReleaseServer(t, 2, http.StatusServiceUnavailable, "archive")
	outPath := filepath.Join(t.TempDir(), "axiom.zip")

	digest, err := downloadToFile(context.Background(), server.URL, outPath, maxReleaseArchiveBytes)
	if err != nil {
		t.Fatalf("downloadToFile: %v", err)
	}
	sum := sha256.Sum256([]byte("archive"))
	if digest != hex.EncodeToString(sum[:]) || calls.Load() != 3 {
		t.Fatalf("digest = %s, calls = %d; want the archive digest after 3 attempts", digest, calls.Load())
	}
}

func TestDownloadToFileDoesNotRetryAMissingAsset(t *testing.T) {
	server, calls := flakyReleaseServer(t, 1, http.StatusNotFound, "archive")
	dir := t.TempDir()

	_, err := downloadToFile(context.Background(), server.URL, filepath.Join(dir, "axiom.zip"), maxReleaseArchiveBytes)
	if err == nil || !strings.Contains(err.Error(), "HTTP 404") || calls.Load() != 1 {
		t.Fatalf("err = %v, calls = %d; want the 404 after a single attempt", err, calls.Load())
	}
	assertNoLeftovers(t, dir)
}

func TestDownloadToFileGivesUpAfterThreeAttempts(t *testing.T) {
	server, calls := flakyReleaseServer(t, 99, http.StatusTooManyRequests, "archive")
	dir := t.TempDir()

	_, err := downloadToFile(context.Background(), server.URL, filepath.Join(dir, "axiom.zip"), maxReleaseArchiveBytes)
	if err == nil || !strings.Contains(err.Error(), "HTTP 429") || calls.Load() != 3 {
		t.Fatalf("err = %v, calls = %d; want the 429 after 3 attempts", err, calls.Load())
	}
	assertNoLeftovers(t, dir)
}

func TestFetchChecksumsRetriesATransientServerError(t *testing.T) {
	server, calls := flakyReleaseServer(t, 1, http.StatusBadGateway, "abc  axiom.zip\n")

	content, err := fetchChecksums(context.Background(), server.URL)
	if err != nil || content != "abc  axiom.zip\n" || calls.Load() != 2 {
		t.Fatalf("content = %q, err = %v, calls = %d; want the manifest after 2 attempts", content, err, calls.Load())
	}
}
