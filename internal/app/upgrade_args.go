package app

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// upgradeArgs is the structured, once-parsed representation of the `upgrade`
// command's argument list. RunArgs parses the raw CLI args into this value
// exactly once before any platform, system, self-update, update-check, backup,
// or execution effect, and runUpgrade consumes only these fields without
// reparsing. See issue #535.
type upgradeArgs struct {
	dryRun     bool
	noBackup   bool
	toolFilter []string
	// to es la release pedida con --to (X.Y.Z, sin la v): Axiom se lleva a ella
	// aunque sea anterior a la instalada.
	to string
}

// errUnsupportedUpgradeArgument is the identifiable sentinel returned when an
// unsupported dash-prefixed argument appears before the standalone "--"
// delimiter. Callers can match it with errors.Is to surface the offending
// token deterministically.
var errUnsupportedUpgradeArgument = errors.New("unsupported upgrade argument")

// errInvalidUpgradeTarget identifica un --to sin valor, con un valor que no es
// una etiqueta estable exacta o combinado con nombres de herramientas.
var errInvalidUpgradeTarget = errors.New("versión de --to no válida")

// stableReleaseTagPattern es la etiqueta estable exacta que firma el pipeline de
// release, la misma que exigen install.sh e install.ps1.
var stableReleaseTagPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// parseUpgradeArgs parses the upgrade command's argument list in a single
// pass, honouring the standalone "--" delimiter. Before the delimiter it
// recognises --dry-run/-n, --no-backup and --to vX.Y.Z (or --to=vX.Y.Z);
// --help and -h are intentionally NOT recognised here so the
// unsupported-option path rejects them (help output is deferred to the
// follow-up help-behavior change). Every other dash-prefixed token is rejected
// with an error wrapping errUnsupportedUpgradeArgument and naming the exact
// offending token. After the delimiter, every token is a positional tool
// filter (not validated). --to only applies to Axiom itself, so it cannot be
// combined with tool filters.
func parseUpgradeArgs(args []string) (upgradeArgs, error) {
	var parsed upgradeArgs
	pastDelimiter := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if pastDelimiter {
			parsed.toolFilter = append(parsed.toolFilter, arg)
			continue
		}

		// The standalone "--" ends option recognition. Everything after it
		// (including dash-prefixed values) becomes a positional filter.
		if arg == "--" {
			pastDelimiter = true
			continue
		}

		// Before the delimiter, only recognised options are allowed.
		switch {
		case arg == "--dry-run" || arg == "-n":
			parsed.dryRun = true
		case arg == "--no-backup":
			parsed.noBackup = true
		case arg == "--to":
			if i+1 >= len(args) {
				return upgradeArgs{}, fmt.Errorf("%w: --to necesita una versión vX.Y.Z", errInvalidUpgradeTarget)
			}
			i++
			target, err := parseUpgradeTarget(args[i])
			if err != nil {
				return upgradeArgs{}, err
			}
			parsed.to = target
		case strings.HasPrefix(arg, "--to="):
			target, err := parseUpgradeTarget(strings.TrimPrefix(arg, "--to="))
			if err != nil {
				return upgradeArgs{}, err
			}
			parsed.to = target
		default:
			// Positional tokens (no leading dash) are tool filters; unknown
			// dash-prefixed options are rejected with the exact token so the
			// caller can report it without ambiguity.
			if strings.HasPrefix(arg, "-") {
				return upgradeArgs{}, fmt.Errorf("%w: %q", errUnsupportedUpgradeArgument, arg)
			}
			parsed.toolFilter = append(parsed.toolFilter, arg)
		}
	}

	if parsed.to != "" && len(parsed.toolFilter) > 0 {
		return upgradeArgs{}, fmt.Errorf("%w: --to solo cambia la versión de Axiom y no admite nombres de herramientas (%s)", errInvalidUpgradeTarget, strings.Join(parsed.toolFilter, ", "))
	}
	return parsed, nil
}

// parseUpgradeTarget valida el valor de --to y lo devuelve sin la v.
func parseUpgradeTarget(value string) (string, error) {
	if !stableReleaseTagPattern.MatchString(value) {
		return "", fmt.Errorf("%w: %q no es una etiqueta estable exacta; usa el formato vX.Y.Z, por ejemplo v3.10.0", errInvalidUpgradeTarget, value)
	}
	return strings.TrimPrefix(value, "v"), nil
}
