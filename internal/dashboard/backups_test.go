package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/backup"
)

// TestGetBackupsReportsSizeOnDisk comprueba que cada respaldo lleva su tamaño en
// disco (la suma de los ficheros de su carpeta), que la pantalla Ecosistema muestra
// junto a la fecha. El manifiesto no guarda el tamaño, así que se calcula al listar.
func TestGetBackupsReportsSizeOnDisk(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	dir := filepath.Join(backup.BackupRootFor(home), "20261029120000")
	snapshot := filepath.Join(dir, "files", "settings.json")
	if err := os.MkdirAll(filepath.Dir(snapshot), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(snapshot, []byte(strings.Repeat("x", 1234)), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	manifestPath := filepath.Join(dir, backup.ManifestFilename)
	if err := backup.WriteManifest(manifestPath, backup.Manifest{
		ID:        "20261029120000",
		CreatedAt: time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC),
		RootDir:   dir,
		Entries: []backup.ManifestEntry{
			{OriginalPath: filepath.Join(home, ".claude", "settings.json"), SnapshotPath: snapshot, Existed: true},
		},
		FileCount: 1,
	}); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	manifestInfo, err := os.Stat(manifestPath)
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	items, err := NewService(t.TempDir()).GetBackups()
	if err != nil {
		t.Fatalf("GetBackups: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("GetBackups devolvió %d respaldos, se esperaba 1", len(items))
	}
	if want := 1234 + manifestInfo.Size(); items[0].SizeBytes != want {
		t.Errorf("SizeBytes = %d, se esperaba %d (fichero del respaldo + manifiesto)", items[0].SizeBytes, want)
	}
	if len(items[0].Files) != 1 {
		t.Errorf("Files = %v, se esperaba un fichero", items[0].Files)
	}
}

// TestBackupSizeBytesToleratesMissingRoot comprueba que un respaldo cuya carpeta
// ya no existe no rompe el listado: el tamaño queda a cero y se omite del JSON.
func TestBackupSizeBytesToleratesMissingRoot(t *testing.T) {
	t.Parallel()
	if got := backupSizeBytes(""); got != 0 {
		t.Errorf("backupSizeBytes(\"\") = %d, se esperaba 0", got)
	}
	if got := backupSizeBytes(filepath.Join(t.TempDir(), "no-existe")); got != 0 {
		t.Errorf("backupSizeBytes(carpeta inexistente) = %d, se esperaba 0", got)
	}
}

// TestCreateBackupFollowsAxiomStateDir comprueba que el respaldo bajo demanda va a
// la raíz de estado de Axiom y que, con AXIOM_STATE_DIR, el listado lo encuentra
// ahí y no deja nada en ~/.axiom.
func TestCreateBackupFollowsAxiomStateDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	stateDir := filepath.Join(t.TempDir(), "estado")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "state.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AXIOM_STATE_DIR", stateDir)

	svc := NewService(t.TempDir())
	item, err := svc.CreateBackup("prueba")
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "backups", item.Name, backup.ManifestFilename)); err != nil {
		t.Errorf("el respaldo debe estar bajo AXIOM_STATE_DIR: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".axiom")); !os.IsNotExist(err) {
		t.Errorf("no debe crearse ~/.axiom con AXIOM_STATE_DIR definida; stat err=%v", err)
	}
	items, err := svc.GetBackups()
	if err != nil {
		t.Fatalf("GetBackups: %v", err)
	}
	if len(items) != 1 || items[0].Name != item.Name {
		t.Errorf("GetBackups() = %v, se esperaba el respaldo recién creado", items)
	}
}

// RF-UIP-03: el respaldo bajo demanda se guarda con origen manual y fijado, para que la rotación
// de install, sync y upgrade no lo borre; el listado devuelve ese origen.
func TestCreateBackupIsManualAndPinned(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AXIOM_STATE_DIR", "")

	svc := NewService(t.TempDir())
	item, err := svc.CreateBackup("")
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	if !item.Pinned || item.Source != string(backup.BackupSourceManual) {
		t.Errorf("CreateBackup = %+v; se esperaba fijado y con origen manual", item)
	}
	m, err := backup.ReadManifest(filepath.Join(backup.BackupRootFor(home), item.Name, backup.ManifestFilename))
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if !m.Pinned || m.Source != backup.BackupSourceManual {
		t.Errorf("manifiesto = pinned %v, source %q; se esperaba fijado y manual", m.Pinned, m.Source)
	}
	items, _ := svc.GetBackups()
	if len(items) != 1 || items[0].Source != "manual" || !items[0].Pinned {
		t.Errorf("GetBackups() = %+v; se esperaba el respaldo manual fijado", items)
	}
}

// RF-UIP-03: POST /api/ecosystem/backups/pin fija y suelta por identificador, exige name y
// pinned (400) y responde 404 sin tocar nada si el respaldo no existe.
func TestEcosystemBackupPinEndpoint(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AXIOM_STATE_DIR", "")

	dir := filepath.Join(backup.BackupRootFor(home), "carpeta")
	manifestPath := filepath.Join(dir, backup.ManifestFilename)
	if err := backup.WriteManifest(manifestPath, backup.Manifest{ID: "20261130120000", CreatedAt: time.Now().UTC(), RootDir: dir, Source: backup.BackupSourceSync}); err != nil {
		t.Fatalf("WriteManifest: %v", err)
	}
	router := NewServer(NewService(t.TempDir())).Router()
	post := func(body string) *httptest.ResponseRecorder {
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/ecosystem/backups/pin", strings.NewReader(body)))
		return rr
	}

	for _, body := range []string{`{"pinned":true}`, `{"name":"20261130120000"}`, `no es json`} {
		if rr := post(body); rr.Code != http.StatusBadRequest {
			t.Errorf("POST %s = %d; se esperaba 400", body, rr.Code)
		}
	}
	if rr := post(`{"name":"no-existe","pinned":true}`); rr.Code != http.StatusNotFound {
		t.Errorf("respaldo inexistente = %d; se esperaba 404", rr.Code)
	}

	rr := post(`{"name":"20261130120000","pinned":true}`)
	var item BackupItem
	if rr.Code != http.StatusOK || json.Unmarshal(rr.Body.Bytes(), &item) != nil || !item.Pinned || item.Source != "sync" {
		t.Fatalf("fijar = %d %s; se esperaba 200 con el respaldo fijado", rr.Code, rr.Body.String())
	}
	if m, _ := backup.ReadManifest(manifestPath); !m.Pinned {
		t.Error("el manifiesto no quedó fijado")
	}
	if rr := post(`{"name":"20261130120000","pinned":false}`); rr.Code != http.StatusOK {
		t.Fatalf("soltar = %d; se esperaba 200", rr.Code)
	}
	if m, _ := backup.ReadManifest(manifestPath); m.Pinned {
		t.Error("el manifiesto sigue fijado tras soltarlo")
	}
	rrGet := httptest.NewRecorder()
	router.ServeHTTP(rrGet, httptest.NewRequest(http.MethodGet, "/api/ecosystem/backups/pin", nil))
	if rrGet.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET = %d; se esperaba 405", rrGet.Code)
	}
}

// El respaldo manual guarda el axiom.yaml del proyecto abierto: registra la raíz del
// proyecto para que el botón de restaurar, que no corre en el proyecto, lo restaure
// aunque el proyecto no cuelgue de home.
func TestCreateBackupRecordsTheProjectRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("AXIOM_STATE_DIR", "")
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "axiom.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	item, err := NewService(project).CreateBackup("")
	if err != nil {
		t.Fatalf("CreateBackup: %v", err)
	}
	m, err := backup.ReadManifest(filepath.Join(backup.BackupRootFor(home), item.Name, backup.ManifestFilename))
	if err != nil {
		t.Fatalf("ReadManifest: %v", err)
	}
	if m.ProjectRoot != project {
		t.Errorf("project_root = %q, se esperaba %q", m.ProjectRoot, project)
	}
}
