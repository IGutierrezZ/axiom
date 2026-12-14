# Vídeos del manual interactivo

Cada apartado de [index.html](index.html) tiene un hueco de vídeo (`<div class="video" data-video="NN-nombre">`). Mientras el vídeo no existe, el hueco muestra su guion de capturas. Cuando existen `videos/NN-nombre.mp4` y su portada `videos/NN-nombre.jpg`, se añade el atributo `data-ready` al hueco y el manual lo reproduce allí mismo.

## Cómo se hace un vídeo

Los vídeos se montan fuera de este repositorio, con [HyperFrames](https://hyperframes.heygen.com) (composición HTML y GSAP que se renderiza a MP4), en la carpeta `manual-axiom/` de la carpeta de edición de vídeo: un proyecto por vídeo (`manual-axiom/NN-nombre/`), y lo común en `manual-axiom/comun/` (herramientas, fuentes, audio y `BRIEF.md`, las reglas de estilo, voz, capturas y privacidad que siguen todos).

1. **Capturas reales del panel.** Arranca un panel propio en un puerto libre y captúralo a 3840×2160 con Chrome sin interfaz. Las capturas no pulsan «Guardar»: los cambios del ejemplo solo existen en la página. Para `init`, `install --dry-run` y los ajustes se usa un repositorio inventado (`comun/tools/crear_demo.sh`) con `AXIOM_STATE_DIR` apuntando a un estado aislado, para no tocar el `~/.axiom` de quien graba.
   ```powershell
   axiom ui --no-browser --print-url --port 47731 --path C:\repos\axiom > panel.txt
   node ../comun/tools/capturar_modelos.mjs panel.txt
   ```
2. **Guion y locución.** El guion va en `guion/NN-nombre.md` y el texto que se lee, en `guion/NN-nombre.locucion.txt`, con grafía fonética para los términos en inglés (`Clod Code`, `sónet`, `jáiku`, `jái`). Voz: `edge-tts --voice es-ES-ElviraNeural --rate=+4%`, una frase por escena. Los tiempos de cada palabra se miden con `whisper-ctranslate2 --word_timestamps True` y las animaciones se colocan sobre ellos.
3. **Escenas.** Una por fichero en `compositions/`, con los tokens del panel en tema oscuro y sus fuentes. `npx hyperframes check` sin errores y revisión de fotogramas con `npx hyperframes snapshot`.
4. **Render y copia para el manual.** Normalizada a −16 LUFS y comprimida:
   ```powershell
   npx hyperframes render --output ..\..\renders\axiom-manual\NN-nombre.mp4
   ffmpeg -i NN-nombre.mp4 -c:v libx264 -crf 24 -preset slow -pix_fmt yuv420p -movflags +faststart -af loudnorm=I=-16:TP=-1.5:LRA=11 -c:a aac -b:a 128k docs/manual/videos/NN-nombre.mp4
   ffmpeg -ss <segundo del título> -i docs/manual/videos/NN-nombre.mp4 -frames:v 1 -vf scale=1280:-1 docs/manual/videos/NN-nombre.jpg
   ```

## Estado

| Vídeo | Duración | Qué enseña |
|---|---|---|
| `00-bienvenida` | 51 s | Qué es Axiom: binario, proyecto y agentes; el orden en cuatro pasos; Inicio del panel. |
| `01-instalar` | 57 s | `install.ps1` firmado, `axiom version`, `axiom doctor`, `upgrade` + `sync`, Ecosistema → Estado. |
| `02-proyecto` | 50 s | Repositorio sin gobernar en el panel, `axiom init` real, `install --dry-run`, `project list`, `project add`. |
| `03-equipo` | 48 s | `axiom.yaml` real, carril, prefijo de rama y versión mínima, Ajustes → Proyecto, `axiom sync`. |
| `04-personal` | 49 s | `workspaces.json` y `state.json`, Ajustes → Preferencias personales, `autofetch status`. |
| `05-panel` | 84 s | Recorrido por Inicio, Incrementos y detalle, Specs vivas, Skills, Ecosistema, Integraciones y Ajustes. |
| `06-agentes` | 49 s | Qué recibe cada agente, `install --agent … --dry-run`, Ecosistema → Agentes, `sync`. |
| `07-flujo` | 78 s | Carriles ODD y SDD, documento ODD real, `git log`, compuertas, `workflow.lane`, Incrementos. |
| `08-modelos` | 46 s | Fases y modelos, Ecosistema → Modelos, `sdd-apply` a opus · high, ficheros que cambian. |
| `09-problemas` | 43 s | `axiom doctor`, Ecosistema → Diagnóstico y Respaldos, `restore --list` y `latest`. |
| `10-dentro` | 75 s | `branch ensure` y `git worktree list`, `branch guard` bloqueando, `gates.yaml` real, enlace de un solo uso (303 y luego 401), respaldos y cadena de firma. |

Todas las capturas son del panel real (el proyecto Axiom o un repositorio inventado con estado aislado), las salidas de terminal son reales con los prefijos de ruta sustituidos, y cada vídeo se revisó con su hoja de fotogramas y la transcripción de Whisper del render.

## Manifiesto

`videos.json` lista, por cada MP4 de `videos/`, su `id`, su tamaño en bytes y su SHA-256. El panel lo embebe y lo usa para validar lo que descarga: corta si el fichero supera los bytes del manifiesto y no lo guarda si el hash no coincide. La prueba `TestManifestMatchesRepositoryVideos` (`go test ./docs/manual`) lo recalcula desde los MP4 y falla si difiere.

Cada vez que vuelvas a renderizar un vídeo, regenera el manifiesto desde la raíz del repositorio y súbelo en el mismo commit que el MP4:

```bash
cd docs/manual
{ echo '{'; echo '  "videos": ['; first=1
  for f in videos/*.mp4; do
    id=$(basename "$f" .mp4); bytes=$(stat -c %s "$f"); sha=$(sha256sum "$f" | cut -d' ' -f1)
    [ "$first" = 1 ] || echo ','; first=0
    printf '    {"id": "%s", "bytes": %s, "sha256": "%s"}' "$id" "$bytes" "$sha"
  done
  echo; echo '  ]'; echo '}'; } > videos.json
```

En macOS usa `stat -f %z` en lugar de `stat -c %s` y `shasum -a 256` en lugar de `sha256sum`.

## Descarga desde el panel

Los MP4 no viajan en el binario (unos 34 MB en total). El panel sirve el manual en `/manual/` (enlace «Manual» de la barra lateral, en pestaña nueva) con las portadas embebidas, y cada hueco de vídeo muestra «No tienes este vídeo descargado» con un botón «Descargar de GitHub (N MB)» y, una vez por página, «Descargar todos».

- `GET /api/manual/videos` devuelve el estado de cada vídeo: `present`, `missing`, `downloading` (con los bytes recibidos) o `failed` (con el mensaje).
- `POST /api/manual/videos/download` con `{"id":"03-equipo"}` o `{"all":true}` lanza la descarga en un trabajo de fondo (uno a la vez; si ya hay uno en curso devuelve su estado) y responde 202. El manual sondea el estado cada segundo.
- Origen: `https://raw.githubusercontent.com/IGutierrezZ/axiom/<ref>/docs/manual/videos/<id>.mp4`, donde `<ref>` es la versión instalada si es exactamente `vX.Y.Z` y `main` en cualquier otro caso (binarios de desarrollo). Usa el proxy del entorno.
- Cada fichero se escribe a un temporal en la misma carpeta y se renombra solo si el tamaño y el SHA-256 coinciden con el manifiesto. Destino: `<AxiomDir>/manual/videos/` (`~/.axiom/manual/videos/`, o `AXIOM_STATE_DIR`). Un fichero cuyo tamaño no coincide cuenta como ausente.
- `GET /manual/videos/<id>.mp4` sirve (con rangos) solo los vídeos del manifiesto ya descargados.

Abierto desde el repositorio con doble clic, el manual sigue usando `videos/<id>.mp4` relativo, sin red ni servidor.
