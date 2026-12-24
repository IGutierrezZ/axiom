# Pipeline de la distribución corporativa en GitLab

> **Borrador.** `.gitlab-ci.yml` todavía no se ha ejecutado en ningún GitLab. La release pública sigue saliendo de GitHub y no usa nada de esta página.

La pipeline compila Axiom desde el repositorio con las actualizaciones en [ese mismo proyecto de GitLab](usage.md#compilar-axiom-con-las-actualizaciones-en-gitlab) y con [autoskills apagado](usage.md#compilar-axiom-sin-autoskills). Lo que se publica son los mismos bytes que se firmaron y se analizaron: no se vuelve a compilar en medio.

## Qué hace

| Fase | Trabajos | Cuándo | Si falla |
| :--- | :--- | :--- | :--- |
| `test` | Formato, `go vet`, código muerto, pruebas de Go y del panel | Siempre | Bloquea |
| `test` | Vulnerabilidades en dependencias (`govulncheck`) | Siempre | Bloquea |
| `test` | SAST y detección de secretos (plantillas de GitLab) | Solicitudes de fusión y rama por defecto | **No bloquea**: deja un informe |
| `compilar` | Compila los seis destinos y comprueba el origen y autoskills en el binario | Siempre; en una etiqueta, además firma | Bloquea |
| `analizar` | Malware con ClamAV sobre todo lo compilado | Siempre | Bloquea |
| `publicar` | Sube los ficheros al registro de paquetes y crea la release | Solo etiquetas `vX.Y.Z` | No hay release |
| `verificar` | Descarga lo publicado como `axiom upgrade` y comprueba firma y huellas | Solo etiquetas `vX.Y.Z` | Avisa: la release ya existe |

La configuración de GoReleaser no está duplicada: `scripts/gitlab-release.sh` la deriva de `.goreleaser.yaml` con tres cambios (origen y autoskills, identidad de la firma y ruta de la configuración). Si ese fichero cambia y ya no encajan, la pipeline falla.

## Preparar el proyecto

1. **Runner:** Linux x86_64 con ejecutor Docker. Necesita salida a Docker Hub, `proxy.golang.org`, `sum.golang.org`, `vuln.go.dev`, GitHub (GoReleaser y syft), los repositorios de Debian y `database.clamav.net`, o sus réplicas internas.
2. **Etiquetas protegidas:** el patrón `v*`, solo para quien publica. La pipeline rechaza una etiqueta sin proteger.
3. **Entorno `release`:** protegido, si la edición de GitLab lo permite.
4. **Variables**, las dos marcadas como protegidas:

   | Variable | Contenido |
   | :--- | :--- |
   | `MINISIGN_PUBLIC_KEYS` | La clave pública, o dos separadas por una coma durante una rotación |
   | `MINISIGN_SECRET_KEY_BASE64` | La clave privada en base64. Enmascarada y limitada al entorno `release` |

5. **Usuarios:** para actualizar necesitan leer el código y el registro de paquetes del proyecto, y un token con permiso `read_api`.

No hace falta ningún token para publicar: se usa el del propio trabajo (`CI_JOB_TOKEN`).

## Publicar una versión

Crea una etiqueta anotada `vX.Y.Z` en la punta de la rama por defecto y súbela. Una versión publicada no se sustituye: si algo está mal, publica la siguiente. Si `publicar` falla a medias, repite el trabajo; la release se crea al final, cuando ya están todos los ficheros.

## Pendiente de decidir

| Tema | Situación |
| :--- | :--- |
| Firma Authenticode de `axiom.exe` | Depende de Sistemas. Tiene que ir justo después de compilar cada binario, antes de calcular su huella y de comprimirlo |
| Analizadores corporativos | Si Sistemas exige los suyos, sustituyen o se suman a SAST, `govulncheck` y ClamAV |
| Que SAST y secretos bloqueen | Las plantillas de GitLab solo informan. Hacer que bloqueen depende de la edición o de un paso propio |
| Clave minisign | Se recomienda una distinta de la pública, para que un fallo en un lado no afecte al otro |
| Pruebas en Windows y macOS | En GitHub corren en sus runners. Aquí solo se compila y se pasa `go vet` para Windows |
| Procedencia | El manifiesto `axiom-release-provenance-v1` sale como compilación local. La procedencia la da el runner de GitLab |
| Instalador para Endpoint Central | Pendiente del formato que pida Sistemas |
