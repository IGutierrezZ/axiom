package update

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"
)

const gitLabPipelineIdentity = "gitlab.example.com/grupo/axiom"

// runGitLabRelease ejecuta un paso de scripts/gitlab-release.sh en dir como lo haría la
// pipeline de la etiqueta v1.2.3. Solo en Linux, que es donde corre.
func runGitLabRelease(t *testing.T, dir string, env []string, args ...string) (string, error) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("la pipeline de GitLab solo se ejecuta en Linux")
	}
	command := exec.Command("bash", append([]string{"scripts/gitlab-release.sh"}, args...)...)
	command.Dir = dir
	command.Env = append(os.Environ(), "CI_SERVER_HOST=gitlab.example.com", "CI_PROJECT_PATH=grupo/axiom", "CI_PROJECT_ID=7", "CI_COMMIT_TAG=v1.2.3", "CI_JOB_TOKEN=token-de-prueba")
	command.Env = append(command.Env, env...)
	output, err := command.CombinedOutput()
	return string(output), err
}

// gitLabReleaseCheckout es una carpeta con los scripts y la configuración que usa la pipeline.
func gitLabReleaseCheckout(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeGitLabFile(t, root, "go.mod", "module github.com/IGutierrezZ/axiom/v4\n")
	writeGitLabFile(t, root, ".goreleaser.yaml", readRepositoryFile(t, ".goreleaser.yaml"))
	for _, name := range []string{"gitlab-release.sh", "canonicalize-release-public-keys.sh"} {
		writeGitLabFile(t, root, "scripts/"+name, readRepositoryFile(t, "scripts", name))
	}
	return root
}

func writeGitLabFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
}

// La configuración corporativa es la pública con tres cambios y ninguno más: así una mejora
// de .goreleaser.yaml llega a las dos.
func TestGitLabReleaseConfigurationIsThePublicOneWithItsOrigin(t *testing.T) {
	root := gitLabReleaseCheckout(t)
	out := filepath.Join(t.TempDir(), "goreleaser.yaml")
	if output, err := runGitLabRelease(t, root, nil, "configuracion", out); err != nil {
		t.Fatalf("configuracion: %v\n%s", err, output)
	}
	derived, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	const module = "github.com/IGutierrezZ/axiom/v4"
	want := strings.NewReplacer(
		"-X main.version={{ .Version }}", "-X main.version={{ .Version }} -X "+module+"/internal/releaseorigin.GitLabProject="+gitLabPipelineIdentity+" -X "+module+"/internal/autoskill.RegistryMode=disabled",
		"repo=IGutierrezZ/axiom;tag=", "repo="+gitLabPipelineIdentity+";tag=",
		"--config .goreleaser.yaml", "--config "+out,
	).Replace(readRepositoryFile(t, ".goreleaser.yaml"))
	if string(derived) != want {
		t.Fatalf("configuración derivada:\n%s", derived)
	}

	writeGitLabFile(t, root, ".goreleaser.yaml", strings.ReplaceAll(want, "main.version", "main.otra"))
	if output, err := runGitLabRelease(t, root, nil, "configuracion", out); err == nil || !strings.Contains(output, "una sola vez") {
		t.Fatalf("un .goreleaser.yaml sin los textos esperados debe fallar: %v\n%s", err, output)
	}
}

type gitLabJob struct {
	Stage   string    `yaml:"stage"`
	Extends yaml.Node `yaml:"extends"`
	Script  []string  `yaml:"script"`
}

func TestGitLabPipelineContract(t *testing.T) {
	pipeline := readRepositoryFile(t, ".gitlab-ci.yml")
	script := readRepositoryFile(t, "scripts", "gitlab-release.sh")

	var header struct {
		Stages    []string          `yaml:"stages"`
		Variables map[string]string `yaml:"variables"`
	}
	if err := yaml.Unmarshal([]byte(pipeline), &header); err != nil {
		t.Fatal(err)
	}
	goVersion := regexp.MustCompile(`(?m)^go (\S+)$`).FindStringSubmatch(readRepositoryFile(t, "go.mod"))
	if goVersion == nil || !strings.HasPrefix(header.Variables["IMAGEN_GO"], "golang:"+goVersion[1]+"-") {
		t.Errorf("IMAGEN_GO = %q no usa la versión de go.mod %v", header.Variables["IMAGEN_GO"], goVersion)
	}
	pinned := regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)
	for name, value := range header.Variables {
		if strings.HasPrefix(name, "IMAGEN_") && !pinned.MatchString(value) {
			t.Errorf("%s = %q no está fijada por su huella", name, value)
		}
	}
	goreleaser := regexp.MustCompile(`GORELEASER_VERSION=(\S+)`).FindStringSubmatch(script)
	if goreleaser == nil || !strings.Contains(readRepositoryFile(t, ".goreleaser.yaml"), "--goreleaser-version "+goreleaser[1]) {
		t.Errorf("la versión de GoReleaser %v no es la de .goreleaser.yaml", goreleaser)
	}
	for _, step := range regexp.MustCompile(`gitlab-release\.sh ([a-z-]+)`).FindAllStringSubmatch(pipeline, -1) {
		if !strings.Contains(script, "\n  "+step[1]+") ") {
			t.Errorf("la pipeline usa el paso %q, que el script no tiene", step[1])
		}
	}

	// Lo que se publica es lo que se firmó y se analizó: hay un solo job que compila la
	// release, el análisis va antes de publicar y la clave no llega a quien publica.
	jobs := map[string]yaml.Node{}
	if err := yaml.Unmarshal([]byte(pipeline), &jobs); err != nil {
		t.Fatal(err)
	}
	var signing []string
	for name, node := range jobs {
		var job gitLabJob
		if node.Kind != yaml.MappingNode || node.Decode(&job) != nil {
			continue
		}
		if strings.Contains(strings.Join(job.Script, "\n"), "MINISIGN_SECRET_KEY") {
			signing = append(signing, name)
		}
	}
	if !slices.Equal(signing, []string{"compilar-y-firmar"}) {
		t.Errorf("jobs con la clave de firma = %q", signing)
	}
	if !slices.Equal(header.Stages, []string{"test", "compilar", "analizar", "publicar", "verificar"}) {
		t.Errorf("fases = %q", header.Stages)
	}
}

// fakeGitLab guarda los paquetes y la release que recibe y los sirve como GitLab: la
// descarga de un fichero de la release redirige al registro de paquetes.
type fakeGitLab struct {
	mu       sync.Mutex
	url      string
	packages map[string][]byte
	release  []byte
	requests []string
}

func (g *fakeGitLab) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, r.Method+" "+r.URL.Path)
	const packages, releases = "/projects/7/packages/generic/axiom/1.2.3/", "/projects/7/releases"
	name, download := strings.CutPrefix(r.URL.Path, releases+"/v1.2.3/downloads/")
	switch {
	case r.Header.Get("JOB-TOKEN") != "token-de-prueba":
		w.WriteHeader(http.StatusUnauthorized)
	case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, packages):
		g.packages[strings.TrimPrefix(r.URL.Path, packages)], _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodPost && r.URL.Path == releases:
		g.release, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	case g.release == nil:
		w.WriteHeader(http.StatusNotFound)
	case download:
		http.Redirect(w, r, g.url+packages+name, http.StatusFound)
	case strings.HasPrefix(r.URL.Path, packages) && g.packages[strings.TrimPrefix(r.URL.Path, packages)] != nil:
		_, _ = w.Write(g.packages[strings.TrimPrefix(r.URL.Path, packages)])
	case r.URL.Path == releases+"/v1.2.3", r.URL.Path == releases+"/permalink/latest":
		_, _ = w.Write(g.release)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestGitLabReleaseIsPublishedOnceAndVerified(t *testing.T) {
	root := gitLabReleaseCheckout(t)
	manifest := ""
	for _, name := range []string{"axiom_1.2.3_linux_amd64.tar.gz", "axiom_1.2.3_windows_amd64.zip", "executable-checksums.txt"} {
		writeGitLabFile(t, root, "dist/"+name, "contenido de "+name)
		manifest += fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("contenido de "+name)), name)
	}
	writeGitLabFile(t, root, "dist/checksums.txt", manifest)
	writeGitLabFile(t, root, "dist/checksums.txt.minisig", "firma")
	writeGitLabFile(t, root, "dist/CHANGELOG.md", "## Novedades\n\n* \"una\"\n")
	// El doble de minisign acepta la firma y devuelve el comentario que diga TRUSTED.
	writeGitLabFile(t, root, "bin/minisign", "#!/bin/sh\nprintf '%s\\n' \"$TRUSTED\"\n")

	key := strings.Fields(readRepositoryFile(t, "internal", "update", "upgrade", "testdata", "minisign-test.pub"))
	gitlab := &fakeGitLab{packages: map[string][]byte{}}
	server := httptest.NewServer(gitlab)
	defer server.Close()
	gitlab.url = server.URL
	env := func(trusted string) []string {
		return []string{
			"PATH=" + filepath.Join(root, "bin") + string(os.PathListSeparator) + os.Getenv("PATH"),
			"CI_API_V4_URL=" + server.URL, "MINISIGN_PUBLIC_KEYS=" + key[len(key)-1], "TRUSTED=" + trusted,
		}
	}
	valid := env("repo=" + gitLabPipelineIdentity + ";tag=v1.2.3")

	// Nada se sube con una firma de otra identidad ni con un fichero cambiado tras firmar.
	if output, err := runGitLabRelease(t, root, env("repo=IGutierrezZ/axiom;tag=v1.2.3"), "publicar"); err == nil || !strings.Contains(output, "la firma de checksums.txt no es válida") {
		t.Fatalf("firma de otra identidad: %v\n%s", err, output)
	}
	const archive = "axiom_1.2.3_windows_amd64.zip"
	writeGitLabFile(t, root, "dist/"+archive, "cambiado")
	if output, err := runGitLabRelease(t, root, valid, "publicar"); err == nil || !strings.Contains(output, "no coinciden con checksums.txt") {
		t.Fatalf("fichero cambiado: %v\n%s", err, output)
	}
	if len(gitlab.requests) != 0 {
		t.Fatalf("peticiones antes de comprobar la firma: %q", gitlab.requests)
	}

	writeGitLabFile(t, root, "dist/"+archive, "contenido de "+archive)
	if output, err := runGitLabRelease(t, root, valid, "publicar"); err != nil {
		t.Fatalf("publicar: %v\n%s", err, output)
	}
	var release struct {
		TagName     string `json:"tag_name"`
		Description string `json:"description"`
		Assets      struct {
			Links []struct {
				Name            string `json:"name"`
				URL             string `json:"url"`
				DirectAssetPath string `json:"direct_asset_path"`
			} `json:"links"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(gitlab.release, &release); err != nil {
		t.Fatalf("release no válida: %v\n%s", err, gitlab.release)
	}
	if release.TagName != "v1.2.3" || !strings.Contains(release.Description, `* "una"`) || len(release.Assets.Links) != 5 || len(gitlab.packages) != 5 {
		t.Fatalf("release = %+v con %d paquetes", release, len(gitlab.packages))
	}
	for _, link := range release.Assets.Links {
		if link.DirectAssetPath != "/"+link.Name || link.URL != server.URL+"/projects/7/packages/generic/axiom/1.2.3/"+link.Name || gitlab.packages[link.Name] == nil {
			t.Errorf("enlace = %+v", link)
		}
	}

	if output, err := runGitLabRelease(t, root, valid, "verificar"); err != nil {
		t.Fatalf("verificar: %v\n%s", err, output)
	}
	if output, err := runGitLabRelease(t, root, valid, "publicar"); err == nil || !strings.Contains(output, "ya existe") {
		t.Fatalf("una versión publicada no se sustituye: %v\n%s", err, output)
	}
	gitlab.packages[archive] = []byte("cambiado en el servidor")
	if output, err := runGitLabRelease(t, root, valid, "verificar"); err == nil || !strings.Contains(output, "no coinciden con checksums.txt") {
		t.Fatalf("un fichero cambiado en GitLab debe detectarse: %v\n%s", err, output)
	}
}
