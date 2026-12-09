package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// H-05 / H-23: `seal --legacy-ref` registra el origen legado del cambio convertido, avisa de
// marcar el original como migrado y `kickoff show` lo proyecta.
func TestRunSDDKickoffSealLegacyRefRecordsTheOriginAndWarns(t *testing.T) {
	root := explainerWorkspace(t, "")
	args := append(append([]string{"seal", "--cwd", root, "--change", "convertido"}, sealPlain...), "--explainer-html", "no", "--legacy-ref", "legacy:US-1234")
	var out bytes.Buffer
	if err := RunSDDKickoff(args, &out); err != nil {
		t.Fatalf("RunSDDKickoff() error = %v", err)
	}
	if got := readSealedKickoff(t, root, "convertido"); !strings.Contains(got, "legacy_ref: legacy:US-1234") {
		t.Fatalf("kickoff.yaml debe llevar legacy_ref:\n%s", got)
	}
	for _, want := range []string{"legacy_ref=legacy:US-1234", "Marca el original legacy:US-1234 como migrado a openspec/changes/convertido"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("la salida debe contener %q:\n%s", want, out.String())
		}
	}

	var shown bytes.Buffer
	if err := RunSDDKickoff([]string{"show", "--cwd", root, "--change", "convertido", "--json"}, &shown); err != nil {
		t.Fatalf("show error = %v", err)
	}
	var result struct {
		Kickoff struct {
			LegacyRef string `json:"legacyRef"`
		} `json:"kickoff"`
	}
	if err := json.Unmarshal(shown.Bytes(), &result); err != nil || result.Kickoff.LegacyRef != "legacy:US-1234" {
		t.Fatalf("show --json legacyRef = %q (err %v):\n%s", result.Kickoff.LegacyRef, err, shown.String())
	}
}

// Con --json el aviso va en `notices`; un valor vacío o de varias líneas se rechaza sin escribir.
func TestRunSDDKickoffSealLegacyRefJSONAndRejections(t *testing.T) {
	root := explainerWorkspace(t, "")
	args := append(append([]string{"seal", "--cwd", root, "--change", "convertido", "--json"}, sealPlain...), "--explainer-html", "no", "--legacy-ref", "legacy:BUG-9")
	var out bytes.Buffer
	if err := RunSDDKickoff(args, &out); err != nil {
		t.Fatalf("RunSDDKickoff() error = %v", err)
	}
	var result struct {
		Notices []string `json:"notices"`
		Kickoff struct {
			LegacyRef string `json:"legacyRef"`
		} `json:"kickoff"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, out.String())
	}
	if result.Kickoff.LegacyRef != "legacy:BUG-9" || len(result.Notices) != 1 || !strings.Contains(result.Notices[0], "como migrado") {
		t.Fatalf("resultado = %+v", result)
	}

	for _, bad := range []string{"", "  ", "a\nb"} {
		other := explainerWorkspace(t, "")
		args := append(append([]string{"seal", "--cwd", other, "--change", "x"}, sealPlain...), "--legacy-ref", bad)
		if err := RunSDDKickoff(args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "--legacy-ref") {
			t.Errorf("--legacy-ref %q: error = %v, se esperaba un rechazo que nombre la bandera", bad, err)
		}
	}
}
