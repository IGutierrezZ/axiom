# ODD: retirar Pi y configurar solo los agentes detectados (retirar-pi-agentes-detectados)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/retirar-pi-agentes-detectados.md`. Espejo Engram: `odd/retirar-pi-agentes-detectados/tasks`, proyecto `axiom`.
> Rama: `inc/retirar-pi-agentes-detectados` · worktree `C:\repos\axiom-wt\retirar-pi-agentes-detectados\axiom`, desde `main` `8c14aa07b`.

## Objetivo

Que Axiom no instale ni proporcione ningún agente: se retira Pi y `axiom install` y `axiom sync` solo configuran los agentes que detectan en el equipo.

## Problema y porqué

- Pi es el único agente para el que Axiom ejecuta instalaciones: `pi install` de seis paquetes npm de terceros y `npm exec --yes --package gentle-engram@latest`. Para distribuir Axiom en la empresa, los componentes no pueden salir de fuentes no revisadas. El usuario decidió retirarlo (2026-12-22).
- Los demás agentes reciben configuración aunque no estén en el equipo: `--agent <id>` no comprueba nada y, sin `--agent` y sin ningún agente detectado, `defaultAgentsFromDetection` los elige todos.

## Decisiones

- **Pi, sin lápidas**, como en `retirar-agentes`: `install`, `sync`, `uninstall` y `doctor` dejan de conocer sus rutas, y la limpieza de lo que dejaron versiones anteriores es manual (notas de migración). Un estado guardado con `pi` sigue cargando: el lector tolerante (`model.IsKnownAgentID`) lo ignora con un aviso. Los campos de estado propios de Pi se ignoran y desaparecen en la siguiente escritura.
- **Detectado** es lo que diga el adaptador (`Adapter.Detect`): el ejecutable o la aplicación están instalados, o existe su carpeta de configuración de usuario. No se cambia la detección de cada agente.
- **`install --agent X`** con algún agente no detectado falla antes de escribir y nombra los que faltan; no se recorta la lista en silencio (mismo criterio que los no seleccionables).
- **`install` sin `--agent`** configura los seleccionables detectados. Sin ninguno, falla antes de escribir y dice que hay que instalar antes un agente; ya no los elige todos.
- **`sync --agent X`** no detectado falla igual. **`sync` con la lista del estado** omite los no detectados con un aviso, sincroniza el resto y no los quita del estado: un proyecto compartido puede registrar agentes que otra persona sí tiene.
- **Dashboard**: instalar en el proyecto un agente no detectado se rechaza con `400` y el motivo antes de escribir.
- **Históricos** sin tocar: `docs/archive`, `docs/audits`, `docs/plan`, `docs/releases` ya publicados, `docs/redesign`, `openspec/changes/archive` y los `odd/tasks/` cerrados.

## Alcance autorizado

Código, pruebas, assets, documentación y specs vivas que mencionan Pi; selección de agentes de `install`, `sync` y dashboard. Fuera de alcance: cómo detecta cada adaptador su agente, el resto de la fase A de la distribución corporativa y cualquier push a GitLab.

## Modo TDD

Desactivado (`openspec/config.yaml`: `strict_tdd: false`). En este equipo no se ejecuta `go test`, `go build` ni `go run` (Cortex): en local, `go vet`, `gofmt` y `scripts/deadcode-ratchet.sh`; las pruebas, en la CI de la PR.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 5.500 líneas borradas y unas 500 nuevas.

## Tareas

- [ ] **T1.** Retirar Pi del código, las pruebas y los assets. Ruta: escritor delegado, para proteger el contexto de la sesión principal (unos 55 ficheros).
- [ ] **T2.** Configurar solo agentes detectados en `install`, `sync` y dashboard, con pruebas. Ruta: en línea, después de T1 (comparten `run.go`, `sync.go` y `validate.go`).
- [ ] **T3.** Documentación, notas de migración y specs vivas (`axiom archive integrate --odd retirar-pi-agentes-detectados`). Ruta: en línea.
- [ ] **T4.** Comprobaciones locales, PR y CI en verde.

## Criterios de aceptación

- El catálogo y `internal/model` no conocen `pi`; `--agent pi` falla como cualquier agente desconocido y un estado que lo incluya carga y sincroniza el resto con un aviso.
- Ningún camino de `install` ni `sync` ejecuta comandos para instalar un agente o sus paquetes.
- `install` y `sync` no escriben la configuración de un agente no detectado.
- `go vet ./...`, `gofmt -l` y el ratchet de código muerto limpios en local; checks obligatorios de la PR en verde.

## Progreso

- 2026-12-22: worktree y documento creados.

## Siguiente paso

T1.
