# autoskills-interruptor

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/autoskills-interruptor.md`. Espejo Engram: `odd/autoskills-interruptor/tasks`.
> Rama: `inc/autoskills-interruptor`.

## Objetivo

Poder compilar Axiom con autoskills apagado, sin cambiar nada en la versión pública.

## Problema y porqué

Una organización puede no admitir skills descargadas de fuentes no revisadas. Autoskills las trae de un registro público (`midudev/autoskills`, rama `main` de GitHub). Se lanza a mano y cada skill pide aprobación, pero hoy no se puede apagar.

## Alcance

`internal/autoskill`, `cmd/axiom` (`skill scan`, ayuda y `skill list --inbox`), `internal/dashboard` (API y pantalla de skills), `docs/usage.md`, `docs/privacidad.md`, `docs/manual-de-inicio.md`, `docs/manual/index.html` y la spec viva `autoskills`.

Fuera de alcance: activarlo en `.goreleaser.yaml`, la pipeline corporativa, `internal/releasepolicy`, `internal/update`, `internal/channel` y los instaladores (los tocan otras dos sesiones).

## Decisiones

- **Una variable de paquete fijada por el enlazador.** `autoskill.RegistryMode`, con `enabled` por defecto. La versión corporativa se compila con `-X github.com/IGutierrezZ/axiom/v4/internal/autoskill.RegistryMode=disabled`. Es exportada para que las pruebas de la CLI y del panel cubran los dos estados en proceso; una guarda exige que ningún otro fichero de producción la nombre.
- **Falla cerrado.** Solo el valor exacto `enabled` enciende el registro. Una errata en el valor (`off`, `Disabled`, vacío) lo deja apagado. Una errata en la ruta de la variable no la detecta el enlazador: por eso se documenta cómo comprobar el binario y una prueba ata la ruta documentada al paquete.
- **El corte está en el cliente.** `FetchIndex` y `FetchSkillFile` son los dos únicos puntos que hacen peticiones al registro, y ambos rechazan antes de tocar la red o la caché. `Scan` rechaza además antes de crear carpetas.
- **`--offline` también se rechaza.** La caché guarda contenido del mismo registro: leerla sería otra forma de proponer skills no revisadas.
- **Propuestas que ya están en el buzón.** Se conservan y se pueden listar, aprobar y rechazar. Aprobar copia la carpeta local del buzón a `skills/`, con la misma validación, y no usa el cliente del registro. La decisión sigue siendo de una persona. Quien no las quiera las descarta con `axiom skill reject <nombre>`.
- **La API responde 403** con `code: autoskills_disabled` y el mismo texto que la CLI. `GET /api/skills/status` dice a la pantalla si puede ofrecer el escaneo.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecutan `go test`, `go build`, `go run` ni `go install` (EDR): en local, `go vet`, `gofmt -l` y `scripts/deadcode-ratchet.sh`; las pruebas las valida la CI.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 550 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Interruptor en `internal/autoskill` y en `axiom skill scan`, con sus pruebas. Ruta: inline.
- [x] T2 · Panel: rechazo en el servidor, estado para la pantalla y pantalla sin escaneo, con sus pruebas. Ruta: inline.
- [x] T3 · Documentación y spec viva integrada. Ruta: inline.

## Criterios de aceptación

- Sin `-ldflags`, `skill scan`, la API y la pantalla se comportan como hoy.
- Con `disabled`, ninguna petición llega al registro, tampoco con `--offline`.
- Con `disabled`, `skill list`, `approve`, `reject`, `index` y `check` siguen funcionando.

## Progreso y evidencia

- T1: `gofmt -l` y `go vet ./cmd/axiom ./internal/autoskill` limpios; `scripts/deadcode-ratchet.sh` sin funciones nuevas. `skill scan` sale de `main.go` a `skill_scan.go` (1864 → 1799 líneas, línea base ajustada). Pruebas escritas y pendientes de la CI.
  - Commit: `9ee6f2445`.
- T2: `gofmt -l` y `go vet ./internal/dashboard` limpios. El manejador del escaneo pasa a `server_skills.go` (`server.go`, 1192 → 1174 líneas, línea base ajustada). Pruebas de Go y de Node escritas y pendientes de la CI; la pantalla no se ha abierto en un navegador.
  - Commit: `c07733e14`.
- T3: `docs/usage.md` (sección «Compilar Axiom sin autoskills»), `docs/privacidad.md`, `docs/manual-de-inicio.md` y `docs/manual/index.html`. Spec viva integrada con `axiom archive integrate --odd autoskills-interruptor` (RF-ASK-14 nuevo; RF-ASK-12 y RF-ASK-13 ampliados).
  - Commit: `e092a3709`.
- Comprobación visual en el navegador, con los assets del worktree y una API simulada. Encendido: el botón «Analizar stack» aparece y escanea. Apagado: no hay botón, el aviso muestra el motivo, el buzón permite aprobar y el foco pasa al título.
- PR IGutierrezZ/axiom#559. Las pruebas de Go y de Node las valida su CI, que tiene que estar en verde para fusionar.
- Sin verificar: no se ha compilado un binario con el `-X`. Es el mismo mecanismo que `releaseMinisignPublicKeys`, y la comprobación del binario queda documentada para la pipeline.

## Siguiente paso

Trabajo cerrado; se fusiona con merge commit cuando la CI esté en verde. Queda para la pipeline corporativa: añadir el `-X`, comprobar el binario con `axiom skill scan --offline` y servir sus propias actualizaciones.

## Spec viva

### Capacidad: autoskills

```openspec
## ADDED Requirements

### Requirement: Registro de Autoskills Desactivable al Compilar (RF-ASK-14)

El uso del registro de `midudev/autoskills` DEBE poder desactivarse al compilar, fijando con el enlazador la variable `RegistryMode` del paquete `internal/autoskill`. El valor por defecto, `enabled`, conserva el comportamiento de la versión pública; cualquier otro valor DEBE desactivarlo. Ninguna opción, variable de entorno ni fichero del usuario DEBE poder activarlo en un binario compilado con él desactivado.

Con el registro desactivado, el sistema NO DEBE hacer ninguna petición al registro ni leer su caché: `axiom skill scan`, también con `--offline`, DEBE terminar con código distinto de cero y un mensaje que explique el motivo y nombre las órdenes que siguen disponibles, y `POST /api/skills/scan` DEBE responder 403 con el código `autoskills_disabled`, sin crear el buzón en ninguno de los dos casos. Las propuestas que ya estén en el buzón DEBEN conservarse y poder listarse, aprobarse y rechazarse; aprobar una DEBE instalar la copia local sin usar el registro. Las skills instaladas, el índice de skills y la validación de skills DEBEN funcionar igual.

#### Scenario: Compilación por defecto
- **DADO** un binario compilado sin fijar `RegistryMode`
- **CUANDO** se ejecuta `axiom skill scan`
- **ENTONCES** el escaneo consulta el registro y deposita propuestas en el buzón

#### Scenario: Escaneo con el registro desactivado
- **DADO** un binario compilado con `RegistryMode=disabled`
- **CUANDO** se ejecuta `axiom skill scan`, con o sin `--offline`, o se envía `POST /api/skills/scan`
- **ENTONCES** la operación se rechaza y explica que autoskills está desactivado en esa versión
- **Y** el registro no recibe ninguna petición

#### Scenario: Valor desconocido
- **DADO** un binario compilado con un `RegistryMode` distinto de `enabled` y de `disabled`
- **CUANDO** se ejecuta `axiom skill scan`
- **ENTONCES** el registro se trata como desactivado

#### Scenario: Aprobación de una propuesta anterior con el registro desactivado
- **DADO** un binario compilado con `RegistryMode=disabled` y una propuesta que ya estaba en el buzón
- **CUANDO** una persona la aprueba
- **ENTONCES** la skill se instala en `skills/` desde la copia local
- **Y** el registro no recibe ninguna petición

## MODIFIED Requirements

### Requirement: Endpoints REST del Buzón de Skills (RF-ASK-12)

El servidor en `internal/dashboard/server.go` DEBE exponer las siguientes rutas REST:
1. `GET /api/skills/inbox`: Retorna la lista JSON de propuestas en el buzón con su metadata y contenido.
2. `POST /api/skills/scan`: Ejecuta el análisis del stack de todos los repositorios del proyecto y deposita las skills del catálogo que le corresponden, retornando el reporte de detección.
3. `POST /api/skills/approve`: Recibe `{"name": "nombre"}` y aprueba la skill especificada.
4. `POST /api/skills/reject`: Recibe `{"name": "nombre"}` y descarta la propuesta especificada.
5. `GET /api/skills/status`: Retorna `scan_enabled` y, cuando el binario se compiló con el registro apagado, `reason` con el motivo.

#### Scenario: Consulta de propuestas vía API REST
- **DADO** una o más propuestas en `.axiom/skills/inbox/`
- **CUANDO** un cliente realiza una petición `GET /api/skills/inbox`
- **ENTONCES** el servidor responde con código `200 OK` y un array JSON de propuestas con sus atributos completos

### Requirement: Interfaz Web SPA para el Buzón de Skills (RF-ASK-13)

La pestaña de "Skills" en el dashboard web DEBE incluir un botón «Analizar stack» que detecta el stack de todos los repositorios del proyecto y propone skills del catálogo de autoskills, y un panel interactivo del "Buzón de Autoskills (Gobernanza Human-in-the-Loop)", permitiendo a los desarrolladores visualizar la procedencia de cada skill (insignia `midudev auditado`), su hash SHA-256 verificado, inspeccionar el contenido markdown y pulsar los botones "Aprobar" o "Rechazar" con actualización reactiva inmediata de la vista. Cuando `GET /api/skills/status` responde `scan_enabled: false`, la pantalla NO DEBE mostrar el botón «Analizar stack» ni recomendar el análisis, y DEBE mostrar el motivo que da el servidor; el buzón y las skills activas DEBEN seguir disponibles.

#### Scenario: Aprobación visual de una skill desde la interfaz web
- **DADO** una propuesta mostrada en el panel del buzón en la interfaz web
- **CUANDO** el usuario presiona el botón "Aprobar" en la tarjeta de la skill
- **ENTONCES** la interfaz envía una petición `POST /api/skills/approve`
- **Y** al recibir respuesta exitosa, actualiza la lista de skills activas y remueve la tarjeta del buzón

#### Scenario: Pantalla de skills en un binario con el registro apagado
- **DADO** un binario compilado con el registro de autoskills apagado
- **CUANDO** el usuario abre la pantalla de skills
- **ENTONCES** no aparece el botón «Analizar stack» y un aviso explica el motivo
- **Y** puede aprobar o rechazar las propuestas que ya estuvieran en el buzón
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ASK:1
    definitive: RF-ASK-14
    capability: autoskills
    requirement: Registro de Autoskills Desactivable al Compilar (RF-ASK-14)
```
