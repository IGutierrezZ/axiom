package dashboard

import (
	"context"
	"fmt"
	"os"
	"time"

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

	report := &DoctorReport{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Project:   root,
		Healthy:   !result.Failed(),
		Checks:    make([]DoctorCheck, 0, len(result.Checks)),
	}
	for _, c := range result.Checks {
		check := DoctorCheck{
			Name:     string(c.Name),
			Category: string(c.Scope),
			Status:   doctorStatusView(c.Status),
			Details:  c.Detail,
		}
		if c.Remedy != nil {
			check.Recommendation = c.Remedy.Description
			check.RemedyID = string(c.Remedy.ID)
			check.Actions = doctorActionsView(c.Remedy.ID)
		}
		report.Checks = append(report.Checks, check)
	}
	return report, nil
}
