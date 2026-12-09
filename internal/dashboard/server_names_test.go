package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPanelName(t *testing.T) {
	s := &Server{}

	rec := httptest.NewRecorder()
	got, ok := s.panelName(rec, "  inc-01 ", "falta")
	if !ok || got != "inc-01" || rec.Code != http.StatusOK {
		t.Fatalf("panelName válido = %q, %v (status %d)", got, ok, rec.Code)
	}

	cases := []struct{ raw, wantError string }{
		{"", "falta"},
		{"   ", "falta"},
		{"../x", ""},
		{`a\b`, ""},
		{"con", ""},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		got, ok := s.panelName(rec, c.raw, "falta")
		if ok || got != "" || rec.Code != http.StatusBadRequest {
			t.Errorf("panelName(%q) = %q, %v (status %d); quería rechazo 400", c.raw, got, ok, rec.Code)
			continue
		}
		var body map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["error"] == "" {
			t.Errorf("panelName(%q): cuerpo %q sin campo error", c.raw, rec.Body.String())
		}
		if c.wantError != "" && body["error"] != c.wantError {
			t.Errorf("panelName(%q): error %q; quería %q", c.raw, body["error"], c.wantError)
		}
	}
}
