# Autorizar el ejecutable de Axiom por su SHA-256

← [Inicio rápido](quickstart.md)

Para administradores que autorizan `axiom.exe` en un EDR (por ejemplo, Cortex XDR) o lo despliegan con una herramienta de gestión de equipos (por ejemplo, Endpoint Central).

## Dónde está la huella

Cada release estable publica **`executable-checksums.txt`** entre sus ficheros, en `https://github.com/IGutierrezZ/axiom/releases/tag/vX.Y.Z`. Lleva una línea por ejecutable:

```text
<sha256>  axiom_X.Y.Z_windows_amd64/axiom.exe
<sha256>  axiom_X.Y.Z_windows_arm64/axiom.exe
<sha256>  axiom_X.Y.Z_linux_amd64/axiom
...
```

La huella que hay que autorizar es la de la línea de tu arquitectura; en la mayoría de los equipos Windows, `windows_amd64`.

| Fichero | Qué huella lleva | Para qué sirve |
|---|---|---|
| `executable-checksums.txt` | La del ejecutable **sin comprimir** | Autorizar `axiom.exe` en el EDR |
| `checksums.txt` | La de cada fichero descargable (`zip`, `tar.gz`, SBOM y el propio `executable-checksums.txt`) | Comprobar una descarga |

- **La huella cambia en cada versión.** Autoriza la nueva antes de desplegarla.
- **Es la misma para todos los usuarios.** El instalador, `axiom upgrade` y el `zip` descargado a mano dejan el mismo `axiom.exe`.
- **Las releases hasta la v4.1.0 no llevan este fichero.** Para ellas, comprueba el `zip` con `checksums.txt` y calcula la huella de `axiom.exe` con `Get-FileHash`.
- **No cubre** un Axiom compilado en el equipo (`go install`) ni otros ejecutables que Axiom puede instalar, como Engram.

## Cómo comprobarla

En PowerShell, en una carpeta vacía. Necesita `minisign` (`winget install jedisct1.minisign`).

1. Descarga los ficheros de la release:

   ```powershell
   $version = "X.Y.Z"
   $carpeta = "axiom_${version}_windows_amd64"
   $origen = "https://github.com/IGutierrezZ/axiom/releases/download/v$version"
   foreach ($f in "$carpeta.zip", "executable-checksums.txt", "checksums.txt", "checksums.txt.minisig") {
     Invoke-WebRequest "$origen/$f" -OutFile $f -UseBasicParsing
   }
   ```

2. Verifica la firma de `checksums.txt`. La clave pública debe llegarte por un canal distinto de la propia release ([detalle](release-signing.md#user-verification)). Tiene que mostrar exactamente `repo=IGutierrezZ/axiom;tag=vX.Y.Z`:

   ```powershell
   minisign -VQm checksums.txt -x checksums.txt.minisig -P "<clave pública de Axiom>"
   ```

3. Comprueba que `executable-checksums.txt` es el que cubre esa firma. Tiene que mostrar `True`:

   ```powershell
   $firmada = ((Select-String -SimpleMatch "executable-checksums.txt" checksums.txt).Line -split '\s+')[0]
   (Get-FileHash executable-checksums.txt -Algorithm SHA256).Hash -eq $firmada
   ```

4. Compara la huella publicada con la del ejecutable. Tiene que mostrar `True`:

   ```powershell
   Expand-Archive "$carpeta.zip"
   $publicada = ((Select-String -SimpleMatch "$carpeta/axiom.exe" executable-checksums.txt).Line -split '\s+')[0]
   (Get-FileHash "$carpeta\axiom.exe" -Algorithm SHA256).Hash -eq $publicada
   $publicada
   ```

   La última línea muestra la huella que hay que autorizar.

Si algún paso no da el resultado esperado, no autorices ni despliegues el ejecutable.

Para comprobar un equipo que ya tiene Axiom, compara la huella publicada con la del ejecutable instalado:

```powershell
Get-FileHash "$env:LOCALAPPDATA\Programs\Axiom\bin\axiom.exe" -Algorithm SHA256
```

## Qué garantiza la release

- `checksums.txt` está firmado con minisign y contiene la huella de `executable-checksums.txt`: cambiar una huella publicada invalida la firma.
- Al publicar, un job de solo lectura descarga la release, extrae cada ejecutable de su archivo y falla si alguna huella no coincide.

El ejecutable no lleva firma Authenticode. El detalle del proceso está en [Release signing](release-signing.md#windows-distribution-unsigned-binary).
