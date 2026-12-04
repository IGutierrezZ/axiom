# ODD: Vuelta a una versión anterior del binario (f2-version-anterior)

## Objetivo

Dar una forma soportada y verificada de instalar una versión concreta de Axiom, también anterior a la instalada:

1. `axiom upgrade --to vX.Y.Z`, que solo baja de versión cuando se pide de forma explícita.
2. Versión explícita en los instaladores: `-Version` (o `AXIOM_VERSION`) en `install.ps1` y `AXIOM_VERSION` en `install.sh`, para el caso en que el binario nuevo no arranca y `upgrade` no sirve para salir.

Las tres vías aplican la misma verificación que hoy (firma minisign de `checksums.txt` con las claves fijadas, comentario de confianza `repo=IGutierrezZ/axiom;tag=<etiqueta>` y SHA-256 del archivo) y el mismo patrón de etiqueta estable exacta (`vX.Y.Z`, sin sufijos).

## Problema y porqué

- `parseUpgradeArgs` (`internal/app/upgrade_args.go:34-69`) solo admite `--dry-run`, `-n` y `--no-backup`; la comprobación (`internal/update/check.go`) siempre compara con la última release y `compareVersions` da por «al día» cualquier versión inferior, así que `upgrade` nunca baja.
- Los instaladores solo instalan la última (`scripts/install.ps1:164-176,271`, `scripts/install.sh:343-374,443`).
- La copia previa de `upgrade` (`internal/update/upgrade/executor.go:40-60`) guarda configuración, no el binario. Volver atrás era descargar y verificar minisign a mano.
- `axiom.min_version` (`internal/workspace/minversion.go`) es un mínimo, no una versión fijada: no cubre esto.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño F2-14 aprobado por el usuario el 2026-12-03: «ambos»).
- **Formato de la versión.** Las tres vías exigen exactamente `vX.Y.Z` (sin ceros a la izquierda ni sufijos), el mismo patrón que ya aplican los instaladores a la etiqueta de la última release. Cualquier otro valor se rechaza antes de descargar nada.
- **`upgrade --to`.** Acepta `--to vX.Y.Z` y `--to=vX.Y.Z`. Solo actúa sobre Axiom: combinarlo con nombres de herramientas se rechaza. La comprobación usa esa etiqueta en lugar de consultar la última release (sin red, como `PinnedVersion`) y fija el canal estable; si la versión pedida difiere de la instalada, en cualquier sentido, hay actualización; si coincide, «al día». Todo lo de después (descarga, firma, checksum, sustitución y reinicio) es el camino de siempre. Un binario `dev` sigue omitiéndose, como hoy.
- **Aviso por `axiom.min_version`.** Antes de ejecutar, `--to` recorre los proyectos registrados en el hub y, por cada uno cuyo `axiom.yaml` exige una versión mínima mayor que la pedida, avisa con su nombre, ruta y mínima. No lo impide (decisión del usuario). Un hub o un `axiom.yaml` ilegible no bloquea: se omite.
- **Instaladores.** La versión explícita solo vale para el binario publicado (verificado con minisign): con el canal beta o con `go install` se rechaza. Con versión explícita no se consulta la API de GitHub; una etiqueta inexistente falla al descargar `checksums.txt`.
- **Mensajes.** Los mensajes nuevos, en castellano (`AGENTS.md`, regla de mensajes del producto), aunque el resto de `upgrade` y de los instaladores siga en inglés. `install.ps1` debe ser ASCII (`TestWindowsInstallScriptIsASCIIOnly`): sus mensajes nuevos van en castellano sin tildes.
- **Autoactualización tras volver atrás.** `upgrade` no pasa por la autoactualización (`isExplicitUpdateFlow`), pero las demás órdenes proponen actualizar a la última (con confirmación y enfriamiento de 6 h). Tras una vuelta atrás, `upgrade --to` recuerda `AXIOM_NO_SELF_UPDATE=1`, y la documentación lo explica.
- **Ayuda.** La línea de `upgrade` en la ayuda global (`cmd/axiom/main.go` y `internal/app/help.go`) menciona `--to`.

## Revalidación contra `main` (`b4271e6ab`, 2026-12-04)

- `parseUpgradeArgs` en `upgrade_args.go:34-69` (el diseño decía `:34-64`); `install.ps1:164,271` y `install.sh:360-368` cuadran (la extracción de la etiqueta está en `:360`, el patrón en `:366-368`).
- `executor.go:40-60` sigue guardando solo configuración.
- Rebasada sobre `origin/main` (`6cad90a11`, con `f2-ci` y su trinquete de tamaño, en verde). `f2-dependencias` (PR 5) aún no está en `main`; esta PR no toca `internal/update/upgrade` (la verificación ya consume `UpdateResult.LatestVersion`), así que no hay conflicto previsible con el traslado del canal.
- Hallazgo: `docs/manual-de-inicio.md` documenta `axiom upgrade --channel beta`, que `parseUpgradeArgs` rechaza, y `go install …/axiom/cmd/axiom@main` sin `/v3`. Se corrige en T4 al documentar `--to` en esa misma sección.

## Alcance autorizado

- T1: `internal/app/upgrade_args.go`, `internal/app/upgrade_report.go`, `internal/app/app.go` (costura), `internal/app/help.go`, `cmd/axiom/main.go` (ayuda), `internal/update/check.go`, `internal/app/upgrade_min_version.go` (aviso de `min_version`), y sus pruebas.
- T2: `scripts/install.ps1` y sus pruebas en `internal/update`.
- T3: `scripts/install.sh` y sus pruebas en `internal/update`.
- T4: `docs/versionado.md`, `docs/usage.md`, `docs/manual-de-inicio.md`, `docs/quickstart.md`, `docs/platforms.md`, `docs/release-signing.md`, `README.md` si procede, y la `## Spec viva` integrada con `axiom archive integrate --odd f2-version-anterior`.
- Fuera de alcance: conservar el binario anterior en la copia de `upgrade`, versión fijada por proyecto u organización, el panel (sigue actualizando a la última).

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go vet` y `go test -run` de los paquetes tocados (`internal/app`, `internal/update`); la batería completa, en la CI de la PR. Los instaladores se prueban con dobles (curl, minisign e `Invoke-WebRequest` falsos): nunca contra releases reales.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 700 líneas.

## Tareas

- [x] T1 · `axiom upgrade --to vX.Y.Z`: análisis del argumento, comprobación con la versión pedida (también inferior) y aviso de los proyectos registrados cuya `min_version` queda por encima; pruebas de `parseUpgradeArgs` (válida, inválida, con `--dry-run`, con filtro), de la selección de la release pedida y del aviso. Commit `42d39e71a`. Pruebas: `TestParseUpgradeArgs*`, `TestRunUpgradeTo*` (`internal/app`), `TestCheckSingleToolSelfTarget*` (`internal/update`), en verde.
- [x] T2 · `install.ps1 -Version` (y `AXIOM_VERSION`): patrón estable exacto, sin consulta a la API, misma verificación; rechazo con beta o `go install`; pruebas en PowerShell con dobles. Commit `bcd30d805`. Prueba: `TestInstallPs1InstallsTheRequestedVersion` (carga el script entero desde un `.ps1` temporal: no cabe en `-EncodedCommand`), en verde junto con las demás de `install.ps1`.
- [x] T3 · `install.sh` con `AXIOM_VERSION`: mismas reglas; pruebas con el curl y el minisign falsos. Commit `30f30f35b`. Prueba: `TestInstallScriptInstallsTheRequestedVersion`, en verde junto con las demás de `install.sh`.
- [x] T4 · Documentación de la vuelta atrás (`docs/versionado.md`, sección «Volver a la versión anterior»; `docs/usage.md`, `docs/manual-de-inicio.md`, `docs/quickstart.md`, `docs/platforms.md`, `README.md`) y `## Spec viva` integrada (`prov:UPD:1` → `RF-UPD-15`, `prov:DIS:1` → `RF-DIS-14`), en el commit que cierra la feature. Commit `82c416acc`.

La verificación de lo descargado no cambia: `upgrade --to` entrega a la ejecución de siempre un `UpdateResult` con la versión pedida, y `Download` ya valida la identidad de la release, la firma con su comentario de confianza y el checksum para cualquier versión (`TestDownloadVerifiesSignatureBeforeArchiveAndPreservesInstalledBinary` y `TestVerifyChecksumsSignatureFailsClosed`).

Ruta: T1 a T4 en línea (cambios acotados y ya mapeados por un explorador de solo lectura; sin motivo para delegar un escritor).

## Criterio de terminado

- `axiom upgrade --to v3.10.0` sobre un `v3.11.0` instala la `v3.10.0` verificada; `--to 3.10.0`, `--to v3.10`, `--to v3.10.0-rc.1` y `--to` sin valor se rechazan sin red.
- Con un proyecto registrado que exige `min_version: 3.11.0`, `--to v3.10.0` avisa con su nombre y ruta y sigue.
- `install.ps1 -Version v1.2.3` y `AXIOM_VERSION=v1.2.3 install.sh` descargan esa etiqueta sin consultar la API y la verifican igual; un valor no estable se rechaza antes de descargar.
- `go vet` y `go test -run` de los paquetes tocados en verde; `scripts/pre-pr-check.sh` en verde.

## Spec viva

### Capacidad: axiom-updater-resilience

```openspec
## ADDED Requirements

### Requirement: Vuelta a una versión concreta con `axiom upgrade --to` (RF-UPD-15)

`axiom upgrade --to vX.Y.Z` DEBE instalar esa release de Axiom, también cuando es anterior a la instalada, con la misma verificación que una actualización estable: firma minisign de `checksums.txt` con las claves incrustadas, comentario de confianza `repo=<owner>/<repo>;tag=vX.Y.Z` y SHA-256 del archivo. El valor DEBE ser una etiqueta estable exacta (`v` seguida de tres números sin ceros a la izquierda ni sufijos); cualquier otro valor, o `--to` sin valor o combinado con nombres de herramientas, DEBE rechazarse antes de consultar la red. Sin `--to`, `axiom upgrade` NO DEBE bajar nunca de versión. Si la versión pedida es la instalada, no se sustituye nada. Antes de sustituir el binario, `--to` DEBE avisar, sin impedirlo, de cada proyecto registrado en el hub cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre, su ruta y la mínima que exige.

#### Scenario: Volver a la versión anterior
- **DADO** un Axiom `v3.11.0` instalado y la release `v3.10.0` publicada y firmada
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0`
- **ENTONCES** se descarga y verifica el archivo de `v3.10.0`
- **Y** el binario instalado pasa a ser el de `v3.10.0`

#### Scenario: Etiqueta que no es estable exacta
- **DADO** cualquier Axiom instalado
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0-rc.1` o `axiom upgrade --to 3.10.0`
- **ENTONCES** la orden falla nombrando el valor y el formato `vX.Y.Z`
- **Y** no consulta la red ni cambia nada

#### Scenario: Proyecto que exige una versión mayor
- **DADO** un proyecto registrado cuyo `axiom.yaml` declara `axiom.min_version: 3.11.0`
- **CUANDO** se ejecuta `axiom upgrade --to v3.10.0`
- **ENTONCES** la salida avisa de que ese proyecto, con su nombre y su ruta, exige Axiom ≥ 3.11.0
- **Y** la vuelta atrás continúa
```

### Capacidad: axiom-distribution-identity

```openspec
## ADDED Requirements

### Requirement: Instaladores con versión explícita (RF-DIS-14)

`install.ps1` (parámetro `-Version`, o la variable `AXIOM_VERSION`) e `install.sh` (variable `AXIOM_VERSION`) DEBEN instalar la release indicada en lugar de la última, con la misma verificación de firma minisign, comentario de confianza y checksum que la instalación de la última. El valor DEBE ser una etiqueta estable exacta (`vX.Y.Z`); cualquier otro valor DEBE rechazarse antes de descargar nada. Con versión explícita, los instaladores NO DEBEN consultar la última release en la API de GitHub. La versión explícita solo DEBE aceptarse con el binario publicado: con el canal beta o con `go install` el instalador DEBE detenerse sin instalar nada.

#### Scenario: Instalar una versión anterior en Linux
- **DADO** la release `v1.2.3` publicada y firmada
- **CUANDO** se ejecuta `install.sh` con `AXIOM_VERSION=v1.2.3`
- **ENTONCES** el script descarga los ficheros de `v1.2.3` sin consultar la última release
- **Y** instala el binario solo después de verificar la firma y el checksum

#### Scenario: Versión que no es estable exacta
- **DADO** `AXIOM_VERSION=1.2.3` o `-Version v1.2.3-rc.1`
- **CUANDO** se ejecuta el instalador
- **ENTONCES** se detiene sin descargar nada y nombra el formato `vX.Y.Z`

#### Scenario: Versión explícita con el canal beta
- **DADO** una versión explícita y el canal beta
- **CUANDO** se ejecuta el instalador
- **ENTONCES** se detiene sin instalar nada
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:UPD:1
    definitive: RF-UPD-15
    capability: axiom-updater-resilience
    requirement: Vuelta a una versión concreta con `axiom upgrade --to` (RF-UPD-15)
  - provisional: prov:DIS:1
    definitive: RF-DIS-14
    capability: axiom-distribution-identity
    requirement: Instaladores con versión explícita (RF-DIS-14)
```
