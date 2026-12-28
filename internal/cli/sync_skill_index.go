package cli

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/skillregistry"
)

// PostSyncSkillRegenerator es el gancho invocado tras un sync exitoso para refrescar el índice de skills.
// Un motivo distinto de skillregistry.SkipNone indica que el índice se omitió y el resultado está vacío.
var PostSyncSkillRegenerator func(workspaceDir, homeDir string) (skillregistry.Result, skillregistry.SkipReason, error) = defaultPostSyncSkillRegenerator

func defaultPostSyncSkillRegenerator(workspaceDir, homeDir string) (skillregistry.Result, skillregistry.SkipReason, error) {
	if reason := skillregistry.RefreshSkip(workspaceDir, homeDir); reason != skillregistry.SkipNone {
		return skillregistry.Result{}, reason, nil
	}
	res, err := skillregistry.Regenerate(workspaceDir, homeDir, skillregistry.RegenerateOptions{
		Force: false,
	})
	return res, skillregistry.SkipNone, err
}

// refreshSkillIndex runs the post-sync hook and records its outcome. A failure is
// a warning: it never fails a sync that already applied.
func (r *SyncResult) refreshSkillIndex(workspaceDir, homeDir string) {
	if PostSyncSkillRegenerator == nil {
		return
	}
	index, skipped, err := PostSyncSkillRegenerator(workspaceDir, homeDir)
	if err != nil {
		r.SkillRegistryError = err.Error()
		return
	}
	r.SkillRegistryRefreshed = index.Regenerated
	r.SkillsIndexed = index.SkillCount
	r.SkillRegistryPath = index.Registry
	r.SkillRegistrySkipped = skipped
}

// skillIndexLine is the line of the sync report about the skill index, or "" when
// the refresh did not run (H-266).
func (r SyncResult) skillIndexLine() string {
	switch {
	case r.SkillRegistryRefreshed:
		return fmt.Sprintf("Skills indexed: %d in %s\n", r.SkillsIndexed, r.SkillRegistryPath)
	case r.SkillRegistryError != "":
		return fmt.Sprintf("WARNING: %s\n", skillIndexRefreshWarning(r.SkillRegistryError))
	case r.SkillRegistrySkipped != skillregistry.SkipNone:
		return fmt.Sprintf("Skill index skipped (%s)\n", r.SkillRegistrySkipped)
	case r.SkillRegistryPath != "":
		return fmt.Sprintf("Skill index unchanged: %s\n", r.SkillRegistryPath)
	}
	return ""
}

func skillIndexRefreshWarning(detail string) string {
	return "skill index refresh: " + detail
}
