# Especificación Viva: Identidad de Distribución de Axiom

> **Dominio:** `axiom-distribution-identity`  
> **Versión Canónica:** 1.0.0  
> **Estado:** Vigente  
> **Idioma:** Español (Castellano peninsular)

---

## 1. Capacidad: `axiom-distribution-identity`

Contrato de nombre publicado por clase de superficie: instalador y tap, compuertas de release, workflows de CI, shim de `crosslane`, namespace de protocolo en `contracts/**`, ruta de módulo Go y nombres de servicio de telemetría de despliegue (este último retirado: RF-DIS-06). Distingue interoperabilidad (lo que lee una máquina, no renombrable sin romper consumidores) de identidad (lo que lee un humano, renombrable).

### Requirement: Taxonomía de interoperabilidad vs. identidad (RF-DIS-01)

El sistema DEBE clasificar cada superficie de nombre publicado en exactamente una de dos categorías: interoperabilidad (contrato de cable consumido por otro software, cuyo renombrado rompe a consumidores) o identidad (superficie leída por una persona, renombrable sin romper ningún contrato). El namespace de protocolo bajo `contracts/**` y los marcadores de contenido gestionado que un componente Go analiza de forma literal DEBEN clasificarse como interoperabilidad. El instalador, el tap de Homebrew, las compuertas de release, el nombre de binario citado en la documentación y los nombres de servicio de despliegue DEBEN clasificarse como identidad.
(Previously: el escenario usaba el esquema `contracts/review-integration/v2/schemas/status.schema.json`, que se retira con RDD (C-01-e); se sustituye por el esquema de consentimiento de `contracts/sdd-integration`, que permanece.)

#### Scenario: El namespace de contracts/** se clasifica como interoperabilidad
- **DADO** el fichero `contracts/sdd-integration/v1/schemas/consent.schema.json` con `"$id": "urn:axiom:contracts:sdd-integration:v1:consent"`
- **CUANDO** se clasifica esa superficie
- **ENTONCES** se clasifica como interoperabilidad
- **Y** ninguna tanda de identidad la modifica
(Previously: el escenario citaba el `$id` `https://gentle-ai.dev/contracts/sdd-integration/v1/schemas/consent.schema.json`, retirado al pasar el contrato de consentimiento a la identidad `axiom`.)

### Requirement: Publicación y compuertas de release bajo identidad propia (RF-DIS-02)

Las compuertas de release (`scripts/verify-release-assets.sh`, `scripts/release-preflight.sh`) y la configuración de GoReleaser DEBEN apuntar a la identidad de distribución de Axiom (`IGutierrezZ/axiom`). Los artefactos de release publicados llevan el prefijo `axiom_{{ .Version }}_*`.
(Previously: la lista de compuertas incluía `scripts/promote-stable-preflight.sh`, retirado con el workflow de promoción de RC.)

#### Scenario: Los activos publicados usan la identidad de Axiom
- **DADO** una versión taggeada del proyecto
- **CUANDO** el pipeline de release construye y publica los activos
- **ENTONCES** los binarios y paquetes se publican bajo el repositorio de Axiom con el nombre `axiom_*`
- **Y** el manifiesto de procedencia y los checksums firmados atestiguan el repositorio `IGutierrezZ/axiom`

### Requirement: Ruta de módulo Go migrada a /v4 (RF-DIS-03)

La ruta de módulo Go DEBE llevar el sufijo de la versión mayor de las etiquetas publicadas: con las etiquetas `v4.x.y`, `github.com/IGutierrezZ/axiom/v4`. La migración desde la ruta `/v3` DEBE ser una única reescritura mecánica aplicada a todos los ficheros que citan la ruta anterior: `go.mod`, los imports, la ruta que declara el actualizador (`GoImportPath` y `GoModulePath`), los `ldflags` de `.goreleaser.yaml`, la ruta de `go install` y los patrones `GOPRIVATE`, `GONOPROXY` y `GONOSUMDB` de los instaladores, y la orden manual que muestra el panel. Los documentos históricos (cambios archivados y documentos ODD de otros cambios) NO DEBEN reescribirse.
(Previously: la ruta migraba de `github.com/gentleman-programming/gentle-ai/v2` a la ruta `/v3` de Axiom.)

#### Scenario: Migración mecánica completa de la ruta de módulo
- **DADO** el módulo declarado con la ruta `/v3` en `go.mod`
- **CUANDO** se ejecuta la migración
- **ENTONCES** `go.mod` y todo fichero vivo que citaba la ruta `/v3` pasan a citar `/v4`
- **Y** `go build ./...` compila en verde tras la migración

#### Scenario: go install resuelve la versión mayor vigente
- **DADO** la etiqueta `v4.0.0` publicada sobre un `go.mod` que declara `github.com/IGutierrezZ/axiom/v4`
- **CUANDO** se ejecuta `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest`
- **ENTONCES** Go instala `v4.0.0`
- **Y** `axiom --version` informa de `v4.0.0`

### Requirement: Namespace de protocolo en contracts/** sin cambios (RF-DIS-04)
El sistema NO DEBE modificar el namespace de protocolo bajo `contracts/**` fuera de un cambio de contrato deliberado: los valores `$id` (el del consentimiento es `urn:axiom:contracts:sdd-integration:v1:consent`), los prefijos de contrato (`axiom.sdd-integration/v1`, `axiom.sdd-integration.consent/v1` y equivalentes) y los esquemas asociados DEBEN permanecer byte a byte idénticos a la versión publicada con la identidad `axiom`, cuyo digest fija `internal/consentenvelope/consent_contract_test.go`. Ningún nombre `gentle-ai` DEBE aparecer en un `$id` ni en un prefijo de contrato.

#### Scenario: contracts/** permanece sin cambios
- **DADO** el estado de `contracts/**/*.schema.json`
- **CUANDO** se auditan los esquemas
- **ENTONCES** cada fichero bajo `contracts/**` coincide con el digest fijado en la prueba del contrato
- **Y** ningún `$id` ni prefijo de contrato contiene `gentle-ai`
- **Y** los agentes y demás consumidores continúan interoperando con el formato publicado
(Previously: el `$id` y los prefijos de ejemplo eran los del namespace `gentle-ai` y el escenario exigía identidad byte a byte sin referencia al digest del contrato.)

### Requirement: Binario gentle-ai retirado y shim de crosslane conservado (RF-DIS-05)

El sistema NO DEBE compilar ni publicar el binario `gentle-ai`: el paquete `cmd/gentle-ai` y el build `gentle-ai-deprecated` de `.goreleaser.yaml` se retiraron por decisión de producto (ODD `seguimientos-restos-upstream`). El shim ejecutable `gentle-ai` de `scripts/crosslane` ya no existe en el repositorio.

#### Scenario: El release publica solo el binario canónico
- **DADO** la configuración de release `.goreleaser.yaml`
- **CUANDO** se resuelven sus builds
- **ENTONCES** el único build es el que compila `./cmd/axiom` como `axiom`
- **Y** ningún build, archivo ni compuerta de release referencia `cmd/gentle-ai` ni un binario `gentle-ai`
(Previously: el requisito obligaba a conservar el shim `gentle-ai` de `scripts/crosslane/battery.go` y `host.go`; esos ficheros ya no existen y ningún artefacto del producto usa el nombre `gentle-ai`.)

### Requirement: Nombres de servicio de telemetría de despliegue (RF-DIS-06) — RETIRADO

> **Retirado:** la telemetría y su despliegue se eliminaron por decisión de producto (ODD `retirada-telemetria-y-restos-upstream`). `deploy/telemetry/` ya no existe y Axiom no envía telemetría. Se conserva el identificador RF-DIS-06 y el texto original solo por trazabilidad; el requisito no vincula.

Los nombres de servicio de despliegue de telemetría (`deploy/telemetry/axiom-telemetry.service`, `deploy/telemetry/axiom-telemetry-backup.service` y paneles de Grafana asociados) DEBEN resolverse hacia la identidad de distribución de Axiom.

#### Scenario: Los nombres de servicio de telemetría se renombran
- **DADO** las definiciones bajo `deploy/telemetry/`
- **CUANDO** se despliega el servicio
- **ENTONCES** los ficheros de unidad y paneles de Grafana citan la identidad de Axiom

---

### Requirement: Raíz de respaldos resuelta exclusivamente a través de internal/backup (RF-DIS-07)

Todo escritor de producción que cree o localice el directorio raíz de respaldos DEBE resolverlo invocando la función de resolución canónica exportada de `internal/backup` (`backup.BackupRootFor(homeDir)`), y NO DEBE construir esa ruta mediante un literal `filepath.Join` propio. Los respaldos que sobrevivan bajo `~/.gentle-ai/backups` DEBEN moverse una sola vez, en el arranque, a la raíz de respaldos de Axiom sin pisar los existentes y reescribiendo `root_dir` y `snapshot_path` de su manifiesto; `ListBackups` NO DEBE leer ninguna segunda raíz.

#### Scenario: Un escritor de producción resuelve la raíz a través del paquete
- **DADO** cualquier componente de backup, sync, run, upgrade o uninstall
- **CUANDO** necesita el directorio raíz de respaldos
- **ENTONCES** lo obtiene invocando la función de resolución canónica de `internal/backup`
(Previously: los respaldos de `~/.gentle-ai/backups` seguían siendo legibles por `ListBackups` sin migración obligatoria.)

### Requirement: Guarda ejecutable contra rutas literales de raíz de respaldos (RF-DIS-08)

El sistema DEBE mantener una prueba automatizada que analice los ficheros de producción de `internal/` y que falle si alguno construye la raíz de respaldos mediante literales directos en lugar de invocar la función de resolución canónica de `internal/backup`.

#### Scenario: La guarda pasa cuando todos los escritores usan la función canónica
- **DADO** que todos los escritores de producción vigilados resuelven la raíz a través de `internal/backup`
- **CUANDO** se ejecuta `go test ./cmd/axiom/...`
- **ENTONCES** la guarda `TestUserStateRootsResolveThroughOwningPackage` pasa sin señalar ningún literal
### Requirement: La Release No Publica el Bundle `review-provider-contract` (RF-DIS-09)

La configuración de GoReleaser, el workflow `release.yml`, el script `scripts/verify-release-assets.sh` y la política de `internal/releasepolicy` NO DEBEN producir, esperar ni verificar el artefacto `gentle-ai-review-provider-contract-<semver>.tar.gz`, ni generar el directorio `.goreleaser-provider-contract`, ni exigir la variable `PROVIDER_CONTRACT_SEMVER`. Los directorios `contracts/review-integration` y `contracts/review-provider-contract` NO DEBEN existir; `contracts/sdd-integration` permanece byte a byte idéntico. Una release sin ese artefacto DEBE superar las compuertas de verificación de assets.
(Previously: la prohibición alcanzaba también a `promote-stable-rc.yml` y `scripts/promote-stable-preflight.sh`, retirados, y al verbo «promover».)

#### Scenario: Los assets esperados no incluyen el bundle

- **DADO** el conjunto de assets que `verify-release-assets.sh` y `internal/releasepolicy` esperan para una versión
- **CUANDO** se compara con los artefactos que declara `.goreleaser.yaml`
- **ENTONCES** ninguno de los dos contiene `review-provider-contract` ni `PROVIDER_CONTRACT_SEMVER`
- **Y** ambos listan los mismos artefactos

#### Scenario: Una release sin el bundle supera las compuertas

- **DADO** una release simulada que contiene todos los artefactos `axiom_*` y ningún `gentle-ai-review-provider-contract-*`
- **CUANDO** se ejecutan la verificación de assets y los tests de `internal/update` y `internal/releasepolicy`
- **ENTONCES** la verificación termina sin error

#### Scenario: Los contratos de revisión no existen y el de SDD permanece

- **DADO** el árbol del repositorio tras la retirada
- **CUANDO** se listan los subdirectorios de `contracts/`
- **ENTONCES** solo existe `sdd-integration`
- **Y** sus ficheros son idénticos a los de antes de la retirada

### Requirement: Procedencia, firma y CI de release con identidad axiom (RF-DIS-10)

El archivo de procedencia de release DEBE llamarse `axiom-release-provenance-v1.tar.gz` y sus esquemas DEBEN ser `axiom.release-provenance/v1` y `axiom.release-provenance/local-build`. Las claves de firma del runner DEBEN llamarse `axiom-release.key` y `axiom-release.pub`, el ejecutable de CI en Windows `axiom.exe` y las imágenes de los e2e `axiom-e2e-*`. `.goreleaser.yaml`, `internal/releasepolicy`, `internal/releaseprovenance` y los scripts de verificación NO DEBEN esperar ni producir ningún nombre `gentle-ai`. Las releases estables DEBEN publicarse solo desde `release.yml`, al subir una tag `vX.Y.Z` sobre `main`; la verificación de assets NO DEBE aceptar la firma de ningún otro workflow.
(Previously: incluía los scripts de promoción y exigía que `scripts/promote-stable-preflight.sh` consultara la release estable en el repositorio propio; el workflow de promoción de RC se retiró sin haberse usado.)

#### Scenario: La procedencia y la firma usan la identidad axiom
- **DADO** una release simulada con los artefactos `axiom_*`
- **CUANDO** se ejecutan la verificación de assets y las pruebas de `internal/releasepolicy` e `internal/releaseprovenance`
- **ENTONCES** esperan `axiom-release-provenance-v1.tar.gz` con el esquema `axiom.release-provenance/v1`
- **Y** ningún fichero de política ni script de release contiene un nombre de artefacto `gentle-ai`

#### Scenario: Solo release.yml firma releases estables
- **DADO** una release cuya atestación nombra un workflow distinto de `IGutierrezZ/axiom/.github/workflows/release.yml`
- **CUANDO** `verify-release-assets.sh` comprueba la identidad del firmante
- **ENTONCES** la verificación falla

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

### Requirement: SBOM y atestación de procedencia de cada release (RF-DIS-13)

Cada release estable DEBE publicar un SBOM SPDX JSON por archivo de plataforma, llamado `<archivo>.sbom.json` y generado por GoReleaser con el syft que fija `scripts/install-syft.sh` (versión y SHA-256 del tarball). El archivo de procedencia NO DEBE llevar SBOM. Los SBOM DEBEN figurar en `checksums.txt`, bajo la firma minisign. El job que publica DEBE atestiguar con `actions/attest-build-provenance` cada fichero de `checksums.txt`, y es el único job con `id-token: write` y `attestations: write`. La verificación posterior DEBE exigir con `gh attestation verify` que cada archivo y cada SBOM tenga una atestación del mismo flujo y la misma referencia que la ejecuta, generada en un runner de GitHub. La política de distribución DEBE rechazar un SBOM de más, de menos, repetido, que no corresponda a un archivo de plataforma o generado por otra configuración.

#### Scenario: La release publica un SBOM por archivo
- **DADO** una versión etiquetada `vX.Y.Z`
- **CUANDO** el pipeline de release publica los activos
- **ENTONCES** cada uno de los seis archivos de plataforma tiene su `<archivo>.sbom.json` en la release y en `checksums.txt`
- **Y** el archivo de procedencia no tiene SBOM

#### Scenario: Un fichero sin atestación detiene la verificación
- **DADO** una release publicada en la que un SBOM no tiene atestación del flujo que la publicó
- **CUANDO** el job `verify` ejecuta `scripts/verify-release-assets.sh`
- **ENTONCES** la verificación falla y nombra ese fichero

#### Scenario: La atestación es de otro flujo o de otra etiqueta
- **DADO** un verificador que se ejecuta desde `release.yml` con una referencia distinta de `refs/tags/vX.Y.Z`, o desde un flujo que no publica releases
- **CUANDO** se ejecuta `scripts/verify-release-assets.sh`
- **ENTONCES** falla antes de verificar ninguna atestación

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

