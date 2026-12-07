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

## Rebase sobre `main` (`b3d6d1c2d`, 2026-12-07)

- Entraron #438 (`f2-spec-sin-index`) y #439 (`f2-panel-sin-cli`). #439 corta la dependencia transitiva del panel con `internal/cli`: el informe de la actualización pasa a `upgradereport.Report` y las órdenes de `internal/app` llegan por `Commands`. `Commands.RunUpgradeTo` y `app.RunUpgradeReportTo` devuelven ahora `upgradereport.Report`, y el panel ya no importa `internal/app`.
- El commit de formato de la prueba (`7b697c669`) quedó vacío al rebasar (el formato va en `73a0b3e1f`) y se descartó. `chore: relanzar la integración continua` es un commit vacío: la CI de `pull_request` no se disparó durante un retraso general de GitHub Actions.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go vet` y `go test -run` de los paquetes tocados (`internal/dashboard`, `internal/app`, `internal/hub`, `internal/update`, `cmd/axiom`, `internal/sizeratchet`) y `node --test` de `internal/dashboard/jstest/ecosystem.test.mjs`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 500 líneas.

## Tareas

- [x] T1 · API: `version` opcional en `POST /api/ecosystem/upgrade`, validada con el patrón de `--to`, ejecutada con `Commands.RunUpgradeTo`; consulta `GET /api/ecosystem/upgrade/min-version`; patrón y lista de proyectos compartidos con la CLI; pruebas. Commit `73a0b3e1f`. Pruebas: `TestEcosystemUpgradeTo*`, `TestEcosystemUpgradeRejectsAVersionThatIsNotStable`, `TestEcosystemUpgradeMinVersion*`, `TestCommandsMissingFailClosed`, `TestEveryDashboardRouteIsClassifiedForTheSecretsCanary` (`internal/dashboard`), `TestRunUpgradeReportTo*` y `TestRunUpgradeTo*` (`internal/app`), `TestImportsDirection`, `TestProductionSizesDoNotGrow` (línea base bajada: `server.go` 1292, `service.go` 1897, `types.go` 1021), en verde.
- [x] T2 · UI: campo «Versión» en «Actualizar herramientas», validación en el navegador, confirmación con el aviso de `min_version`; pruebas `node --test`. Commit `da9d30f3f`. Pruebas: `upgradeVersionInput` y `upgradeVersionConfirm` en `jstest/ecosystem.test.mjs` (103 en verde en `jstest/`), `TestEcosystemUpgradeUIFollowsTheBackgroundJob` con los marcadores nuevos. El diálogo de confirmación respeta los saltos de línea del mensaje (`white-space: pre-line`).
- [x] T3 · Documentación de la vuelta atrás desde el panel (`docs/versionado.md`, «Volver a la versión anterior»: campo «Versión» del panel y copia previa sin binario; `docs/usage.md`; `docs/redesign/README.md`) y `## Spec viva` integrada, en el commit que cierra la feature (`36361240a`). La ayuda del panel es el texto bajo el campo, que remite a `axiom upgrade --to`.

Ruta: T1 a T3 en línea (cambios acotados; sin motivo para delegar un escritor).

## Criterio de terminado

- Con `version: "v3.10.0"`, la actualización de Ecosistema lleva Axiom a esa versión por el camino de `upgrade --to`; con `version` vacía, nada cambia respecto a hoy; con `version: "3.10.0"`, 400 sin lanzar nada.
- Con un proyecto registrado que exige `min_version: 3.11.0`, elegir `v3.10.0` muestra el aviso con su nombre, ruta y mínima antes de confirmar.
- `go vet`, `go test -run` de los paquetes tocados y `node --test` en verde; `scripts/pre-pr-check.sh` en verde.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Actualizar Axiom a una Versión Concreta desde Ecosistema (RF-WEB-59)

La tarjeta «Actualizar herramientas» de Ecosistema DEBE ofrecer, junto al canal, un campo «Versión» opcional. Vacío, la actualización DEBE seguir siendo a la última versión del canal elegido. Con una versión, `POST /api/ecosystem/upgrade` DEBE recibirla en `version` y llevar Axiom a esa release, también cuando es anterior a la instalada, con la misma orden que `axiom upgrade --to` (RF-UPD-15): solo Axiom, en el canal estable, con la misma verificación de firma, comentario de confianza y checksum, en el trabajo de actualización en segundo plano y con la cadena `upgrade` ➔ `sync` de siempre. La versión DEBE ser una etiqueta estable exacta (`vX.Y.Z`); cualquier otro valor DEBE rechazarse con `400` y el código `invalid_version` sin lanzar ningún trabajo, y el navegador DEBE rechazarlo antes de enviarlo. La ruta DEBE seguir exenta de la negativa por `axiom.min_version`. Antes de lanzar, el panel DEBE consultar `GET /api/ecosystem/upgrade/min-version?version=vX.Y.Z` y pedir confirmación con el mismo aviso que `axiom upgrade --to`: cada proyecto registrado cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre, su ruta y la mínima que exige, o que el registro de proyectos no se pudo leer. El aviso NO DEBE impedir seguir.

#### Scenario: Volver a una versión anterior desde el panel
- **DADO** un Axiom `v3.11.0` instalado y la release `v3.10.0` publicada y firmada
- **CUANDO** se escribe `v3.10.0` en «Versión», se pulsa «Actualizar» y se confirma
- **ENTONCES** el panel envía `POST /api/ecosystem/upgrade` con `version: "v3.10.0"`
- **Y** el trabajo en segundo plano ejecuta la orden de `axiom upgrade --to v3.10.0` y después la sincronización

#### Scenario: Sin versión, nada cambia
- **DADO** el campo «Versión» vacío
- **CUANDO** se pulsa «Actualizar» con el canal Estable
- **ENTONCES** la petición no lleva `version` y se actualiza a la última versión del canal, sin pedir confirmación

#### Scenario: Versión que no es estable exacta
- **DADO** `3.10.0` o `v3.10.0-rc.1` como versión
- **CUANDO** llega a `POST /api/ecosystem/upgrade`
- **ENTONCES** la respuesta es `400` con el código `invalid_version` y el formato `vX.Y.Z`
- **Y** no se lanza ningún trabajo

#### Scenario: Proyecto que exige una versión mayor
- **DADO** un proyecto registrado cuyo `axiom.yaml` declara `axiom.min_version: 3.11.0`
- **CUANDO** se pide `v3.10.0` en «Versión»
- **ENTONCES** la confirmación nombra ese proyecto, su ruta y la mínima `3.11.0`
- **Y** al confirmar la vuelta atrás continúa
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-59
    capability: local-web-dashboard
    requirement: Actualizar Axiom a una Versión Concreta desde Ecosistema (RF-WEB-59)
```
