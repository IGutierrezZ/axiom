# ODD: `install.sh` verifica la firma minisign (install-sh-firma-minisign)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/install-sh-firma-minisign.md`. Espejo Engram: `odd/install-sh-firma-minisign/tasks`.
> Rama: `inc/install-sh-firma-minisign` · worktree `C:\repos\axiom-wt\install-sh-firma-minisign\axiom`.

## Objetivo

Que `scripts/install.sh` solo instale un archivo de release autenticado: firma minisign de `checksums.txt` con las claves fijadas, comentario de confianza de la release y checksum por coincidencia exacta. Es la acción F1-5 de la fase 1 de la auditoría de producción (`docs/audits/2026-11-27-auditoria-produccion-multiequipo.md`, hallazgo M-05).

## Problema y porqué

- `install.sh` no descarga ni verifica `checksums.txt.minisig`: confía en un `checksums.txt` del mismo origen que el archivo.
- Busca el checksum con `grep "${archive_name}"`: sin anclar, el `.` es comodín y no detecta duplicados ni subcadenas (`…tar.gz.extra`).
- `--insecure` instala sin verificar si falta `sha256sum`, si falta la entrada o si falla la descarga de `checksums.txt`.
- El actualizador en Go ya lo hace bien (`internal/update/upgrade/download.go`: `verifyChecksumsSignature`, `expectedChecksumFor`, `releaseTrustedComment`), y `install.ps1` fijó las claves en F1-10.

## Decisiones

- **F1-5, aprobada (2026-12-01).** Si falta `minisign`, `install.sh` falla e indica cómo instalarlo (`brew install minisign`, `apt install minisign`). Es asimétrico con `install.ps1` a propósito: en Linux y macOS `minisign` es un paquete del gestor del sistema, y el instalador es la raíz de confianza.
- **Claves.** `RELEASE_MINISIGN_PUBLIC_KEYS`, una o dos separadas por comas para la rotación, con el mismo valor que `$RELEASE_MINISIGN_PUBLIC_KEYS` de `install.ps1`. Las claves de producción no están en el repositorio fuera de los scripts (el binario las recibe por `ldflags` desde la variable `MINISIGN_PUBLIC_KEYS`), así que la prueba de F1-10 se amplía: exige la gramática canónica en ambos scripts y que coincidan entre sí.
- **Comentario de confianza.** Se exige `repo=IGutierrezZ/axiom;tag=vX.Y.Z`, idéntico a `releaseTrustedComment`. La etiqueta leída de la API debe ser una versión estable exacta, como en `install.ps1`.
- **Checksum.** Coincidencia exacta del segundo campo, exactamente una línea de dos campos y 64 caracteres hexadecimales. Si no hay `sha256sum` ni `shasum`, el script falla.
- **`--insecure` se retira.** El checksum es lo único que une el archivo descargado con el manifiesto firmado: saltarlo cuando falta `sha256sum` anula la firma, así que dejarlo «solo para ese caso» mantendría la misma puerta. `sha256sum` (coreutils) y `shasum` (Perl, de serie en macOS) están en todos los sistemas soportados. La opción ya no se acepta: el script falla con un mensaje que explica que se retiró, en lugar de ignorarla en silencio, para que nadie crea que está instalando sin verificar.

## Alcance autorizado

- `scripts/install.sh`.
- Pruebas en `internal/update/` (`install_script_*_test.go`).
- Documentación: `README.md`, `docs/quickstart.md`, `docs/release-signing.md`, `docs/platforms.md`.
- Spec viva: `axiom-distribution-identity`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/update -run '<pruebas>'` y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex): `minisign` y `curl` se simulan con guiones de bash.

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 450 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · `install.sh` verifica la firma y el checksum exacto:
  - claves fijadas, `require_verification_tools`, `expected_checksum`, `verify_checksums_signature` y `sha256_of`;
  - `install_binary` descarga `checksums.txt` y `checksums.txt.minisig`, verifica la firma y luego el checksum; cualquier fallo detiene la instalación;
  - `get_latest_version` exige una etiqueta estable exacta;
  - `--insecure` se rechaza con un mensaje explícito y desaparece de la ayuda;
  - pruebas con una release falsa: firma correcta (también con la segunda clave), firma de otra clave, comentario de otra etiqueta, checksum ambiguo por subcadena, entrada duplicada, checksum distinto, `--insecure` sin efecto sobre la firma y falta de `minisign`;
  - la prueba de claves de F1-10 compara también las de `install.sh`.

  **Ruta:** inline (un script y su prueba, con el diseño cerrado).
  **Evidencia:**
  - `bash -n scripts/install.sh` limpio; `go vet ./internal/update/` limpio;
  - `go test ./internal/update/ -run 'TestInstallScript|TestInstallPs1|TestWindowsInstallScript'` correcto en Windows (Git Bash y PowerShell 5.1);
  - con `-v`, los 14 subcasos de `TestInstallScriptVerifiesTheReleaseSignature` y `TestInstallScriptMatchesTheChecksumExactly` se ejecutan y pasan, sin saltos, y `TestInstallScriptsPinTheSameReleaseKeys` pasa;
  - los casos «firma de otra clave» y «checksum ambiguo por subcadena» instalarían con el script anterior (sin firma y con `grep` sin anclar), así que fallarían sin el cambio.

  **Nota:** la prueba de claves se trasladó desde `TestWindowsInstallScriptInstallsTheVerifiedReleaseZip` a `TestInstallScriptsPinTheSameReleaseKeys`, que cubre los dos scripts, en lugar de duplicarla.
- [x] T2 · Documentación y spec viva: requisito de `install.sh` en `axiom-distribution-identity`, `minisign` como requisito en Linux y macOS, y `docs/release-signing.md` con las claves fijadas en los dos scripts.

  **Ruta:** inline.
  **Evidencia:**
  - `README.md` y `docs/quickstart.md` citan `minisign` como requisito en Linux y macOS; `docs/release-signing.md` describe la verificación de `install.sh`, corrige la frontera de mantenimiento (la clave pública de producción está fijada en los dos instaladores) y añade a la rotación el paso de actualizar ambos scripts. `docs/platforms.md` no necesitaba cambios.
  - `go test ./internal/update/ -run '^(TestReleaseDocumentationStatesArchiveDownloadCeiling|TestUnsignedWindowsDistributionIsDocumented)$'` correcto.
  - `axiom archive integrate --odd install-sh-firma-minisign --check` compone `axiom-distribution-identity` y asigna `prov:DIS:1 → RF-DIS-12`; la integración real se hace en este mismo commit.

## Spec viva

### Capacidad: axiom-distribution-identity

```openspec
## ADDED Requirements

### Requirement: Instalador de Linux y macOS con firma verificada (RF-DIS-12)

`install.sh` DEBE instalar el archivo de release solo después de verificar la firma minisign de `checksums.txt` con las claves públicas fijadas en el script (una, o dos durante una rotación), que DEBEN coincidir con las de `install.ps1`, y de exigir que el comentario de confianza firmado sea exactamente `repo=IGutierrezZ/axiom;tag=<etiqueta>`, con una etiqueta de versión estable exacta. El checksum del archivo DEBE tomarse de la única línea de `checksums.txt` cuyo segundo campo es exactamente el nombre del archivo, con 64 caracteres hexadecimales. Si falta `minisign`, el script DEBE detenerse antes de descargar e indicar cómo instalarlo. Ninguna opción DEBE permitir instalar sin firma ni checksum.

#### Scenario: Firma de otra clave o de otra release
- **DADO** un `checksums.txt` firmado con una clave que no está fijada en el script, o con el comentario de otra etiqueta
- **CUANDO** se ejecuta `install.sh`
- **ENTONCES** el script termina con error
- **Y** no instala nada

#### Scenario: Entrada que solo coincide por subcadena
- **DADO** un `checksums.txt` cuya única entrada para el archivo es `<archivo>.extra`
- **CUANDO** se ejecuta `install.sh`
- **ENTONCES** el script informa de que hay cero entradas para el archivo y no instala nada

#### Scenario: Equipo sin minisign
- **DADO** un equipo sin `minisign` en el `PATH`
- **CUANDO** se ejecuta `install.sh`
- **ENTONCES** el script se detiene antes de descargar nada
- **Y** muestra `brew install minisign` y `apt install minisign`
```

## Criterios de aceptación

- Con un `checksums.txt` cuya firma no verifica con las claves fijadas, o cuyo comentario es de otra etiqueta, no se instala nada.
- Una entrada que solo coincide por subcadena no se toma como checksum del archivo.
- Ninguna opción permite instalar sin firma ni checksum.
- Sin `minisign` el script falla antes de descargar y muestra cómo instalarlo.

## Progreso

- 2026-12-02: worktree creado desde `origin/main` (`9c0ebc24f`).
- 2026-12-02: T1 en `4746f7a29`.
- 2026-12-02: T2 con la integración de la spec viva en `2727805cc`.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr install-sh-firma-minisign -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:DIS:1
    definitive: RF-DIS-12
    capability: axiom-distribution-identity
    requirement: Instalador de Linux y macOS con firma verificada (RF-DIS-12)
```
