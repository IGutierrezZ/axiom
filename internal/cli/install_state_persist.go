package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// persistInstallState escribe el estado de instalación tras una instalación
// correcta: fusiona con el estado previo y sella la versión del binario y el
// digest de los recursos gestionados.
func persistInstallState(store state.Store, newState state.InstallState, agentIDs []string, flags InstallFlags, writer string) error {
	return withStateStoreLock(store, func() error {
		// La fusión parte del estado previo (en un proyecto nuevo, la semilla global),
		// que conserva la versión de quien lo escribió; la del binario que acaba de
		// instalar se sella después, como el digest (H-10).
		installedVersion := newState.InstalledBinaryVersion
		if len(flags.Agents) > 0 {
			merged, mergeErr := mergeExplicitAgentInstallState(store, newState, agentIDs, flags)
			if mergeErr != nil {
				return fmt.Errorf("merge explicit agent install state: %w", mergeErr)
			}
			newState = merged
		} else {
			existing, err := store.Read()
			if errors.Is(err, os.ErrNotExist) {
				existing = state.InstallState{}
			} else if err != nil {
				return err
			}
			newState = mergeFullInstallState(existing, newState)
		}
		if installedVersion != "" {
			newState.InstalledBinaryVersion = installedVersion
		}
		newState.ManagedAssetDigest = writer
		return store.WriteReconciled(newState)
	})
}
