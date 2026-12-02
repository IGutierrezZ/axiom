package dashboard

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/IGutierrezZ/axiom/v3/internal/app"
	"github.com/IGutierrezZ/axiom/v3/internal/cli"
	"github.com/IGutierrezZ/axiom/v3/internal/doctor"
)

// doctorActionOutputLimit acota la salida que viaja al navegador (64 KB).
const doctorActionOutputLimit = 64 << 10

// ErrUnknownDoctorAction se devuelve cuando la acción pedida no está en la lista
// cerrada del servidor.
var ErrUnknownDoctorAction = errors.New("acción de remedio desconocida")

// ErrDoctorActionBusy se devuelve cuando otra operación del ecosistema está en curso.
var ErrDoctorActionBusy = errors.New("hay otra operación del ecosistema en curso")

// Seams de paquete: los tests observan la invocación sin escribir en el proyecto.
var (
	runSkillCheckFn   = cli.RunSkillCheck
	runSkillIndexFn   = app.RunSkillIndex
	doctorActionLabel = map[doctor.ActionID]string{
		doctor.ActionSkillCheck:        "Ejecutar axiom skill check",
		doctor.ActionSkillIndexRefresh: "Regenerar índice de skills",
		doctor.ActionSync:              "Ejecutar axiom sync",
	}
)

// doctorActionsView traduce las acciones del remedio al contrato de la interfaz.
func doctorActionsView(id doctor.RemedyID) []DoctorAction {
	var out []DoctorAction
	for _, a := range doctor.ActionsFor(id) {
		out = append(out, DoctorAction{ID: string(a.ID), Label: doctorActionLabel[a.ID], Mode: string(a.Mode), NeedsConfirmation: a.NeedsConfirmation()})
	}
	return out
}

// RunDoctorAction ejecuta en proceso una acción de remedio de la lista cerrada
// (doctor.LookupAction) sobre el proyecto abierto: nunca lanza un subproceso ni
// acepta argumentos libres. Se serializa con el resto de operaciones de
// ecosistema (opMu) y con la actualización en curso.
func (s *Service) RunDoctorAction(id string) (*EcosystemActionResponse, error) {
	action, ok := doctor.LookupAction(strings.TrimSpace(id))
	if !ok {
		return nil, ErrUnknownDoctorAction
	}
	if !s.opMu.TryLock() {
		return nil, ErrDoctorActionBusy
	}
	defer s.opMu.Unlock()
	if s.update.snapshot().Running {
		return nil, ErrDoctorActionBusy
	}
	// El remedio cambia lo que el Doctor comprueba: su diagnóstico guardado deja de valer.
	defer s.doctorCache.clear()
	root := s.getRootPath()
	name := string(action.ID)

	var out, errOut bytes.Buffer
	var okRun bool
	switch action.ID {
	case doctor.ActionSkillCheck:
		// Los avisos no cambian el código de salida; solo los errores.
		okRun = runSkillCheckFn([]string{"--path", root}, &out, &errOut) == 0
	case doctor.ActionSkillIndexRefresh:
		okRun = runSkillIndexFn([]string{"refresh", "--cwd", root}, &out, &errOut) == 0
	case doctor.ActionSync:
		resp, err := s.runSyncLocked("workspace")
		if resp == nil {
			return nil, err
		}
		resp.Action = name
		resp.Output = limitOutputLines(resp.Output)
		return resp, nil
	default:
		return nil, ErrUnknownDoctorAction
	}

	text := strings.TrimSpace(out.String())
	if e := strings.TrimSpace(errOut.String()); e != "" {
		text = strings.TrimSpace(text + "\n" + e)
	}
	resp := &EcosystemActionResponse{Success: okRun, Action: name, Output: limitOutputLines(splitLines(text))}
	if okRun {
		resp.Message = "Acción completada"
	} else {
		resp.Message = "La acción terminó con errores"
		resp.Error = fmt.Sprintf("%s terminó con errores; revisa la salida", name)
	}
	return resp, nil
}

func splitLines(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

// limitOutputLines recorta la salida a doctorActionOutputLimit bytes (en límite de
// carácter) y añade un aviso cuando recorta.
func limitOutputLines(lines []string) []string {
	var total int
	for i, l := range lines {
		if total+len(l)+1 > doctorActionOutputLimit {
			room := doctorActionOutputLimit - total
			kept := lines[:i:i]
			if room > 1 {
				cut := l[:room-1]
				for len(cut) > 0 && !utf8.ValidString(cut) {
					cut = cut[:len(cut)-1]
				}
				kept = append(kept, cut)
			}
			return append(kept, fmt.Sprintf("[salida recortada: supera %d KB]", doctorActionOutputLimit>>10))
		}
		total += len(l) + 1
	}
	return lines
}
