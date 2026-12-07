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

Rutas: todas inline. Ningún disparador de delegación se cumplió: cada tarea cupo en el presupuesto de evidencia (lectura acotada de su commit de upstream y de los ficheros de Axiom) y ninguna unidad pedía paralelismo ni proteger el contexto.

- [x] **T1 · CodeGraph nativo en OpenCode (`92adfadf`, parcial)** — `0bb55fa70`.
  - `adapter.go`: `parseCodeGraphCommand` acepta `--no-watch`, `--no-telemetry` y ejecutable absoluto (`codegraph`, `.exe`, `.cmd`; rutas Windows también al inspeccionar desde POSIX, y UNC); `--path`, `--path=` y `-p` con valor no vacío marcan proyecto fijado. `codeGraphEntry` toma la entrada autoritativa (jsonc antes que json; un fichero con entrada nunca cae al otro). `PinnedCodeGraphPath` y `NativeCodeGraphWiringError` (fichero, clave `mcp.servers.codegraph` y condición incumplida).
  - `codegraph_contract.go`: una entrada fijada cuenta como configurada por el usuario; la copia y la restauración cubren `opencode.json` y `opencode.jsonc` (antes, con jsonc presente, el json no entraba). `codegraph_guidance.go`: `ReconcileOpenCodeCodeGraph` devuelve el diagnóstico nativo antes de lanzar el instalador, a través de capacidades opcionales del adaptador (sin importar `agents/opencode` desde `communitytool`, a diferencia de upstream).
  - Ampliación sobre upstream: `--no-telemetry`. `codegraph serve --help` de la CLI fijada (1.6.7) lista `-p/--path`, `--mcp`, `--no-watch` y `--no-telemetry`; upstream rechaza la última, y una entrada nativa con ella bloquearía `sync` con el diagnóstico.
  - `docs/components.md`: sección «CodeGraph en OpenCode».
  - Evidencia: `go test ./internal/agents/opencode/ -run 'CodeGraph' -count=1` → ok; `go test ./internal/components/communitytool/ -run 'OpenCode|Pinned|CodeGraph' -count=1` → ok (48 subpruebas nuevas en verde, ninguna saltada).
  - Fuera: las pruebas de `internal/cli/sync_test.go` de upstream (área ajena); el comportamiento ya lo cubren las de `communitytool`.
- [x] **T2 · Sonda acotada de CodeGraph (`5cf53bdc`, solo la sonda)** — `758017ebb`.
  - `codegraph_version.go`: `exec.CommandContext` con tope de 10 s y `WaitDelay` de 2 s (variables de paquete para la prueba); una sonda caducada sin salida es versión ilegible.
  - Prueba con una shim real (`.cmd` en Windows, script en POSIX) cuyo hijo conserva la tubería: con `WaitDelay` vuelve en 0,27 s; sin él (comprobado quitándolo a mano) tarda 10,2 s y falla.
  - Evidencia: `go test ./internal/components/communitytool/ -run 'DefaultCodeGraphInstalledVersion|Version' -count=1` → ok.
  - Fuera: `tool.go` `exec.Command("pnpm","bin","-g")` tampoco tiene tope; el encargo era solo la sonda.
- [x] **T3 · Engram: borrado legacy de Claude con poda fallida (`641c1383`)** — `b4f3b3793`.
  - `inject.go`: `retireManagedLegacyClaudeConfig` informa del fichero borrado junto al error (y conserva la escritura del registro o del `.mcp.json` ya hecha) en los dos ámbitos; `injectWithOptions` propaga `Changed`/`Files` con el error.
  - Pruebas en los dos ámbitos (global y proyecto): poda fallida con permisos de carpeta (se salta en Windows y como root, como en upstream: la ejecuta la CI en Ubuntu) y camino normal con poda.
  - Evidencia: `go test ./internal/components/engram/ -run 'LegacyRemoval|ManagedLegacy|UnmanagedLegacy|ClaudeWorkspace|InjectClaude' -count=1` → ok; `TestInjectClaudeReportsLegacyRemovalWhenParentPruneFails` → SKIP en Windows, pendiente de la CI.
  - Seguimiento fuera de área: `internal/cli/sync.go:1255-1257` y `internal/cli/run.go:1731` descartan el resultado cuando hay error, así que el recuento de cambios de `sync` sigue sin ver ese borrado (la ejecución falla igualmente).
- [x] **T4 · Prueba del catálogo V2 con evento barrera (`066208d7`)** — `c14185da2`.
  - El arnés espera a que el flujo reanude tras un evento barrera y lee el fichero publicado solo sin escrituras en curso. El plugin de Axiom consume eventos igual que el de upstream (solo cambian identidad y ruta `.axiom`).
  - Evidencia: `go test ./internal/assets/ -run 'TestOpenCodeV2CatalogAndRegistry' -count=1` → ok tres veces seguidas (Node 24.20.0).
- [x] **T5 · `.trae/skills` en el registro de skills (`4309309f`, solo esto)** — `c1c19d422`.
  - `registry.go`: `~/.trae/skills` y `<proyecto>/.trae/skills`. La raíz de proyecto obliga a añadir `.trae/skills` a `PROJECT_MARKERS` de los dos `skill-registry.ts` (guarda `TestSkillRegistryPluginMarkersMatchCLIGuard`) y los digests de su revisión anterior (`c8820776`) a `internal/components/sdd/opencode_plugin_digests.go`, con el recuento de `opencode_runtime_test.go`: el mismo patrón que siguió Kiro en `c88207762`.
  - Prueba nueva `TestUserSkillDirsCoverEveryAdapterSkillsDir`: recorre el `SkillsDir` global de cada adaptador registrado.
  - Evidencia: `go test ./internal/skillregistry/ -count=1` → ok; `go test ./internal/assets/ -run 'SkillRegistryPlugin|OpenCodeV2Catalog' -count=1` → ok; `go test ./internal/components/sdd/ -run 'Historical|OpenCode.*Plugin|SkillRegistry|PluginDigest' -count=1` → ok.
- [x] **T6 · Pi (`d4031388`, condicional)** — descartado, sin código (ver Hallazgos).
- [x] **T7 · Subagentes ocultos en OpenCode V2 (`92aba6b8`, investigación)** — sin cambio, prueba manual pendiente (ver Hallazgos).
- [x] **T8 · `docs/opencode-compatibility.md`** — commit de documentación de este documento.
  - Fuera la fila «Native review», los párrafos del revisor y del arnés de host (retirados con RDD: `7b17ef1c4`, `6460791a2`) y el enlace a `odd/tasks/opencode-v2-support.md`, que no existe. Ahora describe los cuatro activos V2 actuales, el job de CI `opencode-v2-contracts` (`.github/workflows/ci.yml:63-81`) y la prueba de Node, y dice que no hay comprobación con un host V2 real.

## Criterios de aceptación

- Un `opencode.json(c)` con CodeGraph nativo válido (incluidos `--no-watch` y ejecutable absoluto) no lanza el instalador ni cambia bytes; uno fijado con `--path/-p` es configuración del usuario; uno nativo deshabilitado o mal formado detiene la conciliación con un error que nombra ruta, clave y condición.
- La sonda `--version` termina en un tiempo acotado.
- El borrado legacy de Claude ya hecho se informa aunque falle la poda.
- Pruebas localizadas en verde; `scripts/pre-pr-check.sh` en verde; checks obligatorios de la PR en verde.

## Hallazgos (T6 y T7)

### T6 · Pi: el nombre de upstream no aplica a Axiom

- Upstream cambia la guía de los hijos de Pi a «Use `mcp__codegraph__codegraph_explore` via `codemode`» porque ya no instala `pi-mcp-adapter`: Pi 0.99+ trae MCP integrado y la extensión lo sustituiría (gentle-ai `origin/main:internal/agents/pi/adapter.go:23-29`, «pi-mcp-adapter is retired»). Ese nombre y `codemode` son del MCP integrado de Pi.
- Axiom sigue declarando `npm:pi-mcp-adapter` (`internal/agents/pi/adapter.go:21-24`) y leyendo su `index.ts` (`internal/components/communitytool/pi_codegraph.go:534`); esa extensión expone el proxy `mcp`, que es lo que nombra hoy `pi_codegraph.go:408`. Cambiar solo el texto dejaría a los hijos pidiendo una herramienta que no existe con el adaptador instalado.
- Decisión: no se adopta. Traerlo exigiría antes retirar `pi-mcp-adapter` y migrar a MCP integrado, fuera del encargo, con Pi sin uso en el equipo.

### T7 · `hidden: true` en OpenCode V2: sin cambio

- Los subagentes de Axiom en OpenCode van con `hidden: true`: `general` y `explore` (`internal/assets/opencode/sdd-overlay-multi.json:32-44`) y los 14 `sdd-*`/`jd-*` (`:46-148`), con allowlist `permission.task` en el orquestador (`:9-30`), que la conversión V2 traduce a la acción `subagent` (`internal/components/sdd/opencode_v2.go:217-222`).
- Código y documentación de OpenCode V2 (Context7 `/anomalyco/opencode`):
  - `packages/core/src/tool/plugin/subagent.ts`: el gancho que añade «Available subagents:» a la descripción de la herramienta filtra `agent.mode !== "primary" && !agent.hidden` y lo que el permiso deniega. `hidden` solo afecta a esa lista.
  - `packages/core/src/agent.ts`: la herramienta resuelve el agente pedido con `Agent.Service.resolve()`, que rechaza solo los desconocidos y los primarios.
  - `services/site/src/docs/content/tools.mdx` (subagent): se lanza por ID; solo vale un agente en modo subagente; permiso `subagent` con el ID como recurso.
  - `services/site/src/docs/content/agents.mdx` (Hidden): «controls visibility, not security».
- Conclusión: en V2 un subagente oculto se puede lanzar por ID si el permiso lo deja; lo que pierde es aparecer en el catálogo que ve el modelo. El orquestador de Axiom nombra explícitamente `explore` y `general` (`internal/assets/opencode/sdd-orchestrator.md:28`) y los `sdd-*` (`:270` y el resto de la tabla de fases), así que no depende del catálogo. El caso de upstream es otro: su trío ODD (`gentle-ai-*`) lo elige el modelo desde el catálogo, por eso lo hace visible.
- Pendiente: prueba manual en un OpenCode V2 real (lanzar `sdd-explore` y un `explore` genérico desde el orquestador). Si fallara, poner `hidden: false` en los `sdd-*` y fallbacks; la fusión de escalares ya converge las entradas existentes y la propiedad se reconoce por `__managed_by`.

## Progreso y evidencia

- Commits: `0bb55fa70` (T1), `758017ebb` (T2), `b4f3b3793` (T3), `c14185da2` (T4), `c1c19d422` (T5) y el de documentación de T8 con este documento.
- Pruebas localizadas en verde en cada tarea (detalle en cada una). Pendiente de la CI: `TestInjectClaudeReportsLegacyRemovalWhenParentPruneFails` (se salta en Windows).
- Área ampliada con justificación: `internal/assets/opencode/plugins*/skill-registry.ts`, `internal/components/sdd/opencode_plugin_digests.go` y `opencode_runtime_test.go` (T5, por la guarda de marcadores y la tabla de digests).

## Siguiente paso

`scripts/axiom-worktree.sh pr upstream-codegraph-opencode --lane odd`, CI y fusión.
