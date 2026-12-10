package marks

// Tipos de la publicación de las marcas que el panel pide y la CLI ejecuta: la publicación vive
// en internal/cli (único importador de sddpublish), y el panel solo conoce la petición y el
// resultado.

// MarksPublishRequest es la petición del dashboard para publicar las marcas de pruebas de un
// cambio (C-06-d): CWD es el workspaceRoot, Change el cambio y Branch la rama que la persona vio
// en la pantalla (vacía si no se ata).
type MarksPublishRequest struct{ CWD, Change, Branch string }

// MarksPublishRefusal es una negativa tipada de la publicación de marcas, con el código, la
// etiqueta, el mensaje y la continuación que da sddpublish.
type MarksPublishRefusal struct {
	Code         string
	Label        string
	Message      string
	Continuation string
	Details      map[string]any
}

// MarksPublishResult es el resultado de publicar las marcas. Status es `published`, `up_to_date`
// o `refused`; con Refusal, Status es `refused`. Commit es el SHA del commit de marcas y
// PushedSHA el SHA subido; GitRoot es el repositorio donde se publicó.
type MarksPublishResult struct {
	Status, Remote, Branch, GitRoot, Commit, PushedSHA string
	Replayed                                           bool
	UncommittedDocs                                    []string
	Warnings                                           []MarksPublishWarning
	Refusal                                            *MarksPublishRefusal
}

// MarksPublishWarning es un aviso que no impide publicar las marcas (H-67): el código de un rol sin
// subir, con el código, la etiqueta, el mensaje y la continuación que da sddpublish.
type MarksPublishWarning struct {
	Code         string
	Label        string
	Message      string
	Continuation string
}
