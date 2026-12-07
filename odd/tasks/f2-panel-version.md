# ODD: Actualizar a una versión concreta desde el panel (f2-panel-version)

## Objetivo

Que el panel (`axiom ui`) permita llevar Axiom a una versión concreta, también anterior a la instalada, y no solo a la última. Reutiliza lo que ya hace `axiom upgrade --to vX.Y.Z`: la misma etiqueta estable exacta, la misma verificación (firma minisign, comentario de confianza y checksum) y el mismo aviso por `axiom.min_version`. Así quien trabaja desde el panel puede quedarse en una versión o volver a una anterior sin pasar por la terminal.

## Problema y porqué

- «Actualizar herramientas» de Ecosistema (`POST /api/ecosystem/upgrade`, `internal/dashboard/server.go:980-991`) solo recibe el canal y ejecuta `app.RunUpgradeReportWithChannel`, que siempre compara con la última release: nunca baja de versión.
- El aviso de versión nueva (`POST /api/system/update`) instala lo que anuncia, que es la última: no es el sitio para elegir versión.
- `upgrade --to` (`internal/app/upgrade_args.go`, `internal/app/upgrade_report.go`) ya resuelve la release pedida sin red y avisa de los proyectos registrados cuyo `axiom.min_version` queda por encima (`internal/app/upgrade_min_version.go`), pero solo desde la CLI.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2.
- **Dónde.** En la tarjeta «Actualizar herramientas» de Ecosistema, junto al canal, un campo «Versión» opcional. Vacío, todo sigue igual: se actualiza a la última del canal elegido. Con una versión, solo se cambia Axiom (como `--to`) en el canal estable, y el canal no se usa.
- **API.** `POST /api/ecosystem/upgrade` admite `version` además de `channel`. Se valida con el mismo patrón que `--to`, que pasa a vivir en `internal/update` (`StableReleaseTagPattern`) para que la CLI y el panel lo compartan; un valor no válido responde 400 sin lanzar nada. La ruta sigue exenta de `withMinVersion`.
- **Inyección.** El panel no importa `internal/cli`. La ejecución de `--to` llega por `dashboard.Commands.RunUpgradeTo`, que `cmd/axiom` conecta con `app.RunUpgradeReportTo`. Sin ella inyectada, la actualización a una versión falla con `errCommandMissing`.
- **Aviso por `axiom.min_version`.** La lista de proyectos registrados cuya mínima supera una versión pasa a `hub.Manager.ProjectsAboveVersion`, que usan la CLI y el panel. El panel la consulta antes de lanzar (`GET /api/ecosystem/upgrade/min-version?version=vX.Y.Z`) y muestra el mismo texto que `upgrade --to` en una confirmación; no impide seguir. Un registro ilegible se dice, como en la CLI. La salida del trabajo repite el aviso, porque lo escribe la propia orden.
- **Confirmación.** Elegir una versión concreta siempre pide confirmación: dice a qué versión pasa Axiom, que solo cambia Axiom y, tras volver atrás, que `AXIOM_NO_SELF_UPDATE=1` evita que las órdenes propongan actualizar.
- **Copia previa.** La copia previa de `upgrade` sigue guardando la configuración y no el binario: decisión del usuario. Para volver atrás bastan `upgrade --to` o este campo.
- **Tamaños.** `server.go`, `service.go` y `types.go` están en la línea base del trinquete: el manejador de Ecosistema y lo nuevo van a ficheros nuevos y la línea base baja con lo que encoja.

## Alcance autorizado

- T1: `internal/update` (patrón compartido), `internal/hub` (proyectos por encima de una versión), `internal/app` (`RunUpgradeReportTo`, uso del patrón y de la función del hub), `internal/dashboard` (petición, trabajo, consulta de `min_version`, `Commands.RunUpgradeTo`), `cmd/axiom/dashboard_commands.go`, `.size-baseline.txt` y sus pruebas.
- T2: `internal/dashboard/assets` (`index.html`, `js/screens/ecosystem.js`, `js/core/ecosystem.js`) y `internal/dashboard/jstest/ecosystem.test.mjs`.
- T3: `docs/versionado.md` (y la ayuda del panel, si la tiene) y la `## Spec viva` integrada con `axiom archive integrate --odd f2-panel-version`.
- Fuera de alcance: conservar el binario anterior en la copia previa, elegir versión en el aviso de versión nueva, listar las releases publicadas.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go vet` y `go test -run` de los paquetes tocados (`internal/dashboard`, `internal/app`, `internal/hub`, `internal/update`, `cmd/axiom`, `internal/sizeratchet`) y `node --test` de `internal/dashboard/jstest/ecosystem.test.mjs`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 500 líneas.

## Tareas

- [x] T1 · API: `version` opcional en `POST /api/ecosystem/upgrade`, validada con el patrón de `--to`, ejecutada con `Commands.RunUpgradeTo`; consulta `GET /api/ecosystem/upgrade/min-version`; patrón y lista de proyectos compartidos con la CLI; pruebas. Commit `4e22ef455`. Pruebas: `TestEcosystemUpgradeTo*`, `TestEcosystemUpgradeRejectsAVersionThatIsNotStable`, `TestEcosystemUpgradeMinVersion*`, `TestCommandsMissingFailClosed`, `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` (`internal/dashboard`), `TestRunUpgradeReportTo*` y `TestRunUpgradeTo*` (`internal/app`), `TestImportsDirection`, `TestProductionSizesDoNotGrow` (línea base bajada: `server.go` 1292, `service.go` 1897, `types.go` 1021), en verde.
- [x] T2 · UI: campo «Versión» en «Actualizar herramientas», validación en el navegador, confirmación con el aviso de `min_version`; pruebas `node --test`. Pruebas: `upgradeVersionInput` y `upgradeVersionConfirm` en `jstest/ecosystem.test.mjs` (103 en verde en `jstest/`), `TestEcosystemUpgradeUIFollowsTheBackgroundJob` con los marcadores nuevos. El diálogo de confirmación respeta los saltos de línea del mensaje (`white-space: pre-line`).
- [ ] T3 · Documentación de la vuelta atrás desde el panel y `## Spec viva` integrada.

Ruta: T1 a T3 en línea (cambios acotados; sin motivo para delegar un escritor).

## Criterio de terminado

- Con `version: "v3.10.0"`, la actualización de Ecosistema lleva Axiom a esa versión por el camino de `upgrade --to`; con `version` vacía, nada cambia respecto a hoy; con `version: "3.10.0"`, 400 sin lanzar nada.
- Con un proyecto registrado que exige `min_version: 3.11.0`, elegir `v3.10.0` muestra el aviso con su nombre, ruta y mínima antes de confirmar.
- `go vet`, `go test -run` de los paquetes tocados y `node --test` en verde; `scripts/pre-pr-check.sh` en verde.

## Spec viva

(pendiente, T3)
