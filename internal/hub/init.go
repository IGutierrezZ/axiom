package hub

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/adoption"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace"
)

// Initializer orquesta la creación del andamiaje de Axiom sobre repositorios nuevos o existentes.
type Initializer struct {
	manager  *Manager
	detector *Detector
}

// NewInitializer construye una instancia del inicializador.
func NewInitializer(mgr *Manager, det *Detector) *Initializer {
	if det == nil {
		det = NewDetector()
	}
	return &Initializer{
		manager:  mgr,
		detector: det,
	}
}

// ForeignPlanningHomeError es el rechazo de axiom init cuando el puntero propio
// del destino resuelve un planning home distinto de <destino>/openspec
// (multi-project-hub RF-HUB-04): crear ese directorio produciría un segundo
// planning home y la ambigüedad de RF-PLH-06 en todos los verbos.
type ForeignPlanningHomeError struct {
	PointerPath   string // .axiom-workspace del propio destino
	PlanningHome  string // planning home que resuelve el puntero
	WorkspaceRoot string // continuación: axiom init --path "<WorkspaceRoot>"
}

// Error nombra el puntero, el planning home resuelto y la continuación.
func (e *ForeignPlanningHomeError) Error() string {
	return fmt.Sprintf("el puntero %s resuelve el planning home %s y no el openspec de este directorio, así que inicializarlo crearía un segundo planning home. Inicializa el repositorio de especificaciones con `axiom init --path %s` o monta la topología a mano según la receta de docs/manual-de-inicio.md",
		pathquote.Quote(e.PointerPath), pathquote.Quote(e.PlanningHome), pathquote.Quote(e.WorkspaceRoot))
}

// ownMarkers es lo que Init encuentra en los marcadores del propio destino.
// Nunca incluye los de un ancestro: el marcador más cercano gana (RF-PLH-02) y
// el destino pasa a ser el suyo.
type ownMarkers struct {
	configPath   string                 // axiom.yaml existente que Init considera suyo; "" si no hay
	pointer      bool                   // el destino tiene un .axiom-workspace propio
	specsConfig  bool                   // configPath es el axiom.yaml del repositorio de specs propio, sin puntero
	declarations workspace.Declarations // declaraciones de ese axiom.yaml
	violations   []string               // violaciones de la validación de carga, una por línea
}

// declares informa de si el axiom.yaml existente declara
// `technical_context:`, `git:`, `workflow:`, `sdd:`, `delivery:`, `integrations:` o `repositories:`, válidos o no, o no se puede
// leer: con --force no se sobrescribe un fichero cuyas declaraciones la
// regeneración perdería (m13). Un bloque inválido cuenta igual que uno válido,
// porque lo que se pierde es lo que el usuario escribió.
//
// `repositories:` con una lista vacía no deja entradas ni error y no cuenta:
// no hay nada que perder.
func (m ownMarkers) declares() bool {
	d := m.declarations
	return d.ParseErr != nil ||
		d.TechnicalContext != nil || d.TechnicalContextErr != nil ||
		d.Git != nil || d.GitErr != nil ||
		d.Workflow != nil || d.WorkflowErr != nil ||
		d.SDD != nil || d.SDDErr != nil ||
		d.Delivery != nil || d.DeliveryErr != nil ||
		d.Integrations != nil || d.IntegrationsErr != nil ||
		d.AcceptanceTests != nil || d.AcceptanceTestsErr != nil ||
		len(d.Repositories) > 0 || d.RepositoriesErr != nil
}

// inspectOwnMarkers evalúa solo los marcadores de absPath, antes de escribir ni
// registrar nada, y nunca llama a workspace.Locate (D-06).
//
//  1. Con un .axiom-workspace propio resuelve el puntero con
//     workspace.ResolveOwnPointer: rechaza con su mismo *LocateError si no
//     resuelve y con *ForeignPlanningHomeError si resuelve un planning home
//     distinto de <absPath>/openspec. La comparación es por ruta y no exige que
//     exista ninguno de los dos.
//  2. Con un axiom.yaml propio sin puntero lee sus declaraciones con
//     workspace.ReadDeclarations. Un rechazo ajeno, por ejemplo un repositorio de
//     especificaciones inexistente, no detiene a init.
//  3. Sin marcadores, init se comporta como antes.
//
// El axiom.yaml que encuentra se valida con el mismo validador de carga que
// LoadConfig, Locate y workspace validate (RF-HUB-04, punto 4).
//
// expectedHome es el planning home que el alta va a usar: <absPath>/openspec, o el
// del repositorio de especificaciones propio en un alta multirepo. Un puntero que
// resuelve otro distinto se sigue rechazando.
func inspectOwnMarkers(absPath, expectedHome string) (ownMarkers, error) {
	var markers ownMarkers
	loc, found, err := workspace.ResolveOwnPointer(absPath)
	if err != nil {
		return ownMarkers{}, err
	}
	if found {
		if !workspace.SamePlanningHome(loc.PlanningHome, expectedHome) {
			return ownMarkers{}, &ForeignPlanningHomeError{
				PointerPath:   filepath.Join(absPath, workspace.WorkspacePointerFilename),
				PlanningHome:  loc.PlanningHome,
				WorkspaceRoot: loc.WorkspaceRoot,
			}
		}
		markers.configPath = loc.ConfigPath
		markers.declarations = loc.Declarations
		markers.pointer = true
	} else if configPath := filepath.Join(absPath, workspace.DefaultConfigFilename); fileExists(configPath) {
		markers.configPath = configPath
		markers.declarations = workspace.ReadDeclarations(configPath)
	} else if root := filepath.Dir(expectedHome); filepath.Clean(root) != filepath.Clean(absPath) {
		// Alta multirepo sin puntero sobre un repositorio de specs que ya trae su axiom.yaml
		// (una segunda persona que lo clonó): ese fichero es el axiom.yaml existente del alta.
		if specsConfig := filepath.Join(root, workspace.DefaultConfigFilename); fileExists(specsConfig) {
			markers.configPath = specsConfig
			markers.declarations = workspace.ReadDeclarations(specsConfig)
			markers.specsConfig = true
		}
	}
	if markers.configPath != "" {
		_, loadErr := workspace.LoadConfig(markers.configPath)
		markers.violations = loadViolations(loadErr)
	}
	// Un `baseline:` residual (RF-TOP-12) no se ignora ni se completa con avisos:
	// el alta se rechaza antes de escribir ni registrar nada, con la guía de
	// migración, y el axiom.yaml existente no se toca.
	if retired := markers.declarations.BaselineRetiredErr; retired != nil {
		return ownMarkers{}, retired
	}
	return markers, nil
}

// loadViolations separa el error acumulado de la carga en una violación por línea.
func loadViolations(err error) []string {
	if err == nil {
		return nil
	}
	var violations []string
	for _, line := range strings.Split(err.Error(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			violations = append(violations, line)
		}
	}
	return violations
}

// Init inicializa un workspace generando axiom.yaml, carpetas canónicas y registrándolo en el Hub.
//
// Antes de escribir ni registrar nada, también antes de crear el directorio
// destino, evalúa los marcadores del propio destino (inspectOwnMarkers). Con una
// `baseline:` residual rechaza el alta (RF-TOP-12), y con un axiom.yaml que no se
// puede leer no crea openspec/specs/, conserva el resto del
// andamiaje de su perfil e informa en InitResult.Notes. Las violaciones de las declaraciones se informan
// pero no cambian el resultado: REQ-24.23 sitúa a init entre las operaciones que
// completan su resultado.
func (ini *Initializer) Init(opts InitOptions) (*InitResult, error) {
	// Las preferencias de worktree se validan antes de escribir ni registrar nada.
	if err := ValidateWorktreePrefs(opts.WorktreePrefs); err != nil {
		return nil, err
	}
	if opts.Path == "" {
		opts.Path = "."
	}

	absPath, err := filepath.Abs(opts.Path)
	if err != nil {
		return nil, fmt.Errorf("ruta de inicialización inválida: %w", err)
	}

	// El hub registra solo el nombre que dio la persona (H-151c): sin él, el registro toma
	// workspace.name del axiom.yaml efectivo, el adoptado o el recién escrito, que lleva el de
	// la carpeta.
	explicitName := strings.TrimSpace(opts.Name)
	if opts.Name == "" {
		opts.Name = filepath.Base(absPath)
	}
	if opts.Topology == "" {
		opts.Topology = "monorepo-embedded"
	}
	layout := layoutFor(opts)

	markers, err := inspectOwnMarkers(absPath, layout.home(absPath))
	if err != nil {
		return nil, err
	}

	// El axiom.yaml existente es el que indica el puntero propio, si lo hay, y no
	// <ruta>/axiom.yaml.
	configPath := filepath.Join(absPath, "axiom.yaml")
	alreadyExisted := markers.configPath != ""
	if alreadyExisted {
		configPath = markers.configPath
	}
	createdFiles := make([]string, 0)
	var adoptedSkillsCount int
	var notes []string
	if len(markers.violations) > 0 {
		for _, violation := range markers.violations {
			notes = append(notes, fmt.Sprintf("El axiom.yaml %s no es válido: %s", pathquote.Quote(configPath), violation))
		}
		notes = append(notes, fmt.Sprintf("Ejecuta `axiom workspace validate --path %s` para ver el informe completo, incluidas las reglas que dependen del sistema de ficheros.", pathquote.Quote(absPath)))
	}

	// --force no sobrescribe un axiom.yaml que declara technical_context:,
	// git: o repositories: (o que no se puede leer): la regeneración perdería la
	// declaración (m13).
	preserveConfig := alreadyExisted && opts.Force && markers.declares()
	notes = append(notes, existingConfigNotes(markers, opts, configPath)...)

	// Con un axiom.yaml que no se puede leer no se crea openspec/specs/: no hay
	// forma de saber qué declara el proyecto.
	writeSpecs := markers.declarations.ParseErr == nil
	if !writeSpecs {
		notes = append(notes, fmt.Sprintf("No se puede leer %s (%v): no se crea openspec/specs/. Ejecuta `axiom workspace validate --path %s` y corrige el fichero.",
			pathquote.Quote(configPath), markers.declarations.ParseErr, pathquote.Quote(absPath)))
	}

	// 1. Si no existe axiom.yaml o se fuerza la recreación. El axiom.yaml que se va
	// a escribir se planifica y se valida antes de crear ni escribir nada: una
	// configuración inválida se rechaza con todas sus violaciones y el disco queda
	// como estaba.
	writeConfig := willWriteConfig(markers, opts)
	plan, err := ini.validateAll(absPath, opts, markers)
	if err != nil {
		return nil, err
	}
	if writeConfig {
		opts.Topology = plan.Topology
	}

	// En un alta multirepo con repositorio de specs propio el axiom.yaml vive en
	// ese repositorio y la carpeta maestra solo lleva el puntero.
	home := layout.home(absPath)
	workspaceRoot := filepath.Dir(home)
	writePointer := layout.valid() && !markers.pointer
	if layout.valid() && !alreadyExisted {
		configPath = filepath.Join(workspaceRoot, workspace.DefaultConfigFilename)
	}

	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, fmt.Errorf("no se pudo asegurar la existencia del directorio destino: %w", err)
	}
	if layout.valid() {
		// El repositorio de specs se crea si no existe, sin git init.
		if err := os.MkdirAll(workspaceRoot, 0755); err != nil {
			return nil, fmt.Errorf("no se pudo crear el repositorio de especificaciones %s: %w", workspaceRoot, err)
		}
	}

	if writeConfig {
		if err := os.WriteFile(configPath, []byte(plan.render()), 0644); err != nil {
			return nil, fmt.Errorf("fallo al escribir %s: %w", configPath, err)
		}
		createdFiles = append(createdFiles, configPath)
		adoptedSkillsCount = plan.AdoptedSkills
	}

	if writePointer {
		pointerPath := filepath.Join(absPath, workspace.WorkspacePointerFilename)
		rel, relErr := filepath.Rel(absPath, configPath)
		if relErr != nil {
			return nil, fmt.Errorf("no se pudo calcular la ruta del axiom.yaml respecto a %s: %w", absPath, relErr)
		}
		if err := os.WriteFile(pointerPath, []byte("config: "+filepath.ToSlash(rel)+"\n"), 0644); err != nil {
			return nil, fmt.Errorf("fallo al escribir %s: %w", pointerPath, err)
		}
		createdFiles = append(createdFiles, pointerPath)
	}

	// 2. Crear carpetas canónicas del arnés SDD.
	if err := createStandardDirs(opts.Profile, workspaceRoot, home, writeSpecs); err != nil {
		return nil, err
	}

	// 2.1 En perfil knowledge, inyectar .mcp.json
	if opts.Profile == "knowledge" || opts.Profile == "spec-only" {
		if err := InjectKnowledgeMCPServers(absPath); err != nil {
			return nil, fmt.Errorf("inyectar servidores MCP en .mcp.json: %w", err)
		}
		createdFiles = append(createdFiles, filepath.Join(absPath, ".mcp.json"))
	}

	// Un alta multirepo que deja la spec fuera de git o sin roles declarados lo avisa (H-02).
	notes = append(notes, multirepoVersioningNotes(opts, absPath, home, keptConfigPath(writeConfig, configPath))...)

	// El alta multirepo se comprueba con el mismo localizador que usan los demás
	// verbos: un fallo aquí es un defecto del alta y se informa, no se ignora.
	if layout.valid() {
		loc, locErr := workspace.LocateAt(absPath)
		if locErr != nil {
			return nil, fmt.Errorf("el alta multirepo dejó un espacio que workspace.LocateAt no resuelve: %w", locErr)
		}
		if !workspace.SamePlanningHome(loc.PlanningHome, home) {
			return nil, fmt.Errorf("el alta multirepo esperaba el planning home %s y workspace.LocateAt resuelve %s", home, loc.PlanningHome)
		}
	}

	// El axiom.yaml que escribe el alta se confirma en local en su repositorio (H-22): lo
	// publicado después depende de él. El push queda a la persona.
	if writeConfig {
		if note := commitConfig(configPath); note != "" {
			notes = append(notes, note)
		}
	}

	// 3. Registrar en el catálogo global si el gestor está provisto
	record, err := ini.registerProject(absPath, explicitName, opts)
	if err != nil {
		return nil, err
	}

	// 4. Informe de adopción (RF-HUB-11), de solo lectura: no ejecuta nada ni crea el cambio.
	adoptionReport, areas, adoptionInstruction := initAdoptionReport(absPath, workspaceRoot, configPath)

	return &InitResult{
		ConfigPath:          configPath,
		Record:              record,
		CreatedFiles:        createdFiles,
		AlreadyExisted:      alreadyExisted && (!opts.Force || preserveConfig),
		AdoptedSkillsCount:  adoptedSkillsCount,
		Notes:               notes,
		SpecsSkipped:        !writeSpecs,
		Adoption:            adoptionReport,
		AdoptionAreas:       areas,
		AdoptionInstruction: adoptionInstruction,
	}, nil
}

func buildAxiomYaml(name, topology string, tech *TechDetection) string {
	var roles []RoleInput
	if topology == "multirepo" && tech != nil && len(tech.ConfiguredRoles) > 0 {
		// Los roles detectados solo se aplican en multirepo.
		roles = tech.ConfiguredRoles
	} else {
		var techList []string
		if tech != nil {
			techList = tech.Frameworks
			if len(techList) == 0 && tech.PrimaryLanguage != "" {
				techList = []string{tech.PrimaryLanguage}
			}
		}
		roles = []RoleInput{
			{
				Key:          "fullstack",
				Name:         name + " Fullstack",
				Repositories: []string{"."},
				NonBlocking:  false,
				Tech:         techList,
			},
		}
	}

	specsRepo := "openspec"
	domainContext := ""
	if tech != nil {
		if tech.SpecsRepository != "" {
			specsRepo = tech.SpecsRepository
		}
		domainContext = tech.DomainContext
	}

	return buildAxiomYamlWithRoles(name, topology, specsRepo, ".", domainContext, roles)
}

func buildAxiomYamlWithRoles(name, topology, specsRepo, root, domainContext string, roles []RoleInput) string {
	var sb strings.Builder
	sb.WriteString("workspace:\n")
	sb.WriteString(fmt.Sprintf("  name: %q\n", name))
	sb.WriteString(fmt.Sprintf("  topology: %q\n", topology))
	if specsRepo == "" {
		specsRepo = "openspec"
	}
	sb.WriteString(fmt.Sprintf("  specs_repository: %q\n", specsRepo))
	// root solo se escribe cuando se indica: el alta multirepo con repositorio de
	// specs propio no lo declara, como el espacio canónico.
	if root != "" {
		sb.WriteString(fmt.Sprintf("  root: %q\n", root))
	}
	sb.WriteString("\n")

	sb.WriteString("roles:\n")
	for _, r := range roles {
		roleKey := strings.TrimSpace(r.Key)
		if roleKey == "" {
			roleKey = slugify(r.Name)
		}
		sb.WriteString(fmt.Sprintf("  %s:\n", yamlKey(roleKey)))
		roleName := strings.TrimSpace(r.Name)
		if roleName == "" {
			roleName = strings.Title(roleKey)
		}
		sb.WriteString(fmt.Sprintf("    name: %q\n", roleName))

		gatePolicy := "blocking"
		if r.NonBlocking {
			// El vocabulario de multirole es blocking, deferred y optional: un rol
			// no bloqueante se escribe como deferred (nunca como advisory).
			gatePolicy = "deferred"
		}
		sb.WriteString(fmt.Sprintf("    gate_policy: %q\n", gatePolicy))

		sb.WriteString("    repositories:\n")
		repos := r.Repositories
		if len(repos) == 0 {
			repos = []string{"."}
		}
		for _, repoPath := range repos {
			sb.WriteString(fmt.Sprintf("      - path: %q\n", filepath.ToSlash(strings.TrimSpace(repoPath))))
		}

		if len(r.Tech) > 0 {
			sb.WriteString("    tech:\n")
			for _, t := range r.Tech {
				sb.WriteString(fmt.Sprintf("      - %q\n", strings.TrimSpace(t)))
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("governance:\n")
	sb.WriteString("  language: \"es\"\n")
	sb.WriteString("  shared_memory: \"engram\"\n")
	if strings.TrimSpace(domainContext) != "" {
		sb.WriteString("  context: |\n")
		for _, line := range strings.Split(domainContext, "\n") {
			sb.WriteString(fmt.Sprintf("    %s\n", line))
		}
	}

	return sb.String()
}

// registerProject registra el proyecto del alta en el hub y lo deja activo. Registra solo el
// nombre que dio la persona (H-151c): sin él, el hub toma workspace.name. Sin gestor devuelve el
// registro que tendría, con la misma regla de nombre.
func (ini *Initializer) registerProject(absPath, explicitName string, opts InitOptions) (WorkspaceRecord, error) {
	if ini.manager != nil {
		rec, err := ini.manager.RegisterWithWorktreePrefs(absPath, explicitName, opts.Topology, opts.WorktreePrefs)
		if err != nil {
			return WorkspaceRecord{}, fmt.Errorf("proyecto configurado pero no pudo registrarse en el Hub: %w", err)
		}
		_, _ = ini.manager.SetActive(rec.ID)
		return *rec, nil
	}
	name, _ := declaredIdentity(absPath, explicitName, opts.Topology)
	if name == "" {
		name = filepath.Base(absPath)
	}
	return WorkspaceRecord{
		ID:           slugify(name),
		Name:         name,
		Path:         absPath,
		Topology:     opts.Topology,
		IsConfigured: true,
	}, nil
}

// initAdoptionReport compone el informe de adopción del alta (RF-HUB-11): el plan del legado
// del repositorio de especificaciones (`sdd.legacy_sources` del axiom.yaml resultante, si lo
// declara), sus áreas con el cambio propuesto y la instrucción para lanzar la adopción desde
// el agente. Sin orígenes ni candidatos no hay informe; sin orígenes no hay áreas ni
// instrucción; un fallo del escaneo deja el informe ausente.
func initAdoptionReport(masterPath, workspaceRoot, configPath string) (*adoption.Summary, []AdoptionArea, string) {
	var legacy []string
	if decl := workspace.ReadDeclarations(configPath); decl.SDD != nil {
		legacy = decl.SDD.LegacySources
	}
	summary, planned, ok := adoptionSummary(workspaceRoot, legacy)
	if !ok || summary.Empty() {
		return nil, nil, ""
	}
	if summary.SourceCount == 0 {
		return &summary, nil, ""
	}
	areas := adoptionAreas(planned)
	return &summary, areas, adoptionInstructionFor(masterPath, areas)
}

// maxAdoptionAreas es el número de áreas que la instrucción del alta enumera.
const maxAdoptionAreas = 8

// adoptionInstructionFor compone la orden y la frase para el agente (RF-HUB-11): adoptar por
// áreas, un cambio SDD por sección H2 o por documento, con `scan --source`, porque un solo
// cambio para todo el repositorio no es revisable ni pasa `adopt check` (H-32). La ruta es la
// carpeta maestra, que `axiom archive adopt` resuelve al repositorio de especificaciones.
// areas no está vacía.
func adoptionInstructionFor(masterPath string, areas []AdoptionArea) string {
	listed := make([]string, 0, maxAdoptionAreas)
	for i, area := range areas {
		if i == maxAdoptionAreas {
			break
		}
		listed = append(listed, fmt.Sprintf("`%s` (cambio `%s`)", area.Source, area.Change))
	}
	more := ""
	if extra := len(areas) - len(listed); extra > 0 {
		more = fmt.Sprintf(" y %d más", extra)
	}
	master := pathquote.Quote(masterPath)
	first := areas[0]
	return fmt.Sprintf("Adopta los requisitos previos de este proyecto en OpenSpec por áreas: un cambio SDD por sección o documento, no todo el repositorio en un solo cambio. Áreas propuestas (%d): %s%s. Para cada área, crea su cambio SDD, ejecuta `axiom archive adopt scan --path %s --source <área> --change <cambio>` (por ejemplo, `axiom archive adopt scan --path %s --source %s --change %s`) y redacta la delta siguiendo la referencia de adopción de la skill sdd-spec; comprueba el resultado con `axiom archive adopt check --path %s --change <cambio>`, que solo exige la cobertura de esa área, y somete la compuerta `spec` a aprobación humana. Un documento que figure en los avisos es un área propia: adóptalo con `--source <documento>`.",
		len(areas), strings.Join(listed, ", "), more, master, master, pathquote.ShellWord(first.Source), first.Change, master)
}

// adoptionAreas asigna a cada área del plan su cambio propuesto (H-32): `adopcion-` y la
// sección (o el nombre del documento entero). Si dos áreas darían el mismo nombre, se usa la
// ruta del documento (seguida de la sección) y, si aún coinciden, un sufijo numérico.
func adoptionAreas(planned []adoption.Area) []AdoptionArea {
	base := make([]string, len(planned))
	count := map[string]int{}
	for i, a := range planned {
		base[i] = adoptionAreaSlug(a.Source[len(a.Document):])
		if base[i] == "" {
			base[i] = adoptionAreaSlug(path.Base(a.Document))
		}
		count[base[i]]++
	}
	used := map[string]bool{}
	areas := make([]AdoptionArea, 0, len(planned))
	for i, a := range planned {
		name := base[i]
		if count[name] > 1 {
			name = adoptionAreaSlug(a.Document)
			if a.Source != a.Document {
				name += "-" + base[i]
			}
		}
		change := "adopcion-" + name
		for n := 2; used[change]; n++ {
			change = fmt.Sprintf("adopcion-%s-%d", name, n)
		}
		used[change] = true
		areas = append(areas, AdoptionArea{Area: a, Change: change})
	}
	return areas
}

// adoptionAreaSlug pasa un ancla o un nombre de documento a un tramo de nombre de cambio: en
// minúsculas, sin extensión ni tildes, con cada tramo que no es letra ASCII ni dígito como un
// guion.
func adoptionAreaSlug(name string) string {
	name = strings.TrimPrefix(name, "#")
	if ext := path.Ext(name); ext != "" && !strings.ContainsAny(ext, " -") {
		name = strings.TrimSuffix(name, ext)
	}
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if folded, ok := adoptionAccentFold[r]; ok {
			r = folded
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
			continue
		}
		if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

// adoptionAccentFold quita la tilde de las vocales y de la ñ y la ç al componer el nombre del
// cambio, que solo admite ASCII.
var adoptionAccentFold = map[rune]rune{
	'á': 'a', 'à': 'a', 'ä': 'a', 'â': 'a', 'é': 'e', 'è': 'e', 'ë': 'e', 'ê': 'e',
	'í': 'i', 'ì': 'i', 'ï': 'i', 'î': 'i', 'ó': 'o', 'ò': 'o', 'ö': 'o', 'ô': 'o',
	'ú': 'u', 'ù': 'u', 'ü': 'u', 'û': 'u', 'ñ': 'n', 'ç': 'c',
}
