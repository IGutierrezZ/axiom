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

- [x] T1 · Origen fijado al compilar, token y comprobación de versión en GitLab; retirada de `advisory.go`. Ruta: inline.
- [x] T2 · Descarga y verificación desde GitLab. Ruta: inline.
- [x] T3 · Panel (orden manual y vídeos) y ayuda. Ruta: inline.
- [x] T4 · Documentación y spec viva integrada. Ruta: inline.

## Criterios de aceptación

- Sin `-ldflags`, las URL, la firma y los textos son los de hoy.
- Con `GitLabProject`, `axiom update`, `axiom upgrade`, `axiom upgrade --to` y el panel no piden a GitHub nada relativo a Axiom.
- El token nunca sale del host del proyecto ni viaja sin TLS.
- Un proyecto privado sin token da un error que explica cómo identificarse.

## Progreso y evidencia

- Contratos de la API contrastados con la documentación de GitLab (releases, ficheros del repositorio y autenticación REST), de `glab config get` y con el cliente GitLab de GoReleaser.

- T1: `gofmt -l` y `go vet` limpios. Pruebas escritas y pendientes de la CI.
  - Commit: `c4f0ea545`.
- T2: la descarga usa la misma verificación (firma, huella y sustitución) que en GitHub; solo cambian las URL y la identidad firmada. Pruebas pendientes de la CI.
  - Commit: `da04f49ba`.
- T3: pruebas de Node, 156 en verde en local; `scripts/deadcode-ratchet.sh` sin funciones nuevas; `go vet` limpio en Windows y en Linux. Pruebas de Go pendientes de la CI.
  - Commit: `7b5d9df69`.
- Primera pasada de la CI: `TestUpdateBannerOffersRestartWhenTheInstalledBinaryDiffers` exigía `axiom@latest` en `update.js`; ahora comprueba que la orden manual sale del servidor. El resto de `internal/dashboard` pasó.
- T4: `docs/usage.md` («Compilar Axiom con las actualizaciones en GitLab»), `docs/privacidad.md` y spec viva integrada con `axiom archive integrate --odd actualizaciones-gitlab`.
- Sin verificar: no se ha compilado un binario con el `-X` ni se ha probado contra un GitLab real; las pruebas simulan sus respuestas a partir de la documentación. Tampoco se ha probado con un `glab` que guarde el token en el llavero del sistema.
- Observado y fuera de alcance: los dos plugins de OpenCode del registro de herramientas siguen comparándose con la última release de GitHub, sin versión fijada.

## Siguiente paso

Abrir la PR y dejar la CI en verde. Queda para la fase de la pipeline: el `-X`, la firma con la identidad de GitLab y los enlaces con `direct_asset_path`.

## Spec viva

### Capacidad: axiom-updater-resilience

```openspec
## ADDED Requirements

### Requirement: Origen de las versiones de Axiom fijado al compilar (RF-UPD-20)

El origen de las versiones de Axiom DEBE fijarse al compilar con la variable `GitLabProject` del paquete `internal/releaseorigin`. Vacía, el valor de la versión pública, Axiom DEBE usar GitHub. Con `<host>/<grupo>/<proyecto>`, la comprobación de versión, `axiom upgrade`, `axiom upgrade --to`, los vídeos del manual y los enlaces DEBEN usar ese proyecto de GitLab, y Axiom NO DEBE pedir a GitHub nada relativo a sí mismo. Con un valor mal formado, la comprobación y la descarga DEBEN fallar sin hacer peticiones ni volver a GitHub. Ninguna opción, variable de entorno ni fichero DEBE cambiar el origen, y `axiom help` DEBE mostrarlo. Las herramientas de terceros DEBEN conservar el suyo.

Con origen GitLab:
- El token DEBE ser `GITLAB_TOKEN` o, sin ella, el que `glab` guarda para el host del proyecto. DEBE enviarse solo por HTTPS y a ese host, y una redirección de HTTPS a HTTP DEBE rechazarse. Sin token, la petición DEBE hacerse sin credenciales.
- Una respuesta 401, 403 o 404 DEBE explicar cómo identificarse.
- La firma del manifiesto DEBE llevar el comentario de confianza `repo=<host>/<grupo>/<proyecto>;tag=vX.Y.Z`; cualquier otro DEBE rechazarse sin cambiar el binario instalado.
- Una última release cuya etiqueta no sea `vX.Y.Z` NO DEBE ofrecerse.
- El panel DEBE proponer `axiom upgrade` como orden manual, y NO DEBE proponer `go install`.

#### Scenario: Versión pública
- **DADO** un binario compilado sin fijar `GitLabProject`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la release se busca, se descarga y se verifica en GitHub como hasta ahora

#### Scenario: Actualización desde el proyecto de GitLab
- **DADO** un binario compilado con un proyecto de GitLab y un usuario con acceso a él
- **CUANDO** se ejecuta `axiom upgrade` y hay una release estable posterior
- **ENTONCES** se descarga de ese proyecto, se comprueban su firma y su SHA-256 y se sustituye el binario
- **Y** no se hace ninguna petición a GitHub relativa a Axiom

#### Scenario: Usuario sin acceso al proyecto
- **DADO** un binario compilado con un proyecto de GitLab privado y un usuario sin token
- **CUANDO** se ejecuta `axiom update`
- **ENTONCES** el error nombra `GITLAB_TOKEN` y `glab auth login --hostname <host>`

#### Scenario: Release firmada para otro origen
- **DADO** una release en el proyecto de GitLab cuyo manifiesto está firmado para `IGutierrezZ/axiom`
- **CUANDO** se ejecuta `axiom upgrade`
- **ENTONCES** la verificación falla y el binario instalado no cambia

#### Scenario: Origen mal formado
- **DADO** un binario compilado con un `GitLabProject` que no es `<host>/<grupo>/<proyecto>`
- **CUANDO** se comprueba si hay una versión nueva
- **ENTONCES** la comprobación falla y explica que el origen no es válido, sin hacer ninguna petición
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UPD:1
    definitive: RF-UPD-20
    capability: axiom-updater-resilience
    requirement: Origen de las versiones de Axiom fijado al compilar (RF-UPD-20)
```
