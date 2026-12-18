# panel-ruta-proyecto

## Objetivo

Que el selector de proyectos del panel distinga dos proyectos con el mismo nombre mostrando su ruta abreviada bajo el nombre (H-224, F7.8 F1, opción A decidida por el usuario).

## Problema y porqué

- `renderProjectList` (`internal/dashboard/assets/js/projects.js`) solo pintaba `p.name`, la insignia «Sin configurar» y el check del activo. `/api/projects` ya devuelve `path` e `id`, pero no se mostraban.
- `upsertWorkspace` (`internal/hub/manager.go`) deduplica solo por ruta, así que dos proyectos con el mismo nombre y distinta ruta coexisten y en el selector eran indistinguibles.

## Alcance

- Módulo puro `internal/dashboard/assets/js/core/projects.js`: `shortPath`, `projectEntries`, `projectListHtml`.
- `renderProjectList` pinta con `projectListHtml`; CSS de la fila en `style.css`.
- Pruebas en `internal/dashboard/jstest/projects.test.mjs`.

Fuera de alcance (decisión del usuario): quitar proyectos desde el panel, cambios en `internal/hub`, endpoints (`internal/dashboard/server.go`) y CLI. Tampoco se toca el disparador del selector (nombre y topología).

## Decisiones

- **Etiqueta.** Barras normalizadas a `/`, sin barras repetidas ni final. Hasta 3 segmentos (la unidad `C:` cuenta como uno) se muestra la ruta entera; con más, `…/` y las dos últimas carpetas. Ruta ausente o en blanco: cadena vacía. Prefijo `/` (POSIX) y `//` (UNC) conservado en las rutas cortas.
- **Siempre visible.** La ruta se muestra siempre en una línea secundaria `dim`, no solo en los duplicados. Los duplicados (mismo nombre sin distinguir mayúsculas) llevan `data-duplicate="true"` para el estilo; hoy el CSS no los distingue más.
- **`title`** con la ruta completa tal como llega de la API (sin normalizar).
- **Sin DOM.** `projectListHtml` devuelve la cadena para poder probarla con `node --test`; escapa todo con `escapeHtml`.
- **Orden.** El de `/api/projects`; no se reordena.

## TDD

Modo: desactivado (sin configuración en `axiom.yaml` ni petición). Aun así, la prueba se escribe y se observa en rojo antes del código. Ejecutor: `node --test` (Node 22+, sin dependencias).

## Tareas

- [x] T1. Función pura de etiquetas de ruta y HTML del selector, con pruebas. Ruta: inline (unidad acotada).
  - RED observado: `node --test internal/dashboard/jstest/projects.test.mjs` → `ERR_MODULE_NOT_FOUND: Cannot find module '…/core/projects.js'`, 1 fallo.
  - GREEN observado: mismos comandos tras crear el módulo → 13 tests, 13 pasan: ruta de Windows corta, larga, POSIX corta y larga, barras finales y repetidas, UNC, ruta vacía o ausente, duplicados con etiquetas distintas, nombre único, orden estable, HTML con escape de nombre y ruta, proyecto sin ruta, activo por ruta, lista vacía.
  - Commit: `6609163c9`.
- [x] T2. Pintado del selector y CSS. Ruta: inline.
  - `renderProjectList` delega en `projectListHtml`; conserva `data-project-id`, `aria-current` y la insignia «Sin configurar». CSS: `.project-item-text` en columna, recorte con elipsis por línea, ruta a 11 px y sin negrita; en el activo hereda el color con `opacity: .75`.
  - Evidencia: `node --test "internal/dashboard/jstest/*.test.mjs"` → 148 tests, 148 pasan; `go test ./internal/dashboard/ -count=1 -run 'Asset|Project|Adoption|Branch|Init'` → `ok` (los tests de activos que leen `js/projects.js` siguen en verde).
  - Comprobación visual parcial: página estática con el `style.css` real y el HTML generado por el módulo, capturada con Edge sin interfaz (360×300). Se ve nombre y ruta en dos líneas, ruta recortada con «…», check e insignia en su sitio. No usa el tema ni las variables que inyecta el panel, y no se ha abierto el panel real (`axiom ui`): el aspecto con el tema real y el foco por teclado quedan sin verificar a ojo.
  - Commit: `f6ae11702`.
  - Corrección tras la PR: el check no obligatorio `CodeQL` marcó en `projects.test.mjs` (línea 71) la alerta «Bad HTML filtering regexp» (`/<script>/` no cubre mayúsculas). Se cambia a `/<script/i`; commit correctivo posterior a `fdea234b7`, porque la rama ya estaba publicada.
- [x] T3. Documento ODD y declaración de spec. Ruta: inline.

## Criterios de aceptación

- Dos proyectos con el mismo nombre y distinta ruta muestran rutas distintas en el selector y llevan `data-duplicate`.
- La ruta se escapa y el `title` lleva la ruta completa.
- `data-project-id`, `aria-current` y la insignia «Sin configurar» no cambian.
- Sin cambios en hub, endpoints ni CLI.

## Impacto en la spec

Sin impacto en la spec
Motivo: `openspec/specs/local-web-dashboard/spec.md` solo exige del selector de proyecto que no pinte la política de ramas y que enlace a «Ajustes del proyecto»; no describe el contenido de cada fila, y este cambio no toca ni lo uno ni lo otro.

## Progreso

- T1, T2 y T3 hechas. Pendiente: PR, CI y fusión.

## Siguiente paso

`scripts/axiom-worktree.ps1 pr panel-ruta-proyecto -Lane odd`, esperar la CI, fusionar con merge commit y `done`.
