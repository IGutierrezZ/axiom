package communitytool

import (
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// codeGraphInstalledVersion probes the CodeGraph binary that DetectStatus
// already resolved and reports its version. It is a package var so tests
// never shell out to a real binary, and it takes the resolved absolute path
// rather than a bare command name so the probe cannot pick up a different
// binary than the one the install step will invoke.
var codeGraphInstalledVersion = defaultCodeGraphInstalledVersion

// codeGraphVersionPattern matches the dotted numeric core of a version string.
// The upstream CLI prints its version inside a decorated banner
// ("┌  CodeGraph v0.9.3"), so anchoring on the digits is what survives the
// decoration changing.
var codeGraphVersionPattern = regexp.MustCompile(`\d+(?:\.\d+)+`)

// La sonda de versión tiene tope: corre dos veces en cada instalación y una CLI
// colgada no debe bloquearla. codeGraphVersionProbeWaitDelay acota además la
// espera a la salida cuando la sonda ya ha caducado: una shim de npm (.cmd en
// Windows, script en POSIX) lanza la CLI real como hijo, que puede mantener
// abiertas las tuberías después de matar a la shim.
var (
	codeGraphVersionProbeTimeout   = 10 * time.Second
	codeGraphVersionProbeWaitDelay = 2 * time.Second
)

func defaultCodeGraphInstalledVersion(cliPath string) (string, bool) {
	cliPath = strings.TrimSpace(cliPath)
	if cliPath == "" {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), codeGraphVersionProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, cliPath, "--version")
	cmd.WaitDelay = codeGraphVersionProbeWaitDelay
	// A nonzero exit still carries usable output on CLIs that print the
	// banner before rejecting the flag, so the output is parsed either way
	// and only an unparseable result counts as "cannot determine". A probe
	// that times out without output falls into the same branch.
	output, err := cmd.CombinedOutput()
	if err != nil && len(output) == 0 {
		return "", false
	}
	return parseCodeGraphVersion(string(output))
}

func parseCodeGraphVersion(output string) (string, bool) {
	match := codeGraphVersionPattern.FindString(output)
	if match == "" {
		return "", false
	}
	return match, true
}

// codeGraphVersionLess reports whether version a precedes version b, comparing
// dotted components numerically. Missing trailing components read as zero, so
// "1.4" precedes "1.4.1".
func codeGraphVersionLess(a, b string) bool {
	left := codeGraphVersionComponents(a)
	right := codeGraphVersionComponents(b)
	for i := 0; i < len(left) || i < len(right); i++ {
		leftPart := 0
		if i < len(left) {
			leftPart = left[i]
		}
		rightPart := 0
		if i < len(right) {
			rightPart = right[i]
		}
		if leftPart != rightPart {
			return leftPart < rightPart
		}
	}
	return false
}

func codeGraphVersionComponents(version string) []int {
	fields := strings.Split(strings.TrimPrefix(strings.TrimSpace(version), "v"), ".")
	components := make([]int, 0, len(fields))
	for _, field := range fields {
		component, err := strconv.Atoi(field)
		if err != nil {
			break
		}
		components = append(components, component)
	}
	return components
}
