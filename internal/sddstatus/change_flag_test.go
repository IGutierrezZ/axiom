package sddstatus

import (
	"encoding/json"
	"strings"
	"testing"
)

// H-43: `sdd status` y `sdd continue` reciben el cambio también con --change, la
// forma de `gate record`, `publish`, `kickoff seal` y `branch ensure`.
func TestParseCommandArgsAcceptsTheChangeFlag(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{name: "posicional", args: []string{"mi-cambio", "--json"}},
		{name: "--change valor", args: []string{"--change", "mi-cambio", "--json"}},
		{name: "--change=valor", args: []string{"--change=mi-cambio", "--json"}},
		{name: "los dos iguales", args: []string{"mi-cambio", "--change", "mi-cambio", "--json"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseCommandArgs(tt.args)
			if err != nil {
				t.Fatalf("ParseCommandArgs(%v) error = %v", tt.args, err)
			}
			if parsed.ChangeName != "mi-cambio" || !parsed.JSON {
				t.Fatalf("ParseCommandArgs(%v) = %+v, quiero ChangeName mi-cambio y JSON", tt.args, parsed)
			}
		})
	}
}

func TestParseCommandArgsRejectsAmbiguousChangeSelectors(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{name: "sin valor", args: []string{"--change"}, want: "--change requires a value"},
		{name: "valor que es una opción", args: []string{"--change", "--json"}, want: "--change requires a value"},
		{name: "valor vacío", args: []string{"--change="}, want: "--change requires a value"},
		{name: "dos cambios distintos", args: []string{"uno", "--change", "otro"}, want: "conflicting change selectors"},
		{name: "--change repetido", args: []string{"--change", "uno", "--change=otro"}, want: "conflicting change selectors"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseCommandArgs(tt.args)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("ParseCommandArgs(%v) error = %v, quiero %q", tt.args, err, tt.want)
			}
		})
	}
}

// Con varios cambios activos y ninguno pedido, status no elige: proyecta los
// candidatos en un campo propio, además de los motivos con un comando por cambio.
func TestAmbiguousSelectionProjectsTheCandidateChanges(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	seedReadyChange(t, root, "first", "- [ ] 1.1 Work\n")
	seedReadyChange(t, root, "second", "- [ ] 1.1 Work\n")

	status, err := Resolve(ResolveOptions{CWD: root})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	projected, err := ProjectStatusV2(status)
	if err != nil {
		t.Fatalf("ProjectStatusV2() error = %v", err)
	}
	raw, err := json.Marshal(projected)
	if err != nil {
		t.Fatal(err)
	}
	var wire struct {
		NextRecommended  string   `json:"nextRecommended"`
		CandidateChanges []string `json:"candidateChanges"`
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if wire.NextRecommended != "select-change" || strings.Join(wire.CandidateChanges, ",") != "first,second" {
		t.Fatalf("nextRecommended = %q, candidateChanges = %v; quiero select-change y [first second]", wire.NextRecommended, wire.CandidateChanges)
	}

	selected, err := Resolve(ResolveOptions{CWD: root, ChangeName: "first"})
	if err != nil {
		t.Fatalf("Resolve(first) error = %v", err)
	}
	if len(selected.CandidateChanges) != 0 {
		t.Fatalf("con un cambio elegido no hay candidatos: %v", selected.CandidateChanges)
	}
}
