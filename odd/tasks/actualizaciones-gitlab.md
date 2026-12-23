# actualizaciones-gitlab

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/actualizaciones-gitlab.md`. Espejo Engram: `odd/actualizaciones-gitlab/tasks`.
> Rama: `inc/actualizaciones-gitlab`.

## Objetivo

Poder compilar un Axiom que tome sus versiones de un proyecto de GitLab, con el token de cada usuario, sin cambiar nada en la versión pública, que sigue en GitHub.

## Problema y porqué

La distribución corporativa exige que Axiom se actualice solo desde el repositorio de la organización. Hoy el origen está fijo en GitHub en la comprobación de versión, la descarga, los vídeos del manual y los enlaces, y el panel propone compilar con `go install` cuando una actualización falla.

## Alcance

`internal/releaseorigin` (nuevo), `internal/update`, `internal/update/upgrade`, `internal/httpdownload`, `internal/dashboard` (orden manual y vídeos), `internal/app` (ayuda), `docs/` y la spec viva `axiom-updater-resilience`.

Fuera de alcance: publicar en GitLab, `.gitlab-ci.yml`, `.goreleaser.yaml`, los instaladores `install.sh` e `install.ps1` (descargan de GitHub y conservan el método `go`), el renombrado del módulo, y las descargas de terceros (Engram, CodeGraph y los plugins de OpenCode).

## Decisiones

- **Una variable fijada por el enlazador.** `releaseorigin.GitLabProject`, vacía por defecto (GitHub). La versión corporativa se compila con `-X github.com/IGutierrezZ/axiom/v4/internal/releaseorigin.GitLabProject=<host>/<grupo>/<proyecto>`. Ninguna opción, variable de entorno ni fichero la cambia.
- **Falla cerrado.** Un valor mal formado no vuelve a GitHub: la comprobación y la descarga se rechazan. Una errata en la ruta de la variable no la detecta el enlazador; `axiom help` muestra el origen y sirve a la pipeline para comprobar el binario.
- **Solo la API de GitLab.** `releases/permalink/latest`, `releases/:tag/downloads/:fichero` y `repository/files/:ruta/raw`. Exige que la release enlace cada fichero con `direct_asset_path` igual a `/<nombre>`, que es lo que hace GoReleaser.
- **Token del usuario.** `GITLAB_TOKEN` y, si falta, el de `glab` para ese host. Va en `Authorization: Bearer`, solo por HTTPS y solo al host del proyecto. Go no reenvía esa cabecera a otro dominio, y los clientes rechazan una redirección de HTTPS a HTTP. Sin token se consulta sin credenciales, que basta si el proyecto es público.
- **La firma ata la release a su origen.** El comentario de confianza de minisign es `repo=<host>/<grupo>/<proyecto>;tag=vX.Y.Z`. Una release firmada para GitHub no vale en GitLab, ni al revés.
- **Sin compilación en el equipo.** Con origen GitLab, el panel propone `axiom upgrade` como orden manual, no `go install`.
- **El manifiesto de avisos se borra.** `internal/update/advisory.go` no tiene lector desde que se retiró la TUI (`a5a53dd31`): solo quedaba una URL de GitHub sin uso.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecutan `go test`, `go build`, `go run` ni `go install` (EDR): en local, `go vet`, `gofmt -l` y `scripts/deadcode-ratchet.sh`; las pruebas las valida la CI.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [ ] T1 · Origen fijado al compilar, token y comprobación de versión en GitLab; retirada de `advisory.go`. Ruta: inline.
- [ ] T2 · Descarga y verificación desde GitLab. Ruta: inline.
- [ ] T3 · Panel (orden manual y vídeos) y ayuda. Ruta: inline.
- [ ] T4 · Documentación y spec viva integrada. Ruta: inline.

## Criterios de aceptación

- Sin `-ldflags`, las URL, la firma y los textos son los de hoy.
- Con `GitLabProject`, `axiom update`, `axiom upgrade`, `axiom upgrade --to` y el panel no piden a GitHub nada relativo a Axiom.
- El token nunca sale del host del proyecto ni viaja sin TLS.
- Un proyecto privado sin token da un error que explica cómo identificarse.

## Progreso y evidencia

- Contratos de la API contrastados con la documentación de GitLab (releases, ficheros del repositorio y autenticación REST), de `glab config get` y con el cliente GitLab de GoReleaser.

## Siguiente paso

T1.
