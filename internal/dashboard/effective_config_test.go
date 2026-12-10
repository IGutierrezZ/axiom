package dashboard

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
	"github.com/IGutierrezZ/axiom/v4/internal/hub"
	"github.com/IGutierrezZ/axiom/v4/internal/workspace/workspacetest"
)

// H-61: en la carpeta maestra de un multirepo (solo `.axiom-workspace`), Inicio, la barrera, los roles
// y el repositorio de specs leen el axiom.yaml del repositorio de specs que resuelve workspace.Locate.
func TestEffectiveConfigFollowsThePointerFromTheMaster(t *testing.T) {
	t.Parallel()
	svc, ws := canonicalService(t, startAtMaster)

	dto, err := svc.GetWorkspace()
	if err != nil {
		t.Fatalf("GetWorkspace: %v", err)
	}
	if !dto.IsConfigured || dto.Topology != "multirepo" || !dto.Compliant || len(dto.Roles) != 2 {
		t.Errorf("GetWorkspace = configurado %v, topología %q, conforme %v (%s), roles %d; se esperaba el multirepo del puntero",
			dto.IsConfigured, dto.Topology, dto.Compliant, dto.Message, len(dto.Roles))
	}
	requireSameDir(t, "Root", dto.Root, ws.Master)

	_, specsDir := svc.specsRepoDir()
	requireSameDir(t, "specsRepoDir", specsDir, ws.Specs)

	if _, cfg, err := svc.effectiveConfig(); err != nil || cfg == nil || cfg.Workspace.Name != "ejemplo-canonico" {
		t.Errorf("effectiveConfig = (%v, %v); se esperaba la configuración del repositorio de specs", cfg, err)
	}
}

// H-61: la regla es la del hub (`hub.IsConfiguredAt`): sin puntero ni axiom.yaml propio la carpeta no
// está configurada, aunque una subcarpeta con nombre de repositorio de specs tenga uno.
func TestWorkspaceWithoutPointerIsNotConfigured(t *testing.T) {
	t.Parallel()
	ws := workspacetest.Canonical(t)
	if err := os.Remove(filepath.Join(ws.Master, ".axiom-workspace")); err != nil {
		t.Fatal(err)
	}
	if hub.IsConfiguredAt(ws.Master) {
		t.Fatal("premisa: sin puntero el hub no debe considerarla configurada")
	}
	dto, err := NewServiceWithHub(ws.Master, nil).GetWorkspace()
	if err != nil {
		t.Fatalf("GetWorkspace: %v", err)
	}
	if dto.IsConfigured || dto.Topology != "unconfigured" {
		t.Errorf("GetWorkspace = configurado %v, topología %q; sin puntero ni axiom.yaml la carpeta no está configurada", dto.IsConfigured, dto.Topology)
	}
}

// H-61: al arrancar en la carpeta maestra, el panel la da de alta en el hub con su topología efectiva.
func TestNewServiceRegistersTheMasterWithItsTopology(t *testing.T) {
	ws := workspacetest.Canonical(t)
	NewService(ws.Master)

	mgr, err := hub.NewManager("")
	if err != nil {
		t.Fatal(err)
	}
	list, err := mgr.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, rec := range list {
		if strings.EqualFold(filepath.Clean(rec.Path), filepath.Clean(ws.Master)) {
			if rec.Topology != "multirepo" || !rec.IsConfigured {
				t.Errorf("alta = topología %q, configurado %v; se esperaba multirepo configurado", rec.Topology, rec.IsConfigured)
			}
			return
		}
	}
	t.Errorf("la carpeta maestra %s no se dio de alta en el hub: %+v", ws.Master, list)
}

// H-61: el respaldo bajo demanda guarda el axiom.yaml efectivo, el del repositorio de specs.
func TestCreateBackupIncludesTheEffectiveConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AXIOM_STATE_DIR", "")
	ws := workspacetest.Canonical(t)

	item, err := NewServiceWithHub(ws.Master, nil).CreateBackup("multirepo")
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	m, err := backup.ReadManifest(filepath.Join(backup.BackupRootFor(home), item.Name, backup.ManifestFilename))
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	want := filepath.Join(ws.Specs, "axiom.yaml")
	wantInfo, err := os.Stat(want)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range m.Entries {
		if info, err := os.Stat(entry.OriginalPath); err == nil && entry.Existed && os.SameFile(info, wantInfo) {
			return
		}
	}
	t.Errorf("el respaldo no incluye %s: %+v", want, m.Entries)
}

// H-61: tras actualizar, la carpeta maestra de un multirepo es un workspace de Axiom y se sincroniza.
func TestPostUpdateSync_RunsInTheMultirepoMaster(t *testing.T) {
	calls := stubRunAppArgs(t, func([]string, io.Writer) error { return nil })
	ws := workspacetest.Canonical(t)
	svc := NewServiceWithHub(ws.Master, nil)
	svc.versions, _, _ = newTestVersionChecker("v3.7.0", []VersionInfo{{Status: versionStatusUpToDate}})

	svc.StartPostUpdateSync()
	st := waitUpdateFinished(t, svc)
	if len(*calls) != 1 || st.Sync == nil || !st.Sync.Executed {
		t.Fatalf("estado = %+v, llamadas %+v; se esperaba la sincronización ejecutada en la maestra", st, *calls)
	}
}
