# ODD: gobierno del proyecto, SBOM y atestación (gobierno-sbom-atestacion)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/gobierno-sbom-atestacion.md`. Espejo Engram: `odd/gobierno-sbom-atestacion/tasks`.
> Rama: `inc/gobierno-sbom-atestacion` · worktree `C:\repos\axiom-wt\gobierno-sbom-atestacion\axiom`.

## Objetivo

Aplicar la parte del repositorio de la acción F1-9 de la fase 1 de la auditoría de producción (hallazgo B-06): canal privado para vulnerabilidades, guía de contribución, propietarios de las rutas críticas, aviso de atribución, SBOM y atestación de procedencia en cada release, y retirada del secreto `HOMEBREW_TAP_TOKEN`, que ya no usa nada.

## Problema y porqué

- No existen `SECURITY.md`, `CONTRIBUTING.md`, `.github/CODEOWNERS` ni `NOTICE`.
- `LICENSE` es MIT con «Copyright (c) 2025 Gentleman Programming» y `CONTRIBUTORS.md` solo lista al proyecto original: no hay atribución explícita ni línea propia para las modificaciones del fork.
- Las releases no llevan SBOM ni una procedencia verificable con herramientas estándar: la procedencia es propia (`internal/releaseprovenancecmd`).
- `HOMEBREW_TAP_TOKEN` es un resto de upstream en `release.yml` y `promote-stable-rc.yml`: el bloque `brews:` se retiró y nada lo lee.

## Decisiones

- **F1-9, aprobada (2026-12-01): toda la parte del repositorio.** Quedan como decisiones del usuario, sin fecha y fuera de esta tarea: un segundo mantenedor, la organización de GitHub o un espejo, y la revisión legal de licencia y marca.
- **`CODEOWNERS` sin revisión obligatoria.** Hay un solo mantenedor: exigir la revisión de propietarios en el ruleset bloquearía sus propias PR. El fichero documenta la propiedad y queda listo para cuando haya un segundo mantenedor.
- **`NOTICE` y copyright propio.** La línea de las modificaciones se atribuye a «los contribuidores de Axiom», sin decidir la titularidad, que depende de la revisión legal pendiente. `LICENSE` y `TRADEMARKS.md` no se tocan.
- **SBOM.** GoReleaser (`sboms:`) genera un SPDX JSON por archivo de plataforma (`ids: [default]`), con nombre `<archivo>.sbom.json`; el archivo de procedencia no lleva SBOM porque solo contiene un manifiesto. Los argumentos de syft se fijan sin `--enrich all` para que el SBOM no dependa de consultas de red. Comprobado en el código de GoReleaser v2.15.2: los SBOM son artefactos `SBOM`, sin `goos` ni `goarch`, y entran en `checksums.txt`, así que quedan cubiertos por la firma minisign.
- **syft.** Lo instala `scripts/install-syft.sh`, que fija la versión (v1.57.1) y el SHA-256 del tarball oficial. Se prefiere a `anchore/sbom-action/download-syft` para no ejecutar código Node de terceros en el job que tiene escritura en las releases. Se instala en todos los jobs que ejecutan GoReleaser: el *snapshot* también genera los SBOM y la política los valida.
- **Atestación.** `actions/attest-build-provenance` v4.2.2, fijada por SHA, con `subject-checksums: dist/checksums.txt` justo después de GoReleaser. `id-token: write` y `attestations: write` solo en el job `release` de los dos flujos que publican; el token sigue llegando por la entrada por defecto de la acción, no por variables de entorno. El job `verify` gana `attestations: read` y `verify-release-assets.sh` comprueba con `gh attestation verify` cada archivo y cada SBOM, ligados al flujo, la etiqueta y la ausencia de *runners* propios.
- **`promote-stable-rc.yml`.** Publica con la misma configuración, así que recibe los mismos cambios. Al tocar su lista de activos esperados se añade también el archivo de procedencia, que faltaba: con la lista anterior, la recuperación `verify-existing` habría fallado siempre ante una release real.

## Alcance autorizado

- Nuevos: `SECURITY.md`, `CONTRIBUTING.md`, `NOTICE`, `.github/CODEOWNERS`, `scripts/install-syft.sh`.
- `CONTRIBUTORS.md`, `.goreleaser.yaml`, `.github/workflows/release.yml`, `promote-stable-rc.yml` y `windows-artifact.yml`.
- `internal/releasepolicy/`, `scripts/verify-release-assets.sh` y las pruebas de `internal/update/` que fijan la release.
- `docs/release-signing.md` y spec viva `axiom-distribution-identity`.
- Fuera: `LICENSE`, `TRADEMARKS.md`, `scripts/install.sh` (F1-5), publicar una release.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./internal/releasepolicy/ ./internal/update/ -run '<pruebas>' -count=1` y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex): las pruebas que ejecutan `go run ./internal/releasepolicycmd` o bash con `gh` simulado solo corren en la CI.

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 700 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Documentos de gobierno: `SECURITY.md` (GitHub Security Advisories, plazos orientativos, última estable con soporte), `CONTRIBUTING.md` (resumen de `AGENTS.md` y del ciclo de PR), `NOTICE` (atribución MIT y línea propia) y `CONTRIBUTORS.md` (mantenedor de Axiom y proyecto original).

  **Ruta:** inline (documentación).
  **Evidencia:** relectura estructural; los enlaces internos (`AGENTS.md`, `docs/testing/windows-tests.md`, `docs/release-signing.md`, `scripts/axiom-worktree.sh`) existen; primera mención de las marcas con ™ según `TRADEMARKS.md`.
  **Pendiente del usuario:** el aviso privado de vulnerabilidades está desactivado en el repositorio (`gh api repos/IGutierrezZ/axiom/private-vulnerability-reporting` → `{"enabled":false}`). Sin activarlo en *Settings → Code security → Private vulnerability reporting*, el enlace de `SECURITY.md` no admite avisos de terceros. Es un ajuste de la cuenta y no se toca desde aquí.
- [x] T2 · `.github/CODEOWNERS` para `internal/update/`, `internal/releasepolicy/`, `.github/workflows/`, `scripts/install*`, `.goreleaser.yaml` e `internal/components/permissions/`, con una prueba que comprueba que cada ruta crítica existe y tiene propietario.

  **Ruta:** inline. Se añaden también `releasepolicycmd`, `releaseprovenancecmd`, `scripts/*release*`, el propio `CODEOWNERS` y `SECURITY.md`.
  **Evidencia:** `go test ./internal/update/ -run TestCodeowners -count=1 -v` pasa (`TestCodeownersCoverCriticalPaths` y `TestCodeownersMatcher`). Con la regla de `/internal/releasepolicy/` comentada, la prueba falla con «critical path internal/releasepolicy/policy.go has no code owner».
- [x] T3 · Retirar `HOMEBREW_TAP_TOKEN` de `release.yml`, `promote-stable-rc.yml`, el YAML canónico de `releasepolicy`, su prueba y `docs/release-signing.md`.

  **Ruta:** inline.
  **Evidencia:**
  - `git grep HOMEBREW_TAP_TOKEN` fuera del archivo histórico solo encuentra la instrucción de no crearlo (`docs/release-signing.md`) y las dos pruebas que lo prohíben;
  - nueva `TestRepositoryReleaseWorkflowMatchesTheCanonicalPlan`: compara `release.yml` con el YAML canónico en proceso (hasta ahora solo lo hacía la CI con `go run`). Pasa, y con el `release.yml` anterior falla;
  - `go test ./internal/update/ ./internal/releasepolicy/ -run 'TestReleaseWorkflowUsesFailClosed|TestStablePromotion|TestRepository|TestValidateArtifacts' -count=1` pasa.
- [x] T4 · SBOM y atestación: `sboms:` en `.goreleaser.yaml`, `scripts/install-syft.sh`, los tres flujos, `releasepolicy` (YAML canónico y recuento de artefactos con los SBOM ligados a cada archivo), `verify-release-assets.sh` con `gh attestation verify`, sus pruebas y `docs/release-signing.md`.

  **Ruta:** inline (el diseño estaba cerrado y la lectura preparaba la escritura).
  **Evidencia:**
  - `go test ./internal/update/ ./internal/releasepolicy/ -run '<familia de release, CODEOWNERS y verificador>' -count=1 -v`: pasan las pruebas en proceso, incluida la nueva `TestValidateArtifactsRequiresOneSBOMPerPlatformArchive` (8 desviaciones rechazadas: SBOM ausente, repetido, del archivo de procedencia, sin archivo, de otro formato, fuera de `dist/`, de otra configuración y ligado a una plataforma);
  - `TestRepositoryGoReleaserConfigMatchesTheCanonicalPlan` y `TestRepositoryReleaseWorkflowMatchesTheCanonicalPlan` pasan con los ficheros del repositorio;
  - `verify-release-assets.sh` con el `gh` y el `minisign` simulados de su prueba, en Git Bash (con envoltorios locales para el CRLF de `jq` y el `*` de `sha256sum` de Cygwin): `release.yml` y `promote-stable-rc.yml` terminan con «authenticated 7 archives and 6 SBOMs» tras 13 `attestation verify`; otra etiqueta, otro flujo y un SBOM sin atestación fallan con su mensaje;
  - `go vet` de los dos paquetes limpio; `bash -n` de los scripts limpio.

  **Solo en la CI:** `TestReleaseAssetVerifierPreservesReadOnlyRotationVerification` (Linux) y la familia `TestReleaseDistributionPolicy*` (`go run`), con cuatro mutaciones nuevas: SBOM de otra herramienta, SBOM ausente, atestación retirada y OIDC a nivel de flujo.
  **Límite conocido:** `promote-stable-rc.yml` instala syft desde el código promovido, así que una RC anterior a este cambio ya no se puede promover (tampoco tendría SBOM que la verificación exige). La recuperación `verify-existing` de una release publicada por `release.yml` tampoco pasaría la atestación, que exige el flujo que verifica.
- [x] T5 · Spec viva (`axiom-distribution-identity`) e integración con `axiom archive integrate --odd`.

  **Ruta:** inline.
  **Evidencia:** `axiom archive integrate --odd gobierno-sbom-atestacion --check` compone la capacidad sin rechazos; la integración real asigna `RF-DIS-13` y modifica `RF-DIS-11` (el escenario de la verificación remota incluye los SBOM). `go test ./internal/idmigration/ -run "TestCubreLines|TestRepositoryLegacyIDResidues"` pasa.

## Spec viva

### Capacidad: axiom-distribution-identity

```openspec
## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Distribución de Windows sin firma Authenticode bajo el manifiesto firmado (RF-DIS-11)

Cada release estable DEBE publicar `axiom_<versión>_windows_amd64.zip` y `axiom_<versión>_windows_arm64.zip`, con `axiom.exe` dentro, junto a los archivos de Linux y macOS y en el mismo `checksums.txt` firmado con minisign. El ejecutable no lleva firma Authenticode. La política de distribución DEBE exigir exactamente los seis destinos y el formato `zip` en Windows, y NO DEBE admitir Scoop. Un workflow manual de solo lectura DEBE poder generar los `zip` de Windows de cualquier revisión como artefacto, sin firmar ni publicar una release. `install.ps1` DEBE comprobar el SHA-256 del `zip`. Si encuentra `minisign.exe`, DEBE verificar además la firma con las claves fijadas en el script; si no lo encuentra, DEBE avisar de forma visible de que solo se comprobó el checksum.
(Previously: la verificación remota exigía exactamente los seis archivos de plataforma, el de procedencia y el manifiesto firmado; ahora exige también sus seis SBOM.)

#### Scenario: La release incluye Windows bajo el mismo manifiesto
- **DADO** una versión etiquetada `vX.Y.Z`
- **CUANDO** el pipeline de release publica los activos
- **ENTONCES** los dos `zip` de Windows aparecen en la release y en `checksums.txt`
- **Y** la verificación remota exige exactamente seis archivos de plataforma, sus seis SBOM, el de procedencia y el manifiesto firmado

#### Scenario: Instalación sin minisign
- **DADO** un equipo Windows sin `minisign.exe` en el `PATH`
- **CUANDO** se ejecuta `install.ps1`
- **ENTONCES** el binario se instala solo si su SHA-256 coincide con `checksums.txt`
- **Y** el instalador avisa de que la firma no se verificó
```

## Criterios de aceptación

- Las pruebas de `releasepolicy` aceptan el plan con 6 SBOM y rechazan uno de más, uno de menos, uno sin archivo y uno del archivo de procedencia.
- `verify-release-assets.sh` exige los SBOM en la release y en el manifiesto firmado, y falla si una atestación no verifica.
- La prueba de `CODEOWNERS` pasa y falla si una ruta crítica pierde propietario.
- `HOMEBREW_TAP_TOKEN` no aparece en flujos, política ni documentación vigente.
- `scripts/pre-pr-check.sh` termina limpio.

## Cómo verificarlo en la primera release (sin publicar ahora)

La primera release estable tras la fusión es la prueba real; la decide el usuario. Comprobaciones:

1. El job `preflight` pasa «Verify release distribution policy» con los 6 SBOM en `dist/artifacts.json`.
2. El job `release` muestra en el resumen la atestación de los 13 sujetos de `checksums.txt`.
3. El job `verify` termina con `remote release verification: authenticated 7 archives and 6 SBOMs` tras verificar las atestaciones.
4. En local: `gh attestation verify axiom_X.Y.Z_linux_amd64.tar.gz --repo IGutierrezZ/axiom --signer-workflow IGutierrezZ/axiom/.github/workflows/release.yml --source-ref refs/tags/vX.Y.Z` (detalle en `docs/release-signing.md`).

## Progreso

- 2026-12-02: worktree creado desde `origin/main` (`0d674e7df`).
- 2026-12-02: T1 en `453314482`, T2 en `745827bee`, T3 en `eabfee89f`, T4 en `45a259243`; T5 con la integración de la spec viva en el commit que cierra la feature.
- 2026-12-02: PR #409; fusión de `origin/main` en `dc7876e45` (sin reescribir historia). La CI detectó que la guarda de firma prohíbe `{{ .ArtifactName }}` en `.goreleaser.yaml`: corregido en `311f6840b` con el nombre por defecto de los SBOM.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr gobierno-sbom-atestacion -Lane odd`, CI, fusión con merge commit y `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:DIS:1
    definitive: RF-DIS-13
    capability: axiom-distribution-identity
    requirement: SBOM y atestación de procedencia de cada release (RF-DIS-13)
```
