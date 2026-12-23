package httpdownload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"
	"time"
)

var fastRetry = Retry{Attempts: 3, Backoff: time.Millisecond}

func TestRetryDoRetriesTransientFailuresUntilSuccess(t *testing.T) {
	calls := 0
	err := fastRetry.Do(context.Background(), func(context.Context) error {
		calls++
		if calls < 3 {
			return fmt.Errorf("download x: %w", &StatusError{Code: http.StatusServiceUnavailable})
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err = %v, calls = %d; want nil y 3", err, calls)
	}
}

func TestRetryDoStopsAfterTheLastAttempt(t *testing.T) {
	calls := 0
	err := fastRetry.Do(context.Background(), func(context.Context) error {
		calls++
		return &StatusError{Code: http.StatusTooManyRequests}
	})
	var status *StatusError
	if !errors.As(err, &status) || status.Code != http.StatusTooManyRequests || calls != 3 {
		t.Fatalf("err = %v, calls = %d; want el 429 tras 3 intentos", err, calls)
	}
}

func TestRetryDoReturnsFinalErrorsAtOnce(t *testing.T) {
	for _, final := range []error{&StatusError{Code: http.StatusNotFound}, &StatusError{Code: http.StatusForbidden}, errors.New("release archive exceeds 10-byte limit"), context.Canceled} {
		calls := 0
		err := fastRetry.Do(context.Background(), func(context.Context) error { calls++; return final })
		if !errors.Is(err, final) || calls != 1 {
			t.Errorf("%v: err = %v, calls = %d; want un solo intento", final, err, calls)
		}
	}
}

func TestRetryDoHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	err := Retry{Attempts: 3, Backoff: time.Hour}.Do(ctx, func(context.Context) error {
		calls++
		cancel()
		return io.ErrUnexpectedEOF
	})
	if calls != 1 || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v, calls = %d; la cancelación debe cortar sin esperar", err, calls)
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestTransientClassification(t *testing.T) {
	cases := map[string]struct {
		err  error
		want bool
	}{
		"cuerpo parado":       {fmt.Errorf("write: %w", errors.Join(errIdle, context.Canceled)), true},
		"cuerpo truncado":     {fmt.Errorf("write: %w", io.ErrUnexpectedEOF), true},
		"plazo de petición":   {context.DeadlineExceeded, true},
		"cancelación":         {context.Canceled, false},
		"HTTP 500":            {&StatusError{Code: 500}, true},
		"HTTP 502":            {&StatusError{Code: 502}, true},
		"HTTP 429":            {&StatusError{Code: 429}, true},
		"HTTP 404":            {&StatusError{Code: 404}, false},
		"conexión reiniciada": {&net.OpError{Op: "read", Err: syscall.ECONNRESET}, true},
		"conexión rechazada":  {&net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, true},
		"DNS temporal":        {&net.DNSError{Err: "timeout", IsTemporary: true}, true},
		"DNS inexistente":     {&net.DNSError{Err: "no such host", IsNotFound: true}, false},
		"tiempo de red":       {&net.OpError{Op: "read", Err: timeoutError{}}, true},
		"otro":                {errors.New("disco lleno"), false},
	}
	for name, tc := range cases {
		if got := transient(tc.err); got != tc.want {
			t.Errorf("%s: transient(%v) = %v; want %v", name, tc.err, got, tc.want)
		}
	}
}

// Un cuerpo que deja de recibir datos se corta con errIdle al pasar el tiempo
// de inactividad, aunque la petición no tenga tope total.
func TestIdleTransportCancelsAStalledBody(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("primeros bytes"))
		w.(http.Flusher).Flush()
		<-release
	}))
	defer server.Close()
	defer close(release)

	client := &http.Client{Transport: &idleTransport{base: server.Client().Transport, idle: 50 * time.Millisecond}}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	if !errors.Is(err, errIdle) || !transient(err) {
		t.Fatalf("ReadAll = %v; want errIdle, pasajero", err)
	}
}

// Una transferencia lenta que sigue avanzando termina: cada lectura con datos
// reinicia el temporizador de inactividad.
func TestIdleTransportLetsASlowButProgressingBodyFinish(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for i := 0; i < 8; i++ {
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(25 * time.Millisecond)
		}
	}))
	defer server.Close()

	client := &http.Client{Transport: &idleTransport{base: server.Client().Transport, idle: 150 * time.Millisecond}}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || string(body) != "xxxxxxxx" {
		t.Fatalf("ReadAll = %q, %v; want los 8 bytes", body, err)
	}
}

func TestNewClientBoundsTheBodyByInactivity(t *testing.T) {
	client := NewClient()
	if client.Timeout != ceiling {
		t.Fatalf("Timeout = %v; want %v", client.Timeout, ceiling)
	}
	transport, ok := client.Transport.(*idleTransport)
	if !ok || transport.idle != idleTimeout {
		t.Fatalf("Transport = %#v; want idleTransport de %v", client.Transport, idleTimeout)
	}
	base, ok := transport.base.(*http.Transport)
	if !ok || base.ResponseHeaderTimeout != headerTimeout {
		t.Fatalf("base = %#v; want ResponseHeaderTimeout %v", transport.base, headerTimeout)
	}
}

func TestRefuseDowngrade(t *testing.T) {
	request := func(url string) *http.Request {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	secure, plain := request("https://a.test/x"), request("http://a.test/x")
	for _, tc := range []struct {
		name    string
		req     *http.Request
		via     []*http.Request
		refused bool
	}{
		{"https a https", secure, []*http.Request{secure}, false},
		{"http a https", secure, []*http.Request{plain}, false},
		{"http a http", plain, []*http.Request{plain}, false},
		{"https a http", plain, []*http.Request{secure}, true},
		{"demasiados saltos", secure, make([]*http.Request, maxRedirects), true},
	} {
		if err := RefuseDowngrade(tc.req, tc.via); (err != nil) != tc.refused {
			t.Errorf("%s: err = %v, se esperaba rechazo = %v", tc.name, err, tc.refused)
		}
	}
	if NewClient().CheckRedirect == nil {
		t.Error("NewClient debe aplicar RefuseDowngrade")
	}
}
