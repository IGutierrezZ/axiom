package upgrade

import (
	"errors"
	"fmt"

	"github.com/IGutierrezZ/axiom/v4/internal/httpdownload"
	"github.com/IGutierrezZ/axiom/v4/internal/releaseorigin"
	"github.com/IGutierrezZ/axiom/v4/internal/update"
)

// releaseSource es de dónde se descarga una release y con qué identidad está firmada.
type releaseSource struct {
	identity     string // <dueño>/<repositorio> en GitHub, <host>/<grupo>/<proyecto> en GitLab
	assetURL     string
	checksumURL  string
	signatureURL string
}

// resolveReleaseSource localiza la release r.LatestVersion de r.Tool. Axiom sale del
// proyecto de GitLab fijado al compilar, si lo hay; todo lo demás, de GitHub.
func resolveReleaseSource(r update.UpdateResult, goos, goarch string) (releaseSource, error) {
	owner, repo, version := r.Tool.Owner, r.Tool.Repo, r.LatestVersion
	github := owner + "/" + repo
	if err := validateReleaseIdentity(github, version); err != nil {
		return releaseSource{}, err
	}
	if update.IsSelfTool(r.Tool) {
		project, err := releaseorigin.GitLab()
		if err != nil {
			return releaseSource{}, err
		}
		if project != nil {
			tag := "v" + version
			checksums := project.AssetURL(tag, "checksums.txt")
			return releaseSource{
				identity:     project.Identity(),
				assetURL:     project.AssetURL(tag, resolveArchiveName(repo, version, goos, goarch)),
				checksumURL:  checksums,
				signatureURL: checksums + ".minisig",
			}, nil
		}
	}
	return releaseSource{
		identity:     github,
		assetURL:     resolveAssetURLFn(owner, repo, version, goos, goarch),
		checksumURL:  resolveChecksumURLFn(owner, repo, version),
		signatureURL: resolveSignatureURLFn(owner, repo, version),
	}, nil
}

// explainAccess añade a un fallo de descarga cómo identificarse en GitLab cuando la
// respuesta es de falta de acceso. En GitHub devuelve err sin cambios.
func explainAccess(tool update.ToolInfo, err error) error {
	var status *httpdownload.StatusError
	if !update.IsSelfTool(tool) || !errors.As(err, &status) {
		return err
	}
	if hint := releaseorigin.AccessHint(status.Code); hint != "" {
		return fmt.Errorf("%w: %s", err, hint)
	}
	return err
}
