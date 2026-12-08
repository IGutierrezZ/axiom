package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// H-03 (prov:WEB:4): --print-url pide imprimir el enlace de sesión en lugar de abrir el navegador.
func TestParseUIFlagsPrintURL(t *testing.T) {
	got, err := parseUIFlags([]string{"--print-url"})
	if err != nil || !got.printURL || got.open() != uiOpenPrint {
		t.Fatalf("--print-url = %+v, %v", got, err)
	}
	if def, _ := parseUIFlags(nil); def.open() != uiOpenBrowser {
		t.Errorf("sin banderas se abre el navegador: %v", def.open())
	}
	if quiet, _ := parseUIFlags([]string{"--no-browser"}); quiet.open() != uiOpenNone {
		t.Errorf("--no-browser no abre ni imprime: %v", quiet.open())
	}
	if both, _ := parseUIFlags([]string{"--no-browser", "--print-url"}); both.open() != uiOpenPrint {
		t.Errorf("--print-url manda sobre --no-browser: %v", both.open())
	}
}

// Con --print-url el enlace de canje, ligado al puerto, sale en la salida; no se abre ningún
// navegador ni se escribe la página puente. El código lo acuña este proceso con el secreto que ya
// tiene cargado: nadie fuera de él lee panel-secret.
func TestOpenUISessionPrintsTheSessionLink(t *testing.T) {
	state := t.TempDir()
	t.Setenv("AXIOM_STATE_DIR", state)
	origBrowser, origOut := openBrowserFn, uiOut
	t.Cleanup(func() { openBrowserFn, uiOut = origBrowser, origOut })
	openBrowserFn = func(target string) error {
		t.Errorf("--print-url no abre el navegador (recibió %q)", target)
		return nil
	}
	var out bytes.Buffer
	uiOut = &out

	if err := openUISession(47711, "a1b2", uiOpenPrint); err != nil {
		t.Fatalf("openUISession(print) = %v", err)
	}

	if !regexp.MustCompile(`http://127\.0\.0\.1:47711/auth\?code=\S+`).MatchString(out.String()) {
		t.Fatalf("la salida no lleva el enlace de canje del puerto 47711:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "60 s") {
		t.Errorf("la salida debe avisar de que el enlace caduca y vale una vez:\n%s", out.String())
	}
	if _, err := os.Stat(filepath.Join(state, "ui-open.html")); err == nil {
		t.Error("--print-url no escribe la página puente")
	}
}
