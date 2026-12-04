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

- [x] T1 · F2-2: retirar la generación de `openspec/INDEX.md` y todo lo que queda huérfano; pruebas de que integrar no crea ni toca `INDEX.md` y de que uno existente queda intacto. Commit `ed54ec5eb`.
- [x] T2 · F2-3: `axiom archive check-ids`, su job de CI y su guarda; pruebas con dos specs que comparten ID y con specs sanas. Commit `74e0db8f4`.
- [x] T3 · `## Spec viva` integrada con `axiom archive integrate --odd f2-spec-viva`, en el commit que cierra la feature. Commit `0699ee56f`.

Ruta: T1, T2 y T3 en línea (cambios acotados y ya mapeados; sin motivo para delegar un escritor).

## Criterio de terminado

- `git grep -n "INDEX.md"` sin resultados fuera de los históricos, de los datos de migración, de RF-UPS-04, de las notas `Previously` y de las pruebas que comprueban que un `INDEX.md` existente queda intacto.
- `axiom archive check-ids` sale con 0 en este repositorio y con un código distinto de 0 y un mensaje que nombra el ID y los ficheros ante un duplicado.
- `go vet` y `go test -run` de los paquetes tocados en verde; `scripts/pre-pr-check.sh` en verde.

## Spec viva

### Capacidad: living-documentation

```openspec
## REMOVED Requirements

### Requirement: Generación Determinista de `openspec/INDEX.md` (RF-LDO-02)

(Reason: Axiom deja de generar `openspec/INDEX.md`: el catálogo de la spec viva se consulta con `axiom archive list`, `axiom archive show` y la pestaña del panel, que lo leen de `openspec/specs/`. Un `INDEX.md` existente se conserva y ya no se modifica.)

### Requirement: Comando `axiom archive sync` (RF-LDO-06)

(Reason: la orden solo regeneraba `openspec/INDEX.md` y se retira con él. `axiom archive sync` sale con código distinto de cero, explica la retirada y remite a `axiom archive list` y `axiom archive check-ids`.)

## MODIFIED Requirements

### Requirement: Detección de Inconsistencias o Requerimientos Huérfanos (RF-LDO-03)

Al indexar, el motor DEBE advertir si alguna especificación carece de título, contiene requerimientos sin escenarios BDD asociados o tiene identificadores de requerimiento duplicados.
(Previously: la advertencia se añadía al informe de sincronización del índice (`SyncReport`), que se retira con `openspec/INDEX.md`; ahora viaja en los avisos del catálogo)

#### Scenario: Advertencia ante requerimiento sin escenarios
- **DADO** un archivo `spec.md` con un encabezado `### Requirement: ...` que no contiene ningún `#### Scenario:`
- **CUANDO** se ejecuta la indexación
- **ENTONCES** el catálogo registra el requerimiento pero añade una advertencia en sus avisos (`warnings`)

### Requirement: Comando `axiom archive coldstart` (RF-LDO-09)

El comando `axiom archive coldstart --change <nombre> [--domain <dominio>] [--path <dir>]` DEBE promover un cambio verificado a especificación viva cuando no existía previamente, en el planning home resuelto. NO DEBE crear ni modificar `openspec/INDEX.md`.
(Previously: tras consolidar la especificación viva, el comando sincronizaba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Ejecución de coldstart para un cambio nuevo
- **DADO** un cambio completado con sus artefactos `spec.md` y `verify-report.md`
- **CUANDO** el usuario ejecuta `axiom archive coldstart --change 2026-09-14-inc-01-axiom-identity-workspace-topology`
- **ENTONCES** se consolida la especificación viva en `openspec/specs/`
- **Y** no se crea `openspec/INDEX.md`

### Requirement: Endpoints REST para Especificaciones Vivas (RF-LDO-10)

El servidor web DEBE exponer las siguientes rutas REST:
- `GET /api/archive/specs`: Retorna el catálogo completo `LivingCatalog` serializado en JSON.
- `GET /api/archive/specs/{domain}`: Retorna el contenido estructurado y texto Markdown de la spec viva del dominio solicitado.

El servidor NO DEBE exponer ninguna ruta que genere o sincronice `openspec/INDEX.md`.

(Previously: el servidor exponía también `POST /api/archive/sync`, que re-indexaba y sincronizaba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Petición HTTP a `/api/archive/specs`
- **DADO** el servidor del Dashboard Web en ejecución
- **CUANDO** se efectúa una petición `GET` a `/api/archive/specs`
- **ENTONCES** responde con código HTTP 200 y cabecera `Content-Type: application/json`
- **Y** el cuerpo contiene la lista de especificaciones vivas con sus requerimientos

#### Scenario: La ruta de sincronización ya no existe
- **DADO** el servidor del Dashboard Web en ejecución
- **CUANDO** se efectúa una petición `POST` a `/api/archive/sync`
- **ENTONCES** no responde con código HTTP 200
- **Y** no se crea `openspec/INDEX.md`

### Requirement: Interfaz Web SPA con Explorador de Documentación Viva (RF-LDO-11)

La interfaz SPA embebida (`assets/index.html`, `app.js`, `style.css`) DEBE incluir una nueva pestaña de navegación **"Especificaciones Vivas"** que permita:
1. Visualizar tarjetas de resumen con el total de especificaciones vivas, requerimientos y escenarios BDD consolidados en el sistema.
2. Navegar interactivamente por los dominios de especificación y leer su contenido formateado con visor de requerimientos y escenarios.

(Previously: la pestaña ofrecía además un botón de acción rápida para re-sincronizar el catálogo (`↻ Sincronizar Catálogo`), que regeneraba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Exploración de especificaciones vivas en el navegador
- **DADO** el usuario con el Dashboard abierto en la pestaña "Especificaciones Vivas"
- **CUANDO** selecciona una especificación de la lista
- **ENTONCES** se carga el detalle del dominio con su propósito, requerimientos y escenarios BDD
- **Y** la pestaña no ofrece ningún botón para sincronizar un índice
```

### Capacidad: knowledge-profile-init

```openspec
## MODIFIED Requirements

### Requirement: Andamiaje Estándar OpenSpec (RF-KNW-03)

El inicializador DEBE crear la estructura canónica de documentación viva dentro del repositorio de especificaciones:
- `openspec/specs/` para las especificaciones vivas organizadas por dominio.
- `openspec/changes/` para las solicitudes de cambio y propuestas.

El inicializador NO DEBE crear `openspec/INDEX.md`.
(Previously: el inicializador creaba también `openspec/INDEX.md` como catálogo maestro con el encabezado del proyecto; Axiom deja de generar ese índice)

#### Scenario: Creación de directorios OpenSpec
- **DADO** la ejecución de `axiom init --profile=knowledge`
- **CUANDO** finaliza la creación de archivos
- **ENTONCES** existen en disco los directorios `openspec/specs/` y `openspec/changes/`
- **Y** no existe el archivo `openspec/INDEX.md`
```

### Capacidad: odd-living-spec-integration

```openspec
## MODIFIED Requirements

### Requirement: `axiom archive integrate --odd <feature>` Compone la Delta sobre la Spec Viva (RF-OLS-02)

`axiom archive integrate --odd <feature>` DEBE leer `odd/tasks/<feature>.md` de la rama actual, validar sus secciones (RF-OLS-01, RF-OLS-05), comprobar las colisiones de identificadores (RF-OLS-04) y la comprobación estructural del contexto (RF-OLS-06), planificar la asignación de los identificadores provisionales de todas las capacidades del documento en un plan único (RF-RID-11, RF-RID-10) y componer cada delta sobre `openspec/specs/<capacidad>/spec.md` con la misma composición nativa que usa el archivado SDD (RF-ARC-11 de `sdd-archive-lifecycle`), ya con los identificadores definitivos. Todas las composiciones y la reescritura del documento ODD DEBEN validarse y componerse en memoria antes de escribir ninguna: o se aplican todas o ninguna (RF-RID-12). Cuando el documento contiene identificadores provisionales, la orden DEBE reescribirlos al definitivo en el propio documento ODD (la valla `openspec` de `## Spec viva` y sus líneas `Cubre:`) dentro del mismo conjunto atómico de escrituras que la spec viva, y DEBE dejar el mapa de provisional a definitivo en el documento y en el informe (RF-RID-14). La orden NO DEBE tener compuertas: ni paradas, ni preguntas, ni aprobación humana (RF-RUT-18 de `organic-agent-trigger-rules`); NO DEBE crear artefactos SDD (`openspec/changes/<cambio>/`, `kickoff.yaml`, `gates.yaml`), NO DEBE escribir fuera de `openspec/specs/` y el documento ODD, NO DEBE crear ni modificar `openspec/INDEX.md`, y NO DEBE modificar el documento ODD cuando este no contiene provisionales que asignar (conserva sus bytes). Un documento inexistente, una sección inválida, una composición no aplicable o un rechazo de las comprobaciones DEBE finalizar con código distinto de cero y con un motivo tipado que nombre la sección o el requisito y la continuación, sin escribir nada, tampoco en el documento ODD. La opción de solo lectura `--check` se rige por RF-OLS-10.
(Previously: la orden dejaba además `openspec/INDEX.md` coherente con las especificaciones integradas cuando el proyecto lo mantenía y podía escribir en él; Axiom deja de generar ese índice y uno existente conserva sus bytes)

#### Scenario: La delta se integra en la spec viva
- **DADO** un documento ODD con `## Spec viva` que añade un requisito `(REQ-31.1)` a la capacidad `facturacion`, sin colisión
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** `openspec/specs/facturacion/spec.md` contiene el requisito
- **Y** el código de salida es `0`
- **Y** no se crea ninguna carpeta bajo `openspec/changes/`

#### Scenario: Todo o nada entre capacidades
- **DADO** un documento ODD con dos capacidades, la segunda con un MODIFIED sobre un requisito que no existe
- **CUANDO** se ejecuta la integración
- **ENTONCES** finaliza con código distinto de cero nombrando la capacidad, la sección y el requisito
- **Y** ninguna especificación de `openspec/specs/` cambia, tampoco la de la primera capacidad
- **Y** el documento ODD conserva sus bytes

#### Scenario: Sin compuertas ni artefactos SDD
- **DADO** una integración válida de un documento sin provisionales
- **CUANDO** se ejecuta en una rama ODD
- **ENTONCES** no pide confirmación ni se detiene
- **Y** no se crean `kickoff.yaml`, `gates.yaml` ni un cambio SDD
- **Y** el documento ODD no se modifica

#### Scenario: Documento inexistente
- **DADO** una rama sin `odd/tasks/inexistente.md`
- **CUANDO** se ejecuta `axiom archive integrate --odd inexistente`
- **ENTONCES** finaliza con código distinto de cero con un motivo tipado que nombra la ruta esperada

#### Scenario: Se asigna el número y se reescribe el documento ODD
- **DADO** un documento ODD con un ADDED con un provisional con la serie `31` fijada en la capacidad `facturacion`, una spec viva con `REQ-31.1` y una línea `Cubre:` del documento que cita ese provisional
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** `openspec/specs/facturacion/spec.md` contiene el requisito con `REQ-31.2`
- **Y** la valla `openspec` del documento ODD y su línea `Cubre:` citan `REQ-31.2` en lugar del provisional
- **Y** el resto del documento conserva sus bytes
- **Y** ningún provisional queda en `openspec/specs/`

#### Scenario: El documento ODD forma parte del conjunto atómico
- **DADO** un documento ODD con provisionales y un fallo inyectado al escribir el último destino
- **CUANDO** se ejecuta la integración
- **ENTONCES** la spec viva y el documento ODD conservan sus bytes originales

#### Scenario: Se escribe solo en los destinos permitidos
- **DADO** una integración válida con provisionales
- **CUANDO** termina
- **ENTONCES** los únicos ficheros modificados están en `openspec/specs/` y el propio documento ODD

#### Scenario: Integrar no crea ni toca `openspec/INDEX.md`
- **DADO** una integración válida, primero en un proyecto sin `openspec/INDEX.md` y después en uno con un `openspec/INDEX.md` existente
- **CUANDO** termina
- **ENTONCES** en el primero no existe `openspec/INDEX.md`
- **Y** en el segundo `openspec/INDEX.md` conserva sus bytes

### Requirement: `axiom archive integrate --odd <feature> --check` Proyecta los Requisitos y el Mapa Previsto sin Escribir (RF-OLS-10)

`axiom archive integrate --odd <feature>` DEBE aceptar una opción de solo lectura `--check` que valide el documento ODD y planifique la integración exactamente como lo haría la integración real (secciones, colisiones, identificadores inexistentes, provisionales mal usados, duplicados entre capacidades, comprobación del contexto), pero NO DEBE escribir ningún fichero: ni la spec viva, ni el documento ODD, ni temporales. La salida JSON del informe (`axiom.odd-integration/v1`) DEBE proyectar, con la opción `--check`, un campo `requirements` con las listas `modifies` (los identificadores existentes que la delta toca: MODIFIED, REMOVED y el nombre antiguo de RENAMED) y `creates` (los requisitos que la delta crea: ADDED), y el mapa previsto de provisional a definitivo con la capacidad de cada entrada (RF-RID-14). El campo `requirements` es aditivo: no cambia ningún campo anterior del informe. Con la opción `--check` el código de salida es `0` si la integración real sería aceptada y distinto de cero, con el mismo motivo tipado, si sería rechazada. Es el equivalente mínimo de `axiom sdd status` para ODD: no existe un status ODD completo.

«Exactamente como la integración real» significa la misma secuencia de comprobaciones: configuración (`baseline:` residual, negativa ISO de RF-OLS-07, patrón accesible de RF-RID-08), documento y secciones (RF-OLS-01, RF-OLS-05), plan único (RF-RID-11), clasificación de lo ya integrado (RF-OLS-03), colisiones (RF-OLS-04), composición en memoria, duplicados entre capacidades (RF-RID-13) y comprobación estructural del contexto técnico de la rama (RF-OLS-06). Solo se omite lo que existe para escribir: la guarda de rama del escritor. Cada entrada del mapa previsto lleva su estado: `assigned` (número nuevo), `kept` (número que el mapa guardado ya asignó y se conserva) o `reassigned` (número ocupado por otro cambio que se sustituiría, con el definitivo anterior). Sobre un documento ya integrado, `--check` termina con `0`, informa de que no hay nada que integrar, proyecta `requirements` con los identificadores que el documento ya lleva y el mapa guardado con todas sus entradas en estado `kept`.
(Previously: `--check` omitía también la regeneración de `openspec/INDEX.md` que hacía la integración real; Axiom deja de generar ese índice)

#### Scenario: `--check` no escribe nada

- **DADO** un documento ODD con un ADDED provisional y un MODIFIED de un requisito existente
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature> --check`
- **ENTONCES** ningún fichero del árbol cambia (spec viva, documento ODD)
- **Y** el código de salida es `0`

#### Scenario: `--check` proyecta `requirements` y el mapa previsto

- **DADO** un documento ODD con un ADDED provisional en `facturacion` y un MODIFIED sobre `REQ-30.1`
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** `requirements.modifies` contiene `REQ-30.1`
- **Y** `requirements.creates` contiene el requisito ADDED
- **Y** el mapa previsto asocia el provisional con el identificador definitivo que se asignaría y la capacidad `facturacion`

#### Scenario: `--check` rechaza lo que la integración rechazaría

- **DADO** un documento ODD con un MODIFIED sobre un identificador inexistente
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con código distinto de cero con el mismo error tipado que la integración real
- **Y** no se escribe nada

#### Scenario: `--check` detecta el duplicado entre capacidades

- **DADO** una spec viva con `REQ-47.1` en dos capacidades y un documento ODD que escribe uno de esos identificadores
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con el error tipado de duplicado entre capacidades (RF-RID-13)

#### Scenario: Sin `--check` el informe conserva sus campos

- **DADO** una integración real sin la opción `--check`
- **CUANDO** se consulta el informe
- **ENTONCES** conserva todos los campos que tenía antes de este cambio

#### Scenario: `--check` sobre un documento ya integrado

- **DADO** un documento ODD con un ADDED provisional ya integrado, con el documento reescrito y el mapa guardado
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** el código de salida es `0` y el informe indica que no hay nada que integrar
- **Y** `requirements.creates` contiene el identificador definitivo que el documento ya lleva
- **Y** el mapa previsto contiene la entrada guardada en estado `kept`

#### Scenario: `--check` distingue una reasignación

- **DADO** un documento ODD ya integrado cuyo definitivo asignado ocupó después otro cambio con un cuerpo distinto, tras un rebase
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** el mapa previsto contiene esa entrada en estado `reassigned`, con el definitivo anterior y el nuevo
- **Y** ningún fichero cambia

#### Scenario: `--check` aplica la comprobación del contexto

- **DADO** un proyecto con `technical_context` cuya rama modifica una ruta de referencia
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con el mismo motivo tipado de la comprobación del contexto que la integración real
- **Y** ningún fichero cambia
```

### Capacidad: sdd-archive-lifecycle

```openspec
## MODIFIED Requirements

### Requirement: Contenido del Archivado (RF-ARC-02)

Al ejecutarse `archive` con su precondición satisfecha (RF-ARC-01), el sistema DEBE: (1) integrar los deltas del incremento en la spec viva `openspec/specs/`, sin crear nunca una segunda spec viva, asignando antes el número definitivo de los identificadores provisionales de todas las capacidades en un plan único, componiendo también las capacidades nuevas, reescribiendo el provisional en la spec viva, las líneas `Cubre:` de las tareas, las deltas del cambio y la matriz de los informes de verify, y escribiendo la traza del mapa de provisional a definitivo (RF-ARC-15); (2) con `technical_context.maintained` declarado, integrar el delta de contexto del cambio en las rutas mantenidas con el mismo mecanismo de edición dirigida con verificación nativa, registrando la traza por entrada (RF-ARC-04), sin modificar nunca las rutas del modo `reference` (RF-CTX-05); (3) transferir el incremento a `openspec/changes/archive/`; y (4) actualizar los roadmaps declarados que referencien el incremento. El archivado NO DEBE crear ni modificar `openspec/INDEX.md`. Las integraciones (1) y (2), incluida la asignación y la reescritura, DEBEN completarse y verificarse antes de la transferencia (3), porque un incremento archivado es inmutable (RF-ARC-03).
(Previously: el punto (4) actualizaba también el inventario maestro `openspec/INDEX.md`; Axiom deja de generar ese índice y uno existente conserva sus bytes)

#### Scenario: Archivado exitoso actualiza incremento, especificación viva y roadmaps

- **DADO** un cambio cuya precondición de archivado ya está satisfecha
- **CUANDO** se ejecuta `archive`
- **ENTONCES** el incremento se transfiere a `openspec/changes/archive/`
- **Y** la especificación viva en `openspec/specs/` incorpora los requerimientos `ADDED`/`MODIFIED`/`REMOVED` del cambio
- **Y** los roadmaps afectados reflejan el incremento como archivado
- **Y** `openspec/INDEX.md` no se crea ni se modifica

#### Scenario: Archivado con contexto mantenido integra el delta de contexto

- **DADO** un cambio con un delta de contexto con una entrada `modify` sobre un documento de `maintained.paths`
- **CUANDO** se ejecuta `archive`
- **ENTONCES** el documento se actualiza según el delta
- **Y** la traza por entrada consta en la carpeta del cambio y en el informe de archive
- **Y** ninguna ruta de `reference.paths` presenta cambios

#### Scenario: La integración se verifica antes de transferir el incremento

- **DADO** un cambio cuya integración falla en la composición o en la verificación nativa
- **CUANDO** se ejecuta `archive`
- **ENTONCES** el incremento permanece en `openspec/changes/<cambio>/` sin transferirse a `openspec/changes/archive/`

#### Scenario: La asignación y la traza se completan antes de transferir

- **DADO** un cambio con ADDED provisionales cuya precondición de archivado ya está satisfecha
- **CUANDO** se ejecuta `archive`
- **ENTONCES** la spec viva contiene identificadores definitivos y la traza del mapa consta en la carpeta archivada del cambio
- **Y** la carpeta se transfiere solo después de completarse la asignación y la reescritura

#### Scenario: Una asignación inválida deja el incremento sin transferir

- **DADO** un cambio con un MODIFIED cuyo identificador no existe en la spec viva
- **CUANDO** se ejecuta `archive`
- **ENTONCES** el incremento permanece en `openspec/changes/<cambio>/`
- **Y** ninguna spec viva ni ningún fichero del cambio cambia

### Requirement: Publicación de la Documentación Tras el Archivado (RF-ARC-08)

Una vez completado `archive`, la documentación que toca el archivado DEBE poder publicarse con `axiom sdd publish --change <x> --archive` (capacidad `sdd-docs-publication`) sobre la rama donde se archivó (el indicador `--archive` selecciona la rama de archivado como rama esperada de `publish`): en `monorepo-embedded`, la rama de archivado `<prefijo>/<cambio>-archive` que prepara `axiom branch ensure --change <x> --archive` (RF-BRA-13 de `change-branch-lifecycle`); en el repositorio de specs de un `multirepo`, su rama de integración, donde se archiva in situ. La publicación DEBE incluir únicamente rutas de la lista cerrada de documentación (RF-PUB-01): la carpeta archivada del cambio bajo `openspec/changes/archive/`, el borrado del directorio `openspec/changes/<x>/`, las especificaciones vivas de `openspec/specs/` que integró el archivado y las rutas de contexto técnico mantenido a las que el archivado integró su delta (RF-ARC-04). NO DEBE incluir código ni rutas de `technical_context.reference`. En un cambio `continuous` con `docs_publication: auto` el orquestador DEBE ejecutar la publicación al cerrar el archivado, sin preguntar (RF-PUB-08); en un cambio sin ese campo DEBE ofrecer `axiom sdd publish --change <x> --archive` como siguiente paso, y en un cambio `checkpointed` DEBE ofrecerlo igualmente, sin parada adicional. `archive` NO DEBE ejecutar `git commit` ni `git push` por sí mismo: la publicación es una orden aparte. Una negativa de `publish` (rama equivocada, almacén sin ficheros, remoto inexistente) es informativa y NO revierte el archivado. La PR documental contra la integración y su merge siguen siendo decisión de la persona (RF-ARC-07).
(Previously: la lista incluía también `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Monorepo publica la rama de archivado

- **DADO** un monorepo con el cambio `x` archivado en la rama `inc/x-archive`, con `openspec/changes/archive/<fecha>-x/` creado, `openspec/changes/x/` eliminado y las especificaciones vivas actualizadas
- **CUANDO** se ejecuta `axiom sdd publish --change x --archive`
- **ENTONCES** `origin/inc/x-archive` contiene un commit con esas rutas de documentación
- **Y** ningún fichero de código fuente aparece en el commit

#### Scenario: Multirepo publica la integración del repositorio de specs

- **DADO** un multirepo con el cambio archivado in situ en la rama de integración del repositorio de specs
- **CUANDO** se ejecuta `axiom sdd publish --change x --archive` en ese repositorio
- **ENTONCES** se sube su rama de integración a `origin` con los documentos archivados

#### Scenario: El contexto mantenido integrado se publica

- **DADO** un archivado que integró su delta de contexto en `docs/arquitectura.md` (`technical_context.maintained`)
- **CUANDO** se ejecuta `axiom sdd publish --change x --archive`
- **ENTONCES** esa ruta figura en el commit
- **Y** una ruta de `technical_context.reference` modificada en el mismo árbol no figura en el commit

#### Scenario: Cambio continuo autorizado publica al archivar

- **DADO** un cambio `continuous` con `docs_publication: auto` cuyo archivado acaba de completarse
- **CUANDO** el orquestador cierra el archivado
- **ENTONCES** ejecuta `axiom sdd publish --change x --archive` sin preguntar

#### Scenario: Cambio continuo sin autorización ofrece la publicación

- **DADO** un cambio `continuous` sin `docs_publication` cuyo archivado acaba de completarse
- **CUANDO** el orquestador cierra el archivado
- **ENTONCES** no ejecuta `publish` y ofrece `axiom sdd publish --change x --archive` como siguiente paso

#### Scenario: Publicar con `--archive` fuera de la rama de archivado se rechaza

- **DADO** un monorepo con el cambio `x` archivado y el repositorio desplegado en la rama del cambio `inc/x`
- **CUANDO** se ejecuta `axiom sdd publish --change x --archive`
- **ENTONCES** se rechaza con `wrong_branch` nombrando `inc/x-archive` como rama esperada
- **Y** no se confirma ni se sube nada

#### Scenario: Sin `--archive` desde la rama de archivado se rechaza nombrando la orden correcta

- **DADO** un monorepo con el cambio `x` archivado y el repositorio desplegado en `inc/x-archive`
- **CUANDO** se ejecuta `axiom sdd publish --change x` sin `--archive`
- **ENTONCES** se rechaza con `wrong_branch` nombrando `inc/x` como rama esperada
- **Y** el mensaje incluye la orden correcta `axiom sdd publish --change x --archive`
- **Y** no se confirma ni se sube nada

#### Scenario: `archive` no publica por sí mismo

- **DADO** un observador instalado en el único punto del producto que ejecuta git
- **CUANDO** se ejecuta `archive` con éxito
- **ENTONCES** el observador no registra `commit` ni `push`

#### Scenario: Una negativa de `publish` no revierte el archivado

- **DADO** un cambio archivado con un commit de código sin subir en la rama de archivado
- **CUANDO** `publish` se niega con `code_commits_unpublished`
- **ENTONCES** el cambio sigue archivado en `openspec/changes/archive/`
- **Y** el orquestador presenta la negativa como informativa con la orden de push
```

### Capacidad: sdd-docs-publication

```openspec
## MODIFIED Requirements

### Requirement: Verbo `axiom sdd publish --change <x>` y Lista Cerrada de Rutas de Documentación (RF-PUB-01)

La CLI DEBE exponer `axiom sdd publish --change <nombre>` con `--cwd` y `--json`, como subcomando de `axiom sdd` y no de `axiom branch`. La orden DEBE operar únicamente sobre las **rutas de documentación**, una lista cerrada formada por: `openspec/changes/<x>/**`; la carpeta de `openspec/changes/archive/**` que corresponde al cambio; `openspec/specs/**`; y las rutas de contexto técnico mantenido declaradas en `axiom.yaml` (`technical_context.maintained`). Las rutas de `technical_context.reference` y `odd/tasks/**` NO DEBEN pertenecer nunca a la lista. Tampoco pertenece a la lista el **estado local** del cambio: los ficheros cuyo nombre empieza por punto situados directamente en la raíz de `openspec/changes/<x>/` o en la raíz de la carpeta archivada del cambio (`openspec/changes/archive/<fecha>-<x>/`). `publish` NUNCA DEBE confirmarlos, ni con `--archive` ni en publicaciones posteriores. Los ficheros con punto de subcarpetas siguen siendo documentación. Toda ruta que no esté en la lista es **código** a efectos de esta capacidad. El indicador opcional `--archive` selecciona la rama de archivado del cambio como rama asignada que `publish` espera (RF-PUB-03 y RF-ARC-08): la publicación posterior al archivado DEBE invocarse como `axiom sdd publish --change <x> --archive`. Sin `--change`, o con un nombre de cambio inválido, la orden DEBE rechazarse sin efectos.

La publicación admite un modo de **lista exacta de rutas** (`Request.Only`), reservado al publicador de marcas (RF-PUB-13) y NO accesible desde `axiom sdd publish`: la lista DEBE validarse contra la lista cerrada y solo puede contener `pruebas-estado.yaml` del cambio; cualquier otra ruta, aunque sea de documentación, DEBE rechazarse antes de ejecutar git. En ese modo, el commit contiene solo las rutas de la lista exacta.
(Previously: la lista cerrada incluía también `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: La orden existe en `sdd` y no en `branch`

- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd publish --help` y `axiom branch --help`
- **ENTONCES** la ayuda de `sdd` lista `publish`
- **Y** la ayuda de `branch` no lista `publish` ni `push`

#### Scenario: La lista incluye el contexto mantenido declarado

- **DADO** un `axiom.yaml` con `technical_context.maintained` que declara `docs/arquitectura.md`
- **CUANDO** `publish` clasifica `docs/arquitectura.md`
- **ENTONCES** es una ruta de documentación

#### Scenario: Las rutas de referencia y `odd/tasks` no son documentación

- **DADO** un `axiom.yaml` con `technical_context.reference` que declara `docs/referencia.md`
- **CUANDO** `publish` clasifica `docs/referencia.md` y `odd/tasks/mi-feature.md`
- **ENTONCES** ambas son código a efectos de esta capacidad
- **Y** ninguna puede confirmarse con `publish`

#### Scenario: Una carpeta archivada de otro cambio no es del cambio

- **DADO** el cambio `x` y una carpeta `openspec/changes/archive/2026-11-01-y/`
- **CUANDO** `publish --change x` clasifica sus rutas
- **ENTONCES** la carpeta archivada de `y` no pertenece a la lista de `x`

#### Scenario: Sin `--change` la orden se rechaza

- **DADO** un repositorio con cambios SDD
- **CUANDO** se ejecuta `axiom sdd publish` sin `--change`
- **ENTONCES** se rechaza con un error que nombra el argumento obligatorio
- **Y** no se confirma ni se sube nada

#### Scenario: El estado local de la raíz no se publica

- **DADO** `openspec/changes/x/.integrations-outbox.yaml` y `openspec/changes/archive/2026-11-19-x/.integrations-outbox.yaml`
- **CUANDO** `publish --change x` y `publish --change x --archive` clasifican sus rutas
- **ENTONCES** ninguno de los dos es documentación
- **Y** ninguna publicación los confirma

#### Scenario: Un fichero con punto anidado sigue siendo documentación

- **DADO** `openspec/changes/archive/2026-11-19-x/specs/.nota`
- **CUANDO** `publish --change x --archive` lo clasifica
- **ENTONCES** es documentación del cambio

#### Scenario: La lista exacta admite solo `pruebas-estado.yaml`
- **DADO** una petición con lista exacta que contiene `openspec/changes/x/pruebas-estado.yaml`
- **CUANDO** se valida contra la lista cerrada
- **ENTONCES** se acepta y el commit contiene solo ese fichero

#### Scenario: La lista exacta rechaza otras rutas
- **DADO** una petición con lista exacta que contiene `openspec/changes/x/design.md` o `internal/x.go`
- **CUANDO** se valida
- **ENTONCES** se rechaza antes de ejecutar ninguna operación git

#### Scenario: El verbo no ofrece la lista exacta
- **DADO** el binario `axiom`
- **CUANDO** se ejecuta `axiom sdd publish --help`
- **ENTONCES** la ayuda no lista ningún indicador de lista exacta de rutas
```

### Capacidad: planning-home-resolution

```openspec
## MODIFIED Requirements

### Requirement: Los Consumidores de Catálogo Comparten la Convención de Raíz (RF-PLH-10)

El servicio de documentación viva (livingdoc, incluido el sintetizador de arranque en frío) y el dashboard web DEBEN obtener la raíz de especificaciones y el planning home del primitivo de RF-PLH-01 y NO DEBEN mantener una convención propia. Las especificaciones vivas y los cambios residen en `<planning home>/specs` y `<planning home>/changes`. Cuando en un proyecto `monorepo-embedded` con `specs_repository` distinto de `""`, `.` y `openspec` existe `<raíz>/<specs_repository>/specs` y difiere de `<planning home>/specs`, los consumidores de catálogo DEBEN leer solo `<planning home>/specs` y emitir un aviso que nombre ambas rutas.
(Previously: el índice `<planning home>/INDEX.md` residía también en el planning home; Axiom deja de generar ese índice)

#### Scenario: Catálogo del workspace canónico
- **DADO** el workspace canónico con `<maestra>/repo-specs/openspec/specs/workspace-topology/spec.md`
- **CUANDO** se ejecuta `axiom archive list` desde `<maestra>`
- **ENTONCES** el listado incluye el dominio `workspace-topology`

#### Scenario: Ubicación divergente en un proyecto embebido
- **DADO** un proyecto `monorepo-embedded` con `specs_repository: specs`, un `specs/specs/antiguo/spec.md` y un `openspec/specs/vigente/spec.md`
- **CUANDO** se ejecuta `axiom archive list`
- **ENTONCES** el listado incluye `vigente` y no incluye `antiguo`
- **Y** se emite un aviso que nombra `specs/specs` y `openspec/specs`

#### Scenario: El dashboard lee el planning home canónico
- **DADO** el dashboard web con el workspace canónico activo (ruta registrada `<maestra>`)
- **CUANDO** se consultan `GET /api/increments` y `GET /api/archive/specs`
- **ENTONCES** ambas respuestas proceden de `<maestra>/repo-specs/openspec`
```

### Capacidad: project-technical-context

```openspec
## MODIFIED Requirements

### Requirement: Un `technical_context:` Inválido Falla Cerrado (RF-CTX-20)

Cuando el planning home es determinable, si `axiom.yaml` no puede leerse como YAML o contiene un bloque `technical_context:` que no supera la validación (RF-CTX-02), el sistema NO DEBE degradar a «sin contexto técnico». El status NO DEBE proyectar localizadores parciales del bloque afectado, DEBE señalar la causa y `axiom workspace validate` como continuación y DEBE marcar el archivado como bloqueado (`dependencies.archive` en `blocked`); las dependencias de las fases de planificación NO DEBEN pasar a `blocked` por esta causa. Un `axiom.yaml` legible que no declara `technical_context:` NO DEBE alterar el comportamiento por errores de validación ajenos a ese bloque. (Es la parte de contexto de REQ-24.18 de `spec-baseline-declaration`.)
(Previously: el escenario de los errores ajenos al bloque ejecutaba `axiom archive sync`, que se retira; ahora ejecuta `axiom archive list`)

#### Scenario: Un `technical_context:` inválido bloquea el archivado
- **DADO** un `axiom.yaml` con `technical_context.maintained.paths: []`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el status no incluye `technicalContext`
- **Y** `dependencies.archive` es `blocked` con una causa que nombra la regla incumplida y `axiom workspace validate`
- **Y** las dependencias de las fases de planificación no son `blocked` por esa causa

#### Scenario: `axiom.yaml` ilegible sin puntero
- **DADO** un proyecto sin puntero cuyo `axiom.yaml` no es YAML válido
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el status resuelve la raíz embebida con un aviso y `dependencies.archive` es `blocked` con la causa

#### Scenario: Errores ajenos al bloque no alteran el comportamiento
- **DADO** un `axiom.yaml` legible sin `technical_context:` y sin la sección `roles`
- **CUANDO** se ejecuta `axiom archive list`
- **ENTONCES** el comando se comporta como antes de este cambio
```

### Capacidad: requirement-identifiers

```openspec
## ADDED Requirements

### Requirement: Comprobación de Identificadores Únicos en Toda la Spec Viva (`axiom archive check-ids`) (RF-RID-17)

La CLI DEBE exponer `axiom archive check-ids [--path <dir>] [--json]` (con `--cwd` como alias de `--path`), que resuelve el planning home, recorre todas las especificaciones de `<planning home>/specs/` con el patrón de identificadores declarado por el proyecto (RF-RID-03) y comprueba que ningún identificador de requisito aparece en más de un requisito, ni dentro de una misma especificación ni entre especificaciones distintas. Reutiliza la detección de duplicados de RF-RID-13, pero sin integración en curso: informa de todos los duplicados de la spec viva y falla ante cualquiera. Con algún duplicado DEBE finalizar con código distinto de cero y con un mensaje que nombre cada identificador repetido, cuántas veces aparece, los ficheros donde aparece y la continuación (renumerar y volver a ejecutar `axiom archive check-ids`); sin duplicados DEBE finalizar con `0` y decirlo. Con `--json` DEBE emitir el informe `axiom.spec-ids/v1` con el planning home, el indicador `ok` y la lista de duplicados con su identificador y sus ficheros, también cuando falla. La orden es de solo lectura: NO DEBE escribir ningún fichero.

#### Scenario: Dos especificaciones con el mismo identificador
- **DADO** una spec viva con `REQ-1.2` en `openspec/specs/facturacion/spec.md` y en `openspec/specs/pagos/spec.md`
- **CUANDO** se ejecuta `axiom archive check-ids`
- **ENTONCES** finaliza con código distinto de cero
- **Y** el mensaje nombra `REQ-1.2` y los dos ficheros
- **Y** con `--json` el informe lleva `ok` falso y el duplicado con sus dos ficheros

#### Scenario: Un identificador repetido dentro de una misma especificación
- **DADO** una spec viva con dos requisitos `REQ-1.1` en `openspec/specs/facturacion/spec.md`
- **CUANDO** se ejecuta `axiom archive check-ids`
- **ENTONCES** finaliza con código distinto de cero y nombra `REQ-1.1` y el fichero

#### Scenario: Especificaciones sanas
- **DADO** una spec viva sin identificadores repetidos
- **CUANDO** se ejecuta `axiom archive check-ids`
- **ENTONCES** finaliza con código `0` e informa de que no hay identificadores duplicados
- **Y** ningún fichero cambia
```

## Progreso

- T1 hecha: `go vet ./...` limpio; `go test` en verde de `internal/livingdoc`, `internal/livespec` (`-run TestApply|TestWriteSet|TestIntegrat`), `internal/dashboard` (`-run TestArchive|TestEveryDashboardRoute|Knowledge|Specs|TestEmbeddedModulesParse`), `internal/hub` (`-run Knowledge|Baseline|Init`), `cmd/axiom` (`-run TestArchive|Knowledge|Help|Init`), `internal/docpaths`, `internal/techcontext` (`-run Verify|Scope`), `internal/idmigration` (`-run TestMigrate|TestRepositoryLegacyIDResidues`), `internal/cli` (`-run TestArchiveIntegrate`), `internal/sddpublish` (`-run TestPublishCommitsArchiveDeletions`), `internal/assets` y `internal/workspace` (`-run Guard|Retired`). La mención de `skills/knowledge-query/SKILL.md` pasa a T2 porque remite a la orden nueva.
- T2 hecha: `livespec.SpecDuplicates` reutiliza `checkDuplicates` sin integración en curso; `axiom archive check-ids` en `internal/cli/archive_check_ids.go`, despachada desde `cmd/axiom`; job `Spec IDs` en `ci.yml` (corre también con `artifacts_only`); guarda `./internal/cli TestRepositorySpecIDsAreUnique` en `scripts/pre-pr-guards.txt`; documentada en `docs/manual-de-inicio.md` (sección 8) y en las ayudas. `go test` en verde de `internal/cli` (`-run TestArchiveCheckIDs|TestRepositorySpecIDsAreUnique|TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign`), `cmd/axiom` (`-run TestArchive`), `internal/assets` e `internal/update` (por `ci.yml`). Este repositorio no tiene identificadores duplicados hoy.
- T3 hecha: `## Spec viva` retira RF-LDO-02 y RF-LDO-06, modifica RF-LDO-03, RF-LDO-09, RF-LDO-10, RF-LDO-11, RF-KNW-03, RF-OLS-02, RF-OLS-10, RF-ARC-02, RF-ARC-08, RF-PUB-01, RF-PLH-10 y RF-CTX-20, y añade `axiom archive check-ids` (`prov:RID:1` → RF-RID-17). `axiom archive integrate --odd f2-spec-viva --check` y la integración real en verde; sin `openspec/INDEX.md` tras integrar. Residuos declarados en `internal/idmigration/residues.yaml` (documento y prueba de `cmd/axiom`) y RF-LDO-02 y RF-LDO-06 en `withdrawnRequirements`. `go test` en verde de `internal/idmigration`, `internal/cli` (`-run TestRepositorySpecIDsAreUnique`) y `cmd/axiom` (`-run TestArchive`). Queda en el propósito de `living-documentation` una mención al catálogo `openspec/INDEX.md`: la delta no puede editar el propósito; se corrige aparte.
- Rebase sobre `origin/main` (`b0e5274a4`): conflictos de `internal/dashboard/server.go` (se retira `handleArchiveSync`) y de `openspec/INDEX.md` (borrado) resueltos; `go vet ./...` limpio, `--check` sin nada que integrar y pruebas de los paquetes tocados en verde. `0caf76948` quita `archive sync` de dos comentarios de las pruebas del panel.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:RID:1
    definitive: RF-RID-17
    capability: requirement-identifiers
    requirement: Comprobación de Identificadores Únicos en Toda la Spec Viva (`axiom archive check-ids`) (RF-RID-17)
```
