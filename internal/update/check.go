package update

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

// CheckAll runs update checks for all registered tools concurrently.
// currentVersion is the build-time version of axiom (from app.Version).
// profile determines platform-specific update instructions.
func CheckAll(ctx context.Context, currentVersion string, profile system.PlatformProfile) []UpdateResult {
	return CheckFiltered(ctx, currentVersion, profile, nil)
}

// CheckOptions afina una comprobación. SelfTarget (X.Y.Z, sin `v`) fija la release a
// la que llevar la herramienta propia en lugar de la última publicada: se compara sin
// consultar la red y hay actualización si difiere de la instalada en cualquier sentido,
// también hacia atrás (`axiom upgrade --to`).
type CheckOptions struct {
	SelfTarget string
}

// CheckFiltered runs update checks for a subset of tools identified by name.
// If toolNames is nil or empty, it behaves identically to CheckAll (all tools).
// Unknown tool names in toolNames are silently ignored.
func CheckFiltered(ctx context.Context, currentVersion string, profile system.PlatformProfile, toolNames []string) []UpdateResult {
	return CheckFilteredWithOptions(ctx, currentVersion, profile, toolNames, CheckOptions{})
}

// CheckFilteredWithOptions es CheckFiltered con opciones explícitas.
func CheckFilteredWithOptions(ctx context.Context, currentVersion string, profile system.PlatformProfile, toolNames []string, opts CheckOptions) []UpdateResult {
	// Build the target slice: all tools when filter is empty, otherwise only matching ones.
	var targets []ToolInfo
	if len(toolNames) == 0 {
		targets = Tools
	} else {
		nameSet := make(map[string]struct{}, len(toolNames))
		for _, n := range toolNames {
			nameSet[n] = struct{}{}
		}
		for _, t := range Tools {
			if _, ok := nameSet[t.Name]; ok {
				targets = append(targets, t)
			}
		}
	}

	results := make([]UpdateResult, len(targets))

	var wg sync.WaitGroup
	for i, tool := range targets {
		wg.Add(1)
		go func(idx int, t ToolInfo) {
			defer wg.Done()
			results[idx] = checkSingleTool(ctx, t, currentVersion, profile, opts)
		}(i, tool)
	}

	wg.Wait()
	return results
}

// checkSingleTool checks a single tool: detects local version, fetches remote, compares.
// opts.SelfTarget pins the self-tool to an exact release.
func checkSingleTool(ctx context.Context, tool ToolInfo, currentBuildVersion string, profile system.PlatformProfile, opts CheckOptions) UpdateResult {
	result := UpdateResult{Tool: tool}
	target := ""
	if IsSelfTool(tool) {
		target = strings.TrimPrefix(strings.TrimSpace(opts.SelfTarget), "v")
	}
	homebrewOwnership := HomebrewNone
	// Axiom itself has no Homebrew formula: never probe ownership for it, so no
	// brew hint can name Gentleman-Programming's same-named formula.
	if profile.PackageManager == "brew" && strings.TrimSpace(tool.NpmPackage) == "" && tool.InstallMethod != InstallCommunityTool && !IsSelfToolName(tool.Name) {
		var err error
		homebrewOwnership, err = homebrewOwnershipDetector(tool.Name)
		if err != nil {
			result.Status = CheckFailed
			result.Err = fmt.Errorf("detect Homebrew ownership for %s: %w; inspect `brew list --formula --full-name`, `brew list --cask --full-name`, and `command -v %s`", tool.Name, err, tool.Name)
			return result
		}
	}

	// Run local detection and remote fetch concurrently.
	var wg sync.WaitGroup
	var localVersion string
	var pluginRegistered bool
	var release githubRelease
	var fetchErr error

	wg.Add(2)

	go func() {
		defer wg.Done()
		if strings.TrimSpace(tool.NpmPackage) != "" {
			localVersion, pluginRegistered = detectOpenCodePluginPackage(tool.NpmPackage)
			return
		}
		localVersion = detectInstalledVersion(ctx, tool, currentBuildVersion)
	}()

	go func() {
		defer wg.Done()
		if target != "" {
			if _, fetchErr = selfGitLabProject(tool); fetchErr == nil {
				release = taggedRelease(tool, target)
			}
			return
		}
		release, fetchErr = latestReleaseForTool(ctx, tool)
	}()

	wg.Wait()

	result.InstalledVersion = localVersion
	result.UpdateHint = updateHintForOwnership(tool, profile, homebrewOwnership)

	// Handle fetch failure.
	if fetchErr != nil {
		result.Err = fetchErr
		result.Status = CheckFailed
		return result
	}

	result.LatestVersion = normalizeVersion(release.TagName)
	result.ReleaseURL = release.HTMLURL

	// Determine status based on local version.
	if localVersion == "" {
		if strings.TrimSpace(tool.NpmPackage) != "" {
			if pluginRegistered {
				result.Status = RegisteredNotMaterialized
				result.UpdateHint = openCodeRegisteredNotMaterializedHint(tool)
				return result
			}
			result.Status = NotInstalled
			return result
		}
		if tool.DetectCmd == nil {
			// axiom with no build version (shouldn't happen, but handle gracefully).
			result.Status = VersionUnknown
		} else {
			// Binary not found on PATH.
			if _, err := lookPath(tool.DetectCmd[0]); err != nil {
				result.Status = NotInstalled
			} else {
				result.Status = VersionUnknown
			}
		}
		return result
	}

	// Check for non-semver local versions.
	// "dev" is a well-known sentinel for source-built binaries — report as DevBuild
	// so the upgrade executor knows to skip this tool without treating it as an error.
	normalizedLocal := normalizeVersion(localVersion)
	if normalizedLocal == "dev" {
		result.Status = DevBuild
		return result
	}
	if !isSemver(normalizedLocal) {
		result.Status = VersionUnknown
		return result
	}

	// Una versión pedida se instala si difiere de la instalada, también si es
	// anterior. Una pseudo-versión de main nunca es la release de sus cifras.
	if target != "" {
		result.Status = UpdateAvailable
		if parseVersionParts(normalizedLocal) == parseVersionParts(result.LatestVersion) && !hasPrereleaseSuffix(localVersion) {
			result.Status = UpToDate
		}
		return result
	}

	// Compare versions.
	result.Status = compareVersions(normalizedLocal, result.LatestVersion)
	// Una prerrelease de la herramienta propia (la pseudo-versión de un binario
	// compilado desde main, v3.9.1-0.<fecha>-<sha>) va por detrás de la release con
	// las mismas cifras: compareVersions solo mira X.Y.Z y las daría por iguales.
	if result.Status == UpToDate && IsSelfTool(tool) && hasPrereleaseSuffix(localVersion) &&
		!hasPrereleaseSuffix(release.TagName) &&
		parseVersionParts(normalizedLocal) == parseVersionParts(result.LatestVersion) {
		result.Status = UpdateAvailable
	}
	return result
}

// hasPrereleaseSuffix dice si la versión lleva sufijo de prerrelease tras X.Y.Z
// (`-…`); los metadatos de compilación (`+dirty`) no cuentan.
func hasPrereleaseSuffix(raw string) bool {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "v")
	raw, _, _ = strings.Cut(raw, "+")
	loc := versionRegexp.FindStringIndex(raw)
	return loc != nil && loc[0] == 0 && loc[1] < len(raw) && raw[loc[1]] == '-'
}

// mainBuildPattern reconoce la pseudo-versión de Go que lleva un binario compilado
// desde una rama (v4.1.1-0.<fecha>-<commit>, con o sin `+dirty`).
var mainBuildPattern = regexp.MustCompile(`-(?:[0-9A-Za-z.]+\.)?[0-9]{14}-[0-9a-f]{12}(?:\+.*)?$`)

// MainBuildNotice explica cómo volver a las releases a quien ejecuta un Axiom compilado
// desde main que va por delante de la última publicada: no hay actualización que
// ofrecer, pero tampoco es una release al día. Devuelve "" en cualquier otro caso.
func MainBuildNotice(results []UpdateResult) string {
	self := SelectSelfToolResult(results)
	if self == nil || self.Status != UpToDate || self.LatestVersion == "" || !mainBuildPattern.MatchString(strings.TrimSpace(self.InstalledVersion)) {
		return ""
	}
	return fmt.Sprintf("Este Axiom (%s) se compiló desde main y va por delante de la última versión publicada (v%s). Pasará a la siguiente publicada con `axiom upgrade`; para volver ya a la v%s, ejecuta `axiom upgrade --to v%s`.",
		self.InstalledVersion, self.LatestVersion, self.LatestVersion, self.LatestVersion)
}

// latestReleaseForTool devuelve la release contra la que se compara la herramienta.
// Con versión fijada por Axiom (PinnedVersion) es la fijada, sin consultar la red: una
// actualización disponible es solo una versión fijada más nueva que la instalada. Sin
// ella, la última release publicada upstream: la de Axiom, en GitHub o en el proyecto de
// GitLab fijado al compilar (releaseorigin).
func latestReleaseForTool(ctx context.Context, tool ToolInfo) (githubRelease, error) {
	if pinned := strings.TrimPrefix(strings.TrimSpace(tool.PinnedVersion), "v"); pinned != "" {
		return taggedRelease(tool, pinned), nil
	}
	project, err := selfGitLabProject(tool)
	if err != nil {
		return githubRelease{}, err
	}
	if project != nil {
		return fetchLatestGitLabRelease(ctx, project)
	}
	return fetchLatestRelease(ctx, tool.Owner, tool.Repo)
}

// taggedRelease es la release vX.Y.Z de la herramienta, construida sin consultar la
// red: si no existe, la descarga de sus ficheros falla.
func taggedRelease(tool ToolInfo, version string) githubRelease {
	tag := "v" + version
	return githubRelease{
		TagName: tag,
		HTMLURL: releasePage(tool, tag),
	}
}

// normalizeVersion strips a leading "v" and extracts a semver pattern.
func normalizeVersion(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "v")

	match := versionRegexp.FindStringSubmatch(raw)
	if len(match) >= 2 {
		return match[1]
	}

	return raw
}

// isSemver checks if a version string looks like a semver (N.N or N.N.N).
func isSemver(v string) bool {
	return versionRegexp.MatchString(v)
}

// compareVersions returns UpToDate if local >= remote, UpdateAvailable otherwise.
func compareVersions(local, remote string) UpdateStatus {
	localParts := parseVersionParts(local)
	remoteParts := parseVersionParts(remote)

	for i := 0; i < 3; i++ {
		if localParts[i] > remoteParts[i] {
			return UpToDate
		}
		if localParts[i] < remoteParts[i] {
			return UpdateAvailable
		}
	}

	return UpToDate // equal
}

// parseVersionParts splits "1.2.3" into [1, 2, 3], padding with zeros.
// Same logic as internal/system/deps.go:parseVersionParts.
func parseVersionParts(version string) [3]int {
	parts := strings.SplitN(version, ".", 3)
	var result [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		result[i] = n
	}
	return result
}
