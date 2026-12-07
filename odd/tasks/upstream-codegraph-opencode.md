# ODD: arreglos de upstream sobre CodeGraph, OpenCode y menores

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/upstream-codegraph-opencode.md`.
> Espejo de recuperación en Engram: topic `odd/upstream-codegraph-opencode/tasks`, proyecto `axiom`.
> Rama `fix/upstream-codegraph-opencode`, worktree `C:\repos\axiom-wt\upstream-codegraph-opencode\axiom`.

## Objetivo

Traer a Axiom v4, re-derivados (sin cherry-pick), los arreglos de gentle-ai (`origin/main` = `413c4f92`) sobre CodeGraph en OpenCode, la sonda de versión de CodeGraph, el borrado legacy de Engram en Claude, la prueba del catálogo V2 de OpenCode y las raíces `.trae/skills` del registro de skills; decidir con evidencia los puntos de Pi y de los subagentes ocultos de OpenCode V2, y limpiar la documentación de compatibilidad de OpenCode de la revisión nativa retirada con RDD.

## Problema y porqué

- Un `opencode.json` con CodeGraph propio (`--no-watch`, ejecutable absoluto o `--path`) no cuenta como cableado efectivo: `sync` ejecuta el instalador de CodeGraph y falla la poscondición (`internal/agents/opencode/adapter.go:186-196` exige `[codegraph serve --mcp]` exacto).
- `codegraph --version` no tiene tope (`internal/components/communitytool/codegraph_version.go:31`) y se ejecuta dos veces por instalación (`tool.go:147` vía `codeGraphNeedsPinnedUpdate` y `tool.go:197`); una shim de npm puede colgarla.
- Si el borrado del fichero legacy de Engram en Claude se hace pero falla la poda de su carpeta, `injectClaudeUserConfig` (`internal/components/engram/inject.go:655-657`) y `injectClaudeWorkspaceMCPJSON` (`:713-715`) devuelven `InjectionResult{}` y el cambio ya hecho no se registra; los llamantes (`:339-342`, `:350-353`) también lo descartan.
- `internal/assets/opencode_v2_plugins_test.go:61-63` sondea el fichero publicado cada 20 ms; un lector abierto puede impedir el reemplazo atómico en Windows.
- Trae está en el catálogo y su adaptador usa `~/.trae/skills`, pero `internal/skillregistry/registry.go:50-71` y `:96-112` no listan `.trae/skills`.
- `docs/opencode-compatibility.md:8-12,16-31,39-44` describe activos de revisión, arnés de host y conformidad de revisión nativa retirados con RDD (`7b17ef1c4`, `6460791a2`) y enlaza `odd/tasks/opencode-v2-support.md`, que no existe.

## Alcance y restricciones

- Área: `internal/agents/opencode/**` (salvo las pruebas nuevas de BOM de la sesión `bom-permisos`), `internal/components/communitytool/**`, `internal/components/engram/inject.go` y sus pruebas, `internal/assets/opencode_v2_plugins_test.go`, `internal/skillregistry/**`, overlays de OpenCode solo con evidencia, `docs/opencode-compatibility.md`, `docs/components.md`.
- Fuera: `internal/components/filemerge/**`, `internal/components/engram/download.go`, `internal/cli/**`, todo lo que dependa de `opencode/file_references.go` (no existe en Axiom).
- Imports `gentle-ai/vN` → `github.com/IGutierrezZ/axiom/v4`. Pruebas localizadas con `-run`; nada de binarios sueltos.
- TDD: desactivado (fuente: `axiom.yaml` no declara modo TDD ni hay elección de sesión); ejecutor `go test` de los paquetes tocados.
- Entrega `single-pr`, un commit por tarea. Previsión: unas 700 líneas (la mayoría pruebas); `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [ ] **T1 · CodeGraph nativo en OpenCode (`92adfadf`, parcial)** — ruta: inline.
  - `adapter.go`: `parseCodeGraphCommand` acepta `--no-watch` y ejecutable absoluto (`codegraph`, `.exe`, `.cmd`, también rutas Windows al inspeccionar en POSIX); `--path`, `--path=` y `-p` con valor no vacío marcan proyecto fijado. `codeGraphEntry` toma la entrada autoritativa (jsonc antes que json; un fichero con entrada nunca cae al otro). `PinnedCodeGraphPath` y `NativeCodeGraphWiringError` (ruta, clave `mcp.servers.codegraph` y condición incumplida).
  - `codegraph_contract.go`: una entrada fijada cuenta como configurada por el usuario (sin instalador ni reescritura). `codegraph_guidance.go`: `ReconcileOpenCodeCodeGraph` devuelve el diagnóstico nativo antes de lanzar el instalador.
  - `docs/components.md`: sección del cableado de CodeGraph en OpenCode.
  - Comprobación: `go test ./internal/agents/opencode/ -run 'CodeGraph'` y `go test ./internal/components/communitytool/ -run 'OpenCode|Pinned|CodeGraph'`.
- [ ] **T2 · Sonda acotada de CodeGraph (`5cf53bdc`, solo la sonda)** — ruta: inline.
  - `codegraph_version.go`: `exec.CommandContext` con tope de 10 s y `WaitDelay` de 2 s; el caso de error sin salida conserva el «no se puede determinar».
  - Comprobación: `go test ./internal/components/communitytool/ -run 'Version'`.
- [ ] **T3 · Engram: borrado legacy de Claude con poda fallida (`641c1383`)** — ruta: inline.
  - `inject.go`: los dos llamantes de `RemoveManagedLegacyClaudeConfig` (`:655`, `:713`) informan del fichero borrado junto al error, y los dos de `injectWithOptions` (`:339`, `:350`) propagan `Changed`/`Files` con el error.
  - Prueba de poda fallida con permisos de carpeta (se salta en Windows y como root, igual que upstream: la verifica la CI en Linux) y prueba del camino feliz con poda.
  - Comprobación: `go test ./internal/components/engram/ -run 'LegacyRemoval|ManagedLegacy'`.
- [ ] **T4 · Prueba del catálogo V2 con evento barrera (`066208d7`)** — ruta: inline.
  - El arnés espera a que el flujo reanude tras un evento barrera en lugar de leer el fichero publicado; lee el destino solo al final.
  - Comprobación: `go test ./internal/assets/ -run 'TestOpenCodeV2CatalogAndRegistry'`.
- [ ] **T5 · `.trae/skills` en el registro de skills (`4309309f`, solo esto)** — ruta: inline.
  - Raíz de usuario `~/.trae/skills` y de proyecto `<proyecto>/.trae/skills`, con prueba.
  - Comprobación: `go test ./internal/skillregistry/`.
- [ ] **T6 · Pi (`d4031388`, condicional)** — ruta: inline, sin código.
- [ ] **T7 · Subagentes ocultos en OpenCode V2 (`92aba6b8`, investigación)** — ruta: inline, sin código.
- [ ] **T8 · `docs/opencode-compatibility.md`** — ruta: inline.
  - Quitar la fila y los párrafos de la revisión nativa, el arnés de host y el enlace roto; describir los cuatro activos V2 actuales y lo que de verdad se comprueba hoy (`scripts/test-opencode-v2-contracts.sh`, `internal/assets/opencode_v2_plugins_test.go`).

## Criterios de aceptación

- Un `opencode.json(c)` con CodeGraph nativo válido (incluidos `--no-watch` y ejecutable absoluto) no lanza el instalador ni cambia bytes; uno fijado con `--path/-p` es configuración del usuario; uno nativo deshabilitado o mal formado detiene la conciliación con un error que nombra ruta, clave y condición.
- La sonda `--version` termina en un tiempo acotado.
- El borrado legacy de Claude ya hecho se informa aunque falle la poda.
- Pruebas localizadas en verde; `scripts/pre-pr-check.sh` en verde; checks obligatorios de la PR en verde.

## Hallazgos (T6 y T7)

_Pendiente de rellenar al cerrar cada tarea._

## Progreso y evidencia

_Sin tareas cerradas todavía._

## Siguiente paso

T1.
