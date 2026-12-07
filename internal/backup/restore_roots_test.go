package backup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// useHomeDir fija el home que resuelve el restore por defecto.
func useHomeDir(t *testing.T, home string) {
	t.Helper()
	original := UserHomeDirFn
	UserHomeDirFn = func() (string, error) { return home, nil }
	t.Cleanup(func() { UserHomeDirFn = original })
}

// mkdirAll crea dir y lo devuelve.
func mkdirAll(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// snapshotModifiedFile escribe path, lo copia en un respaldo y después lo modifica,
// como si una operación posterior lo hubiera cambiado.
func snapshotModifiedFile(t *testing.T, path string) Manifest {
	t.Helper()
	mkdirAll(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest, err := NewSnapshotter().Create(filepath.Join(t.TempDir(), "snapshot"), []string{path})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("modificado\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return manifest
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Fatalf("%s = %q, %v; want %q", path, got, err, want)
	}
}

func assertRefusedByRoots(t *testing.T, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "allowed root") {
		t.Fatalf("Restore() = %v, want rechazo por raíz no permitida", err)
	}
}

// TestRestoreDefaultRootsAdmitTheWorkingDirOfALegacyProjectBackup: un manifiesto
// sin raíz de proyecto registrada (anterior a project_root) se restaura cuando el
// proceso corre en el proyecto, distinto de home, y una entrada cae dentro. En
// otro directorio, en home o en un directorio que contiene a home sigue rechazándose.
func TestRestoreDefaultRootsAdmitTheWorkingDirOfALegacyProjectBackup(t *testing.T) {
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	project := mkdirAll(t, filepath.Join(base, "project"))
	useHomeDir(t, home)
	path := filepath.Join(project, "axiom.yaml")
	manifest := snapshotModifiedFile(t, path)

	for name, dir := range map[string]string{
		"otro directorio":       t.TempDir(),
		"home":                  home,
		"directorio sobre home": base,
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(dir)
			assertRefusedByRoots(t, RestoreService{}.Restore(manifest))
			assertFileContent(t, path, "modificado\n")
		})
	}

	t.Chdir(project)
	if err := (RestoreService{}).Restore(manifest); err != nil {
		t.Fatalf("Restore() desde el proyecto = %v", err)
	}
	assertFileContent(t, path, "original\n")
}

// TestRestoreDefaultRootsAdmitTheRecordedProjectRoot: la raíz del proyecto que
// registró el respaldo basta aunque el proceso no corra en el proyecto, como el
// botón de restaurar del panel.
func TestRestoreDefaultRootsAdmitTheRecordedProjectRoot(t *testing.T) {
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	project := mkdirAll(t, filepath.Join(base, "project"))
	useHomeDir(t, home)
	path := filepath.Join(project, ".claude", "settings.json")
	manifest := snapshotModifiedFile(t, path)
	manifest.ProjectRoot = project
	t.Chdir(t.TempDir())

	if err := (RestoreService{}).Restore(manifest); err != nil {
		t.Fatalf("Restore() con la raíz del proyecto registrada = %v", err)
	}
	assertFileContent(t, path, "original\n")
}

// TestRestoreDefaultRootsRefuseATamperedProjectRoot: el manifiesto es editable, así
// que una raíz registrada que no supera la validación no se admite, ni se recurre al
// directorio de trabajo aunque el proceso corra en el proyecto. La entrada sigue
// rechazándose y el fichero no se toca.
func TestRestoreDefaultRootsRefuseATamperedProjectRoot(t *testing.T) {
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	project := mkdirAll(t, filepath.Join(base, "project"))
	useHomeDir(t, home)
	path := filepath.Join(project, "axiom.yaml")
	if err := os.WriteFile(path, []byte("del usuario\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	volumeRoot := filepath.VolumeName(project) + string(filepath.Separator)

	for name, root := range map[string]string{
		"contiene home":       base,
		"raíz de volumen":     volumeRoot,
		"relativa":            "project",
		"no existe":           filepath.Join(project, "no-existe"),
		"sin entradas dentro": mkdirAll(t, filepath.Join(base, "otro")),
		"es home":             home,
	} {
		t.Run(name, func(t *testing.T) {
			t.Chdir(project)
			manifest := Manifest{
				ProjectRoot: root,
				Entries:     []ManifestEntry{{OriginalPath: path, Existed: false, Kind: PathKindRegularFile}},
			}
			if name == "no existe" {
				manifest.Entries[0].OriginalPath = filepath.Join(root, "axiom.yaml")
			}
			assertRefusedByRoots(t, RestoreService{}.Restore(manifest))
			assertFileContent(t, path, "del usuario\n")
		})
	}
}

func TestProjectRootFor(t *testing.T) {
	base := t.TempDir()
	home := filepath.Join(base, "home")
	project := filepath.Join(base, "project")
	inside := filepath.Join(project, ".mcp.json")
	homeFile := filepath.Join(home, ".claude.json")

	for _, tc := range []struct {
		name      string
		workspace string
		targets   []string
		want      string
	}{
		{name: "destino dentro del proyecto", workspace: project, targets: []string{homeFile, inside}, want: project},
		{name: "sin destinos en el proyecto", workspace: project, targets: []string{homeFile}},
		{name: "el propio proyecto no está estrictamente dentro", workspace: project, targets: []string{project}},
		{name: "proyecto igual a home", workspace: home, targets: []string{homeFile}},
		{name: "sin proyecto", workspace: "", targets: []string{inside}},
		{name: "proyecto relativo", workspace: "project", targets: []string{inside}},
		{name: "destino relativo", workspace: project, targets: []string{filepath.Join("project", ".mcp.json")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ProjectRootFor(home, tc.workspace, tc.targets); got != tc.want {
				t.Fatalf("ProjectRootFor() = %q, want %q", got, tc.want)
			}
		})
	}
}
