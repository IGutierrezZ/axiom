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
- `Manager.Save` no tiene llamantes de producción: se borra. Las pruebas de `internal/hub` siembran el fichero con `writeHubForTest` (en `_test.go`) y las de `engine` y `cli` usan `RegisterWithWorktreePrefs`.
- Las lecturas no toman el bloqueo. En Windows, un lector con el fichero abierto hace fallar un instante el reemplazo (y viceversa), así que la lectura y el reemplazo se repiten de forma acotada (50 × 10 ms) ante `ERROR_ACCESS_DENIED`, `ERROR_SHARING_VIOLATION` o `ERROR_LOCK_VIOLATION`; en POSIX no se reintenta nada. La prueba concurrente incluye lectores para cubrirlo.
- Una versión de esquema sin mayor numérica (o menor que 1) también falla cerrado; una menor más nueva de la mayor 1 (por ejemplo `1.7`) se sigue leyendo.

## Alcance autorizado

`internal/hub/` (gestor, preferencias y pruebas), las pruebas de otros paquetes que usaban `Manager.Save`, la spec viva `multi-project-hub` y este documento.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh`. Suite entera en CI. Sin binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 350 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Bloqueo de fichero entre procesos en todas las mutaciones y `RegisterWithWorktreePrefs` en un único bloqueo; prueba con dos `Manager` y escrituras concurrentes. **Ruta:** inline (unidad pequeña y entendida).
- [x] T2 · Escritura atómica `0600` sin borrado previo, rechazo de una versión mayor futura sin sobrescribir y retirada de `Manager.Save`; pruebas de versión futura y de permisos en POSIX. **Ruta:** inline.
- [x] T3 · Spec viva `multi-project-hub` (RF-HUB-01) e integración con `axiom archive integrate --odd`. **Ruta:** inline.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: Registro Global Centralizado de Workspaces (RF-HUB-01)

El sistema DEBE persistir la lista de proyectos conocidos en un archivo JSON ubicado en el perfil de usuario: `$HOME/.axiom/workspaces.json` (o `%USERPROFILE%\.axiom\workspaces.json` en Windows). El archivo DEBE almacenar:
- Versión del esquema (`"1.0"`).
- ID o ruta del proyecto activo por defecto (`active_workspace`).
- Lista de proyectos registrados (`workspaces`), donde cada entrada contiene:
  - `id`: Identificador alfanumérico único derivado del nombre o slug del directorio.
  - `name`: Nombre descriptivo del proyecto.
  - `path`: Ruta absoluta canónica en el sistema de archivos local.
  - `topology`: Tipo de topología (`monorepo-embedded`, `multirepo`, o `unconfigured`).
  - `registered_at`: Timestamp RFC3339 de registro.
  - `last_accessed`: Timestamp RFC3339 del último acceso.

Cada mutación del registro (alta, baja, purga, proyecto activo, preferencias de worktree y autofetch) DEBE leer, modificar y escribir el fichero bajo un bloqueo de fichero entre procesos (`workspaces.json.lock`), con un reintento acotado si otro proceso lo tiene, de modo que la CLI y el panel no pierdan cambios al coincidir. El alta con preferencias de worktree DEBE escribirse en una sola escritura. La escritura DEBE ser atómica: un temporal privado en la misma carpeta, sincronizado y que reemplaza el fichero sin borrarlo antes, con permisos `0600`. Si el fichero declara una versión mayor de esquema superior a la soportada, el sistema DEBE fallar cerrado con un mensaje que pide actualizar Axiom y NO DEBE sobrescribirlo.

#### Scenario: Creación del archivo de registro en el primer uso
- **DADO** que no existe el directorio ni el archivo `~/.axiom/workspaces.json`
- **CUANDO** se invoca cualquier operación del gestor de Hub
- **ENTONCES** crea automáticamente el directorio `.axiom` y el archivo `workspaces.json` inicial con un array vacío de proyectos
- **Y** no produce ningún fallo de ejecución

#### Scenario: Registro idempotente de un proyecto existente
- **DADO** un proyecto ubicado en `C:\repos\axiom`
- **CUANDO** se llama a `Register(path, name, topology)`
- **ENTONCES** si el proyecto ya estaba registrado por su ruta normalizada, actualiza su nombre, topología y `last_accessed` sin duplicar la entrada
- **Y** persiste el cambio de forma atómica

#### Scenario: Desregistro de un proyecto
- **DADO** un proyecto registrado con ID `ludeka`
- **CUANDO** se ejecuta `Unregister("ludeka")`
- **ENTONCES** elimina la entrada de `workspaces.json`
- **Y** no elimina ni modifica ningún archivo físico del disco del proyecto

#### Scenario: Mutaciones concurrentes de dos procesos no se pierden
- **DADO** dos gestores del hub sobre el mismo `workspaces.json`, como la CLI y el panel
- **CUANDO** registran proyectos y cambian sus preferencias a la vez
- **ENTONCES** el registro final contiene todas las altas y todos los cambios

#### Scenario: Un registro de una versión mayor más nueva no se sobrescribe
- **DADO** un `workspaces.json` con `"version": "2.0"`
- **CUANDO** se carga o se intenta cualquier mutación
- **ENTONCES** falla con un mensaje que pide actualizar Axiom
- **Y** el fichero queda byte a byte igual

#### Scenario: El registro es privado
- **DADO** un sistema POSIX
- **CUANDO** se escribe `workspaces.json`
- **ENTONCES** el fichero queda con permisos `0600`
```

## Criterios de aceptación

- Dos `Manager` sobre el mismo fichero con escrituras concurrentes no pierden ninguna.
- Un `workspaces.json` con versión `2.x` se rechaza al cargar y al mutar, y sus bytes no cambian.
- En POSIX el fichero queda con permisos `0600`.

## Progreso y evidencias

- T1: `go test ./internal/hub/ -run 'TestTwoManagers|TestRegister|Prefs|Autofetch|Prune|Unregister|SetActive|Active'` en verde. Sin el bloqueo de fichero, `TestTwoManagersWritingConcurrentlyLoseNoRegistration` falla (lectura con «Acceso denegado» durante el reemplazo en Windows), así que la prueba detecta la carrera.

- T2: `go test ./internal/hub/` (paquete tocado) en verde, con `TestFutureMajorSchemaVersionFailsClosedWithoutOverwriting`, `TestNewerMinorSchemaVersionStillLoads`, `TestSaveWritesAPrivateFileAndNoTemporaries` (comprueba `0600` fuera de Windows; en local solo se ejecuta en Windows, la CI lo ejecuta en Linux) y la prueba concurrente con lectores. `go test ./internal/branch/engine/ -run 'Hub|Mode'` y `go test ./internal/cli/ -run 'BranchMode|AskMode|Ask'` en verde. `go vet` de `hub`, `cli`, `engine`, `dashboard` y `cmd/axiom`, y `GOOS=linux go vet` de `hub`, `cli` y `engine`, sin avisos.

- T3: `axiom archive integrate --odd hub-bloqueo-entre-procesos` compuso `multi-project-hub` (RF-HUB-01, tres escenarios nuevos) y actualizó `openspec/INDEX.md`.

## Siguiente paso

PR y entrega.

## Commits

- T1: `731c472de` fix(hub): bloqueo de fichero entre procesos en cada mutación de workspaces.json
- T2: `c8a664a6c` fix(hub): escritura atómica 0600 de workspaces.json y rechazo de versiones mayores futuras
- T3: `af1f0b7a0` docs(odd): integrar la spec viva de hub-bloqueo-entre-procesos (RF-HUB-01)
