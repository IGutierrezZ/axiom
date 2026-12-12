package cli

import (
	"log"
	"os"
	"path/filepath"

	"github.com/IGutierrezZ/axiom/v4/internal/model"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// excludeRegeneratedWorkspaceFiles excluye de git lo que la instalación o el sync acaban de dejar
// en la raíz del proyecto root (H-159): de paths, las rutas que existen (las heredadas que solo se
// borran no cuentan). Con root vacío (ámbito global) o igual a HOME no hace nada. Como la exclusión
// del estado, un fallo solo se registra: no debe deshacer una instalación ya verificada.
func excludeRegeneratedWorkspaceFiles(homeDir, root string, paths []string) {
	if root == "" || filepath.Clean(root) == filepath.Clean(homeDir) {
		return
	}
	existing := make([]string, 0, len(paths))
	for _, path := range paths {
		if _, err := os.Lstat(path); err == nil {
			existing = append(existing, path)
		}
	}
	if err := state.EnsureRegeneratedIgnored(root, existing); err != nil {
		log.Printf("no se pudo excluir de git lo que Axiom regenera en %s: %v", root, err)
	}
}

// persistSyncStateAndExclusions persiste el estado del sync y, en un proyecto, excluye de git todo lo
// que el sync gestiona en la raíz, haya cambiado o no en esta ejecución: un sync sin cambios también
// deja las exclusiones al día.
func persistSyncStateAndExclusions(rt *syncRuntime, store state.Store, selection model.Selection, writer string, background model.OpenCodeBackgroundIntent, piBackground model.PiBackgroundIntent) error {
	if err := persistSyncManagedAssetStateWithBackground(store, selection, writer, background, piBackground); err != nil {
		return err
	}
	excludeRegeneratedWorkspaceFiles(store.Home(), store.Root(), rt.managedPaths)
	return nil
}

// persistInstallStateAndExclusions persiste el estado de la instalación y, en un proyecto, excluye
// de git lo que ha escrito en la raíz (las mismas rutas de las que hizo copia de seguridad).
func persistInstallStateAndExclusions(r *installRuntime, store state.Store, newState state.InstallState, agentIDs []string, flags InstallFlags, writer string) error {
	if err := persistInstallState(store, newState, agentIDs, flags, writer); err != nil {
		return err
	}
	if !store.IsProject() {
		return nil
	}
	targets, err := backupTargets(r.homeDir, r.workspaceDir, r.scope, r.selection, r.resolved)
	if err != nil {
		log.Printf("no se pudieron calcular las rutas que Axiom regenera en %s: %v", store.Root(), err)
		return nil
	}
	excludeRegeneratedWorkspaceFiles(store.Home(), store.Root(), targets)
	return nil
}
