# ODD: Binario de Windows publicado sin firma Authenticode (windows-binario-sin-firmar)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/windows-binario-sin-firmar.md`. Espejo Engram: `odd/windows-binario-sin-firmar/tasks`.
> Rama: `inc/windows-binario-sin-firmar` · worktree `C:\repos\axiom-wt\windows-binario-sin-firmar\axiom`.

## Objetivo

Publicar Axiom para Windows (`amd64` y `arm64`) como binario precompilado, idéntico para todos y uno por versión, para que en Windows se instale y actualice sin Go. Es la acción F1-10 de la fase 1 de la auditoría de producción (`docs/audits/2026-11-27-auditoria-produccion-multiequipo.md`, hallazgo B-01).

## Problema y porqué

- `.goreleaser.yaml` solo publica `linux` y `darwin`, en `tar.gz`.
- `scripts/install.ps1` exige `go install`.
- La autoactualización de Windows compila con Go (`strategy.go`, `windows_self_install.go`). El resultado es un `.exe` distinto en cada puesto, sin firmar, que el EDR Cortex borra.
- La decisión D1 (`docs/audits/2026-11-03-vision-producto.md`) retenía Windows hasta tener firma Authenticode de confianza pública.

Un binario publicado tiene una sola huella por versión, que Ciberseguridad puede analizar y permitir en Cortex.

## Decisiones

- **F1-10, opción A (2026-12-01).** Binario publicado sin firma Authenticode. Se revierte D1. La firma pública queda como mejora posterior, no como requisito.
- **Qué se publica.** Un `zip` por destino de Windows, con su línea en el mismo `checksums.txt` firmado con minisign.
- **Antes de publicar.** Un workflow manual de la CI genera los `zip` de Windows como artefacto, sin publicar una release, para que Ciberseguridad los analice con Cortex.
- **Actualizador.** En Windows, el canal estable pasa a `InstallBinary`: descarga el `zip`, verifica la firma minisign del manifiesto y el checksum, y sustituye el `.exe` en uso con `swapSelfBinary`. La beta (`go install …@main`) no cambia. Quien instaló con `go install` migra al binario en su siguiente actualización estable.
- **`install.ps1` (2026-12-01).** Si encuentra `minisign.exe`, verifica la firma. Si no, instala comprobando solo el checksum y muestra un aviso visible. Es asimétrico con `install.sh` a propósito: PowerShell no puede verificar minisign de forma nativa, y las actualizaciones siguientes sí verifican la firma desde el binario.
- **Coste nuevo.** Cada versión es una huella nueva que puede requerir una excepción en Cortex.

## Alcance autorizado

- Release: `.goreleaser.yaml`, `.github/workflows/` (un workflow nuevo para el artefacto de Windows y las listas de activos de la promoción), `internal/releasepolicy/`, `scripts/verify-release-assets.sh`, `scripts/promote-stable-preflight.sh`.
- Actualizador: `internal/update/` e `internal/update/upgrade/`; un paquete compartido para extraer el binario de un `zip`, que también usa `internal/components/engram/`.
- Instalador: `scripts/install.ps1`.
- Documentación: `README.md`, `docs/release-signing.md`, `docs/platforms.md`, `docs/quickstart.md`, la decisión D1 y la spec viva (`axiom-updater-resilience`, `axiom-distribution-identity`).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, y no hay configuración de sesión: se hacen comprobaciones funcionales. Ejecutor: `go test` localizado (`-run`) en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite entera la pasa la CI. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 1200 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

Orden ajustado respecto al encargo: cada commit debe dejar las pruebas en verde, así que la política de release y `verify-release-assets.sh` van con la configuración de GoReleaser (T1), y `WindowsDistributionHoldMessage` se retira con el actualizador (T2), que es donde dejan de ser ciertos sus mensajes.

- [x] T1 · Release de Windows:
  - `windows/amd64` y `windows/arm64` en `zip` en `.goreleaser.yaml` (`format_overrides` con `formats: [zip]`, sintaxis de GoReleaser v2.6+);
  - `internal/releasepolicy/policy.go` con 6 destinos, el YAML canónico nuevo, el binario `axiom.exe` y el `zip` de Windows;
  - el manifiesto de procedencia (`internal/releaseprovenance`) atestigua también los dos `zip`;
  - `scripts/verify-release-assets.sh` y las listas de la promoción (`promote-stable-rc.yml`, `promote-stable-preflight.sh`) con los `zip`;
  - pruebas de política adaptadas, y una prueba nueva en proceso en `internal/releasepolicy`;
  - workflow manual `.github/workflows/windows-artifact.yml`: compila el snapshot con las claves de confianza de la release, pasa la política y sube los `zip` de Windows como artefacto de la ejecución, con sus SHA-256 en el resumen. Sin escritura, sin secretos y sin release.

  **Ruta:** inline (cambios mecánicos sobre una política ya entendida).
  **Evidencia:**
  - `go vet` limpio en `./internal/releasepolicy`, `./internal/update` y `./internal/releaseprovenance`;
  - `go test` correcto en `./internal/releasepolicy` y `./internal/releaseprovenance`, en `./internal/update` con `-run 'Release|Promote|Stable|Provenance|Signing|TestOfficialRelease|TestWindowsArtifact|TestWindowsInstall'`, y en `./internal/assets` y `./cmd/axiom` con `-run` sobre los workflows.

  **Pendiente:** las pruebas de política que ejecutan `go run ./internal/releasepolicycmd` se saltan en local (no se compilan binarios por Cortex) y las cubre la CI. Por eso se añadió `windows_targets_test.go`, que comprueba en proceso el YAML del repositorio y la matriz de 6 destinos.
  **Hallazgos:**
  - Los metadatos de Windows salen del código de GoReleaser v2.15.2: el binario se llama `axiom.exe` (`Extra.Binary` sigue siendo `axiom`), el `zip` lista `axiom.exe` en `Binaries`, y los destinos son `windows_amd64_v1` y `windows_arm64_v8.0`.
  - El hook de procedencia rechaza una ejecución manual sobre una rama. El workflow le retira la identidad de GitHub Actions para que escriba el manifiesto local, que declara que no hay procedencia de release.
  - `promote-stable-rc.yml` ya omitía el archivo de procedencia en su lista, a diferencia de `promote-stable-preflight.sh`. Se deja como estaba, porque está fuera de alcance.
  **Commit:** `18d2be9c9`.
- [x] T2 · Actualizador:
  - `selfUpgradeMethod(tool, profile, beta)` devuelve `InstallBinary` para el canal estable en todos los sistemas, Windows incluido. La beta de Windows sigue en `go install …@main`, o en compilación desde el código si `go install` no resuelve;
  - `upgradeMethod(r, profile)` aplica esa regla de canal donde se conoce el resultado: `runStrategy`, `executeOne`, `ExecuteWithOptions` y la comprobación previa del destino de Go, que ahora solo afecta a la beta de Windows;
  - `Download` acepta Windows para Axiom: el `zip` (`resolveArchiveName`) pasa la misma autenticación minisign y el mismo checksum, se extrae `axiom.exe` y el `.exe` en uso se sustituye con `swapSelfBinary`. Una instalación hecha con `go install` se migra en su propia carpeta. El resto de herramientas conserva su aviso manual en Windows;
  - extractor compartido `internal/binarchive.ExtractZipBinary`: exige exactamente un fichero regular con ese nombre, limita el tamaño y no deja nada si falla. Engram lo usa; se retiran `extractZipBinary`, `byteReaderAt` y el `downloadAndExtractZip` sin llamantes (también de `.deadcode-baseline.txt`);
  - retirados `WindowsDistributionHoldMessage` y `selfWindowsSourceInstallHint`. La pista de Windows pasa a ser `axiom upgrade (downloads pre-built binary)`.

  **Ruta:** el código, inline. La adaptación de las pruebas de enrutado y las pruebas nuevas de `Download` se delegaron en un escritor acotado, para proteger el contexto del orquestador (sesión larga). El orquestador repitió su comando de prueba.
  **Evidencia:**
  - `go build ./...` correcto;
  - `go vet` limpio en Windows y con `GOOS=linux` (`./internal/update/...`, `./internal/binarchive`, `./internal/components/engram`);
  - `go test` correcto en `./internal/binarchive`, `./internal/components/engram`, `./internal/update` y `./internal/update/upgrade` (este último entero y con `-run 'Windows|Method|Download|Beta|Routing|Strategy'`).

  Pruebas nuevas:
  - `download_zip_test.go`: migración de un `axiom.exe` en un `go/bin` al binario publicado; checksum erróneo y `zip` sin binario que dejan el anterior intacto; herramienta ajena sin red; nombre del archivo por sistema;
  - `TestUpgradeMethodSelfToolBetaRouting`;
  - `TestAxiomWindowsStableUpgradeRoutesToBinaryDownload`, que sustituye a la prueba que exigía el aviso manual y ya no usa la identidad gentle-ai.

  **Hallazgo:** el nombre `download_windows_test.go` habría limitado el fichero a Windows por la convención `_windows` de Go, así que se llama `download_zip_test.go`.
  **Commit:** `0f48a6747`.
- [x] T3 · `install.ps1`:
  - el canal estable (por defecto) descarga el `zip` de la última release con `checksums.txt` y su `.minisig`, y comprueba el SHA-256 con coincidencia exacta del nombre y una sola entrada;
  - si `minisign.exe` está en el `PATH`, verifica la firma con las claves fijadas en el script y exige el comentario `repo=IGutierrezZ/axiom;tag=vX.Y.Z`. Si la firma no verifica, no instala nada. Si no hay `minisign.exe`, instala comprobando solo el checksum y muestra un aviso visible;
  - instala en `%LOCALAPPDATA%\Programs\Axiom\bin` (o `-InstallDir`), apartando el `axiom.exe` en uso, y añade la carpeta al `PATH` de usuario. Avisa si otro `axiom.exe` anterior en el `PATH` lo tapa;
  - la beta sigue con `go install …@main`, igual que `-Method go`, y solo ese camino exige Go.

  **Ruta:** inline.
  **Evidencia:**
  - el parser de PowerShell analiza `scripts/install.ps1` sin errores;
  - `go test ./internal/update -run 'InstallPs1|WindowsInstallScript|InstallScripts|TestOfficialRelease|TestWindowsArtifact'` correcto. Incluye `TestInstallPs1BinaryVerificationFunctions`, que ejecuta las funciones reales en `powershell.exe` con un `minisign` falso escrito como `.cmd`. Cubre el checksum exacto, la ausencia de la entrada, la entrada duplicada, la ausencia de `minisign`, la firma válida, la firma de otra etiqueta, la firma inválida y la sustitución del binario.

  **Pendiente:** no se ha ejecutado una instalación real, porque todavía no existe una release con el `zip` de Windows.
  **Hallazgos:**
  - Las claves públicas de minisign no estaban en el repositorio, solo en la variable `MINISIGN_PUBLIC_KEYS`. La clave se fija en `install.ps1` y hay que actualizarla con cada rotación.
  - En PowerShell 5.1, con `$ErrorActionPreference = "Stop"`, el stderr de un comando nativo es un error terminante. La verificación baja la preferencia a `Continue` solo mientras llama a `minisign`.
- [ ] T4 · Guardas y documentación: revertir D1; `docs/release-signing.md`, `docs/platforms.md`, `docs/quickstart.md` y el README; restos de gentle-ai en `internal/update/upgrade/windows_distribution_policy_test.go`; spec viva.

## Progreso

- 2026-12-01: worktree creado y documento registrado.

## Siguiente paso

T1.
