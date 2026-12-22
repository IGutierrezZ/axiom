package update

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestWindowsInstallScriptHasNoUTF8BOM(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "install.ps1")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}
	if bytes.HasPrefix(content, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("scripts/install.ps1 starts with UTF-8 BOM; PowerShell irm | iex treats BOM+#Requires as an invalid command")
	}
}

func TestWindowsInstallScriptIsASCIIOnly(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "install.ps1")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	for i, b := range content {
		if b >= 0x80 {
			line := 1 + bytes.Count(content[:i], []byte("\n"))
			t.Fatalf("scripts/install.ps1 contains non-ASCII byte 0x%X at byte offset %d, line %d; Windows PowerShell 5.1 can misdecode UTF-8 without BOM when running powershell -File", b, i, line)
		}
	}
}

// TestWindowsInstallScriptHasNoUnsafeStringSubexpression guards against the
// PowerShell 5.1 parser failure reported in issue #849. Patterns like
// "($fileSize bytes)" inside a double-quoted string are read by Windows
// PowerShell 5.1 as an invalid subexpression and abort parsing before any code
// runs. Use the -f format operator instead, e.g. ("... {0} bytes" -f $fileSize).
func TestWindowsInstallScriptHasNoUnsafeStringSubexpression(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "install.ps1")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) error = %v", path, err)
	}

	// Match double-quoted strings, then flag any "($identifier <word>" inside
	// them. Scoping to quoted strings avoids false positives on real code such
	// as `foreach ($loc in $locations)`.
	stringLiteral := regexp.MustCompile(`"[^"]*"`)
	unsafeSubexpr := regexp.MustCompile(`\(\$[A-Za-z_][A-Za-z0-9_]*\s+[A-Za-z]`)

	for _, line := range bytes.Split(content, []byte("\n")) {
		for _, str := range stringLiteral.FindAll(line, -1) {
			if unsafeSubexpr.Match(str) {
				t.Errorf("scripts/install.ps1 contains an unsafe ($var word) string subexpression that breaks PowerShell 5.1 parsing: %s\nUse the -f format operator instead.", str)
			}
		}
	}
}

// TestWindowsInstallScriptCreatesDashboardShortcuts pins the dashboard launcher
// contract: Start menu shortcut, sign-in scheduled task on by default, opt-out
// switches and a non-fatal failure path.
func TestWindowsInstallScriptCreatesDashboardShortcuts(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "scripts", "install.ps1"))
	if err != nil {
		t.Fatalf("ReadFile install.ps1 error = %v", err)
	}
	script := string(content)
	for _, want := range []string{
		"[switch]$NoAutostart",
		"[switch]$NoShortcut",
		"New-Object -ComObject WScript.Shell",
		`[Environment]::GetFolderPath("Programs")`,
		`-Arguments "ui --detach"`,
		"-WindowStyle 7",
		"if (-not $NoShortcut)",
		"if (-not $NoAutostart)",
		"Register-ScheduledTask",
		"New-ScheduledTaskTrigger -AtLogOn",
		"-MultipleInstances IgnoreNew",
		`-Argument "ui --detach --no-browser"`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("scripts/install.ps1 is missing %q in the shortcut/autostart flow", want)
		}
	}
	for _, banned := range []string{"[switch]$Autostart", "--app", `GetFolderPath("Startup")`} {
		if strings.Contains(script, banned) {
			t.Errorf("scripts/install.ps1 must not contain %q", banned)
		}
	}
	for _, fn := range []string{"function New-AxiomShortcuts {", "function Register-AxiomLogonTask {"} {
		start := strings.Index(script, fn)
		end := strings.Index(script[start+1:], "\nfunction ")
		if start == -1 || end == -1 {
			t.Fatalf("could not locate %s", fn)
		}
		if strings.Contains(script[start:start+1+end], "Stop-WithError") {
			t.Errorf("%s must warn, never abort the installation", fn)
		}
	}
}

// TestInstallScriptsGoInstallPackageMatchesModuleMajor guards the install
// scripts against the regression upstream shipped in v3.0.1 and fixed in
// 9bf454d4: both scripts build the `go install` package by interpolation, so
// a module-major migration that only rewrites the literal module string
// (e.g. a blanket search-and-replace of the old "gentle-ai" + "/v2" pair)
// misses this line, because it hardcodes the version suffix separately from
// the "axiom" literal. The expected major is derived from go.mod so the
// next migration fails here first.
func TestInstallScriptsGoInstallPackageMatchesModuleMajor(t *testing.T) {
	goMod, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	moduleLine := strings.SplitN(string(goMod), "\n", 2)[0]
	majorMatch := regexp.MustCompile(`^module github\.com/IGutierrezZ/axiom/(v[0-9]+)$`).FindStringSubmatch(strings.TrimSpace(moduleLine))
	if majorMatch == nil {
		t.Fatalf("go.mod module line %q does not carry a major version suffix", moduleLine)
	}
	major := majorMatch[1]

	cases := []struct {
		script  string
		pattern string
	}{
		{"install.sh", `local go_package="github.com/${GITHUB_OWNER}/${GITHUB_REPO}/` + major + `/cmd/${BINARY_NAME}@${version}"`},
		{"install.ps1", `$goPackage = "github.com/$GITHUB_OWNER/$GITHUB_REPO/` + major + `/cmd/$BINARY_NAME@$version"`},
	}
	stale := regexp.MustCompile(`/v[0-9]+/cmd/`)
	for _, tc := range cases {
		content, err := os.ReadFile(filepath.Join("..", "..", "scripts", tc.script))
		if err != nil {
			t.Fatal(err)
		}
		text := string(content)
		if !strings.Contains(text, tc.pattern) {
			t.Errorf("scripts/%s must build the go install package on the %s module: missing %q", tc.script, major, tc.pattern)
		}
		for _, hit := range stale.FindAllString(text, -1) {
			if hit != "/"+major+"/cmd/" {
				t.Errorf("scripts/%s still references %s in a go install package path; go.mod is %s", tc.script, hit, major)
			}
		}
		// Go compares the module path case-sensitively: lowercasing the owner makes
		// `go get` fail with "module declares its path as ... but was required as ...".
		if strings.Contains(text, "ToLower()") || strings.Contains(text, "owner_lc") {
			t.Errorf("scripts/%s must not lowercase the owner when building the go install package", tc.script)
		}
		if strings.Contains(text, "tags are v2.x") {
			t.Errorf("scripts/%s comment still describes v2.x tags", tc.script)
		}
	}
}

// Los instaladores no ofrecen canales ni compilan main: `go install` queda solo para la
// última versión publicada (--method go, -Method go).
func TestInstallScriptsOnlyInstallPublishedVersions(t *testing.T) {
	for script, latest := range map[string]string{
		"install.sh":  "/v4/cmd/${BINARY_NAME}@latest",
		"install.ps1": "/v4/cmd/$BINARY_NAME@latest",
	} {
		content := readRepositoryFile(t, "scripts", script)
		if !strings.Contains(content, latest) {
			t.Errorf("scripts/%s no instala %q con go install", script, latest)
		}
		for _, retired := range []string{"@main", "@$", "--channel", "-Channel", "$Channel", "nightly", "GONOSUMDB", "GOPRIVATE"} {
			if strings.Contains(content, retired) {
				t.Errorf("scripts/%s conserva %q del canal beta retirado", script, retired)
			}
		}
	}
}
