package builtin

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/integrations"
)

// localAccessImports son los paquetes con los que un plugin podría leer o escribir el disco o
// arrancar procesos: el texto de sus errores llevaría rutas locales.
var localAccessImports = map[string]bool{
	"io/fs":         true,
	"io/ioutil":     true,
	"os":            true,
	"os/exec":       true,
	"os/user":       true,
	"path/filepath": true,
	"syscall":       true,
}

// pluginModuleImports son los paquetes del módulo que un plugin puede importar: el contrato de
// puertos, el catálogo y la fuente de secretos. Los fallos de secretos llegan tipados y el panel los
// traduce antes que el *integrations.PortError.
var pluginModuleImports = map[string]bool{
	"internal/integrations":          true,
	"internal/integrations/manifest": true,
	"internal/integrations/secrets":  true,
}

// El panel muestra el texto de un *integrations.PortError en el 502 integration_failed (RF-WEB-57).
// Ese texto no puede llevar rutas locales porque ningún plugin compilado toca el disco ni arranca
// procesos: todo su trabajo es HTTP contra el servicio externo. Un plugin nuevo o una dependencia
// nueva hace fallar esta prueba hasta que se revise su texto de error.
func TestCompiledPluginsDoNotTouchLocalFilesOrProcesses(t *testing.T) {
	t.Parallel()
	module := strings.TrimSuffix(reflect.TypeOf(integrations.PortError{}).PkgPath(), "/internal/integrations")
	root := filepath.Join("..", "..", "..")
	for _, p := range Plugins() {
		typ := reflect.TypeOf(p)
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		rel, ok := strings.CutPrefix(typ.PkgPath(), module+"/")
		if !ok {
			t.Fatalf("el plugin %s no está en el módulo %s: %s", p.Manifest().ID, module, typ.PkgPath())
		}
		paths, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(rel), "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		parsed := 0
		for _, path := range paths {
			if strings.HasSuffix(path, "_test.go") {
				continue
			}
			parsed++
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			for _, spec := range file.Imports {
				imp, _ := strconv.Unquote(spec.Path.Value)
				if localAccessImports[imp] {
					t.Errorf("%s importa %s: el texto de sus errores podría llevar rutas locales al panel", path, imp)
				}
				if inner, ok := strings.CutPrefix(imp, module+"/"); ok && !pluginModuleImports[inner] {
					t.Errorf("%s importa %s: revisa si su texto de error puede llevar rutas locales y añádelo a pluginModuleImports", path, imp)
				}
			}
		}
		if parsed == 0 {
			t.Errorf("no se encontraron ficheros de producción del plugin %s en %s", p.Manifest().ID, rel)
		}
	}
}
