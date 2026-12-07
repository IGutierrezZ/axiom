package backup

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/agents/opencode"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/trae"
	"github.com/IGutierrezZ/axiom/v4/internal/agents/vscode"
	"github.com/IGutierrezZ/axiom/v4/internal/copilotconfig"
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

// useRealUserHome hace que home sea el directorio personal real del proceso: los
// resolutores de VS Code, Trae y Copilot solo respetan el entorno en ese caso. El
// entorno que mueve las carpetas de configuración queda dentro de home hasta que
// la prueba lo cambie.
func useRealUserHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("COPILOT_HOME", "")
	useHomeDir(t, home)
}

// TestRestoreDefaultRootsAdmitEditorUserFoldersUnderARedirectedAppData: con
// %APPDATA% redirigido fuera del perfil, las entradas de las carpetas User de VS
// Code y Trae se restauran; una carpeta vecina de %APPDATA% sigue rechazándose.
func TestRestoreDefaultRootsAdmitEditorUserFoldersUnderARedirectedAppData(t *testing.T) {
	useConfigRootsGOOS(t, "windows")
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	appData := mkdirAll(t, filepath.Join(base, "redirected", "Roaming"))
	useRealUserHome(t, home)
	t.Setenv("APPDATA", appData)
	t.Chdir(home)

	for _, path := range []string{
		filepath.Join(appData, "Code", "User", "settings.json"),
		filepath.Join(appData, "Trae", "User", "mcp.json"),
	} {
		manifest := snapshotModifiedFile(t, path)
		if err := (RestoreService{}).Restore(manifest); err != nil {
			t.Fatalf("Restore(%s) = %v", path, err)
		}
		assertFileContent(t, path, "original\n")
	}

	sibling := filepath.Join(appData, "Otra", "User", "settings.json")
	manifest := snapshotModifiedFile(t, sibling)
	assertRefusedByRoots(t, RestoreService{}.Restore(manifest))
	assertFileContent(t, sibling, "modificado\n")
}

func useConfigRootsGOOS(t *testing.T, goos string) {
	t.Helper()
	original := ConfigRootsGOOS
	ConfigRootsGOOS = goos
	t.Cleanup(func() { ConfigRootsGOOS = original })
}

// TestWithConfigRoots fija las reglas: solo la carpeta exacta de producto, solo con
// un destino estrictamente dentro y nunca si una raíz admitida ya la cubre; con el
// entorno dentro de home o con un home que no es el real, nada cambia.
func TestWithConfigRoots(t *testing.T) {
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	appData := mkdirAll(t, filepath.Join(base, "redirected", "Roaming"))
	xdg := mkdirAll(t, filepath.Join(base, "xdg"))
	useRealUserHome(t, home)
	t.Setenv("APPDATA", appData)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	codeUser := filepath.Join(appData, "Code", "User")
	traeUser := filepath.Join(appData, "Trae", "User")

	for _, tc := range []struct {
		name    string
		goos    string
		home    string
		roots   []string
		targets []string
		want    []string
	}{
		{
			name:    "carpetas User de VS Code y Trae bajo APPDATA redirigido",
			goos:    "windows",
			targets: []string{filepath.Join(codeUser, "settings.json"), filepath.Join(traeUser, "mcp.json")},
			want:    []string{home, codeUser, traeUser},
		},
		{
			name:    "solo la que tiene un destino dentro",
			goos:    "windows",
			targets: []string{filepath.Join(codeUser, "prompts", "axiom.instructions.md")},
			want:    []string{home, codeUser},
		},
		{
			name:    "la propia carpeta no está estrictamente dentro",
			goos:    "windows",
			targets: []string{codeUser},
			want:    []string{home},
		},
		{
			name:    "una vecina de APPDATA no se admite",
			goos:    "windows",
			targets: []string{filepath.Join(appData, "Code", "Otra", "settings.json"), filepath.Join(appData, "Otra", "x.json")},
			want:    []string{home},
		},
		{
			name:    "una raíz admitida ya la cubre",
			goos:    "windows",
			roots:   []string{home, filepath.Join(base, "redirected")},
			targets: []string{filepath.Join(codeUser, "settings.json")},
			want:    []string{home, filepath.Join(base, "redirected")},
		},
		{
			name:    "home que no es el real ignora APPDATA",
			goos:    "windows",
			home:    mkdirAll(t, filepath.Join(base, "otro-home")),
			targets: []string{filepath.Join(codeUser, "settings.json")},
		},
		{
			name:    "XDG_CONFIG_HOME fuera de home en Linux",
			goos:    "linux",
			targets: []string{filepath.Join(xdg, "Code", "User", "settings.json")},
			want:    []string{home, filepath.Join(xdg, "Code", "User")},
		},
		{
			name:    "macOS siempre dentro de home",
			goos:    "darwin",
			targets: []string{filepath.Join(home, "Library", "Application Support", "Code", "User", "settings.json")},
			want:    []string{home},
		},
		{
			name: "sin destinos",
			goos: "windows",
			want: []string{home},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useConfigRootsGOOS(t, tc.goos)
			callHome := home
			if tc.home != "" {
				callHome = tc.home
			}
			roots := tc.roots
			if roots == nil {
				roots = []string{callHome}
			}
			want := tc.want
			if want == nil {
				want = []string{callHome}
			}
			if got := WithConfigRoots(roots, callHome, tc.targets); !slices.Equal(got, want) {
				t.Fatalf("WithConfigRoots() = %v, want %v", got, want)
			}
		})
	}
}

// TestWithConfigRootsSkipsACandidateCoveredCanonically: con APPDATA escrito fuera de
// home pero enlazado dentro, la candidata ya está cubierta por home y no se añade.
func TestWithConfigRootsSkipsACandidateCoveredCanonically(t *testing.T) {
	useConfigRootsGOOS(t, "windows")
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	realAppData := mkdirAll(t, filepath.Join(home, "AppData", "Roaming"))
	link := filepath.Join(base, "enlace")
	if err := os.Symlink(realAppData, link); err != nil {
		t.Skipf("sin permiso para crear enlaces simbólicos: %v", err)
	}
	useRealUserHome(t, home)
	t.Setenv("APPDATA", link)

	target := filepath.Join(link, "Code", "User", "settings.json")
	if got := WithConfigRoots([]string{home}, home, []string{target}); !slices.Equal(got, []string{home}) {
		t.Fatalf("WithConfigRoots() = %v, want solo home", got)
	}
}

// TestProductConfigDirsMatchAdapterResolvers: las candidatas son exactamente las
// carpetas en las que escriben los adaptadores, para el home real y cualquier otro,
// tenga lo que tenga el entorno.
func TestProductConfigDirsMatchAdapterResolvers(t *testing.T) {
	base := t.TempDir()
	realHome := filepath.Join(base, "real")
	otherHome := filepath.Join(base, "other")
	useRealUserHome(t, realHome)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(base, "xdg"))
	t.Setenv("COPILOT_HOME", filepath.Join(base, "copilot"))
	for _, goos := range []string{"windows", "linux", "darwin"} {
		for _, appData := range []string{filepath.Join(base, "redirected", "Roaming"), "", filepath.Join("relative", "Roaming")} {
			for _, home := range []string{realHome, otherHome} {
				t.Run(goos+" "+home+" APPDATA="+appData, func(t *testing.T) {
					useConfigRootsGOOS(t, goos)
					t.Setenv("APPDATA", appData)
					want := []string{
						filepath.Clean(vscode.UserDir(home, goos)),
						filepath.Clean(trae.UserDir(home, goos)),
						filepath.Clean(copilotconfig.Root(home)),
						filepath.Clean(opencode.ConfigPath(home)),
					}
					if got := productConfigDirs(home); !slices.Equal(got, want) {
						t.Fatalf("productConfigDirs() = %v, want %v", got, want)
					}
				})
			}
		}
	}
}

// TestRestoreDefaultRootsAdmitCopilotHomeAndOpenCodeConfigOutsideHome: con
// COPILOT_HOME o XDG_CONFIG_HOME fuera de home, la carpeta de Copilot y la global de
// OpenCode se restauran; una vecina sigue rechazándose.
func TestRestoreDefaultRootsAdmitCopilotHomeAndOpenCodeConfigOutsideHome(t *testing.T) {
	useConfigRootsGOOS(t, "windows")
	base := t.TempDir()
	home := mkdirAll(t, filepath.Join(base, "home"))
	copilotHome := filepath.Join(base, "copilot")
	xdg := filepath.Join(base, "xdg")
	useRealUserHome(t, home)
	t.Setenv("APPDATA", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("COPILOT_HOME", copilotHome)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Chdir(home)

	for _, path := range []string{
		filepath.Join(copilotHome, "mcp-config.json"),
		filepath.Join(copilotHome, "skills", "sdd-apply", "SKILL.md"),
		filepath.Join(xdg, "opencode", "opencode.json"),
	} {
		manifest := snapshotModifiedFile(t, path)
		if err := (RestoreService{}).Restore(manifest); err != nil {
			t.Fatalf("Restore(%s) = %v", path, err)
		}
		assertFileContent(t, path, "original\n")
	}

	for _, sibling := range []string{
		filepath.Join(base, "copilot-otra", "mcp-config.json"),
		filepath.Join(xdg, "otra", "config.json"),
	} {
		manifest := snapshotModifiedFile(t, sibling)
		assertRefusedByRoots(t, RestoreService{}.Restore(manifest))
		assertFileContent(t, sibling, "modificado\n")
	}
}
