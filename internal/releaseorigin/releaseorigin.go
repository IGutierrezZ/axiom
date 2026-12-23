// Package releaseorigin dice de dónde toma Axiom sus propias versiones. La versión
// pública usa GitHub, con las URL de cada consumidor; una distribución corporativa
// fija al compilar un proyecto de GitLab y todo lo relativo a Axiom sale de él. Las
// herramientas de terceros no pasan por aquí.
package releaseorigin

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

// GitLabProject es el proyecto de GitLab del que este binario toma sus versiones, como
// `<host>/<grupo>/<proyecto>`. Vacío, el valor de la versión pública, usa GitHub. Lo fija
// el enlazador:
//
//	-ldflags "-X github.com/IGutierrezZ/axiom/v4/internal/releaseorigin.GitLabProject=gitlab.example.com/grupo/axiom"
//
// Falla cerrado: con un valor mal formado no hay actualizaciones, y nunca se vuelve a
// GitHub. Ninguna opción, variable de entorno ni fichero lo cambia: solo lo asignan el
// enlazador y las pruebas (TestSoloElOrigenNombraGitLabProject).
var GitLabProject = ""

// gitLabProjectPattern exige un host con dominio, en minúsculas y sin puerto, y al menos
// grupo y proyecto. Los subgrupos se admiten.
var gitLabProjectPattern = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+(/[A-Za-z0-9_][A-Za-z0-9_.-]*){2,}$`)

// Dependencias externas de la lectura del token; las pruebas las sustituyen.
var (
	lookPath  = exec.LookPath
	runOutput = func(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).Output() }
)

// Project es un proyecto de GitLab.
type Project struct {
	Host string // gitlab.example.com
	Path string // grupo/proyecto
}

// GitLab devuelve el proyecto de GitLab de este binario, o nil si usa GitHub.
func GitLab() (*Project, error) {
	if GitLabProject == "" {
		return nil, nil
	}
	if !gitLabProjectPattern.MatchString(GitLabProject) {
		return nil, fmt.Errorf("esta versión de Axiom se compiló con un origen de actualizaciones no válido (%q) y no puede actualizarse: pide una versión corregida a quien la distribuye", GitLabProject)
	}
	host, path, _ := strings.Cut(GitLabProject, "/")
	return &Project{Host: host, Path: path}, nil
}

// WebURL es la página del proyecto de GitLab, o "" si este binario usa GitHub. Con un
// valor mal formado devuelve ese mismo valor, para que se vea.
func WebURL() string {
	if GitLabProject == "" {
		return ""
	}
	return "https://" + GitLabProject
}

// Identity es el nombre del proyecto que firma cada release: `<host>/<grupo>/<proyecto>`.
func (p *Project) Identity() string { return p.Host + "/" + p.Path }

// ReleasePage es la página web de una release.
func (p *Project) ReleasePage(tag string) string {
	return "https://" + p.Identity() + "/-/releases/" + url.PathEscape(tag)
}

// LatestReleaseURL es la consulta de la última release publicada.
func (p *Project) LatestReleaseURL() string { return p.api() + "/releases/permalink/latest" }

// AssetURL es la descarga de un fichero de una release. La release debe enlazarlo con
// `direct_asset_path` igual a `/<name>`.
func (p *Project) AssetURL(tag, name string) string {
	return p.api() + "/releases/" + url.PathEscape(tag) + "/downloads/" + url.PathEscape(name)
}

// RawFileURL es la descarga de un fichero del repositorio en una etiqueta o rama.
func (p *Project) RawFileURL(ref, path string) string {
	return p.api() + "/repository/files/" + url.PathEscape(path) + "/raw?ref=" + url.QueryEscape(ref)
}

func (p *Project) api() string {
	return "https://" + p.Host + "/api/v4/projects/" + url.PathEscape(p.Path)
}

// Authorize añade a req el token del usuario si va, por HTTPS, al host del proyecto de
// GitLab. En cualquier otro caso no hace nada: el token no sale de ese host.
func Authorize(req *http.Request) {
	project, err := GitLab()
	if err != nil || project == nil || req.URL.Scheme != "https" || req.URL.Host != project.Host {
		return
	}
	if token := project.token(); token != "" {
		// Bearer y no PRIVATE-TOKEN: sirve también para el token OAuth de glab, y es la
		// cabecera que net/http retira al seguir una redirección a otro dominio.
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

// token es GITLAB_TOKEN o, sin ella, el token que glab guarda para el host del proyecto.
func (p *Project) token() string {
	if token := strings.TrimSpace(os.Getenv("GITLAB_TOKEN")); token != "" {
		return token
	}
	glab, err := lookPath("glab")
	if err != nil {
		return ""
	}
	out, err := runOutput(glab, "config", "get", "token", "--host", p.Host)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// AccessHint explica una respuesta 401, 403 o 404 del proyecto de GitLab, o es "" para
// cualquier otro código y en la versión pública. GitLab responde 404, no 403, a quien no
// puede ver un proyecto privado.
func AccessHint(status int) string {
	project, err := GitLab()
	if err != nil || project == nil {
		return ""
	}
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
		return fmt.Sprintf("la release no existe en %s o no tienes acceso: define GITLAB_TOKEN con un token con permiso read_api, o ejecuta `glab auth login --hostname %s`, y repite `axiom upgrade`", project.Identity(), project.Host)
	}
	return ""
}
