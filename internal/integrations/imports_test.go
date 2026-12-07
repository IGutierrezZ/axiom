package integrations

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "github.com/IGutierrezZ/axiom/v4/"

// repoRoot es la raíz del módulo: este paquete vive en internal/integrations.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("raíz del módulo: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("no se encuentra go.mod en %s: %v", root, err)
	}
	return root
}

// nonTestImports devuelve, por fichero .go que no es de prueba bajo dir (recursivo), sus
// importaciones.
func nonTestImports(t *testing.T, dir string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				return err
			}
			out[path] = append(out[path], p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("recorrer %s: %v", dir, err)
	}
	return out
}

// importers devuelve los ficheros bajo dir que importan alguna ruta que cumpla match.
func importers(t *testing.T, dir string, match func(string) bool) []string {
	t.Helper()
	var found []string
	for file, imports := range nonTestImports(t, dir) {
		for _, p := range imports {
			if match(p) {
				found = append(found, file)
				break
			}
		}
	}
	sort.Strings(found)
	return found
}

func pkg(rel string) func(string) bool {
	full := modulePath + rel
	return func(p string) bool { return p == full || strings.HasPrefix(p, full+"/") }
}

// pkgExact coincide solo con el paquete exacto (sin subpaquetes).
func pkgExact(rel string) func(string) bool {
	full := modulePath + rel
	return func(p string) bool { return p == full }
}

func assertNoImporters(t *testing.T, dir string, match func(string) bool, rule string) {
	t.Helper()
	if found := importers(t, dir, match); len(found) != 0 {
		t.Errorf("regla de importaciones incumplida (%s): %s", rule, strings.Join(found, ", "))
	}
}

func TestImportsDirection(t *testing.T) {
	root := repoRoot(t)

	t.Run("manifest solo importa la biblioteca estándar", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "integrations", "manifest"),
			func(p string) bool { return strings.Contains(strings.SplitN(p, "/", 2)[0], ".") },
			"manifest es una hoja pura")
	})

	t.Run("internal/integrations no importa internal/cli", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "integrations"), pkg("internal/cli"),
			"el núcleo no depende de la capa de verbos")
	})

	t.Run("ni internal/dashboard ni internal/update/upgrade importan internal/cli", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "dashboard"), pkg("internal/cli"),
			"el panel recibe de cmd/axiom las órdenes de la CLI (dashboard.SetCommands)")
		assertNoImporters(t, filepath.Join(root, "internal", "update", "upgrade"), pkg("internal/cli"),
			"el actualizador solo necesita el canal, que vive en internal/channel")
	})

	t.Run("ni internal/dashboard ni internal/update/upgrade dependen de internal/cli por otra vía", func(t *testing.T) {
		for _, from := range []string{"internal/dashboard", "internal/update/upgrade"} {
			if chain := importChain(t, root, from, pkg("internal/cli")); chain != nil {
				t.Errorf("%s depende de internal/cli en producción: %s. Inyecta lo que necesite con "+
					"dashboard.SetCommands o llévalo a un paquete que no dependa de la CLI",
					from, strings.Join(chain, " → "))
			}
		}
	})

	t.Run("internal/branch no importa internal/integrations", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "branch"), pkg("internal/integrations"),
			"el motor de ramas no conoce las integraciones")
	})

	t.Run("internal/workspace no importa internal/integrations salvo manifest", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "workspace"), func(p string) bool {
			return pkg("internal/integrations")(p) && !pkgExact("internal/integrations/manifest")(p)
		}, "workspace solo puede depender de la hoja manifest")
	})

	t.Run("internal/settings solo importa la hoja manifest de integraciones", func(t *testing.T) {
		assertNoImporters(t, filepath.Join(root, "internal", "settings"), func(p string) bool {
			return pkg("internal/integrations")(p) && !pkgExact("internal/integrations/manifest")(p)
		}, "settings solo puede depender de la hoja manifest")
	})

	t.Run("solo internal/integrations/secrets importa go-keyring", func(t *testing.T) {
		isKeyring := func(p string) bool {
			return p == "github.com/zalando/go-keyring" || strings.HasPrefix(p, "github.com/zalando/go-keyring/")
		}
		for _, top := range []string{"internal", "cmd"} {
			for _, user := range importers(t, filepath.Join(root, top), isKeyring) {
				if !strings.Contains(filepath.ToSlash(user), "/internal/integrations/secrets/") {
					t.Errorf("%s importa go-keyring: solo internal/integrations/secrets puede hacerlo", user)
				}
			}
		}
	})

	t.Run("secrets no importa internal/integrations ni workspace", func(t *testing.T) {
		dir := filepath.Join(root, "internal", "integrations", "secrets")
		assertNoImporters(t, dir, pkgExact("internal/integrations"), "secrets no importa el núcleo")
		assertNoImporters(t, dir, pkg("internal/workspace"), "secrets no importa workspace")
	})
}

// TestImportsCheckerDetectsViolations fija que el comprobador no es vacuo: sobre un árbol con
// una importación prohibida la detecta.
func TestImportsCheckerDetectsViolations(t *testing.T) {
	dir := t.TempDir()
	bad := "package x\n\nimport _ \"" + modulePath + "internal/cli\"\n"
	ok := "package y\n\nimport _ \"fmt\"\n"
	test := "package x\n\nimport _ \"" + modulePath + "internal/cli\"\n"
	for name, src := range map[string]string{"bad.go": bad, "ok.go": ok, "bad_test.go": test} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found := importers(t, dir, pkg("internal/cli"))
	if len(found) != 1 || filepath.Base(found[0]) != "bad.go" {
		t.Fatalf("debe detectar solo bad.go (los ficheros de prueba no cuentan), obtuvo %v", found)
	}
	if got := importers(t, dir, pkgExact("internal/clix")); len(got) != 0 {
		t.Fatalf("pkgExact no debe coincidir con otro paquete: %v", got)
	}
}

// importChain devuelve la cadena de importaciones de producción que lleva del paquete from
// (relativo al módulo) a uno que cumpla match, o nil si no hay ninguna. Recorre solo paquetes del
// módulo y, de cada uno, sus ficheros .go que no son de prueba, sin mirar etiquetas de
// compilación: el grafo resultante incluye el de cualquier plataforma.
func importChain(t *testing.T, root, from string, match func(string) bool) []string {
	t.Helper()
	start := modulePath + from
	parent := map[string]string{start: ""}
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(current, modulePath)))
		for _, p := range packageImports(t, dir) {
			if _, seen := parent[p]; seen || !strings.HasPrefix(p, modulePath) {
				continue
			}
			parent[p] = current
			if match(p) {
				var chain []string
				for at := p; at != ""; at = parent[at] {
					chain = append([]string{strings.TrimPrefix(at, modulePath)}, chain...)
				}
				return chain
			}
			queue = append(queue, p)
		}
	}
	return nil
}

// packageImports devuelve, ordenadas y sin repetir, las importaciones de los ficheros .go que no
// son de prueba de dir, sin bajar a sus subcarpetas: las de un solo paquete.
func packageImports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("leer %s: %v", dir, err)
	}
	seen := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("analizar %s: %v", path, err)
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("importación de %s: %v", path, err)
			}
			seen[p] = true
		}
	}
	imports := make([]string, 0, len(seen))
	for p := range seen {
		imports = append(imports, p)
	}
	sort.Strings(imports)
	return imports
}

// TestImportChainDetectsTransitiveDependency fija que la guarda transitiva no es vacua: en un
// módulo de prueba a → b → internal/cli, con a → internal/cli solo en una prueba, la detecta por
// b y no por la prueba.
func TestImportChainDetectsTransitiveDependency(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"internal/a/a.go":      "package a\n\nimport _ \"" + modulePath + "internal/b\"\n",
		"internal/a/a_test.go": "package a\n\nimport _ \"" + modulePath + "internal/cli\"\n",
		"internal/b/b.go":      "package b\n\nimport (\n\t_ \"fmt\"\n\t_ \"" + modulePath + "internal/cli\"\n)\n",
		"internal/cli/cli.go":  "package cli\n",
		"internal/c/c.go":      "package c\n\nimport _ \"" + modulePath + "internal/a/sub\"\n",
		"internal/a/sub/s.go":  "package sub\n",
	}
	for name, src := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := importChain(t, root, "internal/a", pkg("internal/cli"))
	if want := []string{"internal/a", "internal/b", "internal/cli"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("cadena = %v, quiero %v", got, want)
	}
	if got := importChain(t, root, "internal/c", pkg("internal/cli")); got != nil {
		t.Fatalf("internal/c no depende de internal/cli (un subpaquete no arrastra a su padre): %v", got)
	}
}

// usersOf devuelve los ficheros que no son de prueba bajo dir que usan el identificador
// <pkgName>.<symbol> (por ejemplo kickoff.RefuseArchivedWriteExceptLocalState).
func usersOf(t *testing.T, dir, pkgName, symbol string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		if err != nil {
			return err
		}
		used := false
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == symbol {
				if id, ok := sel.X.(*ast.Ident); ok && id.Name == pkgName {
					used = true
				}
			}
			return !used
		})
		if used {
			found = append(found, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("recorrer %s: %v", dir, err)
	}
	sort.Strings(found)
	return found
}

// TestOnlyIntegrationsUsesTheArchivedWriteGuard fija la excepción acotada de MODIFIED REQ-21.18: la
// guarda hermana que autoriza la cola bajo archive/ solo la llama internal/integrations (D-18).
func TestOnlyIntegrationsUsesTheArchivedWriteGuard(t *testing.T) {
	root := repoRoot(t)
	allowed := filepath.Join(root, "internal", "integrations") + string(filepath.Separator)
	allowedUsers := 0
	for _, top := range []string{"internal", "cmd"} {
		for _, user := range usersOf(t, filepath.Join(root, top), "kickoff", "RefuseArchivedWriteExceptLocalState") {
			if !strings.HasPrefix(user, allowed) {
				t.Errorf("%s usa kickoff.RefuseArchivedWriteExceptLocalState: solo internal/integrations puede hacerlo", user)
				continue
			}
			allowedUsers++
		}
	}
	// Desde la cola local, internal/integrations es el único importador: la guarda no queda sin uso.
	if allowedUsers == 0 {
		t.Error("internal/integrations debe usar kickoff.RefuseArchivedWriteExceptLocalState antes de cada escritura en una carpeta del cambio")
	}
}

func TestUsersOfDetectsTheSymbol(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"uses.go":      "package x\n\nimport \"example.test/kickoff\"\n\nvar _ = kickoff.RefuseArchivedWriteExceptLocalState\n",
		"other.go":     "package x\n\nimport \"example.test/kickoff\"\n\nvar _ = kickoff.RefuseArchivedRoot\n",
		"uses_test.go": "package x\n\nimport \"example.test/kickoff\"\n\nvar _ = kickoff.RefuseArchivedWriteExceptLocalState\n",
	}
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	found := usersOf(t, dir, "kickoff", "RefuseArchivedWriteExceptLocalState")
	if len(found) != 1 || filepath.Base(found[0]) != "uses.go" {
		t.Fatalf("debe detectar solo uses.go, obtuvo %v", found)
	}
}

// dirImports devuelve las importaciones de los ficheros .go que no son de prueba directamente en
// dir (sin recursión de directorio).
func dirImports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("leer %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("leer %s: %v", path, err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, src, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parsear %s: %v", path, err)
		}
		for _, imp := range f.Imports {
			p, err := strconv.Unquote(imp.Path.Value)
			if err != nil {
				t.Fatalf("importación ilegible en %s: %v", path, err)
			}
			out = append(out, p)
		}
	}
	return out
}

// reachablePackages recorre el grafo de paquetes del módulo desde startRel (ruta relativa a la raíz
// del módulo) y devuelve las rutas relativas de todos los paquetes alcanzables, directa o
// transitivamente, a través de ficheros que no son de prueba. Solo sigue importaciones con el
// prefijo modulePrefix; las demás (biblioteca estándar, terceros) no aportan paquetes del módulo.
func reachablePackages(t *testing.T, moduleDir, modulePrefix, startRel string) map[string]bool {
	t.Helper()
	seen := map[string]bool{}
	queue := []string{startRel}
	for len(queue) > 0 {
		rel := queue[0]
		queue = queue[1:]
		if seen[rel] {
			continue
		}
		seen[rel] = true
		for _, p := range dirImports(t, filepath.Join(moduleDir, filepath.FromSlash(rel))) {
			if strings.HasPrefix(p, modulePrefix) {
				queue = append(queue, strings.TrimPrefix(p, modulePrefix))
			}
		}
	}
	return seen
}

func TestAdapterAssemblyImportRules(t *testing.T) {
	root := repoRoot(t)

	t.Run("(a) el paquete raíz no importa transitivamente azuredevops ni builtin", func(t *testing.T) {
		reached := reachablePackages(t, root, modulePath, "internal/integrations")
		if !reached["internal/integrations/manifest"] {
			t.Fatal("el recorrido transitivo debería alcanzar manifest: la regla sería vacua")
		}
		for rel := range reached {
			if rel == "internal/integrations/builtin" ||
				rel == "internal/integrations/azuredevops" ||
				strings.HasPrefix(rel, "internal/integrations/azuredevops/") {
				t.Errorf("internal/integrations alcanza %s: el núcleo no puede conocer los adaptadores", rel)
			}
		}
	})

	t.Run("(b) solo builtin y adotest importan azuredevops", func(t *testing.T) {
		sep := string(filepath.Separator)
		allowed := []string{
			filepath.Join(root, "internal", "integrations", "builtin") + sep,
			filepath.Join(root, "internal", "integrations", "azuredevops", "adotest") + sep,
			// El propio paquete y sus subpaquetes no se importan a sí mismos como adaptador.
			filepath.Join(root, "internal", "integrations", "azuredevops") + sep,
		}
		for _, top := range []string{"internal", "cmd"} {
			for _, user := range importers(t, filepath.Join(root, top), pkg("internal/integrations/azuredevops")) {
				ok := false
				for _, prefix := range allowed {
					if strings.HasPrefix(user, prefix) {
						ok = true
					}
				}
				if !ok {
					t.Errorf("%s importa azuredevops: solo builtin y azuredevops/adotest pueden hacerlo", user)
				}
			}
		}
	})

	t.Run("(c) identitystore solo importa la biblioteca estándar, system y filemerge", func(t *testing.T) {
		dir := filepath.Join(root, "internal", "integrations", "identitystore")
		if _, err := os.Stat(dir); err != nil {
			t.Skip("identitystore todavía no existe (llega en la unidad 5)")
		}
		for file, imports := range nonTestImports(t, dir) {
			for _, p := range imports {
				if !strings.Contains(strings.SplitN(p, "/", 2)[0], ".") {
					continue // biblioteca estándar
				}
				if p == modulePath+"internal/system" || p == modulePath+"internal/components/filemerge" {
					continue
				}
				t.Errorf("%s importa %q: identitystore solo admite la biblioteca estándar, internal/system e internal/components/filemerge", file, p)
			}
		}
	})
}

// TestReachablePackagesIsTransitiveAndNotVacuous fija que el recorrido transitivo detecta una
// violación sembrada dos saltos más allá y que ignora los ficheros de prueba.
func TestReachablePackagesIsTransitiveAndNotVacuous(t *testing.T) {
	const prefix = "example.test/mod/"
	dir := t.TempDir()
	layout := map[string]string{
		"a/a.go":      "package a\n\nimport _ \"" + prefix + "b\"\n",
		"b/b.go":      "package b\n\nimport (\n\t_ \"fmt\"\n\t_ \"" + prefix + "bad\"\n)\n",
		"bad/bad.go":  "package bad\n",
		"lonely/l.go": "package lonely\n",
		"a/a_test.go": "package a\n\nimport _ \"" + prefix + "lonely\"\n",
	}
	for name, src := range layout {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := reachablePackages(t, dir, prefix, "a")
	for _, want := range []string{"a", "b", "bad"} {
		if !got[want] {
			t.Errorf("%s debe ser alcanzable: %v", want, got)
		}
	}
	if got["lonely"] {
		t.Error("una importación solo de prueba no cuenta")
	}
}
