package dashboard

import (
	"net/http"
	"testing"
)

// authedWrap añade el Bearer del secreto de la prueba a toda petición que no traiga credencial,
// para las pruebas que recorren la cadena completa sin ser pruebas de la sesión.
func (s *Server) authedWrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			secret, err := s.secrets.get()
			if err != nil {
				panic(err)
			}
			r.Header.Set("Authorization", "Bearer "+secret)
		}
		next.ServeHTTP(w, r)
	})
}

// authedHandler es handler() con la credencial puesta.
func (s *Server) authedHandler() http.Handler {
	return s.authedWrap(s.handler())
}

// testSecret devuelve el secreto vigente del servidor de la prueba.
func testSecret(t *testing.T, s *Server) string {
	t.Helper()
	secret, err := s.secrets.get()
	if err != nil {
		t.Fatalf("secreto de sesión: %v", err)
	}
	return secret
}
