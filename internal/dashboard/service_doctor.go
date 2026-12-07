package dashboard

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/diagnostics"
	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
)

// diagnose ejecuta el doctor real sobre el proyecto con raíz root.
func diagnose(root string) (*DoctorReport, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolver el directorio de usuario: %w", err)
	}
	checks, err := buildDoctorChecks(doctor.Options{Home: home, Root: root})
	if err != nil {
		return nil, err
	}
	result := (doctor.Runner{Checks: checks}).Run(context.Background())
	report := diagnostics.NewReport(result, root, time.Now())
	return &report, nil
}

// WriteDoctorBundle escribe en w el paquete de diagnóstico del proyecto abierto con
// diagnostics.WriteBundle, la misma función que `axiom doctor --bundle`. Usa el
// diagnóstico guardado, el mismo que muestra la pestaña, y no escribe en disco: ni
// siquiera crea la carpeta de ui.log.
func (s *Service) WriteDoctorBundle(w io.Writer) error {
	report, err := s.GetDoctorDiagnostics(false)
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolver el directorio de usuario: %w", err)
	}
	uiLog, _ := diagnostics.UILogPath()
	return diagnostics.WriteBundle(w, diagnostics.Bundle{
		Report:  *report,
		Version: s.binaryVersion(),
		Home:    home,
		Root:    s.getRootPath(),
		UILog:   uiLog,
		Now:     time.Now(),
	})
}
