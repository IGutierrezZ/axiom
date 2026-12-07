package update

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/system"
)

const (
	betaReleaseTagSHA = "1111111111111111111111111111111111111111"
	betaMainSHA       = "2222222222222222222222222222222222222222"
	betaRepoPath      = "/repos/Gentleman-Programming/gentle-ai"
)

// betaReleaseServer simula la API de GitHub para un binario de release en el
// canal beta: la cabeza de main, la etiqueta y la comparación. Una respuesta
// vacía se sirve como 404. Devuelve las rutas pedidas.
func betaReleaseServer(t *testing.T, tagBody, compareBody string) *[]string {
	t.Helper()
	t.Setenv("AXIOM_CHANNEL", "beta")
	var mu sync.Mutex
	requested := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requested = append(requested, r.URL.Path)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		body := ""
		switch r.URL.Path {
		case betaRepoPath + "/commits/main":
			body = fmt.Sprintf(`{"sha":%q,"html_url":"https://github.com/Gentleman-Programming/gentle-ai/commit/%s"}`, betaMainSHA, betaMainSHA)
		case betaRepoPath + "/commits/tags/v4.0.0":
			body = tagBody
		case betaRepoPath + "/compare/" + betaReleaseTagSHA + "..." + betaMainSHA:
			body = compareBody
		}
		if body == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	origClient := httpClient
	t.Cleanup(func() { httpClient = origClient })
	httpClient = server.Client()
	httpClient.Transport = &testTransport{server: server}
	return &requested
}

func tagCommitBody(sha string) string { return fmt.Sprintf(`{"sha":%q}`, sha) }

func checkBetaRelease() UpdateResult {
	return checkSingleTool(context.Background(), upstreamSourceTool, "4.0.0", system.PlatformProfile{}, CheckOptions{})
}

func TestBetaReleaseBinaryIsOfferedMainWhenMainAdvancesItsTag(t *testing.T) {
	requested := betaReleaseServer(t, tagCommitBody(betaReleaseTagSHA), `{"status":"ahead","ahead_by":12,"behind_by":0}`)

	result := checkBetaRelease()

	if result.Status != UpdateAvailable || result.LatestVersion != "main@222222222222" {
		t.Fatalf("status = %q, latest = %q; want update-available a main@222222222222", result.Status, result.LatestVersion)
	}
	if result.UpdateHint != "go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main" {
		t.Fatalf("UpdateHint = %q; want la orden de main de la ruta /v4", result.UpdateHint)
	}
	if !strings.Contains(strings.Join(*requested, " "), "/commits/tags/v4.0.0") {
		t.Fatalf("requested = %v; la etiqueta debía resolverse", *requested)
	}
}

func TestBetaReleaseBinaryOnTheMainHeadIsUpToDate(t *testing.T) {
	requested := betaReleaseServer(t, tagCommitBody(betaMainSHA), "")

	result := checkBetaRelease()

	if result.Status != UpToDate {
		t.Fatalf("status = %q; want up-to-date", result.Status)
	}
	if strings.Contains(strings.Join(*requested, " "), "/compare/") {
		t.Fatalf("requested = %v; el mismo commit no necesita comparación", *requested)
	}
}

func TestBetaReleaseBinaryKeepsTheReleaseWhenMainDoesNotAdvanceIt(t *testing.T) {
	cases := map[string]struct {
		compare string
		want    string
	}{
		"main por detrás":      {`{"status":"behind","ahead_by":0,"behind_by":3}`, "main va por detrás de la release instalada v4.0.0"},
		"main divergente":      {`{"status":"diverged","ahead_by":2,"behind_by":3}`, "main ha divergido de la release instalada v4.0.0"},
		"sin behind_by":        {`{"status":"ahead","ahead_by":2}`, "no se pudo comprobar que main avanza la release instalada v4.0.0"},
		"comparación fallida":  {"", "no se pudo comprobar que main avanza la release instalada v4.0.0"},
		"estado idéntico raro": {`{"status":"identical","ahead_by":0,"behind_by":0}`, "no se pudo comprobar que main avanza la release instalada v4.0.0"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			betaReleaseServer(t, tagCommitBody(betaReleaseTagSHA), tc.compare)

			result := checkBetaRelease()

			if result.Status != VersionUnknown {
				t.Fatalf("status = %q; want version-unknown", result.Status)
			}
			if !strings.Contains(result.UpdateHint, tc.want) || !strings.Contains(result.UpdateHint, "conserva el binario instalado") {
				t.Fatalf("UpdateHint = %q; want %q y conservar el binario", result.UpdateHint, tc.want)
			}
			if got := BetaReleaseUnknownHint(result); got != result.UpdateHint {
				t.Fatalf("BetaReleaseUnknownHint = %q; want el aviso de la comprobación", got)
			}
		})
	}
}

func TestBetaReleaseBinaryWithAnUnresolvedTagGetsTheManualCommand(t *testing.T) {
	for name, tagBody := range map[string]string{"etiqueta inexistente": "", "commit no válido": tagCommitBody("v4.0.0")} {
		t.Run(name, func(t *testing.T) {
			requested := betaReleaseServer(t, tagBody, "")

			result := checkBetaRelease()

			if result.Status != VersionUnknown {
				t.Fatalf("status = %q; want version-unknown", result.Status)
			}
			for _, want := range []string{"no se pudo resolver la etiqueta v4.0.0", "go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main", "GOPROXY=direct"} {
				if !strings.Contains(result.UpdateHint, want) {
					t.Fatalf("UpdateHint = %q; falta %q", result.UpdateHint, want)
				}
			}
			if strings.Contains(strings.Join(*requested, " "), "/compare/") {
				t.Fatalf("requested = %v; sin commit de la etiqueta no se compara", *requested)
			}
		})
	}
}

func TestPlainReleaseTag(t *testing.T) {
	cases := map[string]string{
		"4.0.0":                                  "v4.0.0",
		"v4.0.0":                                 "v4.0.0",
		" 4.10.2 ":                               "v4.10.2",
		"4.0.0-rc.1":                             "",
		"4.0.0+dirty":                            "",
		"04.0.0":                                 "",
		"dev":                                    "",
		"4.0.1-0.20261207120000-abcdefabcdef":    "",
		"v4.0.1-0.20261207120000-abcdefabcdef+x": "",
	}
	for in, want := range cases {
		if got := plainReleaseTag(in); got != want {
			t.Errorf("plainReleaseTag(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestBetaReleaseUnknownHintOnlyForBetaReleaseBinaries(t *testing.T) {
	base := UpdateResult{Tool: upstreamSourceTool, Status: VersionUnknown, InstalledVersion: "4.0.0", LatestVersion: "main@222222222222", UpdateHint: "aviso"}
	if got := BetaReleaseUnknownHint(base); got != "aviso" {
		t.Fatalf("BetaReleaseUnknownHint = %q; want el aviso", got)
	}
	for name, mutate := range map[string]func(*UpdateResult){
		"otro estado":        func(r *UpdateResult) { r.Status = UpToDate },
		"canal estable":      func(r *UpdateResult) { r.LatestVersion = "4.1.0" },
		"pseudo-versión":     func(r *UpdateResult) { r.InstalledVersion = "4.0.1-0.20261207120000-abcdefabcdef" },
		"otra herramienta":   func(r *UpdateResult) { r.Tool = ToolInfo{Name: "engram"} },
		"versión vacía":      func(r *UpdateResult) { r.InstalledVersion = "" },
		"prerrelease propia": func(r *UpdateResult) { r.InstalledVersion = "4.1.0-rc.1" },
	} {
		r := base
		mutate(&r)
		if got := BetaReleaseUnknownHint(r); got != "" {
			t.Errorf("%s: BetaReleaseUnknownHint = %q; want vacío", name, got)
		}
	}
}

func TestRenderCLIDoesNotCallAnUnknownVersionUpToDate(t *testing.T) {
	out := RenderCLI([]UpdateResult{
		{Tool: upstreamSourceTool, Status: VersionUnknown, InstalledVersion: "4.0.0", LatestVersion: "main@222222222222", UpdateHint: "main va por detrás de la release instalada v4.0.0: conserva el binario instalado"},
		{Tool: ToolInfo{Name: "engram"}, Status: UpToDate, InstalledVersion: "1.2.0", LatestVersion: "1.2.0"},
	})
	if strings.Contains(out, "All tools are up to date!") {
		t.Fatalf("RenderCLI dio por buena una versión desconocida:\n%s", out)
	}
	for _, want := range []string{"conserva el binario instalado", "No se pudo determinar el estado de actualización de 1 herramienta(s)."} {
		if !strings.Contains(out, want) {
			t.Fatalf("RenderCLI sin %q:\n%s", want, out)
		}
	}
}
