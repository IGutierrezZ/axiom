package manual

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

type manifestVideo struct {
	ID     string `json:"id"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// TestManifestMatchesRepositoryVideos recalcula id, tamaño y SHA-256 de cada MP4 versionado y
// falla si videos.json difiere: el panel verifica las descargas contra ese manifiesto.
func TestManifestMatchesRepositoryVideos(t *testing.T) {
	raw, err := Files.ReadFile("videos.json")
	if err != nil {
		t.Fatalf("videos.json no está embebido: %v", err)
	}
	var m struct {
		Videos []manifestVideo `json:"videos"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("videos.json no es JSON válido: %v", err)
	}

	paths, err := filepath.Glob(filepath.Join("videos", "*.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	var want []manifestVideo
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		want = append(want, manifestVideo{
			ID:     strings.TrimSuffix(filepath.Base(p), ".mp4"),
			Bytes:  int64(len(data)),
			SHA256: hex.EncodeToString(sum[:]),
		})
	}
	sort.Slice(want, func(i, j int) bool { return want[i].ID < want[j].ID })
	got := append([]manifestVideo(nil), m.Videos...)
	sort.Slice(got, func(i, j int) bool { return got[i].ID < got[j].ID })

	regen := "regenéralo con el script de docs/manual/videos.md (sección «Manifiesto»)"
	if len(got) != len(want) {
		t.Fatalf("videos.json lista %d vídeos y docs/manual/videos tiene %d MP4: %s", len(got), len(want), regen)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("videos.json difiere para %s: manifiesto %+v, MP4 %+v: %s", want[i].ID, got[i], want[i], regen)
		}
	}
}

// TestEmbeddedFilesPresent comprueba que el manual y una portada por vídeo salen del binario.
func TestEmbeddedFilesPresent(t *testing.T) {
	if _, err := Files.ReadFile("index.html"); err != nil {
		t.Fatalf("index.html no está embebido: %v", err)
	}
	paths, _ := filepath.Glob(filepath.Join("videos", "*.mp4"))
	for _, p := range paths {
		jpg := "videos/" + strings.TrimSuffix(filepath.Base(p), ".mp4") + ".jpg"
		if _, err := Files.ReadFile(jpg); err != nil {
			t.Errorf("falta la portada embebida %s: %v", jpg, err)
		}
	}
}
