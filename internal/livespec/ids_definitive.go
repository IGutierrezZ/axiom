package livespec

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/reqid"
)

// checkDefinitiveAdded comprueba los ADDED pendientes con identificador definitivo y sin
// entrada en la traza: no existen en el registro ni se repiten en el propio cambio (A2,
// RF-OLS-04). Los que la traza ya conoce los trata la reintegración (D5). Se compara por
// identidad (serie y número), no por cadena: con un patrón de ancho libre (`<m>`), `RF-1` y
// `RF-001` son el mismo identificador.
func checkDefinitiveAdded(in IDPlanInput, items []classified) error {
	reg, p := in.Registry, in.Pattern
	type tracedKey struct {
		capability string
		key        identityKey
	}
	traced := map[tracedKey]bool{}
	for _, e := range in.Trace.Assignments {
		if k, ok := reg.keyOf(e.Definitive); ok {
			traced[tracedKey{e.Capability, k}] = true
		}
	}
	taken := map[identityKey]bool{}
	for _, item := range items {
		for _, r := range item.pending.Added {
			if _, prov := reqid.ProvisionalInTitle(r.Name); !prov {
				if k, ok := reg.keyOf(p.InTitle(r.Name)); ok {
					taken[k] = true
				}
			}
		}
	}
	firstSeen := map[identityKey]string{}
	for _, item := range items {
		for _, r := range item.pending.Added {
			if _, prov := reqid.ProvisionalInTitle(r.Name); prov {
				continue
			}
			id := p.InTitle(r.Name)
			k, ok := reg.keyOf(id)
			if !ok || traced[tracedKey{item.cap.Name, k}] {
				continue
			}
			if found := reg.LookupIdentity(id); len(found) > 0 {
				return &CollisionError{ID: id, Where: found[0].Where(), NextFree: nextFree(reg, id, taken)}
			}
			// Un identificador del legado solo se reutiliza para adoptar su requisito: el cuerpo lo
			// declara con una línea `Origen:` (H-76, RF-RID-18).
			if reg.isLegacy(id) && len(adoption.ParseOrigins(r.Body)) == 0 {
				return &CollisionError{ID: id, Where: "el legado aún no adoptado (`sdd.legacy_sources`)", NextFree: nextFree(reg, id, taken), Legacy: true}
			}
			if other, dup := firstSeen[k]; dup {
				return &CollisionError{
					ID:       id,
					Where:    fmt.Sprintf("el propio cambio o documento, en las capacidades %s y %s", other, item.cap.Name),
					NextFree: nextFree(reg, id, taken),
				}
			}
			firstSeen[k] = item.cap.Name
		}
	}
	return nil
}
