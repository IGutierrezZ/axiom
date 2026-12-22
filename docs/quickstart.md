# Inicio rápido

Axiom es el producto de este repositorio. Esta guía cubre la instalación con un solo comando, la configuración de los agentes que ya utilizas y las comprobaciones iniciales. La integración de Axiom no instala los runtimes de los agentes ni aplica temas visuales.

## Requisitos

- Linux y macOS: `curl` y `minisign` (`brew install minisign`, `sudo apt install minisign`); el instalador descarga el archivo de la última release y no instala nada si no verifica la firma de `checksums.txt` con las claves fijadas en el script y el checksum del archivo. Sin `minisign` se detiene e indica cómo instalarlo. No hacen falta Go ni Git.
- Windows: solo PowerShell; el instalador descarga el `zip` de la última release. No hacen falta Go ni Git, pero sí `minisign` (`winget install jedisct1.minisign`), con el que el instalador verifica la firma (ver [`release-signing.md`](release-signing.md#windows-distribution-unsigned-binary)).
- Go 1.27.5 o posterior y Git 2.38 o posterior solo si vas a contribuir o compilar desde el checkout (sección «Contribuir / desarrollo»).
- Node.js 18 y npm. Axiom los comprueba y muestra una advertencia con una sugerencia si faltan; no los instala. Son necesarios para CodeGraph y para las integraciones que usan paquetes npm.
- Al menos un agente compatible instalado: Axiom no instala agentes, solo configura los que detecta en el equipo.
- Axiom admite macOS, Linux y Windows. En Linux, la compatibilidad de instalación se limita a Ubuntu/Debian, Arch y Fedora/RHEL y sus derivados indicados por el diagnóstico.

## Instalar Axiom

Un solo comando, sin clonar el repositorio.

Linux y macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | bash
axiom version
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex
axiom version
```

El script de Windows descarga `axiom_<versión>_windows_<arquitectura>.zip`, comprueba su SHA-256 en `checksums.txt` e instala `axiom.exe` en `%LOCALAPPDATA%\Programs\Axiom\bin` (otra carpeta con `-InstallDir`). El ejecutable no lleva firma Authenticode: su integridad la da `checksums.txt`, firmado con minisign. El script exige `minisign.exe` en el `PATH` para verificar esa firma: sin él se detiene antes de descargar nada. Las actualizaciones (`axiom upgrade`) verifican siempre la firma. Para instalar desde `main` (canal beta, que compila con Go 1.27.5 o posterior): en Linux y macOS, `curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | AXIOM_CHANNEL=beta bash` (la variable debe aplicarse a `bash`, no a `curl`); en PowerShell, `$env:AXIOM_CHANNEL = "beta"` antes del comando `irm ... | iex`. Para instalar una versión concreta en lugar de la última, por ejemplo la anterior, usa `AXIOM_VERSION=v3.10.0` (aplicada a `bash`) o, en PowerShell, `-Version v3.10.0` o `$env:AXIOM_VERSION`: véase [Volver a la versión anterior](versionado.md#volver-a-la-versión-anterior).

Si ese directorio no está en el `PATH`, los instaladores lo añaden por ti. `install.ps1` lo añade al `PATH` de usuario (`HKCU\Environment`) sin duplicarlo y conservando el tipo `REG_EXPAND_SZ` y las variables sin expandir. `install.sh` añade al fichero de arranque de tu shell (`~/.bashrc`, o `~/.bash_profile` en macOS; `~/.zshrc`; `~/.config/fish/config.fish`) una línea marcada con `# axiom: PATH` que no se repite. Si la shell no se reconoce, solo avisa y muestra la línea que debes añadir. Abre una terminal nueva para que surta efecto. Con `AXIOM_NO_PERSISTENT_PATH=1` los instaladores no tocan el `PATH` y solo avisan.

## Contribuir / desarrollo

Solo si vas a modificar Axiom: clona el repositorio y compila el ejecutable `axiom`.

```sh
git clone https://github.com/IGutierrezZ/axiom.git
cd axiom
go install ./cmd/axiom
axiom version
```

Para probar la versión del checkout sin instalarla:

```sh
go run ./cmd/axiom version
```

## Registrar el proyecto

Axiom configura tus agentes por proyecto, así que antes registra el repositorio en tu máquina. Si aún no usa Axiom, `axiom init` crea su `axiom.yaml`; si el equipo ya lo tiene, lo adopta sin modificarlo:

```sh
cd /ruta/al/proyecto
axiom init --name mi-proyecto
```

Para registrar un repositorio que ya tiene `axiom.yaml` sin entrar en él: `axiom project add <ruta>` (las opciones van antes de la ruta). `axiom project list` muestra los registrados. Hay un asistente visual en el [manual interactivo](manual/index.html#/proyecto).

## Primera configuración

Empieza validando el plan sin aplicar cambios:

```sh
axiom install --dry-run
```

Si el plan es correcto, aplica la configuración de los agentes y componentes seleccionados:

```sh
axiom install
```

Por defecto, `axiom install` escribe en el proyecto (`--scope workspace`) y no en tu carpeta de usuario; para instalar en la configuración global de los agentes hay que pedir `--scope global`. Detalle en [Uso](usage.md#install).

Axiom no instala ni proporciona agentes: configura los que detecta en el equipo, y pedir con `--agent` uno que no está falla sin escribir nada. Los detalles por agente figuran en [Agentes compatibles](agents.md). La selección de agentes no instala ni sincroniza temas visuales.

Los agentes seleccionados durante la instalación se convierten en el ámbito predeterminado de `axiom sync`. Para comprobar los cambios previstos antes de sincronizar:

```sh
axiom sync --dry-run
```

Para especificar agentes concretos, indica cada destino:

```sh
axiom sync --agent claude-code --agent opencode
```

## Verificación y solución de problemas

Ejecuta el diagnóstico de solo lectura para comprobar la instalación y las herramientas detectadas:

```sh
axiom doctor
```

Si falla una comprobación de instalación o sincronización, revisa primero el resultado del diagnóstico y el informe de verificación. La guía de [copias de seguridad y restauración](rollback.md) explica cómo volver a una configuración respaldada sin confundir una copia de Axiom con una copia histórica de Gentle AI.

`axiom` abre el panel web local cuando se ejecuta en una terminal interactiva (sin terminal interactiva devuelve un error), igual que `axiom ui`. El panel se sirve en `http://127.0.0.1:47700`; en Windows el instalador añade el acceso directo `Axiom` al menú Inicio y una tarea programada que arranca el servidor al iniciar sesión (véase [uso](usage.md#ui)).

## Protecciones integradas

Al seleccionar `permissions`, Axiom aplica a Claude Code, OpenCode una lista de rutas sensibles que incluye `~/.ssh/**` y `~/.aws/credentials` (en Claude Code, ancladas al HOME; en OpenCode, `**/.ssh/**` y `**/.aws/credentials`), `**/*.pem`, `**/*.key` y `.env`. Solo añade reglas de denegación y de confirmación: no activa ningún modo de autoaprobación y, con `--scope workspace`, escribe en el proyecto y no en tu HOME. Consulta el detalle en [Componentes](components.md).

## Plataformas no compatibles

Si la plataforma o distribución no está soportada, Axiom detiene la instalación y muestra el sistema detectado. No uses opciones de otra plataforma para forzarla: consulta primero la salida de `axiom doctor` y la documentación específica del sistema.
