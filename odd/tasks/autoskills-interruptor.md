# autoskills-interruptor

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/autoskills-interruptor.md`. Espejo Engram: `odd/autoskills-interruptor/tasks`.
> Rama: `inc/autoskills-interruptor`.

## Objetivo

Poder compilar Axiom con autoskills apagado, sin cambiar nada en la versión pública.

## Problema y porqué

Axiom se va a distribuir en una empresa cuyo equipo de Sistemas no admite skills descargadas de fuentes no revisadas. Autoskills las trae de un registro público (`midudev/autoskills`, rama `main` de GitHub). Se lanza a mano y cada skill pide aprobación, pero hoy no se puede apagar.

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
- [ ] T3 · Documentación y spec viva integrada. Ruta: inline.

## Criterios de aceptación

- Sin `-ldflags`, `skill scan`, la API y la pantalla se comportan como hoy.
- Con `disabled`, ninguna petición llega al registro, tampoco con `--offline`.
- Con `disabled`, `skill list`, `approve`, `reject`, `index` y `check` siguen funcionando.

## Progreso y evidencia

- T1: `gofmt -l` y `go vet ./cmd/axiom ./internal/autoskill` limpios; `scripts/deadcode-ratchet.sh` sin funciones nuevas. `skill scan` sale de `main.go` a `skill_scan.go` (1864 → 1799 líneas, línea base ajustada). Pruebas escritas y pendientes de la CI.
  - Commit: `9ee6f2445`.
- T2: `gofmt -l` y `go vet ./internal/dashboard` limpios. El manejador del escaneo pasa a `server_skills.go` (`server.go`, 1192 → 1174 líneas, línea base ajustada). Pruebas de Go y de Node escritas y pendientes de la CI; la pantalla no se ha abierto en un navegador.
