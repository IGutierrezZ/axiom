# ODD: huella SHA-256 de los ejecutables en cada release (huella-ejecutable)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/huella-ejecutable.md`. Espejo Engram: `odd/huella-ejecutable/tasks`.
> Rama: `inc/huella-ejecutable` · worktree `C:\repos\axiom-wt\huella-ejecutable\axiom`.

## Objetivo

Cada release publica, además de la huella de los archivos comprimidos, el SHA-256 de los seis ejecutables que van dentro, autenticado con la firma minisign que ya existe y comprobado contra el ejecutable extraído.

## Problema y porqué

Sistemas autoriza el ejecutable en Cortex XDR por su SHA-256 y lo despliega con Endpoint Central. `checksums.txt` solo lleva la huella del `zip` y del `tar.gz`; Cortex ve la de `axiom.exe`, que hoy hay que calcular a mano.

## Decisiones

- **Fichero aparte, `executable-checksums.txt`.** Una línea por ejecutable con el formato de `sha256sum`: `<sha256>  axiom_<versión>_<so>_<arquitectura>/axiom[.exe]`. La ruta es la que deja `Expand-Archive` con sus opciones por defecto, distingue las dos arquitecturas (dentro de los dos `zip` el fichero se llama igual) y permite `sha256sum --check`. Lleva los seis destinos: cuesta lo mismo que los dos de Windows.
- **Autenticado por `checksums.txt`.** El fichero entra en el manifiesto con `checksum.extra_files`, así que lo cubren la firma minisign y la atestación de procedencia, sin una segunda firma ni otra clave.
- **Los clientes instalados no cambian.** `expectedChecksumFor` (`internal/update/upgrade/download.go`), `expected_checksum` (`install.sh`) y `Get-ExpectedChecksum` (`install.ps1`) buscan la línea cuyo segundo campo es exactamente el nombre del archivo e ignoran las demás. Una línea más, con otro nombre, no les afecta. Es lo mismo que ya ocurre con los SBOM.
- **La huella se calcula al compilar.** Un hook `post` de cada destino ejecuta `scripts/release-executable-checksum.sh` sobre el binario de `dist/`, el mismo fichero que GoReleaser archiva después. Los destinos se compilan en paralelo: cada hook añade una sola línea con una única escritura en modo `append`. El orden de las líneas no es fijo y nada depende de él.
- **Descartado: publicar los ejecutables sueltos** (`formats: [binary]`), que también daría su huella en `checksums.txt`. Duplica los activos y abre una segunda vía de descarga que nadie ha pedido.
- **Dos comprobaciones.** Antes de publicar, `internal/releasepolicy` recalcula las huellas del snapshot. Después, `verify-release-assets.sh` extrae cada ejecutable del archivo publicado y lo compara.

## Alcance autorizado

- `.goreleaser.yaml`, `scripts/release-executable-checksum.sh` (nuevo), `scripts/verify-release-assets.sh`, `internal/releasepolicy/`, las pruebas de release de `internal/update/`, `.size-baseline.txt`, documentación y spec viva `axiom-distribution-identity`.
- Fuera: `internal/autoskill`, `internal/channel`, código de producción de `internal/update`, `internal/components/engram`, `scripts/install.ps1` y `scripts/install.sh` (otras sesiones); la mudanza a GitLab; publicar una release.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales. En este equipo el EDR impide ejecutar binarios de Go: en local solo `go vet`, `gofmt -l`, `scripts/deadcode-ratchet.sh` y los scripts de shell; las pruebas las pasa la CI.

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 500 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Generar y publicar `executable-checksums.txt` dentro del manifiesto firmado, con la política de distribución y sus pruebas.

  **Ruta:** inline. **Commit:** `8f88bbf17`.
  **Evidencia:** en el código de GoReleaser v2.15.2, el hook `post` recibe la ruta del binario que se archiva después, y `checksum.extra_files` y `release.extra_files` se resuelven tras compilar. El script, lanzado seis veces en paralelo en Git Bash, deja seis líneas que `sha256sum --check --strict` acepta; con un binario inexistente falla sin escribir. `policy.go` baja de 847 a 744 líneas (el plan canónico pasa a `goreleaser_plan.go`) y sale de `.size-baseline.txt`.
- [x] T2 · `verify-release-assets.sh` compara cada huella con el ejecutable extraído, con sus pruebas.

  **Ruta:** inline. **Commit:** `3f8fe3a0f`.
  **Evidencia:** con archivos reales y el `gh` y el `minisign` simulados de la prueba, en Git Bash: el caso correcto y las líneas en otro orden terminan con «autenticados 7 archivos, 6 SBOM y 6 ejecutables»; una huella de otros bytes, una ausente, una repetida y una mal formada fallan. `expected_checksum` y `Get-ExpectedChecksum` de la etiqueta v4.1.0 devuelven la huella correcta del archivo con el `checksums.txt` nuevo, y `expectedChecksumFor` no ha cambiado desde esa etiqueta.
- [x] T3 · Guía para administradores (`Get-FileHash`) y `docs/release-signing.md`.

  **Ruta:** inline. **Commit:** `05685ff77`.
  **Evidencia:** los pasos 3 y 4 de `docs/autorizar-ejecutable.md`, ejecutados en Windows PowerShell sobre los activos simulados, devuelven `True` y la huella esperada. La descarga y `minisign` (pasos 1 y 2) no se han ejecutado: no hay ninguna release con el fichero.
- [x] T4 · Spec viva e integración con `axiom archive integrate --odd huella-ejecutable`.

  **Ruta:** inline. **Commit:** `7fc58b107`.
  **Evidencia:** la integración asigna RF-DIS-15 y modifica RF-DIS-11, sin rechazos.

## Spec viva

### Capacidad: axiom-distribution-identity

```openspec
## ADDED Requirements

### Requirement: Huella de los ejecutables sin comprimir en cada release (RF-DIS-15)

Cada release estable DEBE publicar `executable-checksums.txt` con una línea por cada uno de los seis ejecutables, en el formato `<sha256>  axiom_<versión>_<so>_<arquitectura>/<ejecutable>`, donde `<ejecutable>` es `axiom.exe` en Windows y `axiom` en los demás destinos. La huella DEBE ser la del ejecutable que va dentro del archivo publicado, byte a byte. El fichero DEBE figurar en `checksums.txt`, de modo que lo cubran la firma minisign y la atestación de procedencia; `checksums.txt` DEBE conservar una sola entrada por archivo y NO DEBE contener las huellas de los ejecutables. La política de distribución DEBE recalcular las huellas sobre el snapshot antes de publicar y rechazar una línea ausente, sobrante, repetida o que no coincida. La verificación posterior DEBE extraer cada ejecutable de su archivo publicado y fallar si su huella no coincide. La documentación DEBE explicar a un administrador dónde está la huella y cómo comprobarla con `Get-FileHash`.

#### Scenario: Un administrador autoriza axiom.exe por su huella
- **DADO** una release `vX.Y.Z` y el `zip` de Windows amd64 descomprimido
- **CUANDO** el administrador ejecuta `Get-FileHash` sobre `axiom.exe`
- **ENTONCES** el resultado es el SHA-256 de la línea `axiom_X.Y.Z_windows_amd64/axiom.exe` de `executable-checksums.txt`
- **Y** la huella de `executable-checksums.txt` figura en el `checksums.txt` firmado

#### Scenario: La huella publicada no es la del ejecutable
- **DADO** una release en la que una línea de `executable-checksums.txt` no coincide con el ejecutable de su archivo
- **CUANDO** el job `verify` ejecuta `scripts/verify-release-assets.sh`
- **ENTONCES** la verificación falla

#### Scenario: El binario cambia después de calcular su huella
- **DADO** un snapshot en el que un ejecutable se modifica después de anotar su huella
- **CUANDO** se ejecuta la política de distribución
- **ENTONCES** la política falla antes de publicar

#### Scenario: Un cliente instalado se actualiza
- **DADO** un Axiom v4.1.0 y una release con `executable-checksums.txt` en `checksums.txt`
- **CUANDO** se ejecuta `axiom upgrade` o un instalador anterior
- **ENTONCES** encuentra exactamente una entrada para su archivo y la usa como hasta ahora

## MODIFIED Requirements

### Requirement: Distribución de Windows sin firma Authenticode bajo el manifiesto firmado (RF-DIS-11)

Cada release estable DEBE publicar `axiom_<versión>_windows_amd64.zip` y `axiom_<versión>_windows_arm64.zip`, con `axiom.exe` dentro, junto a los archivos de Linux y macOS y en el mismo `checksums.txt` firmado con minisign. El ejecutable no lleva firma Authenticode. La política de distribución DEBE exigir exactamente los seis destinos y el formato `zip` en Windows, y NO DEBE admitir Scoop. Un workflow manual de solo lectura DEBE poder generar los `zip` de Windows de cualquier revisión como artefacto, sin firmar ni publicar una release. `install.ps1` DEBE exigir `minisign.exe` antes de descargar nada, verificar la firma de `checksums.txt` con las claves fijadas en el script y comprobar el SHA-256 del `zip`.
(Previously: la verificación remota exigía exactamente los seis archivos de plataforma, sus SBOM, el de procedencia y el manifiesto firmado; ahora exige también `executable-checksums.txt`.)

#### Scenario: La release incluye Windows bajo el mismo manifiesto
- **DADO** una versión etiquetada `vX.Y.Z`
- **CUANDO** el pipeline de release publica los activos
- **ENTONCES** los dos `zip` de Windows aparecen en la release y en `checksums.txt`
- **Y** la verificación remota exige exactamente seis archivos de plataforma, sus seis SBOM, el de procedencia, `executable-checksums.txt` y el manifiesto firmado

#### Scenario: Instalación sin minisign
- **DADO** un equipo Windows sin `minisign.exe` en el `PATH`
- **CUANDO** se ejecuta `install.ps1`
- **ENTONCES** el instalador se detiene antes de descargar nada
- **Y** explica cómo instalar minisign y que no se ha instalado nada
```

## Criterios de aceptación

- La release lleva `executable-checksums.txt` con seis líneas, y `checksums.txt` lleva su huella.
- La política falla si falta una línea, sobra, se repite o no coincide con el binario del snapshot.
- La verificación posterior falla si una huella no coincide con el ejecutable extraído.
- `checksums.txt` conserva una sola entrada por archivo.
- La guía permite a un administrador localizar y comprobar la huella con PowerShell.

## Comprobación con GoReleaser real

El workflow manual de solo lectura `windows-artifact.yml` se ejecutó sobre esta rama (run 51117131857, en verde). GoReleaser v2.15.2 lanzó el hook en los seis destinos y la política de distribución confirmó que las seis huellas son las de los binarios del snapshot. No firma ni publica, así que no cubre la subida ni el job `verify`.

## Pendiente de una release real

- Que GoReleaser suba `executable-checksums.txt` y que el job `verify` termine en verde sobre los activos publicados.
- Que la atestación de procedencia cubra los 14 ficheros de `checksums.txt`.
- Que Cortex XDR calcule para `axiom.exe` la misma huella que se publica.

## Cierre

Las cuatro tareas están hechas en la PR #560, que se fusiona con los checks obligatorios en verde y merge commit. Publicar una release lo decide la persona; en la primera se comprueba lo pendiente, con la lista de `docs/release-signing.md`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:DIS:1
    definitive: RF-DIS-15
    capability: axiom-distribution-identity
    requirement: Huella de los ejecutables sin comprimir en cada release (RF-DIS-15)
```
