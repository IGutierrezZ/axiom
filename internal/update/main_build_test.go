package update

import (
	"strings"
	"testing"
)

// Un binario compilado desde main que va por delante de la última release no tiene
// actualización, pero tampoco es una release al día: el aviso da la orden que lo
// devuelve a la publicada.
func TestMainBuildNotice(t *testing.T) {
	const mainBuild = "v4.1.1-0.20261222101500-0b9359c51aaa"
	tests := []struct {
		name      string
		installed string
		latest    string
		status    UpdateStatus
		want      bool
	}{
		{name: "compilado desde main, por delante", installed: mainBuild, latest: "4.1.0", status: UpToDate, want: true},
		{name: "compilado desde main con cambios locales", installed: mainBuild + "+dirty", latest: "4.1.0", status: UpToDate, want: true},
		{name: "compilado tras una prerrelease", installed: "v4.2.0-rc.1.0.20261222101500-0b9359c51aaa", latest: "4.1.0", status: UpToDate, want: true},
		{name: "ya hay una release que ofrecer", installed: mainBuild, latest: "4.1.1", status: UpdateAvailable},
		{name: "release al día", installed: "4.1.0", latest: "4.1.0", status: UpToDate},
		{name: "prerrelease publicada", installed: "4.2.0-rc.1", latest: "4.1.0", status: UpToDate},
		{name: "comprobación fallida", installed: mainBuild, status: CheckFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results := []UpdateResult{
				{Tool: ToolInfo{Name: "engram"}, Status: UpToDate, InstalledVersion: mainBuild, LatestVersion: "1.0.0"},
				{Tool: upstreamSourceTool, Status: tt.status, InstalledVersion: tt.installed, LatestVersion: tt.latest},
			}
			notice := MainBuildNotice(results)
			if !tt.want {
				if notice != "" {
					t.Fatalf("MainBuildNotice() = %q, se esperaba vacío", notice)
				}
				return
			}
			for _, part := range []string{tt.installed, "se compiló desde main", "`axiom upgrade`", "`axiom upgrade --to v4.1.0`"} {
				if !strings.Contains(notice, part) {
					t.Fatalf("MainBuildNotice() = %q, falta %q", notice, part)
				}
			}
			out := RenderCLI(results)
			if !strings.Contains(out, notice) || strings.Contains(out, "All tools are up to date!") {
				t.Fatalf("RenderCLI debe dar el aviso y no decir que todo está al día:\n%s", out)
			}
		})
	}
}

func TestRenderCLIDoesNotCallAnUnknownVersionUpToDate(t *testing.T) {
	out := RenderCLI([]UpdateResult{
		{Tool: upstreamSourceTool, Status: VersionUnknown, InstalledVersion: "desconocida", LatestVersion: "4.1.0"},
		{Tool: ToolInfo{Name: "engram"}, Status: UpToDate, InstalledVersion: "1.2.0", LatestVersion: "1.2.0"},
	})
	if strings.Contains(out, "All tools are up to date!") {
		t.Fatalf("RenderCLI dio por buena una versión desconocida:\n%s", out)
	}
	if want := "No se pudo determinar el estado de actualización de 1 herramienta(s)."; !strings.Contains(out, want) {
		t.Fatalf("RenderCLI sin %q:\n%s", want, out)
	}
}
