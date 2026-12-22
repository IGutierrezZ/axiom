package dashboard

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/cli"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/integrationstest"
	"github.com/IGutierrezZ/axiom/v4/internal/integrations/secrets"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

const dashboardCanary = "s3cr3t-CANARIO-9f8e7d"

// Rutas de solo lectura que el canario recorre. Cada una se pide con GET y su cuerpo no puede
// contener el valor de ningún secreto de integración (RF-INT-16).
var coveredRoutes = map[string]string{
	"/api/health":               "/api/health",
	"/api/projects":             "/api/projects",
	"/api/workspace":            "/api/workspace",
	"/api/settings":             "/api/settings",
	"/api/settings/personal":    "/api/settings/personal",
	"/api/integrations":         "/api/integrations",
	"/api/integrations/change":  "/api/integrations/change?name=x",
	"/api/increments":           "/api/increments",
	"/api/increments/":          "/api/increments/x",
	"/api/increments/gate/stop": "/api/increments/gate/stop?change=x",
	"/api/roles":                "/api/roles",
	"/api/handoffs":             "/api/handoffs",
	"/api/skills":               "/api/skills",
	"/api/skills/status":        "/api/skills/status",
	"/api/archive/specs":        "/api/archive/specs",
	"/api/archive/adoption":     "/api/archive/adoption",
	"/api/agents":               "/api/agents",
}

// Rutas registradas que el canario no recorre, cada una con su motivo. Ninguna lee el bloque
// integrations: de axiom.yaml, los ficheros de integraciones de la carpeta del cambio ni el
// almacén de secretos: o mutan estado (POST) o consultan otra fuente.
var excludedRoutes = map[string]string{
	"/api/projects/switch":                "mutación (POST): cambia el proyecto activo",
	"/api/projects/add":                   "mutación (POST): registra un proyecto en el hub",
	"/api/projects/init":                  "mutación (POST): inicializa un proyecto",
	"/api/projects/inspect":               "describe una carpeta para el alta: del bloque integrations: solo devuelve los identificadores de los plugins activos, nunca sus valores; no consulta el almacén de secretos",
	"/api/adapters":                       "lista los adaptadores de agentes del sistema; no lee el proyecto",
	"/api/agents/install":                 "mutación (POST): instala un agente en el proyecto",
	"/api/projects/active/worktree-prefs": "preferencias personales de worktrees del hub",
	"/api/integrations/secret":            "mutación (POST): guarda el PAT en el almacén; responde solo la procedencia (TestIntegrationsAPINeverEchoesTheSecret lo ejercita con centinela)",
	"/api/integrations/secret/delete":     "mutación (POST): elimina el PAT del almacén; responde solo la procedencia (TestIntegrationsAPINeverEchoesTheSecret lo ejercita con centinela)",
	"/api/integrations/connect":           "mutación (POST): resuelve y persiste la identidad por la pasarela; errores redactados (TestIntegrationsAPINeverEchoesTheSecret lo ejercita con centinela)",
	"/api/integrations/discover":          "POST bajo demanda: devuelve el descubrimiento del plugin, sin secretos (TestIntegrationsAPINeverEchoesTheSecret lo ejercita con centinela)",
	"/api/integrations/start":             "mutación (POST): alta desde un work item (fase 1, ensure, carpeta, fase 2); errores redactados y nunca copia texto del work item (TestWorkItemStartGatewayErrorsAreRedacted lo ejercita con centinela)",
	"/api/integrations/start/discard":     "mutación (POST): retira solo el staging de un alta fallida, con confirm obligatorio; no lee secretos (TestWorkItemDiscardRequiresConfirmAndOnlyDiscardsTheStaging)",
	"/api/fs/directories":                 "exploración de directorios del sistema de ficheros",
	"/api/fs/native-picker":               "selector nativo de carpetas del sistema",
	"/api/workspace/specs/sync-status":    "estado de git del repositorio de specs; no lee integraciones",
	"/api/branch/stale":                   "entradas obsoletas del registro local de ramas; no lee integraciones",
	"/api/branch/stale/resolve":           "mutación (POST): ejecuta done o ensure sobre una entrada obsoleta; no lee integraciones",
	"/api/workspace/repos/sync-status":    "estado de git de los repositorios del proyecto; no lee integraciones",
	"/api/workspace/repos/fetch":          "mutación (POST): git fetch de los repositorios del proyecto, a lo sumo cada 5 minutos por repositorio",
	"/api/workspace/repos/pull":           "mutación (POST): git pull --ff-only de un repositorio del proyecto, por id del servidor",
	"/api/increments/verify":              "mutación (POST): lanza la verificación",
	"/api/increments/marks":               "mutación (POST): añade una marca de ejecución a pruebas-estado.yaml",
	"/api/increments/marks/publish":       "mutación (POST): publica las marcas de pruebas al remoto de specs",
	"/api/increments/gate":                "mutación (POST): registra la decisión de una puerta; los avisos del despacho de integración salen redactados (TestGateRoutesNeverEchoTheSecret lo ejercita con centinela)",
	"/api/increments/gate/publish":        "mutación (POST): publica los documentos del cambio en su rama atada; no lee secretos (TestGateRoutesNeverEchoTheSecret lo ejercita con centinela)",
	"/api/increments/migrate-cumulative":  "mutación (POST): migra el sumidero acumulativo",
	"/api/skills/inbox":                   "buzón de skills propuestas; no lee integraciones",
	"/api/skills/scan":                    "mutación (POST): escanea tecnologías",
	"/api/skills/approve":                 "mutación (POST): aprueba una skill",
	"/api/skills/reject":                  "mutación (POST): descarta una skill",
	"/api/archive/specs/":                 "especificación viva por dominio de openspec/specs; no lee integraciones",
	"/api/explainer":                      "sirve solo resumen-spec.html o resumen-design.html de la carpeta del cambio; no lee integraciones",
	"/api/ecosystem/doctor":               "diagnóstico del ecosistema de la máquina",
	"/api/ecosystem/doctor/action":        "mutación (POST): ejecuta una acción de remedio de la lista cerrada",
	"/api/ecosystem/doctor/bundle":        "zip comprimido que el canario no lee: no consulta el llavero, y su anonimización la cubre TestEcosystemDoctorBundleIsAnonymous",
	"/api/ecosystem/sync":                 "mutación (POST): sincroniza agentes",
	"/api/ecosystem/upgrade":              "mutación (POST): actualiza herramientas",
	"/api/ecosystem/upgrade/min-version":  "proyectos registrados y su axiom.min_version; no lee integraciones",
	"/api/ecosystem/backups":              "lista copias de seguridad de la máquina",
	"/api/ecosystem/backups/create":       "mutación (POST): crea una copia",
	"/api/ecosystem/backups/restore":      "mutación (POST): restaura una copia",
	"/api/ecosystem/backups/pin":          "mutación (POST): fija o suelta una copia",
	"/api/ecosystem/models":               "catálogo de modelos de agentes",
	"/api/system/version":                 "versión del binario",
	"/api/system/version/main":            "versión del binario frente a la cabeza de main; no lee integraciones",
	"/api/system/update":                  "mutación (POST): actualiza Axiom",
	"/api/system/update/status":           "estado de una actualización en curso",
	"/api/system/restart":                 "mutación (POST): reinicia el dashboard con la última versión",
	"/api/session/challenge":              "reto de identidad público: firma el nonce de la CLI con el secreto, sin revelarlo (TestChallengeVerifiesAndIsBoundToPort)",
	"/auth":                               "canje del código de un solo uso por la cookie de sesión; no lee integraciones",
	"/icons/icon-192.png":                 "recurso estático",
	"/icons/icon-512.png":                 "recurso estático",
	"/icons/icon-maskable-512.png":        "recurso estático",
	"/":                                   "recursos estáticos del panel",
	"/manual/":                            "manual embebido: HTML público del binario, sin datos del proyecto",
	"/manual/videos/":                     "portadas embebidas y MP4 descargados del manual: ficheros públicos del repositorio",
	"/api/manual/videos":                  "estado de los vídeos del manual (ids, tamaños y progreso); no lee el proyecto ni el almacén de secretos",
	"/api/manual/videos/download":         "mutación (POST): descarga de GitHub los vídeos del manual",
}

// registeredRoutes lee las rutas que registran los ficheros de producción del paquete
// (s.mux.HandleFunc / s.mux.Handle): server.go y los que registran rutas propias, como manual.go.
func registeredRoutes(t *testing.T) []string {
	t.Helper()
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listar los ficheros del paquete: %v", err)
	}
	var routes []string
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), source, nil, 0)
		if err != nil {
			t.Fatalf("parsear %s: %v", source, err)
		}
		routes = append(routes, routesIn(file)...)
	}
	sort.Strings(routes)
	return routes
}

// routesIn devuelve las rutas literales registradas con HandleFunc o Handle en un fichero.
func routesIn(file *ast.File) []string {
	var routes []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || (selector.Sel.Name != "HandleFunc" && selector.Sel.Name != "Handle") {
			return true
		}
		if literal, ok := call.Args[0].(*ast.BasicLit); ok && literal.Kind == token.STRING {
			if route, err := strconv.Unquote(literal.Value); err == nil {
				routes = append(routes, route)
			}
		}
		return true
	})
	sort.Strings(routes)
	return routes
}

// La guarda falla si aparece una ruta nueva sin clasificar como cubierta o excluida con motivo.
func TestEveryDashboardRouteIsClassifiedForTheSecretsCanary(t *testing.T) {
	t.Parallel()
	routes := registeredRoutes(t)
	if len(routes) < 20 {
		t.Fatalf("la lectura de server.go solo encontró %d rutas: %v", len(routes), routes)
	}
	for _, route := range routes {
		_, covered := coveredRoutes[route]
		reason, excluded := excludedRoutes[route]
		switch {
		case covered && excluded:
			t.Errorf("la ruta %s está en las dos listas", route)
		case !covered && !excluded:
			t.Errorf("la ruta %s no está clasificada: añádela a coveredRoutes (y al canario) o a excludedRoutes con su motivo", route)
		case excluded && strings.TrimSpace(reason) == "":
			t.Errorf("la ruta %s excluida necesita un motivo", route)
		}
	}
	registered := map[string]bool{}
	for _, route := range routes {
		registered[route] = true
	}
	for route := range coveredRoutes {
		if !registered[route] {
			t.Errorf("la ruta cubierta %s ya no existe en server.go", route)
		}
	}
	for route := range excludedRoutes {
		if !registered[route] {
			t.Errorf("la ruta excluida %s ya no existe en server.go", route)
		}
	}
}

func TestNoReadOnlyDashboardRouteReturnsAnIntegrationSecret(t *testing.T) {
	ws := workspacetest.Embedded(t, ".")
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "axiom.yaml"),
		"workspace:\n  name: ejemplo\n  topology: monorepo-embedded\n  specs_repository: .\nroles:\n  core:\n    name: Core\n    repositories:\n      - path: .\nintegrations:\n  fake:\n    project: p\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "x", "proposal.md"), "# x\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "x", ".integrations-outbox.yaml"), "schema: axiom.integrations-outbox/v1\nchange: x\n")
	workspacetest.WriteFile(t, filepath.Join(ws.Home, "changes", "archive", "2026-01-01-viejo", "proposal.md"), "# viejo\n")

	memory := integrationstest.Install(t, integrationstest.NewFake())
	if err := memory.Set(context.Background(), secrets.Ref{Plugin: "fake", Name: "token"}, secrets.NewSecret(dashboardCanary)); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AXIOM_INTEGRATION_FAKE_TOKEN", dashboardCanary)

	// Cadena completa de seguridad (handler()) con Host local: la que sirve el proceso real.
	svc := NewService(ws.Master)
	svc.SetGatesGateway(cli.NewGatesGateway())
	handler := NewServer(svc).authedHandler()
	paths := make([]string, 0, len(coveredRoutes))
	for _, path := range coveredRoutes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Host = "127.0.0.1"
		handler.ServeHTTP(recorder, request)
		if body := recorder.Body.String(); strings.Contains(body, dashboardCanary) {
			t.Errorf("GET %s devuelve el valor del secreto de integración", path)
		}
		for key, values := range recorder.Header() {
			for _, value := range values {
				if strings.Contains(value, dashboardCanary) {
					t.Errorf("GET %s lleva el secreto en la cabecera %s", path, key)
				}
			}
		}
	}
}
