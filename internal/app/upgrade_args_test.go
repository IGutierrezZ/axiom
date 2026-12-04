package app

import (
	"errors"
	"strings"
	"testing"
)

// TestParseUpgradeArgs is the RED table-driven matrix for the single-pass,
// delimiter-aware upgrade argument parser introduced by issue #535.
//
// PR 1 covers supported flags, filters, delimiter handling, and early rejection.
// The follow-up help-behavior change owns help selection and printUpgradeHelp.
func TestParseUpgradeArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantArgs  upgradeArgs
		wantErr   bool
		wantToken string // substring the error must contain when wantErr
	}{
		{
			name:     "empty args parses to zero state",
			args:     nil,
			wantArgs: upgradeArgs{},
		},
		{
			name:     "dry-run long flag sets dry-run only",
			args:     []string{"--dry-run"},
			wantArgs: upgradeArgs{dryRun: true},
		},
		{
			name:     "dry-run short alias -n sets dry-run only",
			args:     []string{"-n"},
			wantArgs: upgradeArgs{dryRun: true},
		},
		{
			name:     "no-backup flag sets noBackup only",
			args:     []string{"--no-backup"},
			wantArgs: upgradeArgs{noBackup: true},
		},
		{
			name:     "all supported flags set together",
			args:     []string{"--dry-run", "-n", "--no-backup"},
			wantArgs: upgradeArgs{dryRun: true, noBackup: true},
		},
		{
			name:     "positional filters are preserved in order",
			args:     []string{"tool-a", "tool-b"},
			wantArgs: upgradeArgs{toolFilter: []string{"tool-a", "tool-b"}},
		},
		{
			name:     "supported flags and filters preserved together (spec scenario)",
			args:     []string{"--dry-run", "-n", "--no-backup", "tool-a", "tool-b"},
			wantArgs: upgradeArgs{dryRun: true, noBackup: true, toolFilter: []string{"tool-a", "tool-b"}},
		},
		{
			name: "delimiter preserves trailing dash-prefixed filters", args: []string{"--dry-run", "--", "--not-a-flag"},
			wantArgs: upgradeArgs{dryRun: true, toolFilter: []string{"--not-a-flag"}},
		},
		{
			name:      "unsupported long option rejected with exact token",
			args:      []string{"--verbose"},
			wantErr:   true,
			wantToken: `unsupported upgrade argument: "--verbose"`,
		},
		{
			name:      "unsupported short option rejected with exact token",
			args:      []string{"-x"},
			wantErr:   true,
			wantToken: `unsupported upgrade argument: "-x"`,
		},
		{
			name:      "unsupported option rejected before any effect (first unsupported wins)",
			args:      []string{"--dry-run", "--bogus", "tool-a"},
			wantErr:   true,
			wantToken: `unsupported upgrade argument: "--bogus"`,
		},
		{
			name:      "unsupported option after positional filter still rejected",
			args:      []string{"tool-a", "--no-such-flag"},
			wantErr:   true,
			wantToken: `unsupported upgrade argument: "--no-such-flag"`,
		},
		{
			// #535 remediation: --help/-h rejected as unsupported until PR2.
			name: "help long flag rejected as unsupported with exact token", args: []string{"--help"},
			wantErr: true, wantToken: `unsupported upgrade argument: "--help"`,
		},
		{
			name: "help short flag rejected as unsupported with exact token", args: []string{"-h"},
			wantErr: true, wantToken: `unsupported upgrade argument: "-h"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseUpgradeArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseUpgradeArgs(%v) error = nil, want error containing %q", tt.args, tt.wantToken)
				}
				if !strings.Contains(err.Error(), tt.wantToken) {
					t.Fatalf("parseUpgradeArgs(%v) error = %v, want error containing %q", tt.args, err, tt.wantToken)
				}
				// Error must be identifiable: it must wrap or be the sentinel so
				// callers can match the offending token deterministically.
				if !errors.Is(err, errUnsupportedUpgradeArgument) {
					t.Fatalf("parseUpgradeArgs(%v) error is not identifiable: %v (want errors.Is errUnsupportedUpgradeArgument)", tt.args, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseUpgradeArgs(%v) error = %v, want nil", tt.args, err)
			}
			if !equalUpgradeArgs(got, tt.wantArgs) {
				t.Fatalf("parseUpgradeArgs(%v) = %+v, want %+v", tt.args, got, tt.wantArgs)
			}
		})
	}
}

// equalUpgradeArgs compares two upgradeArgs field-by-field, treating nil and
// empty toolFilter slices as equivalent so the table stays readable.
func equalUpgradeArgs(a, b upgradeArgs) bool {
	if a.dryRun != b.dryRun || a.noBackup != b.noBackup || a.to != b.to {
		return false
	}
	if len(a.toolFilter) == 0 && len(b.toolFilter) == 0 {
		return true
	}
	if len(a.toolFilter) != len(b.toolFilter) {
		return false
	}
	for i := range a.toolFilter {
		if a.toolFilter[i] != b.toolFilter[i] {
			return false
		}
	}
	return true
}

// --to vX.Y.Z lleva Axiom a esa release, también hacia atrás. Solo admite la
// etiqueta estable exacta y solo cambia Axiom.
func TestParseUpgradeArgsTo(t *testing.T) {
	valid := []struct {
		name string
		args []string
		want upgradeArgs
	}{
		{name: "valor separado", args: []string{"--to", "v3.10.0"}, want: upgradeArgs{to: "3.10.0"}},
		{name: "valor con igual", args: []string{"--to=v3.10.0"}, want: upgradeArgs{to: "3.10.0"}},
		{name: "con --dry-run", args: []string{"--dry-run", "--to", "v0.9.12"}, want: upgradeArgs{dryRun: true, to: "0.9.12"}},
		{name: "con -n y --no-backup detrás", args: []string{"--to", "v3.10.0", "-n", "--no-backup"}, want: upgradeArgs{dryRun: true, noBackup: true, to: "3.10.0"}},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseUpgradeArgs(tt.args)
			if err != nil {
				t.Fatalf("parseUpgradeArgs(%v) error = %v", tt.args, err)
			}
			if !equalUpgradeArgs(got, tt.want) {
				t.Fatalf("parseUpgradeArgs(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}

	invalid := []struct {
		name string
		args []string
		want string
	}{
		{name: "sin valor", args: []string{"--to"}, want: "--to necesita una versión vX.Y.Z"},
		{name: "valor vacío con igual", args: []string{"--to="}, want: `"" no es una etiqueta estable exacta`},
		{name: "sin la v", args: []string{"--to", "3.10.0"}, want: `"3.10.0" no es una etiqueta estable exacta`},
		{name: "dos cifras", args: []string{"--to", "v3.10"}, want: `"v3.10" no es una etiqueta estable exacta`},
		{name: "prerrelease", args: []string{"--to=v3.10.0-rc.1"}, want: `"v3.10.0-rc.1" no es una etiqueta estable exacta`},
		{name: "cero a la izquierda", args: []string{"--to", "v3.01.0"}, want: `"v3.01.0" no es una etiqueta estable exacta`},
		{name: "con --dry-run y valor inválido", args: []string{"--dry-run", "--to", "latest"}, want: `"latest" no es una etiqueta estable exacta`},
		{name: "otra opción como valor", args: []string{"--to", "--dry-run"}, want: `"--dry-run" no es una etiqueta estable exacta`},
		{name: "con nombres de herramientas", args: []string{"--to", "v3.10.0", "engram"}, want: "no admite nombres de herramientas (engram)"},
		{name: "con filtro tras el delimitador", args: []string{"--to", "v3.10.0", "--", "axiom"}, want: "no admite nombres de herramientas (axiom)"},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseUpgradeArgs(tt.args)
			if err == nil {
				t.Fatalf("parseUpgradeArgs(%v) error = nil, want %q", tt.args, tt.want)
			}
			if !errors.Is(err, errInvalidUpgradeTarget) {
				t.Fatalf("parseUpgradeArgs(%v) error = %v, want errors.Is errInvalidUpgradeTarget", tt.args, err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parseUpgradeArgs(%v) error = %v, want it to contain %q", tt.args, err, tt.want)
			}
		})
	}
}
