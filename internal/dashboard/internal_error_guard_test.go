package dashboard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// serverErrorStatusNames son las constantes de net/http con un estado 5xx.
var serverErrorStatusNames = map[string]bool{
	"StatusInternalServerError":           true,
	"StatusNotImplemented":                true,
	"StatusBadGateway":                    true,
	"StatusServiceUnavailable":            true,
	"StatusGatewayTimeout":                true,
	"StatusHTTPVersionNotSupported":       true,
	"StatusVariantAlsoNegotiates":         true,
	"StatusInsufficientStorage":           true,
	"StatusLoopDetected":                  true,
	"StatusNotExtended":                   true,
	"StatusNetworkAuthenticationRequired": true,
}

// mentionsServerErrorStatus dice si el nodo nombra un estado 5xx: una constante http.Status* o un
// literal entero entre 500 y 599.
func mentionsServerErrorStatus(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(node ast.Node) bool {
		switch v := node.(type) {
		case *ast.SelectorExpr:
			if pkg, ok := v.X.(*ast.Ident); ok && pkg.Name == "http" && serverErrorStatusNames[v.Sel.Name] {
				found = true
			}
		case *ast.BasicLit:
			if v.Kind == token.INT {
				if code, err := strconv.Atoi(v.Value); err == nil && code >= 500 && code <= 599 {
					found = true
				}
			}
		}
		return !found
	})
	return found
}

// callsErrorText dice si el nodo llama a un método `Error()` sin argumentos: el texto de un error.
func callsErrorText(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok && len(call.Args) == 0 {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Error" {
				found = true
			}
		}
		return !found
	})
	return found
}

// errorTextInServerErrors devuelve las posiciones donde una misma expresión mezcla un estado 5xx con
// el texto de un error: los argumentos de una llamada, los campos de un literal compuesto o los dos
// lados de una asignación. Es una comprobación sintáctica: no sigue el valor por variables.
func errorTextInServerErrors(fset *token.FileSet, file *ast.File) []string {
	var found []string
	report := func(n ast.Node, parts []ast.Expr) {
		status, text := false, false
		for _, part := range parts {
			status = status || mentionsServerErrorStatus(part)
			text = text || callsErrorText(part)
		}
		if status && text {
			found = append(found, fset.Position(n.Pos()).String())
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch v := node.(type) {
		case *ast.CallExpr:
			report(v, v.Args)
		case *ast.CompositeLit:
			report(v, v.Elts)
		case *ast.AssignStmt:
			report(v, append(append([]ast.Expr{}, v.Lhs...), v.Rhs...))
		}
		return true
	})
	return found
}

// Ninguna respuesta 5xx del panel lleva el texto de un error: los errores internos pasan por
// respondError o internalErrorMessage, que los registran en ui.log y responden con una referencia.
func TestNoErrorTextInServerErrorResponses(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var found []string
	parsed := 0
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		parsed++
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		found = append(found, errorTextInServerErrors(fset, file)...)
	}
	if parsed == 0 {
		t.Fatal("la guarda no encontró ficheros de producción que examinar")
	}
	sort.Strings(found)
	if len(found) > 0 {
		t.Errorf("respuestas 5xx con el texto de un error; usa respondError o internalErrorMessage (internal_error.go):\n%s", strings.Join(found, "\n"))
	}
}

// portErrorReader es la única función de producción que puede leer un *integrations.PortError: la
// excepción a la regla de los 5xx (RF-WEB-57) queda acotada a ella.
const portErrorReader = "trackerFailureLead"

// portErrorReadsOutsideTheException devuelve las posiciones donde el fichero nombra
// integrations.PortError fuera de la función portErrorReader.
func portErrorReadsOutsideTheException(fset *token.FileSet, file *ast.File) []string {
	var found []string
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == portErrorReader {
			continue
		}
		ast.Inspect(decl, func(node ast.Node) bool {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Sel.Name == "PortError" {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "integrations" {
					found = append(found, fset.Position(sel.Pos()).String())
				}
			}
			return true
		})
	}
	return found
}

// Solo trackerFailureLead lee un *integrations.PortError en el panel: cualquier otro uso podría llevar
// a una respuesta 5xx un texto que no pasó por la auditoría de rutas locales.
func TestOnlyTrackerFailureLeadReadsAPortError(t *testing.T) {
	t.Parallel()
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var found []string
	readers := 0
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == portErrorReader {
				readers++
			}
		}
		found = append(found, portErrorReadsOutsideTheException(fset, file)...)
	}
	if readers != 1 {
		t.Errorf("se esperaba una función %s en el paquete; hay %d", portErrorReader, readers)
	}
	sort.Strings(found)
	if len(found) > 0 {
		t.Errorf("integrations.PortError fuera de %s (internal_error.go):\n%s", portErrorReader, strings.Join(found, "\n"))
	}
}

// La guarda de la excepción detecta un PortError en otra función o en una variable de paquete y
// deja pasar el de trackerFailureLead.
func TestPortErrorGuardFindsReadsOutsideTheException(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"func f(err error) string {\n\tvar p *integrations.PortError\n\t_ = errors.As(err, &p)\n\treturn p.Message\n}": true,
		"var p = &integrations.PortError{}":                                              true,
		"func trackerFailureLead() { var p *integrations.PortError; _ = p }":             false,
		"func (s *Server) trackerFailureLead() { var p *integrations.PortError; _ = p }": true,
	}
	for src, want := range cases {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "p.go", "package p\n\n"+src+"\n", 0)
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		if got := len(portErrorReadsOutsideTheException(fset, file)) > 0; got != want {
			t.Errorf("%s: detectado = %v, se esperaba %v", src, got, want)
		}
	}
}

// La guarda detecta cada forma de devolver el texto de un error con un 5xx y deja pasar los 4xx y
// las llamadas a la función común.
func TestErrorTextGuardFindsEachServerErrorShape(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		`s.respondJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})`:    true,
		`http.Error(w, err.Error(), http.StatusInternalServerError)`:                                   true,
		`s.respondJSON(w, nameErrorStatus(err, http.StatusInternalServerError), body(err.Error()))`:    true,
		`marksRefuse(http.StatusInternalServerError, "c", "no se pudo: "+err.Error(), "")`:             true,
		`workItemFail(http.StatusBadGateway, "c", redact(err.Error()))`:                                true,
		`s.respondJSON(w, 500, map[string]string{"error": err.Error()})`:                               true,
		`_ = MarksRefusal{HTTPStatus: http.StatusServiceUnavailable, Message: err.Error()}`:            true,
		`status, code, message := http.StatusInternalServerError, "c", err.Error()`:                    true,
		`s.respondJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})`:             false,
		`s.respondError(w, http.StatusInternalServerError, "c", err)`:                                  false,
		`body.Error = s.internalErrorMessage("no se pudo", "c", err)`:                                  false,
		`s.respondJSON(w, http.StatusInternalServerError, map[string]string{"error": "mensaje fijo"})`: false,
	}
	for stmt, want := range cases {
		src := fmt.Sprintf("package p\n\nfunc f() {\n\t%s\n}\n", stmt)
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "p.go", src, 0)
		if err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
		if got := len(errorTextInServerErrors(fset, file)) > 0; got != want {
			t.Errorf("%s: detectado = %v, se esperaba %v", stmt, got, want)
		}
	}
}
