# Vídeos del manual interactivo

Cada apartado de [index.html](index.html) tiene un hueco de vídeo (`<div class="video" data-video="NN-nombre">`). Mientras el vídeo no existe, el hueco muestra su guion de capturas. Cuando existen `videos/NN-nombre.mp4` y su portada `videos/NN-nombre.jpg`, se añade el atributo `data-ready` al hueco y el manual lo reproduce allí mismo.

## Cómo se hace un vídeo

Los vídeos se montan fuera de este repositorio, con [HyperFrames](https://hyperframes.heygen.com) (composición HTML y GSAP que se renderiza a MP4), en el proyecto `axiom-manual` de la carpeta de edición de vídeo.

1. **Capturas reales del panel.** Arranca un panel propio en un puerto libre y captúralo a 3840×2160 con Chrome sin interfaz. Las capturas no pulsan «Guardar»: los cambios del ejemplo solo existen en la página.
   ```powershell
   axiom ui --no-browser --print-url --port 47731 --path C:\repos\axiom > panel.txt
   node tools/capturar_modelos.mjs panel.txt
   ```
2. **Guion y locución.** El guion va en `guion/NN-nombre.md` y el texto que se lee, en `guion/NN-nombre.locucion.txt`, con grafía fonética para los términos en inglés (`Clod Code`, `sónet`, `jáiku`, `jái`). Voz: `edge-tts --voice es-ES-ElviraNeural --rate=+4%`, una frase por escena. Los tiempos de cada palabra se miden con `whisper-ctranslate2 --word_timestamps True` y las animaciones se colocan sobre ellos.
3. **Escenas.** Una por fichero en `compositions/`, con los tokens del panel en tema oscuro y sus fuentes. `npx hyperframes check` sin errores y revisión de fotogramas con `npx hyperframes snapshot`.
4. **Render y copia para el manual.** Normalizada a −16 LUFS y comprimida:
   ```powershell
   npx hyperframes render --output ..\renders\axiom-manual\NN-nombre.mp4
   ffmpeg -i NN-nombre.mp4 -c:v libx264 -crf 24 -preset slow -pix_fmt yuv420p -movflags +faststart -af loudnorm=I=-16:TP=-1.5:LRA=11 -c:a aac -b:a 128k docs/manual/videos/NN-nombre.mp4
   ffmpeg -ss <segundo del título> -i docs/manual/videos/NN-nombre.mp4 -frames:v 1 -vf scale=1280:-1 docs/manual/videos/NN-nombre.jpg
   ```

## Estado

| Vídeo | Estado |
|---|---|
| `08-modelos` | Piloto montado (46 s): fases y modelos, Ecosistema → Modelos, tabla de Claude Code, `sdd-apply` a opus · high, ficheros que cambian. |
| Resto | Pendiente de validar el piloto. |
