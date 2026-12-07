package update

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// httpClient is the HTTP client used for GitHub API calls.
// Package-level var for testability (swap in tests via t.Cleanup).
var httpClient = &http.Client{Timeout: 5 * time.Second}

// ghLookPath is exec.LookPath for "gh". Package-level for testability.
var ghLookPath = exec.LookPath

// githubRelease represents the subset of GitHub's release response we need.
type githubRelease struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

type githubCommit struct {
	SHA     string `json:"sha"`
	HTMLURL string `json:"html_url"`
	// Commit carries the committer date so the beta main-head check can tell
	// whether a local pseudo-version build is already ahead of the fetched
	// commit instead of offering every prefix mismatch as an update.
	Commit struct {
		Committer struct {
			Date time.Time `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
}

// resolveGitHubToken returns a GitHub token for API auth, trying in order:
// 1. GITHUB_TOKEN env var
// 2. GH_TOKEN env var (gh CLI convention)
// 3. `gh auth token` CLI output (if gh is available)
// Returns empty string if neither is available.
func resolveGitHubToken() string {
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		return token
	}
	if token := strings.TrimSpace(os.Getenv("GH_TOKEN")); token != "" {
		return token
	}
	if ghPath, err := ghLookPath("gh"); err == nil {
		var out bytes.Buffer
		cmd := exec.Command(ghPath, "auth", "token")
		cmd.Stdout = &out
		if err := cmd.Run(); err == nil {
			if token := strings.TrimSpace(out.String()); token != "" {
				return token
			}
		}
	}
	return ""
}

// fetchLatestRelease fetches the latest release from a GitHub repository.
// Supports optional GITHUB_TOKEN/GH_TOKEN env vars or `gh auth token` to avoid rate limits.
func fetchLatestRelease(ctx context.Context, owner, repo string) (githubRelease, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", owner, repo)

	resp, err := doGitHubRequest(ctx, url)
	if err != nil {
		return githubRelease{}, err
	}
	defer resp.Body.Close()

	if err := checkGitHubResponse(resp, owner, repo); err != nil {
		return githubRelease{}, err
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return githubRelease{}, fmt.Errorf("decode github release: %w", err)
	}

	return release, nil
}

// fetchCommit resuelve ref (la rama `main` o `tags/vX.Y.Z`) al commit al que
// apunta. Con una etiqueta anotada devuelve el commit, no el objeto etiqueta.
func fetchCommit(ctx context.Context, owner, repo, ref string) (githubCommit, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", owner, repo, ref)

	resp, err := doGitHubRequest(ctx, url)
	if err != nil {
		return githubCommit{}, err
	}
	defer resp.Body.Close()

	if err := checkGitHubResponse(resp, owner, repo); err != nil {
		return githubCommit{}, err
	}

	var commit githubCommit
	if err := json.NewDecoder(resp.Body).Decode(&commit); err != nil {
		return githubCommit{}, fmt.Errorf("decode github commit: %w", err)
	}
	return commit, nil
}

// githubCommitComparison es lo que se usa de `GET /compare/<base>...<head>`:
// status es `ahead` cuando head avanza base, y `behind`, `diverged` o
// `identical` en los demás casos.
type githubCommitComparison struct {
	Status   string `json:"status"`
	AheadBy  int    `json:"ahead_by"`
	BehindBy *int   `json:"behind_by"`
}

// compareCommits compara dos commits ya resueltos, nunca referencias móviles.
// `per_page=1` acota la lista de commits; los contadores cubren todo el rango.
func compareCommits(ctx context.Context, owner, repo, base, head string) (githubCommitComparison, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/compare/%s...%s?per_page=1", owner, repo, base, head)

	resp, err := doGitHubRequest(ctx, url)
	if err != nil {
		return githubCommitComparison{}, err
	}
	defer resp.Body.Close()

	if err := checkGitHubResponse(resp, owner, repo); err != nil {
		return githubCommitComparison{}, err
	}

	var comparison githubCommitComparison
	if err := json.NewDecoder(resp.Body).Decode(&comparison); err != nil {
		return githubCommitComparison{}, fmt.Errorf("decodificar la comparación de commits de GitHub: %w", err)
	}
	return comparison, nil
}

func doGitHubRequest(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build github request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "axiom-update-check")

	if token := resolveGitHubToken(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("github API request failed: %w", err)
	}
	return resp, nil
}

func checkGitHubResponse(resp *http.Response, owner, repo string) error {
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusForbidden:
		return fmt.Errorf("github API rate limit exceeded (HTTP 403)")
	case http.StatusNotFound:
		return fmt.Errorf("no releases found for %s/%s (HTTP 404)", owner, repo)
	default:
		return fmt.Errorf("github API returned HTTP %d for %s/%s", resp.StatusCode, owner, repo)
	}
}
