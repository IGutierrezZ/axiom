package model

import (
	"fmt"
	"strings"
)

// KiroPhaseNames devuelve las fases que admiten asignación de modelo en Kiro, en el
// orden del flujo SDD: las mismas que Copilot, porque Kiro tiene un agente por fase
// SDD y de Judgment Day (assets/kiro/agents) y ninguno genérico ni para la sesión
// principal.
func KiroPhaseNames() []string {
	return CopilotPhaseNames()
}

// KiroPhaseAssignmentProblems devuelve una frase por cada violación en las
// asignaciones de Kiro (fase → identificador de modelo): fase desconocida, modelo
// vacío o con caracteres de control, que inyectarían claves en el front matter. El
// identificador no se compara con una lista: los modelos los resuelve el servicio de
// Kiro de cada persona.
func KiroPhaseAssignmentProblems(assignments map[string]string) []string {
	copilot := make(map[string]CopilotPhaseAssignment, len(assignments))
	for phase, id := range assignments {
		copilot[phase] = CopilotPhaseAssignment{Model: id}
	}
	return CopilotPhaseAssignmentProblems(copilot)
}

// ValidateKiroPhaseAssignments es KiroPhaseAssignmentProblems como un único error.
func ValidateKiroPhaseAssignments(assignments map[string]string) error {
	if problems := KiroPhaseAssignmentProblems(assignments); len(problems) > 0 {
		return fmt.Errorf("asignaciones de Kiro no válidas: %s", strings.Join(problems, "; "))
	}
	return nil
}
