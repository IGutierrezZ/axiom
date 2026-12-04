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
