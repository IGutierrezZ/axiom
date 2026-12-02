# ODD: Registro del hub sin pérdidas entre procesos (hub-bloqueo-entre-procesos)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/hub-bloqueo-entre-procesos.md`. Espejo Engram: `odd/hub-bloqueo-entre-procesos/tasks`.
> Rama: `inc/hub-bloqueo-entre-procesos` · worktree `C:\repos\axiom-wt\hub-bloqueo-entre-procesos\axiom`.
> Origen: auditoría de producción, fase 1, acción F1-1 (hallazgo A-02). Diseño aprobado en Engram (`auditoria-produccion/fase1-diseno`).

## Objetivo

Que `~/.axiom/workspaces.json` no pierda cambios cuando la CLI y el panel lo escriben a la vez, que su escritura sea atómica y privada, y que un registro escrito por una versión mayor más nueva de Axiom no se sobrescriba.

## Problema y porqué

- La CLI y el panel escriben el registro con un `sync.RWMutex` propio de cada proceso (`internal/hub/manager.go`). Cada mutación lee, modifica y escribe: si coinciden dos procesos, gana la última y la otra se pierde sin aviso.
- Se escribe con `0644`, sin `Sync`, y en Windows se borra el fichero antes de renombrar, lo que abre una ventana sin registro.
- Se acepta cualquier `version` y se reescribe como `1.0`, perdiendo los campos que no se conocen.

## Decisiones

- Cada mutación del `Manager` (`Register`, `RegisterWithWorktreePrefs`, `Unregister`, `Prune`, `SetActive`, `SetWorktreePrefs`, `SetAutofetch`) se hace bajo un bloqueo de fichero entre procesos, `workspaces.json.lock`, con `fileprim.AcquireLock` y un reintento acotado con backoff y jitter (el patrón de `acquireGateLedgerLockWithRetry`). El `RWMutex` se conserva para las goroutines del mismo proceso.
- `RegisterWithWorktreePrefs` hace el alta y las preferencias en una sola lectura-escritura dentro de un único bloqueo.
- La escritura sigue la secuencia de `registry.Save`: temporal en la misma carpeta, `Sync`, `fileprim.ReplaceAtomic`, `fileprim.SyncDirectory` y permisos `0600`; desaparece el `Remove` previo de Windows.
- Al cargar, una versión mayor superior a la soportada (`DefaultSchemaVersion` = `1.0`) falla cerrado con un mensaje que pide actualizar Axiom; ninguna mutación sobrescribe ese fichero. Decisión del usuario (2026-12-01): fallar cerrado.
- `Manager.Save` no tiene llamantes de producción: se borra y las pruebas que lo usaban siembran el fichero con una ayuda de prueba.

## Alcance autorizado

`internal/hub/` (gestor, preferencias y pruebas), las pruebas de otros paquetes que usaban `Manager.Save`, la spec viva `multi-project-hub` y este documento.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh`. Suite entera en CI. Sin binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 350 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Bloqueo de fichero entre procesos en todas las mutaciones y `RegisterWithWorktreePrefs` en un único bloqueo; prueba con dos `Manager` y escrituras concurrentes. **Ruta:** inline (unidad pequeña y entendida).
- [ ] T2 · Escritura atómica `0600` sin borrado previo, rechazo de una versión mayor futura sin sobrescribir y retirada de `Manager.Save`; pruebas de versión futura y de permisos en POSIX. **Ruta:** inline.
- [ ] T3 · Spec viva `multi-project-hub` (RF-HUB-01) e integración con `axiom archive integrate --odd`. **Ruta:** inline.

## Criterios de aceptación

- Dos `Manager` sobre el mismo fichero con escrituras concurrentes no pierden ninguna.
- Un `workspaces.json` con versión `2.x` se rechaza al cargar y al mutar, y sus bytes no cambian.
- En POSIX el fichero queda con permisos `0600`.

## Progreso y evidencias

- T1: `go test ./internal/hub/ -run 'TestTwoManagers|TestRegister|Prefs|Autofetch|Prune|Unregister|SetActive|Active'` en verde. Sin el bloqueo de fichero, `TestTwoManagersWritingConcurrentlyLoseNoRegistration` falla (lectura con «Acceso denegado» durante el reemplazo en Windows), así que la prueba detecta la carrera.

## Siguiente paso

T2.
