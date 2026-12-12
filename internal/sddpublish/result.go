package sddpublish

import (
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/branch"
)

// Schema es el esquema del JSON de `axiom sdd publish --json` (DD-10, §5.3).
const Schema = "axiom.sdd-publish/v1"

// Remote es el único remoto al que publica `axiom sdd publish`.
const Remote = "origin"

// maxUnpublishedCommits es el límite de commits sin subir que se examinan (DD-09, paso 8); es una
// variable de paquete para que las pruebas lo reduzcan, y ningún código de producción la cambia. Con
// más, la negativa es `unpublished_range_too_large`.
var maxUnpublishedCommits = 500

// Request es la petición de `Publisher.Run`.
type Request struct {
	CWD     string // workspaceRoot resuelto por la CLI, nunca el directorio del proceso
	Change  string
	Archive bool   // plan de archivado (rama `-archive` o integración in situ)
	Branch  string // opcional: la rama que autorizó la persona
	// IncludeChanges son otros cambios cuyos commits de documentos sin subir, mezclados en la rama
	// con los de este, la persona decide publicar juntos (H-164, `--include-change`): sus rutas no
	// cuentan como ajenas ni como código y sus commits ya confirmados suben en el mismo push. Sus
	// documentos sin confirmar no se confirman. Sin ellos nunca se publica trabajo de otro cambio.
	IncludeChanges []string
	// Only restringe la publicación a estos nombres, relativos a la carpeta del cambio, y solo
	// acepta los que da docpaths.ExactAllowed (hoy `pruebas-estado.yaml`). Exige el repositorio de
	// specs in situ y no admite Archive. Solo lo usa el publicador de marcas del dashboard; el verbo
	// `axiom sdd publish` nunca lo rellena.
	Only []string
	// Replay, con Only, habilita un único reintento por reproducción ante `push_non_fast_forward`:
	// recibe el contenido local y el remoto del fichero y devuelve el fusionado. Sin Only se rechaza.
	Replay func(local, remote []byte) ([]byte, error)
}

// Status es el estado de una publicación.
type Status string

const (
	StatusPublished Status = "published"
	StatusUpToDate  Status = "up_to_date"
	StatusRefused   Status = "refused"
)

// Context dice si la publicación es la del cambio o la de su archivado.
type Context string

const (
	ContextChange  Context = "change"
	ContextArchive Context = "archive"
)

// Code es el código tipado de una negativa: un token estable en inglés (DD-09, §5.3).
type Code string

// Los que reenvía `internal/branch` (`config_invalid`, `not_a_git_repository`, `git_failed`,
// `detached_head`, `wrong_branch`, `integration_branch` y los demás de la planificación) conservan
// su código y su etiqueta.
const (
	CodeStoreWithoutFiles       Code = "store_without_files"
	CodeChangeNotFound          Code = "change_not_found"
	CodeRemoteMissing           Code = "remote_missing"
	CodeUnpublishedRangeUnknown Code = "unpublished_range_unknown"
	CodeIdentityMissing         Code = "identity_missing"
	CodeCommitHookRejected      Code = "commit_hook_rejected"
	CodeCommitFailed            Code = "commit_failed"
	CodeUnpublishedRangeTooBig  Code = "unpublished_range_too_large"
	CodeCodeCommitsUnpublished  Code = "code_commits_unpublished"
	CodeForeignDocsUnpublished  Code = "foreign_docs_unpublished"
	CodePushNonFastForward      Code = "push_non_fast_forward"
	CodePushHookRejected        Code = "push_hook_rejected"
	CodeRemoteUnavailable       Code = "remote_unavailable"
	CodePushFailed              Code = "push_failed"
	CodeOnlyPathRejected        Code = "only_path_rejected"
	CodeOnlyRequiresInPlace     Code = "only_requires_in_place"
	CodeOtherCommitsUnpublished Code = "other_commits_unpublished"
	CodeReplayFailed            Code = "replay_failed"
	CodeConfigCommitsIncluded   Code = "config_commits_included"
	CodeIncludeChangeRejected   Code = "include_change_rejected"
	CodeTaskPathsNotPortable    Code = "task_paths_not_portable"
)

// labels son las etiquetas en castellano de los códigos propios de la publicación.
var labels = map[Code]string{
	CodeStoreWithoutFiles:       "almacén sin ficheros",
	CodeChangeNotFound:          "cambio inexistente",
	CodeRemoteMissing:           "no existe el remoto origin",
	CodeUnpublishedRangeUnknown: "sin referencia para calcular lo no subido",
	CodeIdentityMissing:         "identidad de git ausente",
	CodeCommitHookRejected:      "un hook rechazó el commit",
	CodeCommitFailed:            "el commit falló",
	CodeUnpublishedRangeTooBig:  "más de 500 commits sin subir",
	CodeCodeCommitsUnpublished:  "commits de código sin subir",
	CodeForeignDocsUnpublished:  "documentos de otro cambio sin subir",
	CodePushNonFastForward:      "el remoto avanzó",
	CodePushHookRejected:        "un hook (local o remoto) rechazó el push",
	CodeRemoteUnavailable:       "remoto inalcanzable o sin credenciales",
	CodePushFailed:              "el push falló",
	CodeOnlyPathRejected:        "ruta no permitida en la publicación acotada",
	CodeOnlyRequiresInPlace:     "la publicación acotada exige el repositorio de specs in situ",
	CodeOtherCommitsUnpublished: "hay otros commits sin subir",
	CodeReplayFailed:            "la reproducción del push falló",
	CodeConfigCommitsIncluded:   "la configuración sube con este cambio",
	CodeIncludeChangeRejected:   "cambio incluido no admitido",
	CodeTaskPathsNotPortable:    "rutas de tareas no portables en un multirepo",
}

// Label devuelve la etiqueta en castellano de un código: la propia de la publicación o, si es
// uno de los que reenvía `internal/branch`, la de ese paquete.
func Label(code Code) string {
	if label, known := labels[code]; known {
		return label
	}
	return branch.Label(string(code))
}

// Refusal es la negativa tipada de una publicación. Details lleva datos estructurados de la
// negativa: `commits`, `paths`, `timeout`, el recuento de commits.
type Refusal struct {
	Code         Code           `json:"code"`
	Label        string         `json:"label"`
	Message      string         `json:"message"`
	Continuation string         `json:"continuation"`
	Details      map[string]any `json:"details,omitempty"`
}

func refuse(code Code, message, continuation string, details map[string]any) *Refusal {
	return &Refusal{Code: code, Label: Label(code), Message: message, Continuation: continuation, Details: details}
}

// fromBranch convierte un rechazo de `internal/branch` en una negativa de la publicación, con su
// código, su mensaje y su continuación. Los detalles de texto de branch pasan tal cual.
func fromBranch(refusal *branch.Refusal) *Refusal {
	var details map[string]any
	if len(refusal.Details) > 0 {
		details = make(map[string]any, len(refusal.Details))
		for key, value := range refusal.Details {
			details[key] = value
		}
	}
	return refuse(Code(refusal.Code), refusal.Message, refusal.Continuation, details)
}

// RepositoryRef es el repositorio donde se publica.
type RepositoryRef struct {
	Name    string `json:"name"`
	GitRoot string `json:"gitRoot"`
}

// CommitResult es el commit de documentación que creó la publicación.
type CommitResult struct {
	SHA     string   `json:"sha"`
	Message string   `json:"message"`
	Paths   []string `json:"paths"`
}

// PushResult es el push de la rama: la refspec que se subió, el SHA publicado, si la rama
// remota se creó con ese push y los commits que subió, del más antiguo al más reciente.
type PushResult struct {
	Refspec string   `json:"refspec"`
	SHA     string   `json:"sha"`
	Created bool     `json:"created"`
	Commits []string `json:"commits,omitempty"`
}

// Result es el resultado de `Publisher.Run` y el documento `axiom.sdd-publish/v1`. Commit y Push
// se omiten cuando no ocurrieron; con una negativa posterior al commit, Commit sigue presente
// porque el commit local se conserva. Refusal es null salvo con status `refused`.
type Result struct {
	Schema     string         `json:"schema"`
	Change     string         `json:"change"`
	Context    Context        `json:"context"`
	Status     Status         `json:"status"`
	Repository *RepositoryRef `json:"repository,omitempty"`
	Remote     string         `json:"remote"`
	Branch     string         `json:"branch,omitempty"`
	InPlace    bool           `json:"inPlace"`
	Commit     *CommitResult  `json:"commit,omitempty"`
	Push       *PushResult    `json:"push,omitempty"`
	// UnpublishedCommits son los commits de la rama publicada que siguen sin estar en el remoto, del
	// más antiguo al más reciente, cuando la publicación no sube: con una negativa, los que la
	// impiden o quedan en local. Tras un push correcto queda vacío: lo subido va en Push.Commits
	// (H-40).
	UnpublishedCommits []string `json:"unpublishedCommits,omitempty"`
	// Resume es lo que ejecuta quien siga con el cambio publicado.
	Resume []string `json:"resume,omitempty"`
	// UncommittedDocs son los demás documentos del cambio con cambios sin confirmar que la
	// publicación acotada no tocó. Solo aparece con Only.
	UncommittedDocs []string `json:"uncommittedDocs,omitempty"`
	// Replayed dice que el push se hizo tras la reproducción única. Solo aparece con Only y Replay.
	Replayed bool `json:"replayed,omitempty"`
	// Warnings son avisos que no impiden publicar, siempre sin negativa: el código de un rol sin subir
	// en la publicación acotada de las marcas, que no da por hecho ese trabajo (H-67), y, en la
	// publicación ordinaria, los commits de la configuración que han subido con este cambio
	// (`config_commits_included`, H-152).
	Warnings []Warning `json:"warnings,omitempty"`
	// IncludedChanges son los otros cambios que la persona incluyó con `--include-change` y cuyos
	// commits de documentos han subido en el mismo push que este cambio, con esos commits (H-164).
	// Solo aparece tras un push correcto.
	IncludedChanges []IncludedChange `json:"includedChanges,omitempty"`
	Refusal         *Refusal         `json:"refusal"`
}

// IncludedChange es un cambio incluido en la publicación de otro (H-164) y los commits suyos que han
// subido, SHA cortos del más antiguo al más reciente.
type IncludedChange struct {
	Change  string   `json:"change"`
	Commits []string `json:"commits"`
}

// Warning es un aviso que no bloquea: lleva el mismo código, etiqueta, mensaje y continuación que la
// negativa equivalente.
type Warning Refusal

// ExitCode es el código de salida de la orden: 0 con `published` y `up_to_date`, 1 con `refused`.
func (r Result) ExitCode() int {
	if r.Status == StatusRefused {
		return 1
	}
	return 0
}

// ResumeSteps son las órdenes de quien continúa un cambio publicado: traer la rama (decisión de la
// persona) y dejar que `ensure` la adopte (RF-BRA-27). No llevan `-C`: la ruta de quien siga no se
// conoce.
func ResumeSteps(change string) []string {
	return []string{"git fetch origin", fmt.Sprintf("axiom branch ensure --change %s --json", change)}
}
