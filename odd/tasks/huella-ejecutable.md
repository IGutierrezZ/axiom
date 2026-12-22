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

- [ ] T1 · Generar y publicar `executable-checksums.txt` dentro del manifiesto firmado, con la política de distribución y sus pruebas.
- [ ] T2 · `verify-release-assets.sh` compara cada huella con el ejecutable extraído, con sus pruebas.
- [ ] T3 · Guía para administradores (`Get-FileHash`) y `docs/release-signing.md`.
- [ ] T4 · Spec viva e integración con `axiom archive integrate --odd huella-ejecutable`.

## Criterios de aceptación

- La release lleva `executable-checksums.txt` con seis líneas, y `checksums.txt` lleva su huella.
- La política falla si falta una línea, sobra, se repite o no coincide con el binario del snapshot.
- La verificación posterior falla si una huella no coincide con el ejecutable extraído.
- `checksums.txt` conserva una sola entrada por archivo.
- La guía permite a un administrador localizar y comprobar la huella con PowerShell.

## Siguiente paso

T1.
