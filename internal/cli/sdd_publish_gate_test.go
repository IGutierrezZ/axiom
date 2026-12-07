package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/gitcommon"
	"github.com/IGutierrezZ/axiom/v4/internal/kickoff"
	"github.com/IGutierrezZ/axiom/v4/internal/sddgate"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// Pruebas de integración de `axiom sdd publish` encadenado tras `axiom sdd gate record` (RF-PUB-04,
// RF-PUB-07, RF-GAT-15, RF-BRA-27; DD-11, DD-14): en proceso, con git real, un remoto desnudo
// temporal local y sin red. `gate record` solo registra y calcula la orden; `publish` la ejecuta y
// es el único que confirma y sube.

// publishGateProject es el proyecto de una parada con un remoto desnudo `origin` que ya tiene `main`:
// la rama del cambio `feat/x` aún no está publicada.
func publishGateProject(t *testing.T) (ws workspacetest.Workspace, bare string) {
	t.Helper()
	ws = handOffProject(t, guardSealArgs)
	bare = t.TempDir()
	integrateGit(t, bare, "init", "-q", "--bare", "-b", "main")
	integrateGit(t, ws.Master, "remote", "add", "origin", bare)
	integrateGit(t, ws.Master, "push", "-q", "origin", "main")
	return ws, bare
}

// publishInvocationArgs convierte la invocaciÃ³n `axiom sdd publish ...` que devuelve `gate record` en los
// argumentos de RunSDDPublish.
func publishInvocationArgs(t *testing.T, invocation string) []string {
	t.Helper()
	// La ruta se cita con comillas dobles y, en Windows, lleva barras invertidas que no son escapes:
	// se reparte a mano, sin interpretar escapes.
	const prefix = "axiom sdd publish "
	if !strings.HasPrefix(invocation, prefix) {
		t.Fatalf("la invocaciÃ³n %q no es un `axiom sdd publish`", invocation)
	}
	var args []string
	var word strings.Builder
	quoted, started := false, false
	for _, r := range strings.TrimPrefix(invocation, prefix) {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case r == ' ' && !quoted:
			if started {
				args = append(args, word.String())
				word.Reset()
				started = false
			}
		default:
			word.WriteRune(r)
			started = true
		}
	}
	if started {
		args = append(args, word.String())
	}
	return args
}

type gateRecordPublishJSON struct {
	Publish *struct {
		Remote     string `json:"remote"`
		Branch     string `json:"branch"`
		PRTarget   string `json:"prTarget"`
		Invocation string `json:"invocation"`
	} `json:"publish"`
	PublishUnavailable string `json:"publishUnavailable"`
}

func recordForPublish(t *testing.T, ws workspacetest.Workspace, extra ...string) gateRecordPublishJSON {
	t.Helper()
	out, err := gateRecord(t, ws, append(extra, "--json")...)
	if err != nil {
		t.Fatalf("gate record %v: %v", extra, err)
	}
	var document gateRecordPublishJSON
	if err := json.Unmarshal([]byte(out), &document); err != nil {
		t.Fatalf("gate record --json: %v\n%s", err, out)
	}
	if document.Publish == nil {
		t.Fatalf("la aprobación debe devolver publish (publishUnavailable=%q):\n%s", document.PublishUnavailable, out)
	}
	return document
}

// RF-GAT-15 y RF-PUB-07: la salida 2 registra con `gate record` y la invocación que devuelve publica
// `gates.yaml` y los documentos de la carpeta del cambio, sin subir el código que hay en el árbol.
func TestSDDPublishGateChainsAfterHandOffAndPublishesOnlyDocuments(t *testing.T) {
	ws, bare := publishGateProject(t)
	// Código sin confirmar y sin seguimiento: no es documentación y no viaja en ningún push.
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "internal", "core.go"), "package core\n")

	document := recordForPublish(t, ws, "--gate", "spec", "--decision", "approved", "--hand-off")
	if document.Publish.Branch != "feat/x" || document.Publish.PRTarget != "main" || document.Publish.Remote != "origin" {
		t.Fatalf("publish = %+v", document.Publish)
	}

	var out bytes.Buffer
	if err := RunSDDPublish(append(publishInvocationArgs(t, document.Publish.Invocation), "--json"), &out); err != nil {
		t.Fatalf("publish: %v\n%s", err, out.String())
	}
	result := decodePublish(t, out.String())
	if result.Status != "published" || result.Branch != "feat/x" || result.Push == nil || !result.Push.Created {
		t.Fatalf("resultado = %+v", result)
	}
	if result.Commit == nil || !slices.Contains(result.Commit.Paths, "openspec/changes/x/gates.yaml") {
		t.Fatalf("el commit debe llevar gates.yaml: %+v", result.Commit)
	}
	for _, path := range result.Commit.Paths {
		if !strings.HasPrefix(path, "openspec/changes/x/") {
			t.Errorf("el commit solo lleva documentos del cambio, y lleva %q", path)
		}
	}

	published := publishGitOutput(t, bare, "show", "feat/x:openspec/changes/x/gates.yaml")
	if !strings.Contains(published, "handed_off: true") {
		t.Errorf("el remoto debe tener gates.yaml con la cesión:\n%s", published)
	}
	if out, err := publishGitOutputIn(bare, "cat-file", "-e", "feat/x:internal/core.go"); err == nil {
		t.Errorf("el código no se sube: %s", out)
	}
	if _, err := os.Stat(filepath.Join(ws.Master, "internal", "core.go")); err != nil {
		t.Errorf("el código local debe seguir intacto: %v", err)
	}
	if status := strings.TrimSpace(publishGitOutput(t, ws.Master, "status", "--porcelain", "--", "internal")); !strings.HasPrefix(status, "??") {
		t.Errorf("el código sigue sin confirmar y sin preparar: %q", status)
	}
}

// RF-PUB-04 y RF-GAT-10: un role-apply con un commit de código sin subir se registra igualmente (la
// cesión no inspecciona el trabajo del rol) y `publish` informa `code_commits_unpublished` sin
// deshacer la aprobación: el commit de documentación se conserva en local.
func TestSDDPublishGateRefusesUnpublishedCodeAndKeepsTheRecordedApproval(t *testing.T) {
	ws, bare := publishGateProject(t)
	workspacetest.WriteFile(t, filepath.Join(ws.Master, "internal", "core.go"), "package core\n")
	integrateCommit(t, ws.Master, "feat(core): trabajo del rol")

	document := recordForPublish(t, ws, "--gate", "role-apply:core", "--decision", "approved", "--hand-off")

	var out bytes.Buffer
	err := RunSDDPublish(append(publishInvocationArgs(t, document.Publish.Invocation), "--json"), &out)
	if err == nil {
		t.Fatalf("publish debía negarse por el código sin subir:\n%s", out.String())
	}
	result := decodePublish(t, out.String())
	if result.Status != "refused" || result.Refusal == nil || result.Refusal.Code != "code_commits_unpublished" {
		t.Fatalf("resultado = %+v", result)
	}
	if !strings.Contains(result.Refusal.Continuation, "git -C") || !strings.Contains(result.Refusal.Continuation, "push origin feat/x:feat/x") {
		t.Errorf("la continuación debe ser el push de código para la persona: %q", result.Refusal.Continuation)
	}
	if result.Commit == nil {
		t.Error("el commit de documentación se conserva e informa")
	}

	ledger := handOffLedger(t, ws)
	approval, approved := ledger.Approval(kickoff.RoleApplyGate("core"))
	if !approved || !approval.HandedOff {
		t.Fatalf("la aprobación registrada se conserva con la marca: %+v", ledger.Records)
	}
	if out, err := publishGitOutputIn(bare, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
		t.Errorf("la negativa previa al push no sube nada: %s", out)
	}
}

// RF-BRA-27: quien sigue hace `git fetch origin` en otra copia y `axiom branch ensure` adopta la rama
// publicada (`createdFrom: remote`), sin PR fusionada.
func TestSDDPublishGateWhoFollowsAdoptsThePublishedBranchWithEnsure(t *testing.T) {
	ws, bare := publishGateProject(t)
	document := recordForPublish(t, ws, "--gate", "spec", "--decision", "approved", "--hand-off")
	if err := RunSDDPublish(publishInvocationArgs(t, document.Publish.Invocation), io.Discard); err != nil {
		t.Fatalf("publish: %v", err)
	}

	second := filepath.Join(t.TempDir(), "segunda")
	integrateGit(t, filepath.Dir(second), "clone", "-q", bare, second)
	integrateGit(t, second, "fetch", "origin")
	if _, err := publishGitOutputIn(second, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
		t.Fatal("la segunda copia aún no tiene la rama local feat/x")
	}

	var stdout, stderr bytes.Buffer
	if code := RunBranch([]string{"ensure", "--change", "x", "--mode", "in_place", "--cwd", second, "--json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("ensure en la segunda copia: código %d\n%s\n%s", code, stdout.String(), stderr.String())
	}
	var result any
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("ensure --json: %v\n%s", err, stdout.String())
	}
	if !containsCreatedFromRemote(result) {
		t.Errorf("ensure debe adoptar la rama publicada con createdFrom remote:\n%s", stdout.String())
	}
	if got := strings.TrimSpace(publishGitOutput(t, second, "rev-parse", "refs/heads/feat/x")); got != strings.TrimSpace(publishGitOutput(t, bare, "rev-parse", "refs/heads/feat/x")) {
		t.Errorf("la rama local adoptada debe apuntar al SHA publicado: %s", got)
	}
}

func containsCreatedFromRemote(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		if typed["createdFrom"] == "remote" {
			return true
		}
		for _, inner := range typed {
			if containsCreatedFromRemote(inner) {
				return true
			}
		}
	case []any:
		for _, inner := range typed {
			if containsCreatedFromRemote(inner) {
				return true
			}
		}
	}
	return false
}

// RF-PUB-07: ni `gate record` ni los verbos de `axiom branch` ejecutan `push` o `commit`: solo
// `publish` lo hace. Observador dinámico de la cadena completa.
func TestSDDPublishGateOnlyPublishRunsCommitAndPush(t *testing.T) {
	ws, _ := publishGateProject(t)

	var recorded [][]string
	gitcommon.Observe = func(dir string, args []string) { recorded = append(recorded, append([]string{dir}, args...)) }
	t.Cleanup(func() { gitcommon.Observe = nil })

	document := recordForPublish(t, ws, "--gate", "spec", "--decision", "approved", "--hand-off")
	for _, invocation := range recorded {
		if slices.Contains([]string{"push", "commit", "fetch", "pull", "ls-remote"}, invocation[1]) {
			t.Fatalf("gate record no puede ejecutar %s: %v", invocation[1], invocation)
		}
	}
	recorded = nil

	if err := RunSDDPublish(publishInvocationArgs(t, document.Publish.Invocation), io.Discard); err != nil {
		t.Fatalf("publish: %v", err)
	}
	var pushed, committed bool
	for _, invocation := range recorded {
		switch invocation[1] {
		case "push":
			pushed = true
		case "commit":
			committed = true
		case "fetch", "pull", "ls-remote":
			t.Errorf("publish no hace operaciones remotas de lectura: %v", invocation)
		}
	}
	if !pushed || !committed {
		t.Errorf("publish debe confirmar y subir (commit=%v push=%v)", committed, pushed)
	}
}

// publishChangeRequest es la petición de PublishChange sobre el proyecto de publishGateProject.
func publishChangeRequest(ws workspacetest.Workspace, branch string) sddgate.ChangePublishRequest {
	return sddgate.ChangePublishRequest{CWD: ws.Master, Change: "x", Branch: branch}
}

// C-06-f (design D6): PublishChange comparte el núcleo de `axiom sdd publish` y se prueba con un
// remoto desnudo local, sin red ni push real.
func TestPublishChange(t *testing.T) {
	t.Run("publica solo los documentos del cambio y el primer push crea la rama", func(t *testing.T) {
		ws, bare := publishGateProject(t)
		// Código preparado en el índice y gates.yaml sucio: el commit lleva solo documentos.
		workspacetest.WriteFile(t, filepath.Join(ws.Master, "internal", "core.go"), "package core\n")
		integrateGit(t, ws.Master, "add", "--", "internal/core.go")
		gates := filepath.Join(guardChangeRoot(ws), "gates.yaml")
		file, err := os.OpenFile(gates, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.WriteString("# cambio sin confirmar\n"); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}

		result, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/x"))
		if err != nil {
			t.Fatalf("PublishChange: %v", err)
		}
		if result.Status != "published" || result.Branch != "feat/x" || result.Remote != "origin" || result.Refusal != nil {
			t.Fatalf("resultado = %+v", result)
		}
		if result.Commit == "" || result.PushedSHA == "" || result.GitRoot == "" || len(result.Resume) == 0 {
			t.Errorf("faltan commit, SHA subido, repositorio o continuación: %+v", result)
		}
		files := strings.Fields(publishGitOutput(t, ws.Master, "show", "--name-only", "--format=", result.Commit))
		if len(files) == 0 {
			t.Fatal("el commit no lleva ficheros")
		}
		for _, path := range files {
			if !strings.HasPrefix(path, "openspec/changes/x/") {
				t.Errorf("el commit solo lleva documentos del cambio, y lleva %q", path)
			}
		}
		if got := strings.TrimSpace(publishGitOutput(t, bare, "rev-parse", "refs/heads/feat/x")); got != result.PushedSHA {
			t.Errorf("la rama creada en el remoto = %s, se esperaba %s", got, result.PushedSHA)
		}
		if staged := strings.TrimSpace(publishGitOutput(t, ws.Master, "diff", "--cached", "--name-only")); !strings.Contains(staged, "internal/core.go") {
			t.Errorf("el código preparado debe seguir en el índice: %q", staged)
		}
	})

	t.Run("sin cambios devuelve up_to_date sin commit", func(t *testing.T) {
		ws, _ := publishGateProject(t)
		first, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/x"))
		if err != nil || first.Status != "published" {
			t.Fatalf("primera publicación = %+v, %v", first, err)
		}
		head := publishGitOutput(t, ws.Master, "rev-parse", "HEAD")
		second, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/x"))
		if err != nil {
			t.Fatalf("PublishChange: %v", err)
		}
		if second.Status != "up_to_date" || second.Commit != "" || second.Refusal != nil {
			t.Fatalf("resultado = %+v", second)
		}
		if got := publishGitOutput(t, ws.Master, "rev-parse", "HEAD"); got != head {
			t.Errorf("no debe haber commit nuevo: %s -> %s", head, got)
		}
	})

	t.Run("rama distinta se niega con wrong_branch sin subir nada", func(t *testing.T) {
		ws, bare := publishGateProject(t)
		result, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/otra"))
		if err != nil {
			t.Fatalf("PublishChange: %v", err)
		}
		if result.Status != "refused" || result.Refusal == nil || result.Refusal.Code != "wrong_branch" || result.Refusal.Continuation == "" {
			t.Fatalf("resultado = %+v", result)
		}
		if out, err := publishGitOutputIn(bare, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
			t.Errorf("la negativa no sube nada: %s", out)
		}
	})

	t.Run("commits de código sin subir se niegan con code_commits_unpublished", func(t *testing.T) {
		ws, bare := publishGateProject(t)
		workspacetest.WriteFile(t, filepath.Join(ws.Master, "internal", "core.go"), "package core\n")
		integrateCommit(t, ws.Master, "feat(core): trabajo del rol")

		result, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/x"))
		if err != nil {
			t.Fatalf("PublishChange: %v", err)
		}
		if result.Status != "refused" || result.Refusal == nil || result.Refusal.Code != "code_commits_unpublished" {
			t.Fatalf("resultado = %+v", result)
		}
		if !strings.Contains(result.Refusal.Continuation, "push origin feat/x:feat/x") {
			t.Errorf("la continuación es el push de código para la persona: %q", result.Refusal.Continuation)
		}
		if out, err := publishGitOutputIn(bare, "rev-parse", "--verify", "--quiet", "refs/heads/feat/x"); err == nil {
			t.Errorf("la negativa previa al push no sube nada: %s", out)
		}
	})

	t.Run("un remoto que rechaza por no fast-forward da una negativa tipada", func(t *testing.T) {
		ws, bare := publishGateProject(t)
		// Otra copia publica antes una rama feat/x divergente; PublishChange nunca hace fetch ni fuerza.
		other := filepath.Join(t.TempDir(), "otra")
		integrateGit(t, filepath.Dir(other), "clone", "-q", bare, other)
		integrateGit(t, other, "switch", "-q", "-c", "feat/x")
		workspacetest.WriteFile(t, filepath.Join(other, "ajeno.txt"), "otra persona\n")
		integrateGit(t, other, "add", "--", "ajeno.txt")
		integrateGit(t, other, "-c", "user.name=Otra", "-c", "user.email=otra@example.test", "commit", "-q", "-m", "docs: ajeno")
		integrateGit(t, other, "push", "-q", "origin", "feat/x")
		remoteHead := strings.TrimSpace(publishGitOutput(t, bare, "rev-parse", "refs/heads/feat/x"))

		result, err := PublishChange(context.Background(), publishChangeRequest(ws, "feat/x"))
		if err != nil {
			t.Fatalf("PublishChange: %v", err)
		}
		if result.Status != "refused" || result.Refusal == nil || result.Refusal.Code != "push_non_fast_forward" || result.Refusal.Continuation == "" {
			t.Fatalf("resultado = %+v", result)
		}
		if got := strings.TrimSpace(publishGitOutput(t, bare, "rev-parse", "refs/heads/feat/x")); got != remoteHead {
			t.Errorf("el remoto no debe cambiar: %s -> %s", remoteHead, got)
		}
	})
}
