# ODD: compilación de Windows en cada PR y trinquete de tamaños (f2-ci)

## Objetivo

1. Que una PR que rompe la compilación o `go vet` en Windows falle en la CI aunque no toque ficheros de plataforma, sin gastar un runner de Windows.
2. Frenar el crecimiento de los ficheros de producción más grandes y de las funciones más largas con un trinquete como el de código muerto: ninguno crece, no entra uno nuevo y la línea base baja cuando algo encoge.

## Problema y porqué

- `windows-runtime` solo corre en una PR cuando el diff toca `*_windows.go`, `*_other.go`, `*_unix.go` o los workflows (job `changes` de `.github/workflows/ci.yml`); la suite completa de Windows es manual, con etiqueta o semanal. Un cambio en un fichero común que rompe la compilación de Windows no se ve hasta esa suite.
- Unos pocos ficheros (`internal/sdd/inject.go`, `internal/cli/run.go`, `internal/cli/sync.go`, `cmd/axiom/main.go`) concentran cambios y conflictos y siguen creciendo; nada lo impide.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño aprobado por el usuario: F2-4 el 2026-12-02 y el trinquete de F2-8 el 2026-12-03).
- **F2-4.** Un paso `GOOS=windows go vet ./...` en el job `binary-smoke` (Linux), que ya bloquea la fusión a través de `Unit Tests`. Compila los ficheros de Windows sin ejecutar nada: detecta errores de compilación y de `vet`, no de comportamiento.
- **F2-8, solo el trinquete.** Prueba Go con `go/parser` y `go/ast` en un paquete propio, `internal/sizeratchet`, y línea base `.size-baseline.txt` en la raíz, ordenada por bytes como `.deadcode-baseline.txt`. Mide los ficheros `.go` de producción (sin `_test.go`, `testdata` ni directorios ocultos) de más de 800 líneas y las funciones y métodos de 150 líneas o más (de `func` a la llave de cierre), sin mirar las etiquetas de compilación: el resultado es el mismo en cualquier plataforma.
  - Falla si una entrada crece, si aparece una nueva y si una entrada de la línea base encogió o desapareció sin bajar la línea base: así la holgura no se acumula.
  - Regeneración: `AXIOM_SIZE_BASELINE=update go test ./internal/sizeratchet -run TestProductionSizesDoNotGrow`. Solo baja o quita entradas; se niega si algo creció o es nuevo. Subir un límite es una edición a mano de la línea base, visible en la revisión. Sin línea base, la escribe entera.
  - Guarda transversal: va en `scripts/pre-pr-guards.txt`. En la CI corre en el grupo `rest` de `go-tests`.
  - El troceo de los ficheros no entra: se hará cuando se toque cada uno.
  - Los ficheros generados (`// Code generated ... DO NOT EDIT.`) no cuentan.

## Revalidación contra `main` (`b4271e6ab`, 2026-12-04)

- `inject.go` está en `internal/components/sdd/inject.go` (no en `internal/sdd/`): 3594 líneas, `Inject` con 461.
- `internal/cli/run.go` 3230 y `internal/cli/sync.go` 2389, como en el diseño; `cmd/axiom/main.go` bajó a 2114 (la retirada de `axiom archive sync`).
- 20 ficheros de más de 800 líneas y 25 funciones de 150 o más (el diseño contaba 24).
- `windows-runtime` y su filtro de rutas, sin cambios; la CI no tenía ningún paso con `GOOS=windows`.

## Alcance autorizado

- T1: `.github/workflows/ci.yml` (paso nuevo en `binary-smoke`) y, si `vet` destapa avisos reales, los ficheros afectados.
- T2: `internal/sizeratchet/` (nuevo), `.size-baseline.txt` (nuevo), `scripts/pre-pr-guards.txt`, `AGENTS.md` (junto al trinquete de código muerto).
- Fuera de alcance: trocear ficheros o funciones; cambiar `windows-runtime` o su filtro de rutas.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `GOOS=windows go vet ./...` y `go test ./internal/sizeratchet`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por acción. Previsión: unas 350 líneas.

## Tareas

- [x] T1 · F2-4: paso `GOOS=windows go vet ./...` en el job de Linux (`binary-smoke`); comprobar que hoy pasa y que un error de compilación solo de Windows lo hace fallar. Evidencia (2026-12-04, sobre `b4271e6ab`): `GOOS=windows go vet ./...` sale con 0 y sin avisos; con `return "x"` en una función `int` añadida temporalmente a `internal/cli/compatibility_transaction_windows.go`, `GOOS=windows go vet ./internal/cli` sale con 1 («cannot use "x" (untyped string constant) as int value») y `GOOS=linux go vet ./internal/cli` sale con 0; cambio revertido. Commit `ce4fc06af`.
- [x] T2 · F2-8: trinquete de tamaños con su línea base, su guarda y su documentación; comprobar que falla con un fichero que crece y con una función nueva de 150 líneas, y que pasa cuando algo encoge y la línea base se ajusta. Evidencia: `go test ./internal/sizeratchet -count=1` en verde, con `TestRatchetFailsWhenAFileGrows` (900 → 901 falla y la regeneración se niega a subir el límite), `TestRatchetFailsWithANewLongFunction` (una función nueva de 150 líneas falla), `TestRatchetDemandsAndAcceptsALowerBaselineWhenSomethingShrinks` (lo que encoge o baja del umbral falla hasta regenerar; tras regenerar, pasa) y `TestMeasureCountsOnlyProductionCodeAboveTheLimits` (umbrales exactos; excluye pruebas, `testdata`, ocultos y generados; nombra los métodos `Tipo.Método`). Commit `8ad674ec1`; tras rebasar sobre `76c72b5b9` la línea base sigue vigente.

Ruta: T1 y T2 en línea (cambios acotados; sin motivo para delegar un escritor).

## Criterio de terminado

- La CI de la PR ejecuta `GOOS=windows go vet ./...` en `Binary Smoke` y pasa.
- `go test ./internal/sizeratchet` pasa sobre `main` rebasado; la línea base refleja el `main` del momento de la PR.
- `scripts/pre-pr-check.sh` en verde.
