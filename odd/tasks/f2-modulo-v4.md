# ODD: Renombrar el módulo Go a /v4 (f2-modulo-v4)

## Objetivo

Que el módulo Go se llame `github.com/IGutierrezZ/axiom/v4`, para que la etiqueta `v4.0.0` sea válida para la herramienta de Go: `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest` resuelve la v4 y los binarios compilados desde `main` informan de una pseudoversión 4.x, compatible con `axiom.min_version: 4.0.0`.

## Problema y porqué

- La fase 2 trae cambios incompatibles (`axiom doctor` sale con código 1 si falla una comprobación; se retiró `axiom archive sync`), así que la próxima versión es `v4.0.0`.
- Go exige que un módulo con etiquetas `v4.x.y` declare el sufijo `/v4`. Con `module github.com/IGutierrezZ/axiom/v3`, `go install …/v3/...@latest` se queda en `v3.12.0` y una compilación desde `main` informa de `3.12.1-0.…`.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2. Prefijo de rama `refactor`.
- **Sustitución mecánica.** `github.com/IGutierrezZ/axiom/v3` pasa a `github.com/IGutierrezZ/axiom/v4` en `go.mod`, en todos los `.go` y en las referencias vivas fuera de Go (`.goreleaser.yaml`, instaladores, `update.js`, documentación). Los históricos (`openspec/changes/archive/`, `odd/tasks/` de otros cambios, `docs/plan/`) no se tocan.
- **Actualizador.** `internal/update/registry.go` declara la ruta `/v4`. La actualización estable descarga el binario publicado en todos los sistemas y no depende de la ruta del módulo. El canal beta compila con `go install <ruta>@main`: un binario beta v3 ya instalado pedirá `…/v3/cmd/axiom@main` y Go lo rechazará porque el `go.mod` de `main` declara `/v4`. Ese mensaje lo da el binario antiguo, cuyo código no se puede cambiar desde aquí, así que la transición se documenta en `docs/versionado.md` con la orden exacta de instalación a mano.
- **Commit incompatible.** El commit que cambia `go.mod` lleva `refactor!:` y un pie `BREAKING CHANGE:` con el nuevo camino de `go install`.

## Alcance autorizado

- T1: `go.mod`, todos los `.go` y lo que se ejecuta o se empaqueta con la ruta: `.goreleaser.yaml`, `scripts/install.ps1`, `scripts/install.sh` (la ruta de `go install`, también la que componen con `$GITHUB_REPO`, y los patrones `GOPRIVATE`) e `internal/dashboard/assets/js/update.js`. Van juntos porque `internal/update` e `internal/releasepolicy` comprueban que los instaladores y `.goreleaser.yaml` usan la versión mayor de `go.mod`.
- T2: `docs/platforms.md`, `docs/release-signing.md`, `docs/manual-de-inicio.md` (incluido el `go install` sin sufijo de las líneas 85-90), `docs/versionado.md` (migración a v4) y la `## Spec viva` integrada con `axiom archive integrate --odd f2-modulo-v4`.
- Fuera de alcance: crear la etiqueta o la release; cambiar el mensaje de error del binario v3 ya instalado; `.github/workflows/ci.yml`.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `gofmt`, `go build ./...`, `go vet ./...`, `GOOS=windows go vet ./...` y `go test -run` de `internal/update/...`, `internal/assets`, `cmd/axiom`, `internal/sizeratchet` y `TestImportsDirection`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 2.400 líneas, casi todas de la sustitución mecánica de imports.

## Tareas

- [x] T1 · Módulo e imports a `/v4` (`go.mod`, `.go`, `registry.go` y pruebas que fijan la ruta, `.goreleaser.yaml`, instaladores y `update.js`); `refactor!:` con `BREAKING CHANGE:`. Commit `e63d57279`. Comprobaciones: `gofmt -l` vacío; `go build ./...`, `go vet ./...` y `GOOS=linux go vet ./...` limpios (la máquina es Windows); `go test -run` de `internal/update` (incluida `TestInstallScriptsGoInstallPackageMatchesModuleMajor`, que detectó la ruta `/v3` que los instaladores componen con `$GITHUB_REPO`), `internal/update/upgrade`, `internal/assets`, `internal/sizeratchet`, `internal/releasepolicy`, las guardas de imports (`TestImportsDirection` y demás), `cmd/axiom`, `internal/dashboard` e `internal/components/engram`, y `node --test` de `internal/dashboard/jstest` (103), en verde.
- [x] T2 · Referencias fuera de Go (`docs/platforms.md`, `docs/release-signing.md`, `docs/manual-de-inicio.md`, incluido el `go install` sin sufijo de versión mayor), sección «Migración a v4» en `docs/versionado.md` con la orden del canal beta, y `## Spec viva` integrada con `axiom archive integrate --odd f2-modulo-v4`, commit `90d02c52f` (RF-DIS-03 renombrado y modificado, escenario de RF-UPD-07). Comprobaciones: `axiom archive integrate --odd f2-modulo-v4 --check` sin nada pendiente; `git grep "IGutierrezZ/axiom/v3"` solo devuelve históricos y este documento.

Ruta: T1 y T2 en línea (sustitución mecánica; sin motivo para delegar un escritor).

## Criterio de terminado

- `git grep "IGutierrezZ/axiom/v3"` solo devuelve históricos.
- `gofmt`, `go build ./...`, `go vet ./...` y `GOOS=windows go vet ./...` limpios; pruebas focalizadas en verde; `scripts/pre-pr-check.sh` en verde.
- PR fusionada con merge commit y checks obligatorios en verde.

## Spec viva

RF-DIS-03 pasa de la migración a `/v3` a la ruta `/v4` que exige la etiqueta `v4.0.0`; se renombra porque su título nombraba `/v3`. El escenario de RF-UPD-07 citaba la ruta `/v3` como ejemplo de `go install`.

### Capacidad: axiom-distribution-identity

```openspec
## RENAMED Requirements

### Requirement: Ruta de módulo Go migrada a /v3 (RF-DIS-03) → Ruta de módulo Go migrada a /v4 (RF-DIS-03)

(Reason: la versión mayor pasa a 4 y Go exige que la ruta del módulo lleve el sufijo `/v4`; el requisito conserva su identidad y su texto se modifica en la sección MODIFIED de este delta bajo el nombre nuevo.)

## MODIFIED Requirements

### Requirement: Ruta de módulo Go migrada a /v4 (RF-DIS-03)

La ruta de módulo Go DEBE llevar el sufijo de la versión mayor de las etiquetas publicadas: con las etiquetas `v4.x.y`, `github.com/IGutierrezZ/axiom/v4`. La migración desde la ruta `/v3` DEBE ser una única reescritura mecánica aplicada a todos los ficheros que citan la ruta anterior: `go.mod`, los imports, la ruta que declara el actualizador (`GoImportPath` y `GoModulePath`), los `ldflags` de `.goreleaser.yaml`, la ruta de `go install` y los patrones `GOPRIVATE`, `GONOPROXY` y `GONOSUMDB` de los instaladores, y la orden manual que muestra el panel. Los documentos históricos (cambios archivados y documentos ODD de otros cambios) NO DEBEN reescribirse.
(Previously: la ruta migraba de `github.com/gentleman-programming/gentle-ai/v2` a la ruta `/v3` de Axiom.)

#### Scenario: Migración mecánica completa de la ruta de módulo
- **DADO** el módulo declarado con la ruta `/v3` en `go.mod`
- **CUANDO** se ejecuta la migración
- **ENTONCES** `go.mod` y todo fichero vivo que citaba la ruta `/v3` pasan a citar `/v4`
- **Y** `go build ./...` compila en verde tras la migración

#### Scenario: go install resuelve la versión mayor vigente
- **DADO** la etiqueta `v4.0.0` publicada sobre un `go.mod` que declara `github.com/IGutierrezZ/axiom/v4`
- **CUANDO** se ejecuta `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest`
- **ENTONCES** Go instala `v4.0.0`
- **Y** `axiom --version` informa de `v4.0.0`
```

### Capacidad: axiom-updater-resilience

```openspec
## MODIFIED Requirements

### Requirement: Versión de build visible y consistente (RF-UPD-07)

El símbolo de versión en `cmd/axiom/main.go` DEBE declararse como variable mutable sin valor por defecto (`var version string`), para que el linker (`-X main.version=...`) inyecte el tag exacto en los flujos de CI y GoReleaser. La versión informada DEBE resolverse con esta prioridad:
1. el valor inyectado;
2. si no hay inyección, `debug.ReadBuildInfo().Main.Version`, que `go install …@vX` rellena, salvo que esté vacía o sea `(devel)`;
3. la constante `fallbackVersion` como último recurso.
(Previously: el escenario de `go install` usaba la ruta `/v3` y la versión `v3.6.0`.)

#### Scenario: Inyección de versión en tiempo de enlace
- **DADO** una compilación con `-ldflags="-X main.version=v3.5.0"`
- **CUANDO** se ejecuta `axiom --version`
- **ENTONCES** la salida refleja `v3.5.0`

#### Scenario: Binario instalado con go install
- **DADO** un binario instalado con `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@v4.0.0`, sin ldflags
- **CUANDO** se ejecuta `axiom --version`
- **ENTONCES** la salida refleja `v4.0.0`, no la constante `fallbackVersion`
```
