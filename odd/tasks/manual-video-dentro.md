# Vídeo del apartado «Por dentro» del manual

## Objetivo

Añadir al apartado «Por dentro» de `docs/manual/index.html` un vídeo de la misma serie que los otros diez (`10-dentro`), con el flujo HyperFrames de `C:\repos\edicion_videos\manual-axiom\comun\BRIEF.md`.

## Por qué

Es el único apartado de contenido sin vídeo. Explica garantías que no se ven en la pantalla habitual, así que el vídeo debe mostrar pruebas reales: el worktree aislado, un `gates.yaml`, la lista de respaldos y el enlace de un solo uso del panel.

## Alcance y restricciones

- Producción en `C:\repos\edicion_videos\manual-axiom\10-dentro\`; en el repositorio solo entran `docs/manual/videos/10-dentro.{mp4,jpg}`, su entrada en `videos.json` y el hueco `data-video` del apartado.
- Salida de terminal real, en el repositorio inventado con `AXIOM_STATE_DIR` aislado o en solo lectura sobre el repositorio Axiom. Nada de datos personales ni de KVP25.
- Sin `go test`/`go build` locales: `embed_test.go` (manifiesto frente a MP4) se valida en CI.
- TDD: desactivado (contenido pasivo); comprobación funcional en el navegador.

## Tareas

- [x] T1 — Producir `10-dentro` (agente delegado: el contexto de producción de vídeo es grande y aislable). Proyecto en `C:\repos\edicion_videos\manual-axiom\10-dentro\`; 75,2 s, 7 escenas; `plugin-cli check` sin errores; Whisper coincide con el guion.
- [x] T2 — Revisar el render. Hoja de contactos propia (un fotograma cada 3 s) y cuatro fotogramas a tamaño completo (ensure, guard, `gates.yaml`, panel): todo legible y sin datos personales; el `gates.yaml` es de `openspec/changes/archive/2026-10-12-inc-24-spec-baseline-profile/` con `actor: cli`. Detalle menor aceptado: el aro de `recorded_at` roza la «Z» final.
- [x] T3 — Integrar: MP4 (3 313 183 bytes) y JPG, entrada en `videos.json` con su sha256, hueco `data-video="10-dentro"` con `data-ready`, `data-dur="75 s"` y siete `data-shots`; fila en `docs/manual/videos.md`.
- [x] T4 — Navegador (manual servido en local): el vídeo carga (`readyState` 4, 75,2 s), se reproduce y usa su portada; los únicos 404 son las fuentes, fuera de la raíz del servidor de prueba.

## Corrección de texto

El agente comprobó que `GET /` con `Host: evil.example` responde 200. En el código, `needsLocalGuard` (`internal/dashboard/server.go:302`) exige Host y Origin locales solo a la API, a `/auth` y a los métodos que mutan; los recursos estáticos no exponen nada. La tarjeta «Un panel solo para ti» ahora dice «Su API rechaza peticiones con un Host u Origin ajenos».

## Criterios de aceptación

- El vídeo se carga desde el manual abierto como fichero y sus datos coinciden con el código.
- `videos.json` coincide byte a byte con el MP4.

## Progreso

- Worktree `C:\repos\axiom-wt\manual-video-dentro\axiom`, rama `inc/manual-video-dentro`.
