package changestart

// Tipos del alta desde un work item que la pasarela de la CLI devuelve al panel: la aplicabilidad,
// el resultado de cada fase y el rechazo tipado. Fields de un rechazo lleva solo datos de confianza
// (motivo, tipo, etiqueta, cambio y carril), nunca texto del work item.

// WorkItemApplicability dice si el alta desde un work item aplica y, si no, por qué.
type WorkItemApplicability struct {
	Applicable bool
	Plugin     string // id del plugin que aporta el puerto de work items
	RefAlias   string
	Reason     string // por qué no aplica, en castellano
}

// WorkItemStartOutcome es el resultado de la fase 1.
type WorkItemStartOutcome struct {
	Change, ExternalRef string
	Status              string // staged | already_staged | already_adopted
	Warnings            []string
}

// WorkItemStagedOutcome es el staging pendiente de un cambio (reintento sin repetir la fase 1).
type WorkItemStagedOutcome struct {
	Change, ExternalRef string
}

// WorkItemAdoptOutcome es el resultado de la fase 2.
type WorkItemAdoptOutcome struct {
	Change, Status string // adopted | already_adopted
	Warnings       []string
}

// WorkItemDiscardOutcome es el resultado del descarte del staging.
type WorkItemDiscardOutcome struct {
	Change, Status string // discarded | nothing_to_discard
	Warnings       []string
}

// WorkItemRefusal es un rechazo tipado de las fases del alta desde un work item. Fields lleva solo
// datos de confianza (motivo, tipo, etiqueta, cambio y carril).
type WorkItemRefusal struct {
	Code, Message, Continuation string
	Fields                      map[string]string
}

func (r *WorkItemRefusal) Error() string { return r.Message }
