package cli

import (
	"testing"

	"github.com/IGutierrezZ/axiom/v4/internal/acceptancetests/marks"
	"github.com/IGutierrezZ/axiom/v4/internal/sddpublish"
)

// H-67: el aviso del código del rol sin subir llega al resultado que conoce el panel, sin negativa.
func TestMarksPublishResultCarriesWarnings(t *testing.T) {
	got := marksPublishResult(sddpublish.Result{
		Status: sddpublish.StatusPublished, Remote: "origin", Branch: "main",
		Warnings: []sddpublish.Warning{{Code: sddpublish.CodeCodeCommitsUnpublished, Label: "commits de código sin subir",
			Message: "la rama inc/x de repo-backend tiene commits de código sin subir (abc1234)", Continuation: "sube tú `git push`"}},
	})
	want := marks.MarksPublishWarning{Code: "code_commits_unpublished", Label: "commits de código sin subir",
		Message: "la rama inc/x de repo-backend tiene commits de código sin subir (abc1234)", Continuation: "sube tú `git push`"}
	if got.Refusal != nil || got.Status != "published" || len(got.Warnings) != 1 || got.Warnings[0] != want {
		t.Fatalf("resultado = %+v", got)
	}
	if empty := marksPublishResult(sddpublish.Result{Status: sddpublish.StatusUpToDate}); empty.Warnings != nil {
		t.Errorf("sin avisos no hay avisos: %+v", empty.Warnings)
	}
}
