package sdd

import (
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/IGutierrezZ/axiom/v4/internal/components/filemerge"
	"github.com/IGutierrezZ/axiom/v4/internal/components/skills"
	"github.com/IGutierrezZ/axiom/v4/internal/model"
)

const (
	skillFileName = "SKILL.md"
	// claudePhaseFileName es el nombre de las instrucciones de una fase SDD en Claude
	// Code. Allí una skill gana al comando homónimo de .claude/commands: con
	// skills/sdd-init/SKILL.md, /sdd-init ejecuta la skill, y si esta lleva
	// `user-invocable: false` lo rechaza. Sin SKILL.md la carpeta no es una skill y el
	// comando vuelve a ser el que se ejecuta (H-259). Los subagentes leen el fichero
	// por su ruta, así que no necesitan que esté registrado como skill.
	claudePhaseFileName = "PHASE.md"
)

// phaseSkillReference reconoce, en los textos embebidos, la ruta del SKILL.md de una
// fase SDD.
var phaseSkillReference = regexp.MustCompile(regexp.QuoteMeta(skillsDirPlaceholder) + `/(sdd-[a-z]+)/SKILL\.md`)

// PhaseSkillFileName es el fichero que contiene las instrucciones de una fase SDD
// (skills/sdd-*) en el agente indicado. Un agente vacío es una carpeta compartida.
func PhaseSkillFileName(agent model.AgentID) string {
	if agent == model.AgentClaudeCode {
		return claudePhaseFileName
	}
	return skillFileName
}

// InstalledSkillPath traduce la ruta de un fichero de skill embebido a la que se
// instala para el agente: solo cambia el SKILL.md de una fase SDD.
func InstalledSkillPath(path string, agent model.AgentID) string {
	dir, file := filepath.Split(path)
	if file != skillFileName || !skills.IsSDDSkill(model.SkillID(filepath.Base(dir))) {
		return path
	}
	return filepath.Join(dir, PhaseSkillFileName(agent))
}

// withInstalledPhasePaths añade a las rutas embebidas las que se instalan con otro
// nombre. Conserva las primeras porque injectPhaseSkills las retira.
func withInstalledPhasePaths(paths []string, agent model.AgentID) []string {
	all := append([]string(nil), paths...)
	for _, path := range paths {
		if installed := InstalledSkillPath(path, agent); installed != path {
			all = append(all, installed)
		}
	}
	return all
}

// injectPhaseSkills escribe las skills de SDD con el nombre de fichero del agente y,
// si es otro, retira el SKILL.md de una instalación anterior, que seguiría tapando el
// comando. Cada sync ya sobrescribía ese fichero entero, así que se retira sin comparar.
func injectPhaseSkills(skillDir, capability string, agent model.AgentID, writeFile func(string, []byte, fs.FileMode) (filemerge.WriteResult, error), removeFile func(string) (bool, error)) (InjectionResult, error) {
	written, err := skills.InjectDirectoryWithCapabilityWithWriter(skillDir, compatibilitySDDSkillIDs, capability, func(path string, content []byte, mode fs.FileMode) (filemerge.WriteResult, error) {
		return writeFile(InstalledSkillPath(path, agent), content, mode)
	})
	if err != nil {
		return InjectionResult{}, err
	}
	result := InjectionResult{Changed: written.Changed}
	for _, path := range written.Files {
		installed := InstalledSkillPath(path, agent)
		result.Files = append(result.Files, installed)
		if installed == path {
			continue
		}
		removed, err := removeFile(path)
		if err != nil {
			return InjectionResult{}, err
		}
		if removed {
			result.Changed = true
			result.Files = append(result.Files, path)
		}
	}
	return result, nil
}
