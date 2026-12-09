package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/doctor"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// H-12: Claude Code no arranca ningún servidor del .mcp.json de proyecto sin
// aprobarlo, no solo Engram. project:mcp_approval nombra cada servidor pendiente y
// solo lee: nunca aprueba nada.
func TestDoctorWarnsAboutEveryUnapprovedProjectMCPServer(t *testing.T) {
	const projectMCP = `{"mcpServers":{"context7":{"command":"npx"},"engram":{"command":"engram"},"interno":{"command":"interno"}}}`
	cases := []struct {
		name        string
		local       string
		agents      []string
		wantStatus  doctor.Status
		wantPending []string
		wantAbsent  bool
	}{
		{name: "ninguno aprobado", agents: []string{"claude-code"}, wantStatus: doctor.StatusWarn, wantPending: []string{"context7", "engram", "interno"}},
		{name: "solo engram aprobado", local: `{"enabledMcpjsonServers":["engram"]}`, agents: []string{"claude-code"}, wantStatus: doctor.StatusWarn, wantPending: []string{"context7", "interno"}},
		{name: "rechazado cuenta como pendiente", local: `{"enableAllProjectMcpServers":true,"disabledMcpjsonServers":["interno"]}`, agents: []string{"claude-code"}, wantStatus: doctor.StatusWarn, wantPending: []string{"interno"}},
		{name: "todos aprobados", local: `{"enableAllProjectMcpServers":true}`, agents: []string{"claude-code"}, wantStatus: doctor.StatusPass},
		{name: "sin Claude Code no aplica", agents: []string{"vscode-copilot"}, wantAbsent: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stubDoctorWorld(t)
			home := t.TempDir()
			root := t.TempDir()
			t.Chdir(t.TempDir())
			if err := state.ProjectStore(home, root).Write(state.InstallState{InstalledAgents: tc.agents}); err != nil {
				t.Fatal(err)
			}
			writeApprovalFixture(t, filepath.Join(root, ".mcp.json"), projectMCP)
			writeApprovalFixture(t, filepath.Join(root, ".claude", "settings.local.json"), tc.local)

			got := runDoctorChecks(t, doctor.Options{Home: home, Root: root})

			r, ok := got[doctor.CheckProjectMCPApproval]
			if tc.wantAbsent {
				if ok {
					t.Fatalf("project:mcp_approval = %+v, no se esperaba sin Claude Code", r)
				}
				return
			}
			if !ok || r.Status != tc.wantStatus {
				t.Fatalf("project:mcp_approval = %+v (presente %v), se esperaba %s", r, ok, tc.wantStatus)
			}
			if tc.wantStatus != doctor.StatusWarn {
				return
			}
			if !strings.Contains(r.Detail, strings.Join(tc.wantPending, ", ")) || r.Remedy == nil {
				t.Fatalf("detalle = %q, se esperaba que nombrara %v con remedio", r.Detail, tc.wantPending)
			}
			for _, approved := range []string{"context7", "engram", "interno"} {
				if !containsString(tc.wantPending, approved) && strings.Contains(r.Detail, approved+",") {
					t.Errorf("detalle = %q nombra %s, que está aprobado", r.Detail, approved)
				}
			}
		})
	}
}
