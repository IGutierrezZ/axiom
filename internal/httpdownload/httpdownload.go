// Package httpdownload reúne lo que hace tolerante una descarga de un artefacto
// publicado (una release de Axiom, el binario fijado de Engram) a una red lenta o
// inestable: un tiempo máximo de inactividad del cuerpo en lugar de un tiempo
// total y un reintento acotado de los fallos pasajeros. No decide nada sobre la
// integridad: la huella SHA-256 y la firma minisign se comprueban después de la
// descarga, fuera de este paquete, y su fallo nunca se reintenta.
package httpdownload

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"runtime"
	"sync"
	"syscall"
	"time"
)

const (
	// idleTimeout es lo más que puede pasar el cuerpo de una respuesta sin
	// recibir un byte antes de cancelar el intento.
	idleTimeout = 60 * time.Second
	// ceiling es el tope de una petición completa: una transferencia lenta que
	// sigue avanzando termina; solo una que no avanza se corta antes.
	ceiling = 30 * time.Minute
	// headerTimeout acota la espera de las cabeceras de la respuesta.
	headerTimeout = 30 * time.Second
)

// errIdle indica un cuerpo que no recibió nada durante el tiempo de inactividad.
// Es un tiempo agotado y, por tanto, pasajero.
var errIdle = errors.New("descarga detenida: no se recibieron datos durante el tiempo máximo de inactividad")

// NewClient devuelve el cliente HTTP de las descargas de artefactos: los tiempos
// de conexión y TLS del transporte por defecto, 30 s para las cabeceras, 60 s de
// inactividad como máximo en el cuerpo y un tope de 30 minutos por petición. No
// sigue redirecciones de HTTPS a HTTP.
func NewClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = headerTimeout
	return &http.Client{
		Timeout:       ceiling,
		Transport:     &idleTransport{base: transport, idle: idleTimeout},
		CheckRedirect: RefuseDowngrade,
	}
}

// maxRedirects es el tope de saltos que aplica net/http por defecto.
const maxRedirects = 10

// RefuseDowngrade es la política de redirecciones (http.Client.CheckRedirect) de las
// peticiones que pueden llevar un token: rechaza pasar de HTTPS a HTTP, porque net/http
// reenvía la cabecera Authorization si el host no cambia.
func RefuseDowngrade(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("más de %d redirecciones", maxRedirects)
	}
	if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return fmt.Errorf("redirección de HTTPS a %s rechazada", req.URL.Scheme)
	}
	return nil
}

// StatusError es una respuesta distinta de 200. Solo 5xx y 429 son pasajeros.
// Su texto es el que ya daban las descargas («HTTP <código>»).
type StatusError struct{ Code int }

func (e *StatusError) Error() string { return fmt.Sprintf("HTTP %d", e.Code) }

// Retry repite una descarga ante fallos pasajeros. El valor cero no sirve: se
// parte de DefaultRetry. Es un tipo con campos para que las pruebas acorten la
// espera.
type Retry struct {
	// Attempts es el número total de intentos.
	Attempts int
	// Backoff es la espera base: el intento n espera Backoff·2^(n-2) más hasta
	// Backoff/2 de variación aleatoria.
	Backoff time.Duration
}

// DefaultRetry es la política de producción: hasta 3 intentos.
var DefaultRetry = Retry{Attempts: 3, Backoff: time.Second}

// Do ejecuta attempt y lo repite mientras falle por una causa pasajera: conexión
// reiniciada, abortada o rechazada, tiempo agotado (también un cuerpo parado),
// cuerpo truncado, DNS temporal, HTTP 5xx o 429. Cualquier otro error, y la
// cancelación de ctx, terminan al momento. attempt debe poder repetirse: no deja
// nada a medias cuando falla.
func (r Retry) Do(ctx context.Context, attempt func(context.Context) error) error {
	var err error
	for n := 0; n < r.Attempts; n++ {
		if n > 0 {
			delay := r.Backoff << (n - 1)
			if half := int64(r.Backoff / 2); half > 0 {
				delay += time.Duration(rand.Int64N(half))
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return errors.Join(err, ctx.Err())
			case <-timer.C:
			}
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return errors.Join(err, ctxErr)
		}
		err = attempt(ctx)
		if err == nil || ctx.Err() != nil || !transient(err) {
			return err
		}
	}
	return err
}

// Códigos de Winsock que syscall no traduce a ECONNRESET y similares.
const (
	wsaECONNABORTED syscall.Errno = 10053
	wsaECONNRESET   syscall.Errno = 10054
	wsaETIMEDOUT    syscall.Errno = 10060
	wsaECONNREFUSED syscall.Errno = 10061
)

// transient dice si err es un fallo de red que merece otro intento.
func transient(err error) bool {
	if errors.Is(err, errIdle) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	if errors.Is(err, context.Canceled) {
		return false // La cancelación del llamante es final.
	}
	if errors.Is(err, context.DeadlineExceeded) {
		// Tiempos del transporte (conexión, TLS, cabeceras) o el tope de la
		// petición; el plazo del propio llamante lo atrapa ctx.Err() en Do.
		return true
	}
	var status *StatusError
	if errors.As(err, &status) {
		return status.Code >= 500 || status.Code == http.StatusTooManyRequests
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return dns.IsTemporary || dns.IsTimeout
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ECONNRESET, syscall.ECONNREFUSED, syscall.ECONNABORTED, syscall.ETIMEDOUT:
			return true
		}
		if runtime.GOOS == "windows" {
			switch errno {
			case wsaECONNABORTED, wsaECONNRESET, wsaETIMEDOUT, wsaECONNREFUSED:
				return true
			}
		}
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}

// idleTransport cancela la petición cuyo cuerpo deja de recibir bytes durante
// idle. Cada lectura que trae datos reinicia el temporizador.
type idleTransport struct {
	base http.RoundTripper
	idle time.Duration
}

func (t *idleTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, cancel := context.WithCancel(req.Context())
	response, err := t.base.RoundTrip(req.WithContext(ctx))
	if err != nil {
		cancel()
		return nil, err
	}
	response.Body = newIdleBody(response.Body, t.idle, cancel)
	return response, nil
}

// CloseIdleConnections reenvía al transporte base para que http.Client siga
// liberando las conexiones del pool.
func (t *idleTransport) CloseIdleConnections() {
	if closer, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

type idleBody struct {
	body    io.ReadCloser
	idle    time.Duration
	cancel  context.CancelFunc
	timer   *time.Timer
	mu      sync.Mutex
	expired bool
}

// newIdleBody envuelve body con el tiempo máximo de inactividad: si ninguna
// lectura trae datos durante idle, cancel aborta la petición y la lectura
// pendiente falla con errIdle. Close detiene el temporizador y libera cancel.
func newIdleBody(body io.ReadCloser, idle time.Duration, cancel context.CancelFunc) io.ReadCloser {
	reader := &idleBody{body: body, idle: idle, cancel: cancel}
	reader.timer = time.AfterFunc(idle, func() {
		reader.mu.Lock()
		reader.expired = true
		reader.mu.Unlock()
		cancel()
	})
	return reader
}

func (r *idleBody) Read(p []byte) (int, error) {
	n, err := r.body.Read(p)
	r.mu.Lock()
	expired := r.expired
	r.mu.Unlock()
	if expired {
		return n, errors.Join(errIdle, err)
	}
	if n > 0 {
		r.timer.Reset(r.idle)
	}
	return n, err
}

func (r *idleBody) Close() error {
	r.timer.Stop()
	err := r.body.Close()
	r.cancel()
	return err
}
