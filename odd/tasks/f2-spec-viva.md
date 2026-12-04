# ODD: Spec viva sin índice generado y con IDs únicos (f2-spec-viva)

## Objetivo

1. Dejar de generar `openspec/INDEX.md`: cada integración lo reescribía (totales, tabla por dominio y fecha) y dos ramas que integran chocaban siempre en él. Ningún código interpreta su contenido: el panel y `axiom archive list` escanean `openspec/specs/`.
2. Añadir una orden de producto que recorra `openspec/specs/` y falle ante identificadores de requisito duplicados, para que un duplicado entre dos ramas que integran a la vez falle en la PR y no meses después.

## Problema y porqué

- `internal/livingdoc/indexer.go` (`SyncIndexForProject`, `RenderIndexMarkdown`) escribe `INDEX.md` con `os.WriteFile`; lo disparan `livespec.Integration.Apply` (solo si ya existe), `axiom archive sync`, `axiom archive coldstart`, el botón «Sincronizar catálogo» del panel (`POST /api/archive/sync`) y `axiom init --profile knowledge`.
- `checkDuplicates` (`internal/livespec/ids.go`) solo bloquea los IDs que escribe la integración en curso; dos ramas que asignan el mismo `RF-X-n` y se fusionan sin conflicto dejan un duplicado silencioso.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño aprobado por el usuario el 2026-12-02).
- **Retirada completa de `INDEX.md`.** Se retiran el generador, sus disparadores, la ruta en `docpaths` y en el conjunto permitido de `techcontext`, las menciones de las skills y `openspec/INDEX.md` de este repositorio. Un `INDEX.md` que ya exista en un proyecto se conserva: Axiom deja de tocarlo.
- **`axiom archive sync`.** Su único efecto era regenerar el índice: se retira. La orden responde con un mensaje que explica la retirada y remite a `axiom archive list` y `axiom archive check-ids`, y sale con código 1 (falla cerrado: un script que la llame se entera).
- **Avisos del escaneo (RF-LDO-03).** Antes solo los devolvía la sincronización (`SyncReport`); ahora `GetCatalog` los incorpora a `Warnings` del catálogo, que ya muestran `axiom archive list` y el panel.
- **Panel.** Se retiran el botón «Sincronizar catálogo», `POST /api/archive/sync` y `Service.SyncLivingDocs`: el panel ya relee las specs en cada carga.
- **Nombre de la orden nueva.** `axiom archive check-ids`: el grupo `axiom archive` es el de la spec viva (`list`, `show`, `integrate`); no existe un grupo `axiom spec`.
- **Lógica de duplicados.** La orden carga el registro de `openspec/specs/` (`livespec.LoadRegistry` con `SpecsOnly`) y reutiliza `checkDuplicates` sin integración en curso; cualquier duplicado la hace fallar.
- **CI.** Job propio `Spec IDs` en `ci.yml` que corre también en las PR que solo tocan artefactos de planificación (los archivados solo tocan `openspec/`, y es ahí donde nace un duplicado). La guarda de `scripts/pre-pr-guards.txt` es una prueba de Go que ejecuta la orden en proceso sobre el propio repositorio.

## Revalidación contra `main` (`b99d5ae26`, 2026-12-04)

- Rutas del diseño correctas: `indexer.go:46` (`ScanSpecs`), `:199` (`RenderIndexMarkdown`, antes `:208`), `:265` (`os.WriteFile`), `livespec/apply.go:148`, `hub/init.go:283`, `docpaths.go:52`, `techcontext/verify.go:420`, `sdd-archive/SKILL.md:200-206`, `_shared/project-baseline-convention.md:24`, `ids.go:791`.
- Más disparadores de los previstos: `axiom archive sync` (`cmd/axiom/main.go`), `axiom archive coldstart` (vía `Service.ColdStart`), el aviso de `axiom init`, `skills/knowledge-query/SKILL.md` y la ayuda de `axiom archive integrate`.
- Más requisitos de la spec viva que lo citan: además de RF-ARC-02 (4) y RF-OLS-10, RF-LDO-02, RF-LDO-03, RF-LDO-06, RF-LDO-09, RF-LDO-10, RF-LDO-11, RF-KNW-03, RF-OLS-02, RF-PUB-01 y RF-CTX-20.
- `GetIndexPath` sigue sin llamantes de producción (está en `.deadcode-baseline.txt`).

## Alcance autorizado

- T1: `internal/livingdoc`, `internal/livespec`, `internal/hub`, `internal/docpaths`, `internal/techcontext`, `internal/dashboard` (botón, ruta y servicio de sincronización), `internal/cli/archive_integrate.go` (ayuda), `cmd/axiom/main.go`, skills embebidas y `skills/knowledge-query`, `docs/manual-de-inicio.md`, `docs/ROADMAP.md`, `.deadcode-baseline.txt`, `openspec/INDEX.md` (`git rm`), y sus pruebas.
- T2: `internal/livespec` (función exportada sobre `checkDuplicates`), `internal/cli` (orden nueva), `cmd/axiom/main.go`, `.github/workflows/ci.yml`, `scripts/pre-pr-guards.txt`, `docs/manual-de-inicio.md`.
- T3: `## Spec viva` integrada con `axiom archive integrate --odd f2-spec-viva`.
- Fuera de alcance: los históricos (`docs/archive`, `docs/plan`, `docs/audits`, `openspec/changes/archive`, `odd/tasks/` cerrados), los datos de migración de `internal/idmigration` (`contexts.yaml`, `residues.yaml`) y RF-UPS-04, que nombra `INDEX.md` como ruta protegida de las tandas de absorción y sigue siendo cierto.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go vet` y `go test -run` de los paquetes tocados; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 900 líneas (borrado mayoritario).

## Tareas

- [x] T1 · F2-2: retirar la generación de `openspec/INDEX.md` y todo lo que queda huérfano; pruebas de que integrar no crea ni toca `INDEX.md` y de que uno existente queda intacto. Commit `c5c046dea`.
- [x] T2 · F2-3: `axiom archive check-ids`, su job de CI y su guarda; pruebas con dos specs que comparten ID y con specs sanas.
- [ ] T3 · `## Spec viva` integrada con `axiom archive integrate --odd f2-spec-viva`, en el commit que cierra la feature.

Ruta: T1, T2 y T3 en línea (cambios acotados y ya mapeados; sin motivo para delegar un escritor).

## Criterio de terminado

- `git grep -n "INDEX.md"` sin resultados fuera de los históricos, de los datos de migración, de RF-UPS-04, de las notas `Previously` y de las pruebas que comprueban que un `INDEX.md` existente queda intacto.
- `axiom archive check-ids` sale con 0 en este repositorio y con un código distinto de 0 y un mensaje que nombra el ID y los ficheros ante un duplicado.
- `go vet` y `go test -run` de los paquetes tocados en verde; `scripts/pre-pr-check.sh` en verde.

## Progreso

- T1 hecha: `go vet ./...` limpio; `go test` en verde de `internal/livingdoc`, `internal/livespec` (`-run TestApply|TestWriteSet|TestIntegrat`), `internal/dashboard` (`-run TestArchive|TestEveryDashboardRoute|Knowledge|Specs|TestEmbeddedModulesParse`), `internal/hub` (`-run Knowledge|Baseline|Init`), `cmd/axiom` (`-run TestArchive|Knowledge|Help|Init`), `internal/docpaths`, `internal/techcontext` (`-run Verify|Scope`), `internal/idmigration` (`-run TestMigrate|TestRepositoryLegacyIDResidues`), `internal/cli` (`-run TestArchiveIntegrate`), `internal/sddpublish` (`-run TestPublishCommitsArchiveDeletions`), `internal/assets` y `internal/workspace` (`-run Guard|Retired`). La mención de `skills/knowledge-query/SKILL.md` pasa a T2 porque remite a la orden nueva.
- T2 hecha: `livespec.SpecDuplicates` reutiliza `checkDuplicates` sin integración en curso; `axiom archive check-ids` en `internal/cli/archive_check_ids.go`, despachada desde `cmd/axiom`; job `Spec IDs` en `ci.yml` (corre también con `artifacts_only`); guarda `./internal/cli TestRepositorySpecIDsAreUnique` en `scripts/pre-pr-guards.txt`; documentada en `docs/manual-de-inicio.md` (sección 8) y en las ayudas. `go test` en verde de `internal/cli` (`-run TestArchiveCheckIDs|TestRepositorySpecIDsAreUnique|TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign`), `cmd/axiom` (`-run TestArchive`), `internal/assets` e `internal/update` (por `ci.yml`). Este repositorio no tiene identificadores duplicados hoy.
- T3 en curso.
