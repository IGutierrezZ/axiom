package sizeratchet

// Trinquete de tamaños, como el de código muerto (scripts/deadcode-ratchet.sh):
// no exige trocear lo que ya es grande, pero impide que crezca y que aparezca
// algo nuevo igual de grande.
//
// Mide los ficheros .go de producción (sin _test.go, sin los generados, sin
// testdata ni directorios ocultos) de más de fileLineLimit líneas y las
// funciones y métodos de funcLineLimit líneas o más, de la palabra func a la
// llave de cierre. Lee los ficheros con go/parser sin mirar las etiquetas de
// compilación, así que el resultado es el mismo en cualquier plataforma.
//
// La prueba falla:
//   - si una entrada de la línea base crece: trocea lo que tocas; si de verdad
//     no se puede, sube su límite a mano en .size-baseline.txt y explica por
//     qué en el commit;
//   - si aparece una entrada nueva: trocéala antes de que entre;
//   - si una entrada encogió o dejó de superar el umbral y la línea base no
//     bajó con ella: la holgura que dejaría permitiría volver a crecer.
//
// Regenerar la línea base (solo baja o quita entradas; se niega si algo creció
// o es nuevo, y sin fichero lo escribe entero):
//
//	AXIOM_SIZE_BASELINE=update go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow

import (
	"bytes"
	"fmt"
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

const (
	fileLineLimit = 800
	funcLineLimit = 150
	baselineName  = ".size-baseline.txt"
	updateEnv     = "AXIOM_SIZE_BASELINE"
	updateCommand = updateEnv + "=update go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow"
)

const baselineHeader = `# Línea base del trinquete de tamaños (internal/sizeratchet).
# Ficheros de producción de más de 800 líneas: <ruta>	<líneas>
# Funciones de 150 líneas o más: <ruta>	<función>	<líneas>
# Ninguna entrada puede crecer y no puede entrar una nueva. Cuando algo encoge,
# bájala con:
#   ` + updateCommand + `
`

func TestProductionSizesDoNotGrow(t *testing.T) {
	root := repoRoot(t)
	current, err := measure(root)
	if err != nil {
		t.Fatalf("medir el repositorio: %v", err)
	}
	if len(current) == 0 {
		t.Fatalf("no se midió ningún fichero de producción en %s", root)
	}
	path := filepath.Join(root, baselineName)

	if mode := os.Getenv(updateEnv); mode != "" {
		if mode != "update" {
			t.Fatalf("%s=%q no es un valor válido; el único es update", updateEnv, mode)
		}
		if err := update(path, current); err != nil {
			t.Fatal(err)
		}
		t.Logf("línea base escrita en %s: %d entradas", path, len(current))
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer %s: %v; genérala con:\n  %s", baselineName, err, updateCommand)
	}
	baseline, err := parseBaseline(data)
	if err != nil {
		t.Fatalf("%s: %v", baselineName, err)
	}
	if report := compare(baseline, current); report != "" {
		t.Fatal(report)
	}
}

// sizes asocia cada entrada medida a su número de líneas. La clave de un
// fichero es su ruta; la de una función, "<ruta>\t<función>".
type sizes map[string]int

// measure recorre el repositorio y devuelve los ficheros y funciones que
// superan sus umbrales.
func measure(root string) (sizes, error) {
	out := sizes{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata" || name == "vendor" || name == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(fset, path, data, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if ast.IsGenerated(file) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if lines := countLines(data); lines > fileLineLimit {
			out[rel] = lines
		}
		seen := map[string]int{}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			lines := fset.Position(fn.End()).Line - fset.Position(fn.Pos()).Line + 1
			symbol := funcName(fn)
			// Varias funciones init en un mismo fichero comparten nombre.
			seen[symbol]++
			if n := seen[symbol]; n > 1 {
				symbol += "#" + strconv.Itoa(n)
			}
			if lines >= funcLineLimit {
				out[rel+"\t"+symbol] = lines
			}
		}
		return nil
	})
	return out, err
}

func countLines(data []byte) int {
	lines := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		lines++
	}
	return lines
}

// funcName devuelve el nombre de una función, o "Tipo.Método" para un método,
// como lo escribe deadcode.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	expr := fn.Recv.List[0].Type
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
		case *ast.IndexExpr:
			expr = e.X
		case *ast.IndexListExpr:
			expr = e.X
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			return e.Name + "." + fn.Name.Name
		default:
			return fn.Name.Name
		}
	}
}

func parseBaseline(data []byte) (sizes, error) {
	out := sizes{}
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(raw, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 2 && len(fields) != 3 {
			return nil, fmt.Errorf("línea %d: se esperaba <ruta>\\t<líneas> o <ruta>\\t<función>\\t<líneas>: %q", i+1, line)
		}
		lines, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil || lines <= 0 {
			return nil, fmt.Errorf("línea %d: número de líneas no válido: %q", i+1, line)
		}
		key := strings.Join(fields[:len(fields)-1], "\t")
		if _, dup := out[key]; dup {
			return nil, fmt.Errorf("línea %d: entrada repetida: %q", i+1, key)
		}
		out[key] = lines
	}
	return out, nil
}

func formatBaseline(s sizes) []byte {
	var b strings.Builder
	b.WriteString(baselineHeader)
	for _, key := range sortedKeys(s) {
		fmt.Fprintf(&b, "%s\t%d\n", key, s[key])
	}
	return []byte(b.String())
}

// sortedKeys ordena por bytes, como LC_ALL=C sort en .deadcode-baseline.txt.
func sortedKeys(s sizes) []string {
	keys := make([]string, 0, len(s))
	for k := range s {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// growth lista lo que creció o es nuevo respecto a la línea base.
func growth(baseline, current sizes) []string {
	var out []string
	for _, key := range sortedKeys(current) {
		got := current[key]
		want, ok := baseline[key]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("  nuevo: %s (%d líneas)", display(key), got))
		case got > want:
			out = append(out, fmt.Sprintf("  creció: %s (%d → %d líneas)", display(key), want, got))
		}
	}
	return out
}

// slack lista las entradas de la línea base que encogieron o dejaron de
// superar su umbral.
func slack(baseline, current sizes) []string {
	var out []string
	for _, key := range sortedKeys(baseline) {
		want := baseline[key]
		got, ok := current[key]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("  ya no supera el umbral o no existe: %s (%d líneas en la línea base)", display(key), want))
		case got < want:
			out = append(out, fmt.Sprintf("  encogió: %s (%d → %d líneas)", display(key), want, got))
		}
	}
	return out
}

// compare devuelve el informe de fallo, o "" si el código respeta la línea base
// y la línea base no tiene holgura.
func compare(baseline, current sizes) string {
	var b strings.Builder
	if grown := growth(baseline, current); len(grown) > 0 {
		fmt.Fprintf(&b, "Ficheros de más de %d líneas o funciones de %d o más que crecen o son nuevos:\n%s\n",
			fileLineLimit, funcLineLimit, strings.Join(grown, "\n"))
		b.WriteString("Trocea lo que tocas. Si de verdad no se puede, sube su límite a mano en " +
			baselineName + " y explica por qué en el commit.\n")
	}
	if loose := slack(baseline, current); len(loose) > 0 {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "La línea base tiene holgura: estas entradas encogieron y la línea base no bajó con ellas:\n%s\n",
			strings.Join(loose, "\n"))
		b.WriteString("Bájala en este mismo cambio con:\n  " + updateCommand + "\n")
	}
	return b.String()
}

// update escribe la línea base con las medidas actuales. Con una línea base
// previa, solo la deja bajar: se niega si algo creció o es nuevo.
func update(path string, current sizes) error {
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		baseline, err := parseBaseline(data)
		if err != nil {
			return fmt.Errorf("%s: %v", baselineName, err)
		}
		if grown := growth(baseline, current); len(grown) > 0 {
			return fmt.Errorf("la regeneración solo baja la línea base y esto creció o es nuevo:\n%s\n"+
				"Trocéalo o, si de verdad no se puede, sube su límite a mano en %s",
				strings.Join(grown, "\n"), baselineName)
		}
	case !os.IsNotExist(err):
		return err
	}
	return os.WriteFile(path, formatBaseline(current), 0o644)
}

func display(key string) string {
	return strings.ReplaceAll(key, "\t", " ")
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no se encontró go.mod en ningún directorio superior")
		}
		dir = parent
	}
}

// --- Pruebas del propio trinquete, sobre un repositorio de juguete ---

func writeGo(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// goFile devuelve un fichero Go de exactamente total líneas con una función
// "Long" de funcLines líneas (0: sin función).
func goFile(total, funcLines int) string {
	lines := []string{"package toy", ""}
	if funcLines > 0 {
		lines = append(lines, "func Long() {")
		for i := 0; i < funcLines-2; i++ {
			lines = append(lines, "\t_ = 0")
		}
		lines = append(lines, "}")
	}
	for len(lines) < total {
		lines = append(lines, "// relleno")
	}
	return strings.Join(lines, "\n") + "\n"
}

func mustMeasure(t *testing.T, root string) sizes {
	t.Helper()
	got, err := measure(root)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestMeasureCountsOnlyProductionCodeAboveTheLimits(t *testing.T) {
	root := t.TempDir()
	writeGo(t, root, "big/big.go", goFile(fileLineLimit+1, funcLineLimit))
	writeGo(t, root, "small/small.go", goFile(fileLineLimit, funcLineLimit-1))
	writeGo(t, root, "big/big_test.go", goFile(fileLineLimit+50, funcLineLimit+50))
	writeGo(t, root, "big/testdata/fixture.go", goFile(fileLineLimit+50, 0))
	writeGo(t, root, ".hidden/h.go", goFile(fileLineLimit+50, 0))
	writeGo(t, root, "gen/gen.go", "// Code generated by toy. DO NOT EDIT.\n\n"+goFile(fileLineLimit+50, 0))
	writeGo(t, root, "methods/m.go", "package toy\n\ntype T[K any] struct{}\n\n"+
		strings.Replace(goFile(10, funcLineLimit), "package toy\n\nfunc Long()", "func (t *T[K]) Long()", 1))

	got := mustMeasure(t, root)
	want := sizes{
		"big/big.go":           fileLineLimit + 1,
		"big/big.go\tLong":     funcLineLimit,
		"methods/m.go\tT.Long": funcLineLimit,
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("measure = %v, want %v", got, want)
	}
}

func TestRatchetFailsWhenAFileGrows(t *testing.T) {
	root := t.TempDir()
	writeGo(t, root, "a/a.go", goFile(900, 0))
	baseline := mustMeasure(t, root)
	writeGo(t, root, "a/a.go", goFile(901, 0))

	report := compare(baseline, mustMeasure(t, root))
	if !strings.Contains(report, "creció: a/a.go (900 → 901 líneas)") {
		t.Fatalf("un fichero que crece debe fallar; informe:\n%s", report)
	}
	if err := update(writeBaseline(t, root, baseline), mustMeasure(t, root)); err == nil ||
		!strings.Contains(err.Error(), "creció: a/a.go") {
		t.Fatalf("la regeneración debe negarse a subir un límite; err = %v", err)
	}
}

func TestRatchetFailsWithANewLongFunction(t *testing.T) {
	root := t.TempDir()
	writeGo(t, root, "a/a.go", goFile(20, 0))
	baseline := mustMeasure(t, root)
	writeGo(t, root, "a/a.go", goFile(20, funcLineLimit))

	report := compare(baseline, mustMeasure(t, root))
	if !strings.Contains(report, fmt.Sprintf("nuevo: a/a.go Long (%d líneas)", funcLineLimit)) {
		t.Fatalf("una función nueva de %d líneas debe fallar; informe:\n%s", funcLineLimit, report)
	}
}

func TestRatchetDemandsAndAcceptsALowerBaselineWhenSomethingShrinks(t *testing.T) {
	root := t.TempDir()
	writeGo(t, root, "a/a.go", goFile(900, funcLineLimit+10))
	writeGo(t, root, "b/b.go", goFile(850, 0))
	path := writeBaseline(t, root, mustMeasure(t, root))

	writeGo(t, root, "a/a.go", goFile(880, funcLineLimit+5))
	writeGo(t, root, "b/b.go", goFile(700, 0))
	current := mustMeasure(t, root)
	report := compare(readBaseline(t, path), current)
	for _, want := range []string{
		"encogió: a/a.go (900 → 880 líneas)",
		fmt.Sprintf("encogió: a/a.go Long (%d → %d líneas)", funcLineLimit+10, funcLineLimit+5),
		"ya no supera el umbral o no existe: b/b.go (850 líneas en la línea base)",
		updateCommand,
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("falta %q en el informe:\n%s", want, report)
		}
	}

	if err := update(path, current); err != nil {
		t.Fatalf("la regeneración debe bajar la línea base: %v", err)
	}
	if report := compare(readBaseline(t, path), current); report != "" {
		t.Fatalf("tras bajar la línea base debe pasar; informe:\n%s", report)
	}
	if got := readBaseline(t, path); got["a/a.go"] != 880 || len(got) != 2 {
		t.Fatalf("línea base regenerada = %v", got)
	}
}

func writeBaseline(t *testing.T, root string, s sizes) string {
	t.Helper()
	path := filepath.Join(root, baselineName)
	if err := os.WriteFile(path, formatBaseline(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func readBaseline(t *testing.T, path string) sizes {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := parseBaseline(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
