# ODD: retirar el canal beta de Axiom y de Engram

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/retirar-canal-beta.md`, en la rama `inc/retirar-canal-beta` (creada desde `main` `a5716d709`).
> Espejo de recuperación en Engram: topic `odd/retirar-canal-beta/tasks`, proyecto `axiom`.

## Objetivo

Que Axiom y Engram solo se instalen y se actualicen con releases publicadas y verificadas. Desaparece el canal que compilaba `main` en el equipo del usuario.

## Problema y porqué

- Axiom se va a distribuir en una empresa cuyo departamento de sistemas prohíbe compilar en equipos personales y solo admite releases publicadas y firmadas.
- El canal beta (`AXIOM_CHANNEL=beta`, `--channel beta`, alias `nightly`, y «Main» en el panel) compila Axiom y Engram desde `main` con `go install`, sin firma ni huella.
- Un binario compilado desde `main` (pseudoversión) sigue hoy a `main` aunque no haya canal definido.

## Alcance autorizado

- `internal/channel`, `internal/cli`, `internal/components/engram`, `internal/system`, `internal/update`, `internal/update/upgrade`, `internal/app`, `internal/dashboard`, `cmd/axiom/dashboard_commands.go`, `scripts/install.{ps1,sh}`, documentación y spec viva.
- Fuera: la instalación por `go install` de una versión etiquetada (`--method go`, `-Method go`), el paso de las actualizaciones a GitLab, la huella del ejecutable y el interruptor de autoskills (otras sesiones).

## Decisiones

- **`AXIOM_CHANNEL` deja de leerse y se avisa.** Es estado guardado del usuario: la política de retirada pide ignorarlo y avisar, no fallar. `install`, `setup`, `update`, `upgrade` y los instaladores muestran el aviso con cualquier valor que no sea `stable` y siguen con la última release.
- **`--channel` y `-Channel` desaparecen sin lápida.** Son opciones retiradas: fallan como cualquier opción desconocida, antes de instalar nada.
- **Un binario compilado desde `main` se compara siempre con releases.** `axiom upgrade` lo lleva a la siguiente release en cuanto alcanza sus cifras; `axiom upgrade --to vX.Y.Z` lo lleva ya a la última publicada. No se baja de versión sin `--to` (RF-UPD-15): el binario puede haber escrito estado que la release anterior no conoce. `update` y `upgrade` dicen la orden exacta en lugar de dar el binario por una release al día.
- **Se borra también la compilación desde un clon y la autoinstalación con `go install` en Windows:** solo las usaba el canal beta. La actualización estable de Axiom descarga el binario publicado en todos los sistemas.

## Modo de trabajo

- En este equipo no se ejecuta `go test`, `go build` ni `go run` (el EDR bloquea los binarios). En local: `go vet`, `gofmt -l` y `bash scripts/deadcode-ratchet.sh`. RED y GREEN de las pruebas, en la CI de la PR.
- Ruta: todas las tareas en línea, sin disparador de delegación (las unidades comparten paquetes).
- Entrega: `single-pr`, un commit por tarea. Previsión: unas 2500 líneas, en su mayoría borrados.

## Tareas

- [x] **T1 · Engram e `install`.** Fuera `internal/channel`, `engram_beta.go`, `--channel` y la rama `go install @main` de Engram; aviso de `AXIOM_CHANNEL`. Commit `7ce8b4c9c`.
- [x] **T2 · Actualizador.** `internal/update`, `internal/update/upgrade` e `internal/app` comparan e instalan solo releases; vuelta a estable de un binario de `main`, con prueba. Commit `b8735198c`.
- [x] **T3 · Panel.** Fuera el selector de canal, «Buscar en main» y `GET /api/system/version/main`. Commit `bd546f68e`.
- [x] **T4 · Instaladores.** `install.sh` e `install.ps1` sin canal.
- [ ] **T5 · Documentación, nota de retirada, spec viva y cierre.**

## Criterios de aceptación

- Ninguna ruta de código ni instrucción del producto compila o anuncia `main`.
- Con `AXIOM_CHANNEL=beta`, `install`, `setup`, `update`, `upgrade` y los instaladores usan la última release y lo avisan.
- Un binario `v4.1.1-0.<fecha>-<commit>` vuelve a releases con `axiom upgrade` o `axiom upgrade --to`, cubierto por pruebas.
- Engram solo se instala desde la descarga con versión y SHA-256 fijados (o con Homebrew donde ya lo gestiona).
- La CI de la PR pasa los checks obligatorios.
