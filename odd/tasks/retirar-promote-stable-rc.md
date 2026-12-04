# ODD: Retirar el workflow de promoción de RC a estable (retirar-promote-stable-rc)

## Objetivo

Retirar `promote-stable-rc.yml` y todo lo que existe solo para él, y dejar la spec viva `axiom-distribution-identity` describiendo la única vía de publicación que queda: una tag `vX.Y.Z` sobre `main` que dispara `release.yml`.

## Problema y porqué

- El workflow promueve a estable una *release candidate* ya publicada, pero ningún workflow publica RC: `release.yml` ignora las tags `v*-*` y GoReleaser no tiene configuración de prerelease. Nunca se ha ejecutado y no hay ninguna prerelease en el repositorio.
- Para devolver al entorno `release` a su estado necesita `RELEASE_ENVIRONMENT_POLICY_TOKEN`, un token con permiso de administración sobre los entornos que no existe y que sería un secreto muy potente sin ningún uso.
- Mantiene vivas cuatro alertas de CodeQL (`actions/cache-poisoning/poisonable-step`) y fija acciones en el plan de release que bloquean las subidas.

## Decisiones

- **Carril.** ODD, elegido por el usuario (lane `ask`). Los MODIFIED de la spec viva son consecuencia mecánica de la retirada.
- **Corrección arrastrada.** RF-DIS-11 seguía diciendo que `install.ps1` instala sin minisign con un aviso; desde la #416 se detiene antes de descargar. Se corrige en el mismo delta porque es la misma capacidad y quedó desfasada por un cambio anterior.
- **Históricos.** No se tocan `docs/plan`, `docs/releases`, `openspec/changes/archive` ni los `odd/tasks/` cerrados.

## Alcance autorizado

- Borrar `.github/workflows/promote-stable-rc.yml` y `scripts/promote-stable-preflight.sh`.
- Quitar de `scripts/verify-release-assets.sh` la identidad de firmante del workflow retirado.
- Quitar sus pruebas y menciones en `internal/update` (`release_security_test.go`, `codeowners_test.go`, `workflow_cache_test.go`).
- Actualizar `docs/release-signing.md` y el comentario de `.github/dependabot.yml`.
- Spec viva `axiom-distribution-identity`: MODIFIED de RF-DIS-02, RF-DIS-09, RF-DIS-10 y RF-DIS-11, integrados con `axiom archive integrate --odd retirar-promote-stable-rc`.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones con `go vet` y `go test` de `internal/update` y `internal/releasepolicy`, sin la batería completa.

## Entrega

`single-pr`: una PR con un commit por tarea.

## Tareas

- [x] T1 · Retirar el workflow, su script de preflight, la identidad de firmante en `verify-release-assets.sh`, sus pruebas y las menciones en docs y `dependabot.yml`. Commit `4b22403e2`.
- [x] T2 · `## Spec viva` integrada con `axiom archive integrate --odd retirar-promote-stable-rc`, en el commit que cierra la feature.

Ruta: T1 y T2, en línea (cambio mecánico y acotado).

## Criterio de terminado

- `git grep -i -E "promote-stable|StablePromotion|RELEASE_ENVIRONMENT_POLICY"` sin resultados fuera de los históricos y de este documento.
- `go vet` y `go test` de `internal/update` e `internal/releasepolicy` en verde; la batería completa, en la CI de la PR.
- `scripts/pre-pr-check.sh` en verde.

## Progreso

- T1 hecha (`4b22403e2`): `go vet` y `go test ./internal/update/` y `./internal/releasepolicy/` en verde. El caso nuevo «retired promotion workflow fails closed» está en `TestReleaseAssetVerifierPreservesReadOnlyRotationVerification`, que se salta en Windows: lo ejecuta la CI de Linux.
- T2 hecha: `axiom archive integrate --odd retirar-promote-stable-rc` compuso `openspec/specs/axiom-distribution-identity/spec.md` y regeneró `openspec/INDEX.md`; `git grep` de `promote-stable` solo deja las notas `Previously` de la spec y los históricos.
- PR #424 abierta. Siguiente paso: sus checks obligatorios y la fusión.

## Spec viva

### Capacidad: axiom-distribution-identity

```openspec
## MODIFIED Requirements

### Requirement: Publicación y compuertas de release bajo identidad propia (RF-DIS-02)

Las compuertas de release (`scripts/verify-release-assets.sh`, `scripts/release-preflight.sh`) y la configuración de GoReleaser DEBEN apuntar a la identidad de distribución de Axiom (`IGutierrezZ/axiom`). Los artefactos de release publicados llevan el prefijo `axiom_{{ .Version }}_*`.
(Previously: la lista de compuertas incluía `scripts/promote-stable-preflight.sh`, retirado con el workflow de promoción de RC.)

#### Scenario: Los activos publicados usan la identidad de Axiom
- **DADO** una versión taggeada del proyecto
- **CUANDO** el pipeline de release construye y publica los activos
- **ENTONCES** los binarios y paquetes se publican bajo el repositorio de Axiom con el nombre `axiom_*`
- **Y** el manifiesto de procedencia y los checksums firmados atestiguan el repositorio `IGutierrezZ/axiom`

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
(Previously: si no encontraba `minisign.exe`, `install.ps1` instalaba tras comprobar solo el checksum, con un aviso; desde la #416 se detiene.)

#### Scenario: La release incluye Windows bajo el mismo manifiesto
- **DADO** una versión etiquetada `vX.Y.Z`
- **CUANDO** el pipeline de release publica los activos
- **ENTONCES** los dos `zip` de Windows aparecen en la release y en `checksums.txt`
- **Y** la verificación remota exige exactamente seis archivos de plataforma, sus seis SBOM, el de procedencia y el manifiesto firmado

#### Scenario: Instalación sin minisign
- **DADO** un equipo Windows sin `minisign.exe` en el `PATH`
- **CUANDO** se ejecuta `install.ps1`
- **ENTONCES** el instalador se detiene antes de descargar nada
- **Y** explica cómo instalar minisign y que no se ha instalado nada
```
