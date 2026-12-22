package dashboard

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// G4.1 y G4.3: la validación del formulario de alta vive en un módulo puro de
// js/core/ y se ejecuta con Node, igual que la lógica de worktrees.
func TestProjectFormValidationRuntime(t *testing.T) {
	t.Parallel()
	out := runNodeModules(t, []string{"projectform"},
		"import { validateProjectForm, buildRoles, repoPathProblem, violationsFromError, splitList } from './projectform.mjs';\n"+
			"const card = (o) => ({ key: '', name: '', repos: '', tech: '', nonBlocking: false, ...o });\n"+
			"console.log(JSON.stringify({\n"+
			"  noPath: validateProjectForm({ path: '  ', cards: [] }).violations,\n"+
			"  ok: validateProjectForm({ path: '/p', cards: [card({ key: 'web', name: 'Web UI', repos: 'src/web, .', tech: 'go, react', nonBlocking: true }), card({ name: 'Base de datos' })] }),\n"+
			"  empty: buildRoles([card({}), card({ key: '  ' })]),\n"+
			"  orphan: buildRoles([card({ repos: 'src' })]).violations,\n"+
			"  dup: buildRoles([card({ key: 'web' }), card({ key: 'web' }), card({ key: 'Api' }), card({ key: 'api' }), card({ name: 'Web' })]).violations,\n"+
			"  paths: ['src/web', '.', './a/../b', '/abs', '\\\\\\\\share', 'C:\\\\\\\\x', 'D:rel', '../fuera', 'a/../../fuera', '..\\\\\\\\fuera', ''].map(repoPathProblem),\n"+
			"  badRepos: buildRoles([card({ key: 'core', repos: '/abs, ../x, ok' })]).violations,\n"+
			"  errList: violationsFromError({ message: 'x', data: { violations: ['a', 'b'] } }),\n"+
			"  errPlain: violationsFromError({ message: 'caído' }),\n"+
			"  list: splitList(' a, b ,, c ,'),\n"+
			"  monoRoles: validateProjectForm({ path: '/p', topology: 'monorepo-embedded', cards: [card({ key: 'core', repos: '.' }), card({ key: 'qa', repos: '/abs' })] }),\n"+
			"  multiRoles: validateProjectForm({ path: '/p', topology: 'multirepo', specsRepository: 'repo-specs', cards: [card({ key: 'core', repos: 'a' }), card({ key: 'qa', repos: 'b' })] }),\n"+
			"  switched: ['multirepo', 'monorepo-embedded'].map(topology => validateProjectForm({ path: '/p', topology, specsRepository: 'repo-specs', cards: [card({ key: 'core', repos: 'a' }), card({ key: 'qa', repos: 'b' })] }).roles.length),\n"+
			"}));\n")
	var res struct {
		NoPath []string `json:"noPath"`
		Ok     struct {
			Roles []struct {
				Key          string   `json:"key"`
				Name         string   `json:"name"`
				Repositories []string `json:"repositories"`
				Tech         []string `json:"tech"`
				NonBlocking  bool     `json:"non_blocking"`
			} `json:"roles"`
			Violations []string `json:"violations"`
		} `json:"ok"`
		Empty struct {
			Roles      []any    `json:"roles"`
			Violations []string `json:"violations"`
		} `json:"empty"`
		Orphan    []string `json:"orphan"`
		Dup       []string `json:"dup"`
		Paths     []string `json:"paths"`
		BadRepos  []string `json:"badRepos"`
		ErrList   []string `json:"errList"`
		ErrPlain  []string `json:"errPlain"`
		SplitList []string `json:"list"`
		MonoRoles struct {
			Roles      []any    `json:"roles"`
			Violations []string `json:"violations"`
		} `json:"monoRoles"`
		MultiRoles struct {
			Roles      []any    `json:"roles"`
			Violations []string `json:"violations"`
		} `json:"multiRoles"`
		Switched []int `json:"switched"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, out)
	}

	if len(res.NoPath) != 1 || !strings.Contains(res.NoPath[0], "ruta del proyecto") {
		t.Errorf("sin ruta debe haber un único error de ruta: %q", res.NoPath)
	}

	if len(res.Ok.Violations) != 0 || len(res.Ok.Roles) != 2 {
		t.Fatalf("un formulario válido no debe dar violaciones y sí 2 roles: %+v", res.Ok)
	}
	web, db := res.Ok.Roles[0], res.Ok.Roles[1]
	if web.Key != "web" || web.Name != "Web UI" || !web.NonBlocking || len(web.Repositories) != 2 || len(web.Tech) != 2 || web.Tech[1] != "react" {
		t.Errorf("rol web mal construido: %+v", web)
	}
	if db.Key != "base-de-datos" || db.Name != "Base de datos" || len(db.Repositories) != 1 || db.Repositories[0] != "." || len(db.Tech) != 0 {
		t.Errorf("rol sin clave debe derivarla del nombre y tomar «.» por defecto: %+v", db)
	}

	if len(res.Empty.Roles) != 0 || len(res.Empty.Violations) != 0 {
		t.Errorf("las tarjetas vacías se ignoran sin error: %+v", res.Empty)
	}
	if len(res.Orphan) != 1 || !strings.Contains(res.Orphan[0], "sin identificador ni nombre") {
		t.Errorf("repositorios sin identificador ni nombre son un error: %q", res.Orphan)
	}

	// web repetido, Api/api por mayúsculas y «Web» (derivada de nombre) contra web.
	if len(res.Dup) != 3 ||
		!strings.Contains(res.Dup[0], "«web» está repetido") ||
		!strings.Contains(res.Dup[1], "solo se distinguen por las mayúsculas") ||
		!strings.Contains(res.Dup[2], "«web» está repetido") {
		t.Errorf("claves duplicadas mal informadas: %q", res.Dup)
	}

	wantPaths := []bool{false, false, false, true, true, true, true, true, true, true, false}
	for i, want := range wantPaths {
		if got := res.Paths[i] != ""; got != want {
			t.Errorf("repoPathProblem caso %d: problema=%v, quiero %v (%q)", i, got, want, res.Paths[i])
		}
	}
	if len(res.BadRepos) != 2 {
		t.Errorf("deben informarse la ruta absoluta y la que sale del proyecto, y no «ok»: %q", res.BadRepos)
	}

	if len(res.ErrList) != 2 || res.ErrList[0] != "a" {
		t.Errorf("violationsFromError debe devolver la lista del servidor: %q", res.ErrList)
	}
	if len(res.ErrPlain) != 1 || !strings.Contains(res.ErrPlain[0], "caído") {
		t.Errorf("sin lista debe devolver el mensaje: %q", res.ErrPlain)
	}
	if len(res.SplitList) != 3 {
		t.Errorf("splitList = %q", res.SplitList)
	}

	// RF-HUB-12: en monorepo-embedded el formulario no envía roles (el servidor
	// escribe el fullstack canónico) ni valida las tarjetas; multirepo los conserva.
	if len(res.MonoRoles.Roles) != 0 || len(res.MonoRoles.Violations) != 0 {
		t.Errorf("monorepo-embedded debe devolver roles vacíos sin violaciones de roles: %+v", res.MonoRoles)
	}
	if len(res.MultiRoles.Roles) != 2 || len(res.MultiRoles.Violations) != 0 {
		t.Errorf("multirepo debe conservar los roles del formulario: %+v", res.MultiRoles)
	}
	if len(res.Switched) != 2 || res.Switched[0] != 2 || res.Switched[1] != 0 {
		t.Errorf("al pasar de multirepo a monorepo-embedded con roles definidos debe devolver roles vacíos: %v", res.Switched)
	}
}

// El modal envía `tech` por rol y muestra la lista de violaciones del servidor.
func TestAddProjectModalWiresTechAndViolations(t *testing.T) {
	t.Parallel()
	projects := readAsset(t, "js/projects.js")
	for _, marker := range []string{
		"role-tech-input", "validateProjectForm(", "violationsFromError(", "showViolations(",
	} {
		if !strings.Contains(projects, marker) {
			t.Errorf("projects.js debe contener %q", marker)
		}
	}
	if row := funcBody(t, projects, "addRoleRow"); !strings.Contains(row, "Tecnologías") {
		t.Errorf("cada tarjeta de rol debe tener el campo de tecnologías:\n%s", row)
	}
}

// G4.2: el repositorio de specs es obligatorio y admisible solo en multirepo.
func TestProjectFormMultirepoSpecsRuntime(t *testing.T) {
	t.Parallel()
	out := runNodeModules(t, []string{"projectform"},
		"import { validateProjectForm, specsRepositoryProblem } from './projectform.mjs';\n"+
			"const v = (o) => validateProjectForm({ path: '/p', cards: [], ...o });\n"+
			"console.log(JSON.stringify({\n"+
			"  mono: v({ topology: 'monorepo-embedded', specsRepository: '' }),\n"+
			"  monoIgnoresSpecs: v({ topology: 'monorepo-embedded', specsRepository: '../x' }),\n"+
			"  multiOk: v({ topology: 'multirepo', specsRepository: ' repo-specs ' }),\n"+
			"  multiEmpty: v({ topology: 'multirepo', specsRepository: '  ' }).violations,\n"+
			"  problems: ['.', './', '/abs', 'C:\\\\x', '../fuera', 'a/../../b', 'repo-specs', 'repos/specs'].map(specsRepositoryProblem),\n"+
			"}));\n")
	var res struct {
		Mono struct {
			SpecsRepository string   `json:"specsRepository"`
			Violations      []string `json:"violations"`
		} `json:"mono"`
		MonoIgnoresSpecs struct {
			SpecsRepository string   `json:"specsRepository"`
			Violations      []string `json:"violations"`
		} `json:"monoIgnoresSpecs"`
		MultiOk struct {
			SpecsRepository string   `json:"specsRepository"`
			Violations      []string `json:"violations"`
		} `json:"multiOk"`
		MultiEmpty []string `json:"multiEmpty"`
		Problems   []string `json:"problems"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, out)
	}
	if len(res.Mono.Violations) != 0 || res.Mono.SpecsRepository != "" || len(res.MonoIgnoresSpecs.Violations) != 0 || res.MonoIgnoresSpecs.SpecsRepository != "" {
		t.Errorf("en monorepo-embedded no se pide ni se envía repositorio de specs: %+v %+v", res.Mono, res.MonoIgnoresSpecs)
	}
	if len(res.MultiOk.Violations) != 0 || res.MultiOk.SpecsRepository != "repo-specs" {
		t.Errorf("multirepo con repositorio válido: %+v", res.MultiOk)
	}
	if len(res.MultiEmpty) != 1 || !strings.Contains(res.MultiEmpty[0], "obligatorio") {
		t.Errorf("multirepo sin repositorio debe dar un error de obligatorio: %q", res.MultiEmpty)
	}
	wantBad := []bool{true, true, true, true, true, true, false, false}
	for i, want := range wantBad {
		if got := res.Problems[i] != ""; got != want {
			t.Errorf("specsRepositoryProblem caso %d: problema=%v, quiero %v (%q)", i, got, want, res.Problems[i])
		}
	}
}

// El campo del repositorio de specs está en el modal, oculto salvo en multirepo.
func TestAddProjectModalShowsSpecsRepositoryOnlyForMultirepo(t *testing.T) {
	t.Parallel()
	html, projects := readAsset(t, "index.html"), readAsset(t, "js/projects.js")
	modal := html[strings.Index(html, `id="modal-add-project"`):]
	modal = modal[:strings.Index(modal, "</dialog>")]
	if !strings.Contains(modal, `id="field-project-specs-repository" hidden`) || !strings.Contains(modal, `id="input-project-specs-repository"`) {
		t.Error("el campo del repositorio de specs debe estar en el modal de alta y oculto por defecto")
	}
	// RF-HUB-12: el constructor de roles también queda oculto salvo en multirepo.
	if !strings.Contains(modal, `id="field-project-roles" hidden`) || !strings.Contains(modal, `id="roles-builder-container"`) {
		t.Error("la sección de roles debe estar en el modal de alta y oculta por defecto (monorepo-embedded)")
	}
	for _, marker := range []string{"updateTopologyFields", "'multirepo'", "specs_repository", "#field-project-roles", "fieldRoles.hidden"} {
		if !strings.Contains(projects, marker) {
			t.Errorf("projects.js debe contener %q", marker)
		}
	}
}

// G4.6: el catálogo de adaptadores deshabilita los que no admiten workspace y el
// fallo parcial de la instalación se convierte en un aviso.
func TestProjectFormAdaptersRuntime(t *testing.T) {
	t.Parallel()
	out := runNodeModules(t, []string{"projectform"},
		"import { adapterOptions, adapterWarning } from './projectform.mjs';\n"+
			"console.log(JSON.stringify({\n"+
			"  options: adapterOptions([{ id: 'claude-code', name: 'Claude Code', workspace: true }, { id: 'trae-ide', name: 'Trae', workspace: false, reason: 'solo usuario' }, { id: 'x', workspace: false }, { id: 'cursor', name: 'Cursor', workspace: true, detected: false }]),\n"+
			"  none: adapterOptions(undefined),\n"+
			"  ok: adapterWarning({ adapters: { requested: ['a'], installed: ['a'] } }),\n"+
			"  noAdapters: adapterWarning({}),\n"+
			"  nullResponse: adapterWarning(null),\n"+
			"  partial: adapterWarning({ adapters: { requested: ['a'], installed: [], error: 'sin red' } }),\n"+
			"}));\n")
	var res struct {
		Options []struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			Disabled bool   `json:"disabled"`
			Reason   string `json:"reason"`
		} `json:"options"`
		None         []any  `json:"none"`
		OK           string `json:"ok"`
		NoAdapters   string `json:"noAdapters"`
		NullResponse string `json:"nullResponse"`
		Partial      string `json:"partial"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		t.Fatalf("salida de node ilegible: %v\n%s", err, out)
	}
	if len(res.Options) != 4 || res.Options[0].Disabled || res.Options[0].Reason != "" {
		t.Fatalf("opciones inesperadas: %+v", res.Options)
	}
	if !res.Options[1].Disabled || res.Options[1].Reason != "solo usuario" {
		t.Errorf("un adaptador sin workspace sale deshabilitado con su motivo: %+v", res.Options[1])
	}
	if !res.Options[2].Disabled || res.Options[2].Name != "x" || res.Options[2].Reason == "" {
		t.Errorf("sin nombre ni motivo se usan valores por defecto: %+v", res.Options[2])
	}
	if !res.Options[3].Disabled || res.Options[3].Reason != "no se detecta en este equipo" {
		t.Errorf("un adaptador que no está en el equipo sale deshabilitado con el motivo: %+v", res.Options[3])
	}
	if len(res.None) != 0 || res.OK != "" || res.NoAdapters != "" || res.NullResponse != "" {
		t.Errorf("sin catálogo o sin fallo no hay opciones ni aviso: %+v", res)
	}
	if !strings.Contains(res.Partial, "sin red") || !strings.Contains(res.Partial, "se ha creado") {
		t.Errorf("el fallo parcial debe avisar de que el proyecto se creó y del motivo: %q", res.Partial)
	}
}

func TestAddProjectModalOffersAdapters(t *testing.T) {
	t.Parallel()
	html, projects := readAsset(t, "index.html"), readAsset(t, "js/projects.js")
	modal := html[strings.Index(html, `id="modal-add-project"`):]
	modal = modal[:strings.Index(modal, "</dialog>")]
	if !strings.Contains(modal, `id="adapters-container"`) {
		t.Error("el modal de alta debe tener el contenedor de adaptadores")
	}
	for _, marker := range []string{"/api/adapters", "adapterOptions(", "adapterWarning(", "adapter-input", "adapters"} {
		if !strings.Contains(projects, marker) {
			t.Errorf("projects.js debe contener %q", marker)
		}
	}
	submit := regexp.MustCompile(`(?s)api\('/api/projects/init',.*?\}\);`).FindString(projects)
	if !strings.Contains(submit, "...registrationPrefs(") || !strings.Contains(submit, "adapters") {
		t.Errorf("la petición de alta debe seguir enviando las preferencias y los adaptadores:\n%s", submit)
	}
}

// RF-HUB-18: el modal de alta pregunta qué comparte la carpeta y, si ya está configurada, pasa a
// modo «unirse»: oculta lo compartido, ofrece autofetch y registra con /api/projects/add.
func TestAddProjectModalOffersTheJoinMode(t *testing.T) {
	t.Parallel()
	html, js := readAsset(t, "index.html"), readAsset(t, "js/projects.js")
	for _, id := range []string{`id="project-join-summary"`, `id="field-project-topology"`, `id="field-project-autofetch"`, `id="input-project-autofetch"`} {
		if !strings.Contains(html, id) {
			t.Errorf("index.html no contiene %s", id)
		}
	}
	for _, want := range []string{"/api/projects/inspect?path=", "/api/projects/add", "joinRequest(", "joinSummary("} {
		if !strings.Contains(js, want) {
			t.Errorf("projects.js no usa %s", want)
		}
	}
}

// RF-WEB-66: la raíz de worktrees del alta y de las preferencias personales tiene explorador.
func TestWorktreeRootFieldsOfferTheFolderPicker(t *testing.T) {
	t.Parallel()
	html, projects, ajustes := readAsset(t, "index.html"), readAsset(t, "js/projects.js"), readAsset(t, "js/screens/ajustes.js")
	for _, id := range []string{"btn-browse-project-worktree-root", "btn-browse-worktree-prefs-root"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("index.html no tiene el botón %s", id)
		}
	}
	if !strings.Contains(projects, "#btn-browse-project-worktree-root") {
		t.Error("projects.js no enlaza el explorador de la raíz de worktrees del alta")
	}
	if !strings.Contains(ajustes, "#btn-browse-worktree-prefs-root") || !strings.Contains(ajustes, "[data-browse-for]") {
		t.Error("ajustes.js no enlaza los exploradores de Ajustes")
	}
}

// El repositorio de especificaciones del alta multirepo tiene explorador y guarda la ruta relativa a la
// carpeta del proyecto.
func TestSpecsRepositoryFieldOffersTheFolderPicker(t *testing.T) {
	t.Parallel()
	html, projects := readAsset(t, "index.html"), readAsset(t, "js/projects.js")
	if !strings.Contains(html, `id="btn-browse-project-specs-repository"`) {
		t.Error("index.html no tiene el botón btn-browse-project-specs-repository")
	}
	if !strings.Contains(projects, "#btn-browse-project-specs-repository") || !strings.Contains(projects, "inputSpecs.value = relativeToProject(") {
		t.Error("projects.js no enlaza el explorador del repositorio de especificaciones con la ruta relativa")
	}
}

// El alta multirepo declara los repositorios de código con su explorador, cada rol los elige con
// casillas y el formulario avisa en vivo de los que no tienen rol.
func TestMultirepoRepositoriesAreDeclaredAndAssignedToRoles(t *testing.T) {
	t.Parallel()
	html, projects := readAsset(t, "index.html"), readAsset(t, "js/projects.js")
	for _, id := range []string{"field-project-repos", "btn-add-repo-row", "repos-builder-container", "project-repos-warning"} {
		if !strings.Contains(html, `id="`+id+`"`) {
			t.Errorf("index.html no tiene %s", id)
		}
	}
	if row := funcBody(t, projects, "addRepoRow"); !strings.Contains(row, "btn-browse-repo") || !strings.Contains(row, "relativeToProject(") {
		t.Errorf("cada repositorio debe tener explorador con ruta relativa:\n%s", row)
	}
	if role := funcBody(t, projects, "addRoleRow"); !strings.Contains(role, "role-repos-choices") || strings.Contains(role, "role-repos-input") {
		t.Errorf("los roles deben elegir los repositorios de la lista con casillas:\n%s", role)
	}
	if refresh := funcBody(t, projects, "refreshReposWarning"); !strings.Contains(refresh, "warnings") || !strings.Contains(refresh, "#project-repos-warning") {
		t.Errorf("el aviso de repositorios sin rol debe actualizarse en vivo:\n%s", refresh)
	}
	// Marcar una casilla solo refresca el aviso: repintar las casillas les quitaría el foco.
	if choices := funcBody(t, projects, "renderRoleRepoChoices"); !strings.Contains(choices, "'change', refreshReposWarning") {
		t.Errorf("las casillas de repositorio deben refrescar solo el aviso:\n%s", choices)
	}
	if !strings.Contains(projects, "repositories, name: inputName.value") {
		t.Error("el envío debe pasar la lista de repositorios y el nombre a validateProjectForm")
	}
}
