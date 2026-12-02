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
- [x] T3 · Dashboard: botón «Analizar stack», mensajes y etiquetas sin minería (`index.html`, `skills.js`). Ruta: inline.
- [x] T4 · Documentación (`manual-de-inicio`, `components`, README si aplica) y spec viva `autoskills` integrada con `axiom archive integrate --odd skills-solo-autoskills`. Ruta: inline.
- [x] T5 · Corrección de la CI de la PR #398: `TestIDMapMatchesLivingSpecs` exige que cada ID del mapa inmutable `openspec/id-map.yaml` exista en la spec viva, y RF-ASK-06 y 07 se retiraron. La prueba admite ahora requisitos retirados declarados con motivo (`withdrawnRequirements`), sin tocar el mapa ni su huella. Ruta: inline.

## Progreso y evidencia

- T1: `go vet` limpio en autoskill, dashboard y cmd/axiom; `go test ./internal/autoskill/...` ok; `go test ./cmd/axiom -run Skill` ok; `go test ./internal/dashboard -run Skill` ok. `offline` se conserva (ver Decisiones). Commit: `54b59a16f`.
- T2: `go test ./internal/autoskill/...` ok (incluye `TestDetectorCubreTodosLosRepositoriosDelProyecto`, multirepo con repositorio compartido por dos roles). Commit: `f0eed3517`.
- T3: botón «Analizar stack» con su `title`, mensajes sin minería y `ORIGIN_LABEL` solo con `midudev` (un origen antiguo `mined` en un buzón existente se muestra con su valor crudo); `go test ./internal/dashboard -run 'Skill|Scan|Asset|Static'` ok. Un `go test ./internal/dashboard` completo falló mientras se editaban ficheros del worktree en paralelo (mensaje de una guarda sobre escrituras en el checkout); se deja a la CI. Commit: `e441e41f0`.
- T4: `manual-de-inicio` (sección 7) y la visión empresarial (2.6) sin minería; `README` y `components.md` no la describían. `axiom archive integrate --odd skills-solo-autoskills`: capacidad `autoskills` composed (RF-ASK-06 y 07 eliminados; RF-ASK-04, 08, 11, 12 y 13 modificados; 655 → 653 requisitos). Quedan en la spec el título, el Propósito y el encabezado vacío de la capacidad `autoskill-heuristic-miner`, que el delta no puede reescribir (no se edita `openspec/specs` a mano).

- T5: `go test ./internal/idmigration/ -count=1` ok. Commit: `450e4bf51`.

## Siguiente paso

PR #398 abierta; fusionar cuando pasen los checks obligatorios y ejecutar `done`.

## Spec viva

### Capacidad: autoskills

```openspec
## REMOVED Requirements

### Requirement: Minería de Convenciones en Código Go (RF-ASK-06)

(Reason: el escaneo de skills solo hace la parte de autoskills (stack → catálogo del registro); se retira el minero heurístico de patrones del código local.)

### Requirement: Generación Canónica de Borradores de Skill Minada (RF-ASK-07)

(Reason: sin minero no se generan borradores de skills a partir de patrones; el origen `mined` deja de existir.)

## MODIFIED Requirements

### Requirement: Detección de Stack Multi-Rol basada en `axiom.yaml` (RF-ASK-04)

El detector DEBE cargar la configuración del workspace desde `axiom.yaml`, iterar sobre todos los roles configurados y evaluar las tecnologías declaradas o presentes en las rutas de todos los repositorios del proyecto. Las rutas relativas de los repositorios MUST resolverse contra la carpeta maestra del workspace, como hace `axiom doctor`, y cada repositorio MUST analizarse una sola vez aunque lo declaren varios roles (se atribuye al primero por orden alfabético). En un proyecto monorepo-embedded se analiza su único repositorio.

#### Scenario: Detección de tecnologías en repositorios de roles
- **DADO** un archivo `axiom.yaml` con roles asociados a directorios de repositorios locales
- **CUANDO** se ejecuta el detector de tecnologías
- **ENTONCES** se identifican las tecnologías de cada rol evaluando dependencias en `package.json`, `go.mod`, `Cargo.toml` u otros manifiestos
- **Y** cada tecnología detectada se vincula con el rol correspondiente y con sus skills asociadas según `SKILLS_MAP`

#### Scenario: Repositorio compartido por varios roles
- **DADO** un `axiom.yaml` multirepo en el que dos roles declaran el mismo repositorio, uno con ruta `repo-api` y otro con `./repo-api`
- **CUANDO** se ejecuta el detector de tecnologías
- **ENTONCES** el repositorio se analiza una sola vez y cada tecnología se detecta una sola vez

### Requirement: Depósito de Propuestas en Bandeja de Entrada Transitoria (RF-ASK-08)

Las skills detectadas desde el registro de `midudev` DEBEN depositarse en la ruta transitoria `.axiom/skills/inbox/<nombre>/`, compuesta por:
1. `SKILL.md`: El contenido completo de la directriz.
2. `metadata.json`: Metadatos que certifican el origen (`midudev`), URL o fuente, suma SHA-256, estado de verificación criptográfica (`verified: true`), rol asignado, fecha de propuesta y justificación de detección.

#### Scenario: Depósito de propuesta de skill en el buzón
- **DADO** un escaneo que descubre una nueva skill aplicable
- **CUANDO** el gestor de buzón procesa la coincidencia
- **ENTONCES** se crea la carpeta `.axiom/skills/inbox/<nombre>/`
- **Y** se escriben los archivos `SKILL.md` y `metadata.json` con su estado pendiente de aprobación

### Requirement: Subcomandos de la CLI `axiom skill` (RF-ASK-11)

El comando `axiom skill` DEBE soportar los siguientes subcomandos:
1. `axiom skill scan [--role <rol>] [--path <directorio>] [--offline]`: Detecta el stack de todos los repositorios del proyecto y propone las skills del catálogo de `midudev/autoskills` que le corresponden, poblando el buzón transitorio. Con `--offline` lee el registro solo de la caché local.
2. `axiom skill list [--inbox] [--path <directorio>]`: Lista las skills activas en el proyecto o, con la bandera `--inbox`, lista las propuestas pendientes de revisión con su procedencia y estado SHA-256.
3. `axiom skill approve <nombre> [--path <directorio>]`: Aprueba e instala una skill en `skills/`.
4. `axiom skill reject <nombre> [--path <directorio>]`: Rechaza y elimina una propuesta del buzón.

#### Scenario: Ejecución de escaneo por línea de comandos
- **DADO** un workspace con configuración de roles en `axiom.yaml`
- **CUANDO** se ejecuta `axiom skill scan`
- **ENTONCES** la CLI muestra en consola las tecnologías detectadas, las skills consultadas y el número de propuestas depositadas en el buzón

#### Scenario: Listado del buzón por línea de comandos
- **DADO** un buzón con propuestas pendientes
- **CUANDO** se ejecuta `axiom skill list --inbox`
- **ENTONCES** la CLI imprime una tabla formateada con: Nombre de la Skill, Origen (`midudev`), Estado SHA-256 (`VERIFICADO`) y Rol asociado

### Requirement: Endpoints REST del Buzón de Skills (RF-ASK-12)

El servidor en `internal/dashboard/server.go` DEBE exponer las siguientes rutas REST:
1. `GET /api/skills/inbox`: Retorna la lista JSON de propuestas en el buzón con su metadata y contenido.
2. `POST /api/skills/scan`: Ejecuta el análisis del stack de todos los repositorios del proyecto y deposita las skills del catálogo que le corresponden, retornando el reporte de detección.
3. `POST /api/skills/approve`: Recibe `{"name": "nombre"}` y aprueba la skill especificada.
4. `POST /api/skills/reject`: Recibe `{"name": "nombre"}` y descarta la propuesta especificada.

#### Scenario: Consulta de propuestas vía API REST
- **DADO** una o más propuestas en `.axiom/skills/inbox/`
- **CUANDO** un cliente realiza una petición `GET /api/skills/inbox`
- **ENTONCES** el servidor responde con código `200 OK` y un array JSON de propuestas con sus atributos completos

### Requirement: Interfaz Web SPA para el Buzón de Skills (RF-ASK-13)

La pestaña de "Skills" en el dashboard web DEBE incluir un botón «Analizar stack» que detecta el stack de todos los repositorios del proyecto y propone skills del catálogo de autoskills, y un panel interactivo del "Buzón de Autoskills (Gobernanza Human-in-the-Loop)", permitiendo a los desarrolladores visualizar la procedencia de cada skill (insignia `midudev auditado`), su hash SHA-256 verificado, inspeccionar el contenido markdown y pulsar los botones "Aprobar" o "Rechazar" con actualización reactiva inmediata de la vista.

#### Scenario: Aprobación visual de una skill desde la interfaz web
- **DADO** una propuesta mostrada en el panel del buzón en la interfaz web
- **CUANDO** el usuario presiona el botón "Aprobar" en la tarjeta de la skill
- **ENTONCES** la interfaz envía una petición `POST /api/skills/approve`
- **Y** al recibir respuesta exitosa, actualiza la lista de skills activas y remueve la tarjeta del buzón
```
