package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
)

// H-151a (RF-HUB-11): `axiom init` por CLI imprime el plan de áreas de adopción y la
// instrucción para el agente, como el modal del panel.
func TestInitPrintsTheAdoptionPlan(t *testing.T) {
	_, project := prefsHub(t)
	registrationConsole(t, false, nil)
	requisitos := filepath.Join(project, "docs", "requisitos.md")
	if err := os.MkdirAll(filepath.Dir(requisitos), 0o755); err != nil {
		t.Fatal(err)
	}
	content := "# Requisitos\n\nIntroducción.\n\n## RF-001 Alta de usuario\n\nEl sistema permite el alta.\n\n## RF-002 Baja de usuario\n\nEl sistema permite la baja.\n"
	if err := os.WriteFile(requisitos, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	code, out := initProject(t, "--path", project, "--name", "nuevo")

	if code != 0 {
		t.Fatalf("init salió con %d:\n%s", code, out)
	}
	for _, want := range []string{
		"Adopción de requisitos: 1 origen",
		"Áreas propuestas (2)",
		"docs/requisitos.md#rf-001-alta-de-usuario «RF-001 Alta de usuario»",
		"cambio adopcion-rf-001-alta-de-usuario",
		"cambio adopcion-rf-002-baja-de-usuario",
		"Instrucción para el agente:",
		"axiom archive adopt scan --path",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("la salida de init no contiene %q:\n%s", want, out)
		}
	}
}

// Sin informe de adopción, init no imprime la sección.
func TestInitWithoutSourcesPrintsNoAdoptionPlan(t *testing.T) {
	_, project := prefsHub(t)
	registrationConsole(t, false, nil)

	code, out := initProject(t, "--path", project, "--name", "nuevo")

	if code != 0 {
		t.Fatalf("init salió con %d:\n%s", code, out)
	}
	if strings.Contains(out, "Adopción de requisitos") || strings.Contains(out, "Instrucción para el agente") {
		t.Errorf("sin orígenes no hay plan de adopción:\n%s", out)
	}
}

// El plan agrupa las áreas por documento, lista los candidatos y los avisos, y sin orígenes no
// da la instrucción aunque el resultado la traiga.
func TestPrintAdoptionPlanGroupsAreasByDocument(t *testing.T) {
	res := &hub.InitResult{
		Adoption: &adoption.Summary{
			SourceCount:       2,
			UnitCount:         3,
			ContextCandidates: []adoption.ContextCandidate{{Path: "ARCHITECTURE.md", Mode: "maintained", Reason: "arquitectura"}},
			Warnings:          []string{"notas.docx no se puede leer"},
		},
		AdoptionAreas: []hub.AdoptionArea{
			{Area: adoption.Area{Source: "a.md#uno", Document: "a.md", Title: "Uno", Units: 1}, Change: "adopcion-uno"},
			{Area: adoption.Area{Source: "prd.txt", Document: "prd.txt", Units: 1}, Change: "adopcion-prd"},
			{Area: adoption.Area{Source: "a.md#dos", Document: "a.md", Title: "Dos", Units: 1}, Change: "adopcion-dos"},
		},
		AdoptionInstruction: "Adopta por áreas.",
	}
	var out bytes.Buffer
	printAdoptionPlan(&out, res)
	text := out.String()

	if strings.Count(text, "      a.md\n") != 1 {
		t.Errorf("a.md debe aparecer una vez como documento:\n%s", text)
	}
	if strings.Index(text, "a.md#dos") > strings.Index(text, "prd.txt (") {
		t.Errorf("las áreas de a.md van juntas, antes del siguiente documento:\n%s", text)
	}
	for _, want := range []string{
		"2 orígenes, 3 unidades",
		"· prd.txt (1 unidad) → cambio adopcion-prd",
		"Candidato a technical_context (mantenida): ARCHITECTURE.md — arquitectura",
		"[AVISO] Adopción: notas.docx no se puede leer",
		"Adopta por áreas.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("el plan no contiene %q:\n%s", want, text)
		}
	}

	res.Adoption.SourceCount = 0
	out.Reset()
	printAdoptionPlan(&out, res)
	if strings.Contains(out.String(), "Instrucción para el agente") {
		t.Errorf("sin orígenes no se da la instrucción:\n%s", out.String())
	}

	out.Reset()
	printAdoptionPlan(&out, &hub.InitResult{})
	if out.Len() != 0 {
		t.Errorf("sin informe no se imprime nada:\n%s", out.String())
	}
}
