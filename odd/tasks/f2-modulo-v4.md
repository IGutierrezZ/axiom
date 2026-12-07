# ODD: Renombrar el módulo Go a /v4 (f2-modulo-v4)

## Objetivo

Que el módulo Go se llame `github.com/IGutierrezZ/axiom/v4`, para que la etiqueta `v4.0.0` sea válida para la herramienta de Go: `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest` resuelve la v4 y los binarios compilados desde `main` informan de una pseudoversión 4.x, compatible con `axiom.min_version: 4.0.0`.

## Problema y porqué

- La fase 2 trae cambios incompatibles (`axiom doctor` sale con código 1 si falla una comprobación; se retiró `axiom archive sync`), así que la próxima versión es `v4.0.0`.
- Go exige que un módulo con etiquetas `v4.x.y` declare el sufijo `/v4`. Con `module github.com/IGutierrezZ/axiom/v3`, `go install …/v3/...@latest` se queda en `v3.12.0` y una compilación desde `main` informa de `3.12.1-0.…`.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2. Prefijo de rama `refactor`.
- **Sustitución mecánica.** `github.com/IGutierrezZ/axiom/v3` pasa a `github.com/IGutierrezZ/axiom/v4` en `go.mod`, en todos los `.go` y en las referencias vivas fuera de Go (`.goreleaser.yaml`, instaladores, `update.js`, documentación). Los históricos (`openspec/changes/archive/`, `odd/tasks/` de otros cambios, `docs/plan/`) no se tocan.
- **Actualizador.** `internal/update/registry.go` declara la ruta `/v4`. La actualización estable descarga el binario publicado en todos los sistemas y no depende de la ruta del módulo. El canal beta compila con `go install <ruta>@main`: un binario beta v3 ya instalado pedirá `…/v3/cmd/axiom@main` y Go lo rechazará porque `main` declara `/v4` («module declares its path as … but was required as …»). Ese mensaje lo da el binario antiguo, cuyo código no se puede cambiar desde aquí, así que la transición se documenta en `docs/versionado.md` con la orden exacta de instalación a mano.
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

- [ ] T1 · Módulo e imports a `/v4` (`go.mod`, `.go`, `registry.go` y pruebas que fijan la ruta, `.goreleaser.yaml`, instaladores y `update.js`); `refactor!:` con `BREAKING CHANGE:`.
- [ ] T2 · Referencias fuera de Go, migración a v4 en `docs/versionado.md` y `## Spec viva` integrada.

Ruta: T1 y T2 en línea (sustitución mecánica; sin motivo para delegar un escritor).

## Criterio de terminado

- `git grep "IGutierrezZ/axiom/v3"` solo devuelve históricos.
- `gofmt`, `go build ./...`, `go vet ./...` y `GOOS=windows go vet ./...` limpios; pruebas focalizadas en verde; `scripts/pre-pr-check.sh` en verde.
- PR fusionada con merge commit y checks obligatorios en verde.
