package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
)

// fetchLatestGitLabRelease devuelve la última release publicada de Axiom en su proyecto
// de GitLab. GitLab no marca las prerreleases, así que una etiqueta que no sea vX.Y.Z se
// rechaza en lugar de ofrecerse.
func fetchLatestGitLabRelease(ctx context.Context, project *releaseorigin.Project) (githubRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, project.LatestReleaseURL(), nil)
	if err != nil {
		return githubRelease{}, fmt.Errorf("build gitlab request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "axiom-update-check")
	releaseorigin.Authorize(req)

	resp, err := httpClient.Do(req)
	if err != nil {
		return githubRelease{}, fmt.Errorf("consultar la última release en %s: %w", project.Host, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if hint := releaseorigin.AccessHint(resp.StatusCode); hint != "" {
			return githubRelease{}, fmt.Errorf("GitLab respondió HTTP %d: %s", resp.StatusCode, hint)
		}
		return githubRelease{}, fmt.Errorf("GitLab respondió HTTP %d al consultar la última release de %s", resp.StatusCode, project.Identity())
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return githubRelease{}, fmt.Errorf("decode gitlab release: %w", err)
	}
	if !StableReleaseTagPattern.MatchString(release.TagName) {
		return githubRelease{}, fmt.Errorf("la última release de %s (%q) no es una versión estable vX.Y.Z", project.Identity(), release.TagName)
	}
	return githubRelease{TagName: release.TagName, HTMLURL: project.ReleasePage(release.TagName)}, nil
}

// selfGitLabProject devuelve el proyecto de GitLab del que sale tool, o nil si sale de
// GitHub. Solo la herramienta propia puede venir de GitLab.
func selfGitLabProject(tool ToolInfo) (*releaseorigin.Project, error) {
	if !IsSelfTool(tool) {
		return nil, nil
	}
	return releaseorigin.GitLab()
}

// releasePage es la página web de la release tag de tool.
func releasePage(tool ToolInfo, tag string) string {
	if project, err := selfGitLabProject(tool); err == nil && project != nil {
		return project.ReleasePage(tag)
	}
	return fmt.Sprintf("https://github.com/%s/%s/releases/tag/%s", tool.Owner, tool.Repo, tag)
}

// ReleasesPage es la página web con las releases de tool.
func ReleasesPage(tool ToolInfo) string {
	if web := releaseorigin.WebURL(); web != "" && IsSelfTool(tool) {
		return web + "/-/releases"
	}
	return fmt.Sprintf("https://github.com/%s/%s/releases", tool.Owner, tool.Repo)
}
