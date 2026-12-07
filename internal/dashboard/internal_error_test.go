package dashboard

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/settings"
)

// internalRefPattern extrae la referencia del mensaje de error interno.
var internalRefPattern = regexp.MustCompile(`^(?:.*\. )?Error interno \(ref\. ([0-9a-f]{8})\); detalle en ui\.log$`)

// internalRef devuelve la referencia de un mensaje de error interno, o falla si el mensaje no lo es.
func internalRef(t *testing.T, message string) string {
	t.Helper()
	m := internalRefPattern.FindStringSubmatch(message)
	if m == nil {
		t.Fatalf("el mensaje no es de error interno: %q", message)
	}
	return m[1]
}

// uiLogEntry devuelve la entrada de ui.log con la referencia indicada (ui.log del HOME aislado de
// las pruebas), o falla si no está.
func uiLogEntry(t *testing.T, ref string) string {
	t.Helper()
	data, err := os.ReadFile(UILogPath())
	if err != nil {
		t.Fatalf("no se pudo leer ui.log: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "ref="+ref+" ") {
			return line
		}
	}
	t.Fatalf("ui.log no tiene la referencia %s:\n%s", ref, data)
	return ""
}

// diskError es un error de disco con una ruta, como los que devuelve os.
func diskError() error {
	return &fs.PathError{Op: "open", Path: "/home/persona/proyecto/secreto/axiom.yaml", Err: fs.ErrPermission}
}

// Un error de disco en un 5xx no devuelve la ruta y sí la referencia, y ui.log recibe el error
// completo con esa misma referencia.
func TestRespondErrorHidesTheDiskPathAndLogsItUnderTheReference(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	s := NewServer(NewService(t.TempDir()))
	s.errLog = &log

	rr := httptest.NewRecorder()
	s.respondError(rr, http.StatusInternalServerError, "workspace_unreadable", diskError())

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("estado = %d", rr.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if body["code"] != "workspace_unreadable" {
		t.Errorf("code = %q", body["code"])
	}
	if strings.Contains(rr.Body.String(), "/home/persona") || strings.Contains(rr.Body.String(), "permission") {
		t.Errorf("la respuesta lleva el texto del error: %s", rr.Body.String())
	}
	ref := internalRef(t, body["error"])
	entry := log.String()
	for _, want := range []string{"ref=" + ref, "code=workspace_unreadable", "open /home/persona/proyecto/secreto/axiom.yaml", "permission denied"} {
		if !strings.Contains(entry, want) {
			t.Errorf("el registro no contiene %q:\n%s", want, entry)
		}
	}
}

// Por debajo de 500 respondError conserva el texto del error, como los 400 de validación.
func TestRespondErrorKeepsTheTextBelowFiveHundred(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	s := NewServer(NewService(t.TempDir()))
	s.errLog = &log

	rr := httptest.NewRecorder()
	s.respondError(rr, http.StatusBadRequest, "cumulative_migration_failed", errors.New("nombre no válido"))

	if rr.Code != http.StatusBadRequest || !strings.Contains(rr.Body.String(), `"error":"nombre no válido"`) {
		t.Errorf("respuesta = %d %s", rr.Code, rr.Body.String())
	}
	if log.Len() != 0 {
		t.Errorf("un 400 no se registra: %s", log.String())
	}
}

// Sin destino sustituido, el error se añade a ui.log.
func TestInternalErrorMessageAppendsToUILog(t *testing.T) {
	t.Parallel()
	s := NewServer(NewService(t.TempDir()))

	message := s.internalErrorMessage("no se pudo registrar la decisión", "gate_record_failed", diskError())

	if !strings.HasPrefix(message, "no se pudo registrar la decisión. Error interno (ref. ") {
		t.Errorf("mensaje = %q", message)
	}
	entry := uiLogEntry(t, internalRef(t, message))
	if !strings.Contains(entry, "code=gate_record_failed") || !strings.Contains(entry, "/home/persona/proyecto/secreto/axiom.yaml") {
		t.Errorf("entrada = %q", entry)
	}
}

// `write_failed` conserva su mensaje (si el reemplazo llegó a producirse) sin la causa de E/S, que
// queda en ui.log.
func TestSettingsWriteFailedKeepsTheOutcomeAndHidesTheCause(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	s := NewServer(NewService(t.TempDir()))
	s.errLog = &log
	err := &settings.Error{Code: settings.CodeWriteFailed, Message: "no se pudo escribir axiom.yaml; axiom.yaml conserva su contenido anterior", Cause: diskError()}

	rr := httptest.NewRecorder()
	s.respondSettingsError(rr, err)

	var body settingsErrorBody
	if jerr := json.Unmarshal(rr.Body.Bytes(), &body); jerr != nil {
		t.Fatalf("JSON inválido: %v", jerr)
	}
	if rr.Code != http.StatusInternalServerError || body.Code != "write_failed" {
		t.Fatalf("respuesta = %d %s", rr.Code, rr.Body.String())
	}
	if !strings.HasPrefix(body.Error, "no se pudo escribir axiom.yaml; axiom.yaml conserva su contenido anterior. Error interno (ref. ") {
		t.Errorf("error = %q", body.Error)
	}
	if strings.Contains(rr.Body.String(), "/home/persona") {
		t.Errorf("la respuesta lleva la ruta: %s", rr.Body.String())
	}
	if !strings.Contains(log.String(), "ref="+internalRef(t, body.Error)) || !strings.Contains(log.String(), "/home/persona/proyecto/secreto/axiom.yaml") {
		t.Errorf("registro = %s", log.String())
	}
}
