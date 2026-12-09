package cli

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
	"github.com/IGutierrezZ/axiom/v4/internal/sddstatus"
)

// RunSDDStatus is the CLI entry point for `axiom sdd-status [<change> | --change <change>]`.
func RunSDDStatus(args []string, stdout io.Writer) error {
	parsed, err := sddstatus.ParseCommandArgs(args)
	if err != nil {
		return err
	}

	status, err := sddstatus.Resolve(sddstatus.ResolveOptions{
		CWD:                 parsed.CWD,
		ChangeName:          parsed.ChangeName,
		IncludeInstructions: parsed.IncludeInstructions,
	})
	if err != nil {
		return fmt.Errorf("resolve sdd status: %w", err)
	}

	if parsed.JSON {
		if parsed.Contract == sddstatus.AxiomStatusContractV1 || parsed.Contract == sddstatus.AxiomStatusContractV2 {
			status.SchemaName = sddstatus.AxiomSchemaName
		}
		projected, projectionErr := sddstatus.ProjectStatusV2(status)
		if projectionErr != nil {
			return fmt.Errorf("project SDD status v2: %w", projectionErr)
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(projected)
	}

	_, err = fmt.Fprintln(stdout, sddstatus.RenderMarkdown(status))
	return err
}

// RunSDDContinue is the CLI entry point for `axiom sdd-continue [<change> | --change <change>]`.
func RunSDDContinue(args []string, stdout io.Writer) error {
	parsed, err := sddstatus.ParseCommandArgs(args)
	if err != nil {
		return err
	}

	status, err := sddstatus.Resolve(sddstatus.ResolveOptions{
		CWD:                 parsed.CWD,
		ChangeName:          parsed.ChangeName,
		IncludeInstructions: true,
	})
	if err != nil {
		return fmt.Errorf("resolve sdd status: %w", err)
	}
	// Guarda B (RF-CLI-05, D-11): con blocked(wrong_branch) no se prepara el marcador de instancia y se
	// muestra el bloqueo tal cual: la autoridad de edición no se evalúa con la rama equivocada, así que
	// la preparación sería un no-op, y la continuación que nombra el motivo no autoriza ninguna fase.
	if !sddstatus.BlockedByWrongBranch(status) {
		// Guarda A (RF-BRA-20): solo cuando se va a escribir el marcador de instancia.
		if sddstatus.ChangeInstanceMarkerPending(status) {
			if err := guardChangeWriter(*status.ChangeRoot, *status.ChangeName, "sdd continue", branch.ContextOrdinary); err != nil {
				return err
			}
		}
		if err := sddstatus.PrepareChangeInstanceConsent(status); err != nil {
			return fmt.Errorf("prepare sdd continuation consent: %w", err)
		}
		status, err = sddstatus.Resolve(sddstatus.ResolveOptions{
			CWD:                 parsed.CWD,
			ChangeName:          parsed.ChangeName,
			IncludeInstructions: true,
		})
		if err != nil {
			return fmt.Errorf("resolve prepared sdd continuation status: %w", err)
		}
	}

	if parsed.JSON {
		if parsed.Contract == sddstatus.AxiomStatusContractV1 || parsed.Contract == sddstatus.AxiomStatusContractV2 {
			status.SchemaName = sddstatus.AxiomSchemaName
		}
		projected, projectionErr := sddstatus.ProjectStatusV2(status)
		if projectionErr != nil {
			return fmt.Errorf("project SDD status v2: %w", projectionErr)
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(projected)
	}

	_, err = fmt.Fprintln(stdout, sddstatus.RenderDispatcherMarkdown(status))
	return err
}
