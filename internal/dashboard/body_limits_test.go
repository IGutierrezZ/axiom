package dashboard

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// F0-3: un cuerpo declarado mayor que el límite global se rechaza con 413 antes de leerlo, también
// en endpoints sin límite propio.
func TestRequestBodyOverGlobalLimitIs413(t *testing.T) {
	_, h := securityTarget(t)
	body := bytes.Repeat([]byte("a"), maxRequestBody+1)
	req := httptest.NewRequest(http.MethodPost, "/api/increments/verify", bytes.NewReader(body))
	req.Host = "127.0.0.1"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("cuerpo de %d bytes = %d; quería 413", len(body), rr.Code)
	}
}

// F0-3: un cuerpo sin longitud declarada se corta al alcanzar el límite global.
func TestRequestBodyWithoutLengthIsCappedByTheGlobalLimit(t *testing.T) {
	s := NewServer(NewService(t.TempDir()))
	var read int64
	var readErr error
	probe := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read, readErr = io.Copy(io.Discard, r.Body)
	})
	req := httptest.NewRequest(http.MethodPost, "/api/x", io.MultiReader(strings.NewReader(strings.Repeat("a", maxRequestBody)), strings.NewReader("exceso")))
	req.Host = "127.0.0.1"
	req.ContentLength = -1
	s.authedWrap(s.withHeaders(probe)).ServeHTTP(httptest.NewRecorder(), req)
	if readErr == nil || read > maxRequestBody {
		t.Fatalf("se leyeron %d bytes sin error (%v); el límite es %d", read, readErr, maxRequestBody)
	}
}

// F0-3: el servidor real fija ReadHeaderTimeout e IdleTimeout además de los de lectura y escritura.
func TestServerTimeouts(t *testing.T) {
	s := NewServer(NewService(t.TempDir()))
	if _, err := s.ListenAndServe(0); err != nil {
		t.Fatalf("ListenAndServe: %v", err)
	}
	defer s.Shutdown(t.Context())
	if s.httpServer.ReadHeaderTimeout != 5*time.Second || s.httpServer.IdleTimeout != 120*time.Second {
		t.Errorf("ReadHeaderTimeout = %v, IdleTimeout = %v", s.httpServer.ReadHeaderTimeout, s.httpServer.IdleTimeout)
	}
}
