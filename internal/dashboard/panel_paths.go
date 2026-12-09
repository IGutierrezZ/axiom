package dashboard

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/pathsafe"
)

// panelDir convierte en absoluta una ruta de carpeta que elige la persona en el panel (proyecto,
// carpeta del explorador) y la valida con pathsafe.LocalPath. Admite la unidad de Windows sin barra
// ("C:") que envía el explorador. Con missing no vacío, una ruta vacía es ese error; si no, una ruta
// vacía es la carpeta de trabajo, como filepath.Abs. Quien la llama usa el valor devuelto, que
// CodeQL trata como saneado, nunca el de la petición.
func panelDir(raw, missing string) (string, error) {
	p := strings.TrimSpace(raw)
	if p == "" && missing != "" {
		return "", errors.New(missing)
	}
	if len(p) == 2 && p[1] == ':' {
		p += `\`
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return pathsafe.LocalPath(abs)
}

// ensureHubManager abre el registro del hub si el servicio arrancó sin él.
func (s *Service) ensureHubManager() error {
	if s.hubManager != nil {
		return nil
	}
	mgr, err := hub.NewManager("")
	if err != nil {
		return err
	}
	s.hubManager = mgr
	return nil
}
