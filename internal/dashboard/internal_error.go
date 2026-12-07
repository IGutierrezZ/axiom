package dashboard

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/integrations"
)

// Un error interno del panel (cualquier respuesta 5xx que nace de un error de Go) no viaja en la
// respuesta: su texto suele llevar rutas del disco. Se registra completo en ui.log con una
// referencia corta y la respuesta lleva un código estable y el mensaje con esa referencia. La
// guarda TestNoErrorTextInServerErrorResponses impide devolver `.Error()` con un estado 5xx.
//
// La única excepción es el motivo de un *integrations.PortError en el 502 integration_failed
// (trackerFailureLead); la guarda TestOnlyTrackerFailureLeadReadsAPortError la acota a esa función.

// trackerFailureLead añade a lead el motivo que dio el servicio externo cuando err es, o envuelve, un
// *integrations.PortError: token caducado, permisos, proyecto incorrecto, lo que la persona necesita
// para corregirlo. Usa el Message del PortError, nunca el texto que lo envuelve, y lo vuelve a pasar
// por redact. Ese Message llega ya saneado (secretos rastreados redactados, una línea, 512 caracteres)
// y no lleva rutas locales: ningún plugin compilado toca el disco ni arranca procesos
// (TestCompiledPluginsDoNotTouchLocalFilesOrProcesses, en internal/integrations/builtin). Sin
// PortError, o con un motivo vacío, devuelve lead tal cual. El error completo sigue yendo a ui.log.
func trackerFailureLead(lead string, err error, redact func(string) string) string {
	var portErr *integrations.PortError
	if !errors.As(err, &portErr) {
		return lead
	}
	reason := strings.TrimSpace(redact(portErr.Message))
	if reason == "" {
		return lead
	}
	return lead + ": " + reason
}

// internalErrorMessageFormat es el mensaje de un error interno; %s es la referencia.
const internalErrorMessageFormat = "Error interno (ref. %s); detalle en ui.log"

// respondError responde un error de servicio con el estado indicado. Con un estado 5xx registra err
// en ui.log y responde `{"code", "error"}` con el mensaje saneado; por debajo de 500 (un estado que
// depende del error, como el de nameErrorStatus) conserva el `{"error": <texto>}` de siempre.
func (s *Server) respondError(w http.ResponseWriter, status int, code string, err error) {
	if status < http.StatusInternalServerError {
		s.respondJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	s.respondJSON(w, status, map[string]string{"code": code, "error": s.internalErrorMessage("", code, err)})
}

// respondActionFailure responde el 500 de una acción del ecosistema (sincronizar, restaurar un
// respaldo): el informe conserva su mensaje fijo, y el error y la salida de la orden van a ui.log.
func (s *Server) respondActionFailure(w http.ResponseWriter, code string, resp *EcosystemActionResponse, err error) {
	if resp == nil {
		s.respondError(w, http.StatusInternalServerError, code, err)
		return
	}
	cause := err
	if resp.Error != "" {
		cause = fmt.Errorf("%s: %w", resp.Error, err)
	}
	if len(resp.Output) > 0 {
		cause = fmt.Errorf("%w\nsalida:\n%s", cause, strings.Join(resp.Output, "\n"))
	}
	resp.Error = s.internalErrorMessage("", code, cause)
	resp.Output = nil
	s.respondJSON(w, http.StatusInternalServerError, resp)
}

// internalErrorMessage registra err en ui.log bajo una referencia nueva y devuelve el mensaje para
// la respuesta. lead es una frase fija y sin rutas que da contexto («no se pudo registrar la
// decisión»); vacía, el mensaje es solo el de error interno.
func (s *Server) internalErrorMessage(lead, code string, err error) string {
	ref := newErrorRef()
	s.logInternalError(ref, code, err)
	message := fmt.Sprintf(internalErrorMessageFormat, ref)
	if lead = strings.TrimRight(strings.TrimSpace(lead), "."); lead != "" {
		return lead + ". " + message
	}
	return message
}

// redactedError es la causa de un error interno con los secretos ya sustituidos: ui.log nunca
// recibe un secreto.
type redactedError string

func (e redactedError) Error() string { return string(e) }

// redactCause devuelve err con su texto pasado por redact.
func redactCause(err error, redact func(string) string) error {
	return redactedError(redact(err.Error()))
}

// newErrorRef devuelve una referencia de 8 caracteres hexadecimales.
func newErrorRef() string {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// logInternalError escribe una entrada por error: fecha, referencia, código y el error completo.
// Las líneas siguientes de un error de varias líneas van sangradas para que la entrada se lea
// entera. Un fallo al escribir no cambia la respuesta.
func (s *Server) logInternalError(ref, code string, err error) {
	text := "(sin detalle)"
	if err != nil {
		text = strings.ReplaceAll(strings.TrimRight(err.Error(), "\n"), "\n", "\n\t")
	}
	line := fmt.Sprintf("%s [panel] error interno ref=%s code=%s: %s\n",
		s.clock().UTC().Format(time.RFC3339), ref, code, text)
	s.errLogMu.Lock()
	defer s.errLogMu.Unlock()
	dest := s.errLog
	if dest == nil {
		dest = uiLogWriter{}
	}
	_, _ = io.WriteString(dest, line)
}

// uiLogWriter añade cada escritura a ui.log, abriéndolo y cerrándolo cada vez: con `axiom ui` en
// primer plano la salida de error es la terminal, no ui.log.
type uiLogWriter struct{}

func (uiLogWriter) Write(p []byte) (int, error) {
	f, _, err := OpenUILog()
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return f.Write(p)
}
