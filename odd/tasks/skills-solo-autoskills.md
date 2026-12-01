# ODD: El botón de Skills solo hace la parte de autoskills (skills-solo-autoskills)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/skills-solo-autoskills.md`. Espejo Engram: `odd/skills-solo-autoskills/tasks`.
> Rama: `inc/skills-solo-autoskills` · worktree `C:\repos\axiom-wt\skills-solo-autoskills\axiom`.

## Objetivo

Que el botón de la pantalla Skills del dashboard (y `axiom skill scan`) haga únicamente lo que hace autoskills de midudev: detectar el stack tecnológico de todos los repositorios del proyecto y proponer skills del catálogo del registro. Se elimina por completo la minería heurística de patrones.

## Problema y porqué

- El botón «Escanear stack y minar patrones» mezcla dos mecanismos: autoskills (stack → catálogo) y un minero determinista de patrones del código local (`internal/autoskill/miner.go`), con tres patrones fijos, que el usuario no quiere.
- El detector recorre los repositorios de `axiom.yaml`, pero resuelve las rutas relativas contra la raíz recibida y no contra la carpeta maestra, como hace `axiom doctor`, y un mismo repositorio asignado a dos roles se analiza dos veces.

## Decisiones

- **Minería fuera de extremo a extremo:** núcleo (`miner.go`, `OriginMined`, `MiningProposal`, `MinedSkillsCount`, `SkillsInvalid`, `InvalidSkill`), CLI, dashboard, documentación y spec viva.
- **`Approve` sin distinción de origen:** se retira `inboxOrigin` y la rama canónica de las minadas; toda propuesta se valida con el perfil portable (las del registro no son reescribibles). `TestApproveMinadaExigeCanonico` se elimina.
- **`offline` se conserva.** No era solo de la minería: `Client.offline` hace que el registro se lea de la caché local sin red (`client.go`). Se mantiene en el flag `--offline`, el DTO y la API, con la descripción corregida.
- **Todos los repositorios:** el detector resuelve las rutas relativas contra la carpeta maestra (`workspace.LocateAt(raíz).Master`, igual que el doctor) y deduplica por ruta absoluta limpia, de modo que un repositorio no se analiza dos veces; en monorepo-embedded cuenta el único repositorio una vez. Los roles se recorren ordenados para que el rol atribuido sea determinista.
- **Se conservan** `skills/axiom-go-table-tests` y `skills/axiom-idiomatic-error-wrapping`: son skills de usuario ya aprobadas, no código de minería. Los registros históricos (`docs/archive/**`, `odd/tasks/fix-miner-frontmatter.md`, `openspec/changes/archive/**`) no se tocan.
- **Botón:** pasa a «Analizar stack», con un `title` que dice que detecta el stack de todos los repositorios del proyecto y propone skills del catálogo de autoskills.

## Alcance autorizado

`internal/autoskill`, `cmd/axiom/main.go` (`skill scan` y su ayuda), `internal/dashboard` (servicio, DTO, `index.html`, `skills.js`), `docs/manual-de-inicio.md`, `docs/components.md`, `README.md` si describe la minería como vigente, y la spec viva `autoskills` (vía `## Spec viva`).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales con `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 700 líneas, casi todas borrado. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Quitar la minería del núcleo, la CLI y el servicio del dashboard (`NewManager` de 3 argumentos, `Scan` sin minería, `Approve` sin origen, borrado de `miner.go` y sus pruebas, salida y ayuda de `skill scan`). Ruta: inline (borrado mecánico de código entendido).
- [x] T2 · Detector sobre todos los repositorios: rutas relativas contra la carpeta maestra, deduplicación por ruta absoluta y prueba con un `axiom.yaml` multirepo. Ruta: inline.
- [ ] T3 · Dashboard: botón «Analizar stack», mensajes y etiquetas sin minería (`index.html`, `skills.js`). Ruta: inline.
- [ ] T4 · Documentación (`manual-de-inicio`, `components`, README si aplica) y spec viva `autoskills` integrada con `axiom archive integrate --odd skills-solo-autoskills`. Ruta: inline.

## Progreso y evidencia

- T1: `go vet` limpio en autoskill, dashboard y cmd/axiom; `go test ./internal/autoskill/...` ok; `go test ./cmd/axiom -run Skill` ok; `go test ./internal/dashboard -run Skill` ok. `offline` se conserva (ver Decisiones). Commit: `54b59a16f`.
- T2: `go test ./internal/autoskill/...` ok (incluye `TestDetectorCubreTodosLosRepositoriosDelProyecto`, multirepo con repositorio compartido por dos roles).

## Siguiente paso

T3.
