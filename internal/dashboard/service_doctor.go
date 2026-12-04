package dashboard

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/diagnostics"
	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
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
