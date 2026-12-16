package cli

import (
	"errors"
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/components/communitytool"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

type codeGraphGuidanceSyncStep struct {
	id           string
	homeDir      string
	runner       communitytool.Runner
	changedFiles *[]string
	// notes recibe los avisos no fatales (un agente que sigue sin el servidor
	// de CodeGraph) que el informe de sync muestra como WARNING.
	notes  *[]string
	before map[string]syncFileSnapshot
	// guidanceBeforeSync records whether CodeGraph guidance existed before the
	// sync pipeline ran: persona may replace whole prompt files earlier in the
	// same sync, so detecting it at Run time would miss it and drop it.
	guidanceBeforeSync bool
}

func (s *codeGraphGuidanceSyncStep) ID() string {
	return s.id
}

func (s *codeGraphGuidanceSyncStep) Run() (runErr error) {
	before, err := snapshotSyncFiles(communitytool.CodeGraphManagedPaths(s.homeDir))
	if err != nil {
		return err
	}
	s.before = before
	defer func() {
		if runErr != nil {
			runErr = errors.Join(runErr, restoreSyncFiles(s.before))
		}
	}()

	status := communitytool.DetectStatus(model.CommunityToolCodeGraph, s.homeDir, communitytool.DetectorFunc(cmdLookPath))
	if status.CLI == communitytool.AvailabilityAvailable && communitytool.NeedsOpenCodeCodeGraphReconcile(s.homeDir) {
		reconciled, err := communitytool.ReconcileOpenCodeCodeGraph(s.homeDir, s.runner)
		if err != nil {
			return fmt.Errorf("sync OpenCode CodeGraph wiring: %w", err)
		}
		s.addChanged(reconciled)
	}
	// Los agentes con destino nativo que aún no tienen el servidor (detectados
	// después de instalar CodeGraph, o destino nuevo de esta versión) se
	// registran aquí; antes solo lo hacía `axiom install`.
	if status.CLI == communitytool.AvailabilityAvailable {
		native, err := communitytool.ReconcileNativeCodeGraphTargets(s.homeDir, s.runner)
		if err != nil {
			return fmt.Errorf("sync CodeGraph agent wiring: %w", err)
		}
		s.addChanged(native.GuidanceInjectionResult)
		if s.notes != nil {
			*s.notes = append(*s.notes, native.Notes...)
		}
	}

	res, configured, err := communitytool.RefreshCodeGraphGuidanceIfConfigured(s.homeDir, communitytool.DetectorFunc(cmdLookPath))
	if err == nil && !configured && s.guidanceBeforeSync && status.CLI == communitytool.AvailabilityAvailable {
		res, err = communitytool.InjectCodeGraphGuidance(s.homeDir)
		configured = true
	}
	if err != nil {
		return fmt.Errorf("sync CodeGraph guidance: %w", err)
	}
	if !configured {
		res, err = communitytool.CleanLegacyCodeGraphGuidance(s.homeDir)
		if err != nil {
			return fmt.Errorf("sync legacy CodeGraph guidance cleanup: %w", err)
		}
	}
	s.addChanged(res)
	return nil
}

func (s *codeGraphGuidanceSyncStep) addChanged(result communitytool.GuidanceInjectionResult) {
	if s.changedFiles != nil && result.Changed {
		*s.changedFiles = append(*s.changedFiles, result.Files...)
	}
}

func (s *codeGraphGuidanceSyncStep) Rollback() error {
	return restoreSyncFiles(s.before)
}
