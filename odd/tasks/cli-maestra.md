# ODD: la CLI resuelve la maestra multirepo en validate, ui y project list

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/cli-maestra.md`.
> Espejo de recuperación en Engram: topic `odd/cli-maestra/tasks`, proyecto `axiom`.

Tipo: bug

Rama: `fix/cli-maestra` (worktree `C:\repos\axiom-wt\cli-maestra\axiom`). Sesión S16 de la ronda 2 (H-104, H-100, H-98).

## Objetivo

Que tres verbos de la CLI sigan el puntero `.axiom-workspace` y resuelvan la carpeta maestra de un multirepo como ya hacen `doctor` y el panel:

- `workspace validate` ejecutado en el repositorio de especificaciones no da un falso NON-COMPLIANT (H-104).
- `/api/health` dice qué espacio de trabajo sirve, y `ui` / `ui --print-url` avisan cuando el panel del puerto es de otro proyecto (H-100).
- `project list` no marca «SIN CONFIG» la maestra de un multirepo configurado (H-98).

## Alcance y restricciones

- Ficheros: `cmd/axiom/main.go`, `cmd/axiom/workspace_validate_worktree.go`, `cmd/axiom/ui_launch.go`, sus pruebas, `internal/dashboard/health.go` (y su prueba propia) e `internal/hub/configured.go`.
- No se tocan `internal/dashboard` (salvo `health.go`) ni `internal/hub` (salvo `configured.go`): son de otras sesiones (H-61 y demás).
- TDD: `strict_tdd: false` en `openspec/config.yaml`, pero la ronda exige RED observado antes de corregir. Ejecutor: `go test` focalizado con `-run`.
- Ruta de cada tarea: inline (unidades de menos de ~100 líneas; sin disparador de delegación).
- Previsión: ~200 líneas.

## Exploración

### H-104 · `workspace validate` desde el repositorio de specs

- Causa confirmada en `main`: `runWorkspaceValidate` toma `--path` como carpeta maestra (`cmd/axiom/main.go:486-500`) y `validationTarget` solo recurre a `workspace.Locate` cuando el directorio es un worktree enlazado **sin** marcador propio (`cmd/axiom/workspace_validate_worktree.go:20-38`). En `Kvp.Spec` hay `axiom.yaml` (marcador propio, `OriginConfig`), así que se valida con `Kvp.Spec` como maestra y todas las rutas de los roles fallan.
- `doctor` resuelve con `workspace.Locate` y valida contra `loc.Master` (`internal/cli/doctor_workspace.go:68-71`).
- `LocateAt(dir)` con un `axiom.yaml` directo ya deduce la maestra: `locateFromConfig` usa `deduceMaster`, que sube tantos niveles como segmentos tenga `specs_repository` cuando el directorio termina en ellos (`internal/workspace/locate.go:338-345`, `499-529`). Basta con usar `own.Master` cuando difiere de `--path`.
- Reproducción (RED): `validate --path <maestra>/repo-specs` del fixture canónico (`workspacetest.Canonical`).

### H-100 · `ui --print-url` da el panel de otro proyecto

- Causa confirmada: `runUI` sondea el puerto pedido (por defecto `47700`) y, si el panel acepta el secreto del usuario (`ProbeOurs`), abre o imprime su enlace sin mirar qué proyecto sirve (`cmd/axiom/main.go:1173-1188`). Como el secreto es por usuario, cualquier panel propio, de cualquier proyecto, es «ProbeOurs».
- `/api/health` solo devuelve `service` y `version` (`internal/dashboard/health.go:32-50`); el servicio guarda la ruta registrada que sirve en `rootPath` (`internal/dashboard/service.go:167-171`).
- `/api/health` va sin sesión pero con la guarda de Host/Origin locales (`internal/dashboard/server.go:298-330`, `session.go:345`). La ruta del proyecto no es un secreto; no se expone nada derivado del secreto.
- Decisión dentro del triaje («avisa o usa otro puerto»): **avisar**. Cambiar de puerto en silencio rompería la PWA ligada a su origen (`health.go:17-20`), y el panel es un hub que puede conmutar de proyecto. El aviso nombra el espacio servido y el arreglo (`--port`).
- Comparación: el espacio servido coincide si es el mismo directorio que `--path` o que la maestra que resuelve `workspace.Locate(--path)` (así `--path` en el repositorio de specs no da un falso aviso). Un panel anterior que no publica `workspace` no se juzga.

### H-98 · `project list` marca «SIN CONFIG» la maestra multirepo

- Causa confirmada: `cmd/axiom/main.go:1817` comprueba solo `<ruta>/axiom.yaml`.
- `internal/hub/configured.go:8-11` ya resuelve el caso (H-31) con `LocateAt`, pero **no está exportado** (la ficha dice «ya exportado»; el triaje dice «exportar»). Lo usan seis llamadas de `internal/hub/manager.go`; renombrarlo tocaría ese fichero, de otra sesión. Se añade `IsConfiguredAt` exportado en `configured.go` y la función interna sigue con sus llamantes.

### ¿Dónde más pasa esto?

- `cmd/axiom/main.go:201-203` `hasWorkspaceConfig`: cuenta un puntero roto como configurado (lo usa `runUI` para elegir el proyecto activo). Candidato.
- `internal/hub/min_version.go:24` y `internal/autoskill/detector.go:34` cargan `axiom.yaml` desde la ruta registrada sin `Locate`; dependen del respaldo de subdirectorios de `ResolveConfigFile`. Candidatos a verificar.
- `internal/dashboard/service.go:203,643,698,1568`: es H-61 (otra sesión).

## Tareas

- [x] **T1 · H-104** — `validationTarget` usa la maestra que deduce el `axiom.yaml` propio de `--path`; prueba con el canónico desde `repo-specs`. Prueba: `TestWorkspaceValidateFromTheSpecsRepositoryUsesTheMasterFolder` (RED: NON-COMPLIANT con `repo-specs` como maestra; GREEN).
- [x] **T2 · H-100** — `/api/health` publica `workspace`; `ui` avisa si el panel del puerto sirve otro espacio de trabajo. Pruebas: `TestHealthPublishesTheServedWorkspace`, `TestServedWorkspaceNotice`, `TestWarnIfServingAnotherWorkspace` (RED de compilación; GREEN).
- [x] **T3 · H-98** — `hub.IsConfiguredAt` exportado y usado por `project list`. Prueba: `TestProjectListStatusFollowsTheWorkspacePointer` (RED con la lógica antigua: la maestra salía «SIN CONFIG»; GREEN). La prueba es en proceso: el subproceso de `runAxiom` relanza `TestMain` con otro home y no vería el hub de la prueba.
- [x] **T4 · Cierre** — `axiom archive integrate --odd cli-maestra`, PR, `wait`, merge y `done`.

## Impacto en la spec

Sin impacto en la spec

Motivo: restauran el comportamiento ya especificado de resolución del planning home (RF-PLH, `workspace.Locate`) y del hub (H-31) en tres verbos; el aviso de `ui` es diagnóstico y no cambia ningún contrato.

## Verificación en F7

- F7.2: `axiom workspace validate` desde `Kvp.Spec` da COMPLIANT con la maestra como directorio base.
- F7.2: `axiom ui --print-url` con dos paneles activos avisa de que el del puerto sirve otro proyecto.
- F7.2: `axiom project list` muestra `kvp25` y `kvp25-ui` como CONFIGURADO.

## Candidatos a hallazgo

- `hasWorkspaceConfig` (`cmd/axiom/main.go:201`) da por configurada una carpeta con un puntero roto.
- `hub.ProjectsAboveVersion` (`internal/hub/min_version.go:24`) y `autoskill.Detect` (`internal/autoskill/detector.go:34`) leen `axiom.yaml` sin `workspace.Locate`.

## Progreso

- Exploración cerrada; T1–T3 implementadas con su prueba y su commit; cierre con integrate y PR.

## Commits

| Tarea | Commit |
|---|---|
| T1 · H-104 | `551678e68` |
| T2 · H-100 | `0c8d15fa3` |
| T3 · H-98 | `4eb51effb` |
| T4 · Cierre | commit de cierre con `axiom archive integrate --odd cli-maestra` |

## Verificación ejecutable

- `go test ./cmd/axiom -run 'TestProjectList|TestWorkspaceValidate|TestServedWorkspace|TestWarnIfServing'` → ok.
- `go test ./internal/dashboard -run 'TestHealth|Canary|SecurityHeaders|TestProbeAxiom|Session'` → ok.
- `go test ./internal/hub` → ok. `go vet ./cmd/axiom ./internal/hub` → sin avisos.
- `pre-pr-check.sh`: la guarda de tamaño pidió no hacer crecer `cmd/axiom/main.go`; `projectConfigStatus` vive en `cmd/axiom/project_list_status.go` y la línea base baja a 2045.
