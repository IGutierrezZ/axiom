package assets

import (
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/isoevidence"
)

// carril-sdd-versatil U21 (RF-ORQ-17): pins de texto de la guía ISO, el perfil de
// bug, la matriz de verify y la excepción ISO. Las skills describen los formatos y
// el motor los valida; estas pruebas fijan que la guía conserve los literales
// exactos, porque el carril ODD usa la misma sección y la misma línea.

const sddISOConventionPath = "skills/_shared/sdd-iso-convention.md"

// sddSharedSection devuelve el cuerpo de una sección de sdd-orchestrator-sections.md.
func sddSharedSection(t *testing.T, name string) string {
	t.Helper()
	shared := MustRead("skills/_shared/sdd-orchestrator-sections.md")
	start := "<!-- sdd-orchestrator-section:" + name + ":start -->"
	end := "<!-- sdd-orchestrator-section:" + name + ":end -->"
	from := strings.Index(shared, start)
	to := strings.Index(shared, end)
	if from < 0 || to < from {
		t.Fatalf("sdd-orchestrator-sections.md has no %q section", name)
	}
	return shared[from+len(start) : to]
}

func requireContains(t *testing.T, label, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("%s missing %q", label, want)
		}
	}
}

func TestSDDISOConvention(t *testing.T) {
	content := MustRead(sddISOConventionPath)

	requireContains(t, sddISOConventionPath, content,
		"## Informe de bug",
		"## Impacto en la spec",
		"Sin impacto en la spec",
		"## Matriz de verificación",
		"Observado:",
		"Esperado:",
		"Referencia:",
		"Motivo:",
		"Cubre: REQ-x[, REQ-y ...]",
		"`ruta/fichero:símbolo`",
		"`TestX`",
		"axiom sdd archive-check --cwd <workspaceRoot> --change <name>",
		"run `axiom sdd archive-integrate` again: it skips what is already integrated and keeps the numbers already assigned",
		"axiom sdd trace --cwd <dir> --change <name>",
		// La matriz histórica baja a nivel 3 con fecha (RF-REV-08, D10).
		"### Matriz de verificación (histórica, AAAA-MM-DD)",
		"A report with history never has two level-2 matrix sections.",
		// Las tres rutas del bug.
		"| Existing requirement |",
		"| No impact on the spec |",
		"| Delta |",
		// RF-ISO-10: en ISO el motivo es la evidencia y la matriz vacía es válida.
		"the `Motivo:` is the evidence of a bug without impact",
		"an absent or empty matrix is valid",
	)

	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "verdict:") {
			t.Errorf("%s has a line that starts with `verdict:`: %q", sddISOConventionPath, line)
		}
	}
}

func TestSDDSkillsReferenceISOConvention(t *testing.T) {
	for _, path := range []string{
		"skills/sdd-propose/SKILL.md",
		"skills/sdd-spec/SKILL.md",
		"skills/sdd-tasks/SKILL.md",
		"skills/sdd-verify/SKILL.md",
		"skills/sdd-onboard/SKILL.md",
	} {
		t.Run(path, func(t *testing.T) {
			requireContains(t, path, MustRead(path), "_shared/sdd-iso-convention.md")
		})
	}

	t.Run("skills/sdd-verify/references/report-format.md", func(t *testing.T) {
		requireContains(t, "report-format.md", MustRead("skills/sdd-verify/references/report-format.md"), "_shared/sdd-iso-convention.md")
	})
}

func TestReportFormatHistoricalMatrix(t *testing.T) {
	report := MustRead("skills/sdd-verify/references/report-format.md")

	requireContains(t, "report-format.md", report,
		"**Historical context:**",
		"lower its heading to level 3 with the date",
		"### Matriz de verificación (histórica, AAAA-MM-DD)",
		"never has two level-2 matrix sections",
		"## Matriz de verificación",
		"Never write a line that starts with `verdict:` in it.",
	)

	// La skill de verify declara la matriz como sección adicional sin `verdict:`.
	requireContains(t, "sdd-verify/SKILL.md", MustRead("skills/sdd-verify/SKILL.md"),
		"additional section of the consolidated report, next to \"Cumplimiento técnico\"",
		"without any line that starts with `verdict:`",
		"A bug without impact on the spec has no matrix.",
	)
}

// carril-sdd-versatil U22 (RF-ORQ-17, RF-ARC-09, RF-ARC-10): la negativa del
// archivado ISO la decide Go, pero la skill es quien invoca el verbo; este pin
// falla si pierde el paso previo a componer o mover.
func TestSDDArchiveRequiresArchiveCheck(t *testing.T) {
	skill := MustRead("skills/sdd-archive/SKILL.md")

	from := strings.Index(skill, "### Archive Readiness")
	to := strings.Index(skill, "### Honest Partial Archive")
	if from < 0 || to < from {
		t.Fatal("sdd-archive/SKILL.md lost the Archive Readiness section")
	}
	readiness := skill[from:to]
	requireContains(t, "Archive Readiness", readiness,
		"**Archive check (mandatory, before composing or moving).**",
		"axiom sdd archive-check --cwd <workspaceRoot> --change <name>",
		"before `axiom sdd archive-integrate` and before any move",
		"On a non-zero exit, STOP and return `blocked`, quoting its typed reasons",
		"run `axiom sdd archive-integrate` again and then finish the move",
		"`../_shared/sdd-iso-convention.md`",
	)

	// El paso precede a toda composición y a todo movimiento de la skill.
	check := strings.Index(skill, "axiom sdd archive-check --cwd <workspaceRoot> --change <name>")
	for _, later := range []string{"### Archive Branch Flow", "### Step 2: Sync Delta Specs to Main Specs", "### Step 3: Move to Archive"} {
		if at := strings.Index(skill, later); at < 0 || check > at {
			t.Errorf("archive-check (offset %d) must come before %q (offset %d)", check, later, at)
		}
	}

	// RF-ORQ-17: el flujo de archivado no cambia; la rama `-archive` y el PR
	// documental aparte siguen siendo el único modo.
	requireContains(t, "sdd-archive/SKILL.md", skill,
		"`axiom branch ensure --cwd \"<workspaceRoot>\" --change <c> --archive --json`",
		"separate documentation pull request",
	)
}

// carril-sdd-versatil U23 (RF-ISO-02, RF-CLI-11, RF-ORQ-17): el contrato de status
// documenta la proyección `iso`, la ruta `verify` y la lista cerrada de motivos,
// que coincide con la de isoevidence.
func TestSDDStatusContractISO(t *testing.T) {
	const path = "skills/_shared/sdd-status-contract.md"
	contract := MustRead(path)

	requireContains(t, path, contract,
		// Proyección `iso`.
		"iso: # optional; omitted when axiom.yaml has no `sdd:` block and the selected change is not ISO",
		"project: iso | not_iso | invalid",
		"reason: <only with project invalid>",
		"change: iso | not_iso # absent without a selected change",
		"state: valid | invalid | missing | not_required",
		"`invalid` fails closed: it is never read as `not_iso`",
		// Un cambio sin instantánea es no ISO.
		"so a change without it",
		"is not ISO, even if the project later declares ISO, and no ISO rule applies to it",
		// Forma del motivo y ruta verify.
		"`blocked(<token>): <detail>; <continuation>`",
		"`nextRecommended` is `verify` with the reason in `blockedReasons`",
		"With a valid matrix that has failing rows (`iso_matrix_failed`) the route is `resolve-blockers`",
		"The `verify` route replaces `await-gate` only when the open gate is `integration`",
		"Every other change keeps verification optional.",
		// El QA diferido no bloquea verify.
		"A `deferred` or `optional` role that is still pending never blocks `verify`",
	)

	from := strings.Index(contract, "### Typed reasons")
	to := strings.Index(contract, "### Verify route in an ISO change")
	if from < 0 || to < from {
		t.Fatal("sdd-status-contract.md lost the Typed reasons section")
	}
	row := regexp.MustCompile("(?m)^\\| `([a-z_]+)` \\|")
	var published []string
	for _, match := range row.FindAllStringSubmatch(contract[from:to], -1) {
		published = append(published, match[1])
	}

	var want []string
	for _, code := range isoevidence.AllCodes() {
		want = append(want, string(code))
	}
	sort.Strings(published)
	sort.Strings(want)
	if strings.Join(published, ",") != strings.Join(want, ",") {
		t.Errorf("the token table of the status contract differs from isoevidence.AllCodes():\npublished %v\nwant      %v", published, want)
	}
	if len(want) != 13 {
		t.Errorf("isoevidence.AllCodes() has %d tokens, the design lists 13", len(want))
	}
}

func TestSDDISOPins(t *testing.T) {
	t.Run("persistence contract keeps the general rule and declares the ISO exception", func(t *testing.T) {
		content := MustRead("skills/_shared/persistence-contract.md")
		requireContains(t, "persistence-contract.md", content,
			"Missing or failed verification never gates archive.",
			"The one exception is an ISO change",
			"must be valid and successful before archive",
			"review findings stay informational",
		)
	})

	t.Run("dependency graph makes verify mandatory in ISO", func(t *testing.T) {
		section := sddSharedSection(t, "Dependency Graph")
		requireContains(t, "Dependency Graph", section,
			"Verification is opt-in and may inspect partial work.",
			"In an ISO change (`iso.change: iso`), verify is mandatory before archive",
			"status routes to `verify` while the verification matrix is missing or invalid",
			"archive stays blocked until it is valid and successful",
			"Every other change keeps verification opt-in.",
		)
	})

	t.Run("kickoff section sends the ISO project to SDD and seals without a hand-made folder", func(t *testing.T) {
		section := sddSharedSection(t, "SDD Change Kickoff and Block Gates")
		requireContains(t, "SDD Change Kickoff and Block Gates", section,
			"the `iso` field of the status projects `project: iso`",
			"the project is ISO and only uses SDD",
			"without asking the lane question, also with `lane: ask`",
			"The seal creates the change folder and copies the project's `sdd.iso` into `kickoff.yaml`: never create the folder by hand beforehand.",
		)
	})

	t.Run("independent review keeps findings informational and only the matrix blocks", func(t *testing.T) {
		section := sddSharedSection(t, "SDD Independent Review")
		requireContains(t, "SDD Independent Review", section,
			"The one exception is an ISO change (`iso.change: iso`)",
			"there `verify` is mandatory before archive (status routes to `verify` while the matrix is missing or invalid)",
			"the verification matrix of the report does condition archive",
			"the block comes from the validity of the matrix and never from a finding, a `JUDGMENT: ESCALATED` verdict or a coverage review, which stay informational",
			// RF-REV-04 remite a la condición de RF-RCL-03 sin repetirla.
			"is enabled by the condition that status projects (RF-RCL-03)",
			// RF-REV-06: en ISO una matriz que falla hace que el verify no sea limpio.
			"counts as a failed required check: the verify is not clean",
		)
		if strings.Contains(section, "keeps waiting for every `role-apply` approval") {
			t.Error("SDD Independent Review repeats the verify condition of RF-RCL-03 instead of referring to it")
		}
	})

	t.Run("no skill tells the agent to create the change folder by hand", func(t *testing.T) {
		for _, path := range []string{"skills/sdd-propose/SKILL.md", "skills/sdd-onboard/SKILL.md"} {
			content := MustRead(path)
			for _, banned := range []string{"create the change folder structure", "Create the change folder and write"} {
				if strings.Contains(content, banned) {
					t.Errorf("%s still tells the agent to create the change folder by hand: %q", path, banned)
				}
			}
			requireContains(t, path, content, "axiom sdd kickoff seal")
		}
	})

	// Paridad entre runtimes: todo orquestador que compone la sección de revisión
	// independiente (la lleva cada runtime) recibe la excepción ISO, la remisión del
	// proyecto ISO a SDD y la regla de sellado; el que además compone el grafo de
	// dependencias recibe el verify obligatorio. Las plantillas no cambian.
	t.Run("every orchestrator carries the ISO doctrine", func(t *testing.T) {
		composed := 0
		for _, path := range allSDDOrchestratorAssetPaths(t) {
			raw := MustRead(path)
			if !strings.Contains(raw, "{{AXIOM_SDD_SECTION:SDD Independent Review}}") {
				continue
			}
			composed++
			t.Run(path, func(t *testing.T) {
				resolved := mustReadResolved(path)
				requireContains(t, path, resolved,
					"The one exception is an ISO change (`iso.change: iso`)",
					"there `verify` is mandatory before archive (status routes to `verify` while the matrix is missing or invalid)",
					"the project is ISO and only uses SDD",
					"never create the folder by hand beforehand",
				)
				if strings.Contains(raw, "{{AXIOM_SDD_SECTION:Dependency Graph}}") {
					requireContains(t, path, resolved,
						"In an ISO change (`iso.change: iso`), verify is mandatory before archive",
						"Every other change keeps verification opt-in.",
					)
				}
			})
		}
		if composed == 0 {
			t.Fatal("no orchestrator composes the SDD Independent Review section")
		}
	})
}

// C-03-b (RF-RID-15): sdd-spec describe el identificador provisional del ADDED, su cita en
// `Cubre:` y la forma con ángulos para los textos validados.
func TestSDDSpecDescribesProvisionalIdentifiers(t *testing.T) {
	const path = "skills/sdd-spec/SKILL.md"
	requireContains(t, path, MustRead(path),
		"#### Provisional Identifiers for New Requirements",
		"`### Requirement: {Name} (prov:<series>:<ordinal>)`",
		"A provisional is valid only in the name of an ADDED requirement",
		"Cite it exactly as written in the `Cubre:` lines",
		"(`axiom sdd archive-integrate`)",
		"`prov:<series>:<ordinal>`), which is not a token",
		"or a provisional identifier (`prov:<series>:<ordinal>`) in an ADDED one",
	)
}

// C-03-b (RF-RID-15): la convención ISO cubre el provisional en el ADDED, en `Cubre:` y en la
// matriz, y nombra el verbo.
func TestSDDISOConventionCoversProvisionalIdentifiers(t *testing.T) {
	requireContains(t, sddISOConventionPath, MustRead(sddISOConventionPath),
		"A provisional identifier (`prov:<series>:<ordinal>`, for example `(prov:30:1)`) is valid in the name of an ADDED requirement",
		"never valid in MODIFIED, REMOVED or RENAMED (`iso_requirement_id`)",
		"`Cubre:` accepts a provisional declared by an ADDED requirement of the same change",
		"The `Requisito` column of the matrix accepts the provisional identifier of an ADDED requirement",
		"`axiom sdd archive-integrate` rewrites it with the assigned number when the change is archived",
		"`sdd-archive` runs it before `axiom sdd archive-integrate` and before any move",
	)
}

// C-03-b (RF-RID-15, RF-ARC-15): sdd-archive integra el cambio con una sola invocación del verbo,
// después de `archive-check` y antes del movimiento, manda `--check` tras cada rebase y ya no
// conserva el bucle `archive-compose` por dominio, la copia `cp` de una capacidad nueva ni la
// regeneración del catálogo con `archive sync`, retirado.
func TestSDDArchiveIntegratesWithOneNativeInvocation(t *testing.T) {
	skill := MustRead("skills/sdd-archive/SKILL.md")

	const invocation = "axiom sdd archive-integrate --cwd \"<workspaceRoot>\" --change \"{change-name}\" --json"
	if got := strings.Count(skill, invocation); got != 1 {
		t.Fatalf("sdd-archive carries the plain invocation %d times, want exactly 1", got)
	}
	requireContains(t, "sdd-archive/SKILL.md", skill,
		"#### Integrate the Change Specs (one native invocation)",
		"Run it once, from the archive branch, after `axiom sdd archive-check`",
		"between `axiom archive context prepare` and the context\n  edits",
		"`axiom sdd archive-integrate --cwd \"<path>\" --change \"{change-name}\" --check --json`",
		"after\n  every rebase of the archive branch",
		"`duplicate_assigned_id`",
		"`axiom branch done --force`",
		"`--superseded-requirements \"Nombre Req 1 (REQ-x.y), <capacidad>/Nombre Req 2 (REQ-x.z)\"`",
		"incluido el identificador entre paréntesis",
		"`superseded_requirement_ambiguous`",
		"## Identificadores Asignados",
	)
	for _, gone := range []string{
		"axiom sdd archive-compose \\n",
		"#### If Main Spec Exists",
		"#### If Main Spec Does NOT Exist",
		"mkdir -p \"$target_dir\"",
		".compose-tmp",
		"axiom archive sync",
		"openspec/INDEX.md` with the native producer",
	} {
		if strings.Contains(skill, gone) {
			t.Errorf("sdd-archive/SKILL.md still carries the former per-domain flow: %q", gone)
		}
	}

	// Orden: archive-check, integración, instantánea y movimiento.
	last := -1
	for _, fragment := range []string{
		"**Archive check (mandatory, before composing or moving).**",
		invocation,
		"### Step 3: Move to Archive",
	} {
		at := strings.Index(skill, fragment)
		if at < 0 || at < last {
			t.Errorf("archive step %q is out of order (at %d, previous at %d)", fragment, at, last)
		}
		last = at
	}
}
