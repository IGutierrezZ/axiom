package adoption

import (
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// RF-ADP-01: el orden de decisión del tipo propuesto por unidad.
func TestProposeKinds_OrdenDeDecision(t *testing.T) {
	cases := []struct {
		name string
		file string
		unit Unit
		want string
	}{
		{"id en el titulo gana al nombre del fichero", "glosario.md", Unit{Title: "RF-010 Paciente", ForeignIDs: []string{"RF-010"}}, "requisito"},
		{"id solo en el cuerpo, fichero de glosario", "00_Glosario.md", Unit{Title: "Cita", ForeignIDs: []string{"RF-001"}}, "glosario"},
		{"modelo de datos por el titulo", "requisitos.md", Unit{Title: "Modelo de datos"}, "modelo-datos"},
		{"interfaces externas son integraciones", "requisitos.md", Unit{Title: "Interfaces externas"}, "integraciones"},
		{"interfaces de usuario son interfaz", "requisitos.md", Unit{Title: "Interfaces de usuario"}, "interfaz"},
		{"introduccion sin ids no tiene propuesta", "requisitos.md", Unit{Title: "Introducción"}, ""},
		{"id en el cuerpo y sin palabra clave", "requisitos.md", Unit{Title: "Alta", ForeignIDs: []string{"RF-002"}}, "requisito"},
		{"autenticacion es seguridad", "requisitos.md", Unit{Title: "Autenticación"}, "seguridad"},
		{"flujos de negocio", "requisitos.md", Unit{Title: "Flujos de negocio"}, "flujos"},
		{"palabra completa, no subcadena", "requisitos.md", Unit{Title: "Capital"}, ""},
		{"separadores y tildes", "requisitos.md", Unit{Title: "Términos/definiciones"}, "glosario"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			units := []Unit{tc.unit}
			ProposeKinds(units, tc.file)
			if units[0].Kind != tc.want {
				t.Fatalf("Kind = %q, quería %q", units[0].Kind, tc.want)
			}
		})
	}
}

func TestProposeKinds_ClavesDeLaListaCerrada(t *testing.T) {
	closed := map[string]bool{}
	for _, d := range workspace.SpecDocumentTypes() {
		closed[d.Name] = true
	}
	for _, group := range kindKeywords {
		if !closed[group.kind] {
			t.Errorf("el tipo %q de la tabla no está en workspace.SpecDocumentTypes()", group.kind)
		}
		for _, word := range group.words {
			if word != normalizeKindText(word)[1:len(normalizeKindText(word))-1] {
				t.Errorf("la palabra clave %q no está normalizada", word)
			}
		}
	}
}

func TestScan_PropuestaDeKindEnElInventario(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"docs/00_Glosario.md": "# Glosario\n\n## Paciente\n\nPersona atendida (ver RF-001).\n",
		"docs/requisitos.md":  requisitosDoc,
	})
	inv := mustScan(t, root)
	kinds := map[string]string{}
	for _, src := range inv.Sources {
		for _, u := range src.Units {
			kinds[src.Path+"#"+u.Anchor] = u.Kind
		}
	}
	if kinds["docs/00_Glosario.md#paciente"] != "glosario" || kinds["docs/requisitos.md#rf-001-alta-de-usuario"] != "requisito" {
		t.Fatalf("kinds = %v", kinds)
	}
	if kinds["docs/requisitos.md#requisitos"] != "" {
		t.Fatalf("la unidad sin propuesta debe quedar vacía: %v", kinds)
	}
	data, err := inv.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range strings.Split(string(data), "- anchor:") {
		if strings.Contains(block, "title: Requisitos") && strings.Contains(block, "kind:") {
			t.Fatalf("la unidad sin propuesta no debe llevar `kind:`:\n%s", block)
		}
	}
	if !strings.Contains(string(data), "kind: glosario") {
		t.Fatalf("el YAML debe llevar `kind: glosario`:\n%s", data)
	}
}
