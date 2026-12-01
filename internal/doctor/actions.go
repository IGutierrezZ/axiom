package doctor

// ActionID identifies a safe, closed-set command that a front end may run for a
// remedy. It is not free text: the front end can only ask for one of these ids.
type ActionID string

const (
	// ActionSkillCheck is the read-only equivalent of `axiom skill check`.
	ActionSkillCheck ActionID = "skill-check"
	// ActionSkillIndexRefresh is `axiom skill index refresh`: it rewrites a
	// derived index.
	ActionSkillIndexRefresh ActionID = "skill-index-refresh"
	// ActionSync is `axiom sync --scope workspace`.
	ActionSync ActionID = "sync"
)

// Action is one executable response offered for a remedy.
type Action struct {
	ID   ActionID   `json:"id"`
	Mode ActionMode `json:"mode"`
}

// NeedsConfirmation reports whether the action must be confirmed by a person
// before it runs.
func (a Action) NeedsConfirmation() bool { return a.Mode != ActionAutomatic }

// remedyActions is the allowlist: the actions each remedy offers. A remedy that
// is not listed stays manual and has no button.
var remedyActions = map[RemedyID][]Action{
	RemedySync: {{ID: ActionSync, Mode: ActionConfirmation}},
	RemedyFixSkills: {
		{ID: ActionSkillCheck, Mode: ActionAutomatic},
		{ID: ActionSkillIndexRefresh, Mode: ActionConfirmation},
	},
}

// ActionsFor returns the executable actions of a remedy, or nil when it is
// manual-only.
func ActionsFor(id RemedyID) []Action {
	return append([]Action(nil), remedyActions[id]...)
}

// LookupAction returns the allowlisted action with that id, if any.
func LookupAction(id string) (Action, bool) {
	for _, list := range remedyActions {
		for _, a := range list {
			if string(a.ID) == id {
				return a, true
			}
		}
	}
	return Action{}, false
}
