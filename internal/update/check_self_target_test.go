package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// CheckOptions.SelfTarget (axiom upgrade --to) compara la herramienta propia con la
// release pedida, sin consultar la red y en el canal estable, y la da por
// disponible si difiere de la instalada en cualquier sentido.
func TestCheckSingleToolSelfTargetSelectsTheRequestedRelease(t *testing.T) {
	tests := []struct {
		name  string
		local string
		want  UpdateStatus
	}{
		{name: "versión anterior a la instalada", local: "3.11.0", want: UpdateAvailable},
		{name: "versión posterior a la instalada", local: "3.9.4", want: UpdateAvailable},
		{name: "la misma versión", local: "3.10.0", want: UpToDate},
		{name: "la misma versión con v", local: "v3.10.0", want: UpToDate},
		{name: "pseudo-versión de main con las mismas cifras", local: "3.10.0-0.20261201120000-6eff4a1ba110", want: UpdateAvailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// El canal beta del proceso no debe llevar la versión pedida a main.
			t.Setenv("AXIOM_CHANNEL", "beta")
			var requests atomic.Int32
			useFakeGitHub(t, func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				http.NotFound(w, r)
			})

			result := checkSingleTool(context.Background(), upstreamSourceTool, tt.local, system.PlatformProfile{}, CheckOptions{SelfTarget: "3.10.0"})

			if n := requests.Load(); n != 0 {
				t.Fatalf("la comprobación con versión pedida hizo %d peticiones a GitHub; debe no consultar la red", n)
			}
			if result.Err != nil {
				t.Fatalf("Err = %v", result.Err)
			}
			if result.Status != tt.want {
				t.Fatalf("Status = %q, want %q", result.Status, tt.want)
			}
			if result.LatestVersion != "3.10.0" {
				t.Fatalf("LatestVersion = %q, want 3.10.0", result.LatestVersion)
			}
			if want := "https://github.com/Gentleman-Programming/gentle-ai/releases/tag/v3.10.0"; result.ReleaseURL != want {
				t.Fatalf("ReleaseURL = %q, want %q", result.ReleaseURL, want)
			}
		})
	}
}

func TestCheckSingleToolSelfTargetLeavesOtherToolsOnTheLatestRelease(t *testing.T) {
	useFakeGitHub(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/other/releases/latest" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(githubRelease{TagName: "v9.9.9"})
	})
	other := ToolInfo{Name: "other", Owner: "owner", Repo: "other"}

	result := checkSingleTool(context.Background(), other, "dev", system.PlatformProfile{}, CheckOptions{SelfTarget: "3.10.0"})

	if result.LatestVersion != "9.9.9" {
		t.Fatalf("LatestVersion = %q, want 9.9.9: SelfTarget solo fija la herramienta propia", result.LatestVersion)
	}
}

func useFakeGitHub(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	origClient := httpClient
	t.Cleanup(func() { httpClient = origClient })
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	httpClient = server.Client()
	httpClient.Transport = &testTransport{server: server}
}
