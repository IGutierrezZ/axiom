# ODD: reglas de denegación más completas (reglas-deny-ampliadas)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/reglas-deny-ampliadas.md`. Espejo Engram: `odd/reglas-deny-ampliadas/tasks`.
> Rama: `inc/reglas-deny-ampliadas` · worktree `C:\repos\axiom-wt\reglas-deny-ampliadas\axiom`.

Origen: auditoría de producción, fase 1, acción F1-3 (hallazgo M-03). Diseño aprobado en Engram (`auditoria-produccion/fase1-diseno`).

## Objetivo

Que las reglas de denegación que Axiom inyecta cubran las credenciales habituales de nube, contenedores, paquetes y GPG, y los `.env` de cualquier carpeta, y documentar qué protege Axiom en cada agente.

## Problema y porqué

Hoy solo Claude Code y OpenCode reciben reglas (`internal/components/permissions/inject.go`, `agentOverlay`). Sus listas no cubren `~/.azure`, `~/.kube`, `~/.gnupg`, `~/.docker/config.json`, `~/.npmrc`, `~/.netrc`, `~/.git-credentials`, el resto de `~/.aws` y de `~/.config/gh`, `~/.config/gcloud`, ni los `.env` de subcarpetas (Claude Code). El resto de agentes no recibe nada, y no hay documentación de qué protege Axiom en cada uno.

## Alcance autorizado

- `internal/components/permissions/` (listas y, si procede, agentes nuevos) y sus pruebas.
- `internal/components/uninstall/` (desinstalación exacta) y sus pruebas.
- Un documento nuevo en `docs/` con la tabla por agente.
- Este documento.

Fuera de alcance: el *sandbox* de Bash de Claude Code (aplazado con F1-7).

## Restricciones

- Se mantienen la unión con las reglas del usuario y la desinstalación exacta (`Overlay`/`LegacyOverlay`).
- Las reglas son una barrera para la herramienta de lectura, no un aislamiento: Bash puede leer igual.
- Codex: no se tocan sus perfiles de permisos (#1794).

## Decisiones

- **Ningún agente nuevo recibe reglas.** Según la investigación (fuentes en `docs/proteccion-credenciales.md`): VS Code Copilot y Copilot CLI no tienen denegación de lectura persistente; Gemini CLI (regex sobre JSON, nivel de proyecto no funcional), Antigravity (solo rutas absolutas, sin `~` ni `**`, que exigiría un overlay dependiente del HOME y romper la desinstalación por overlay estático) y Cursor (sin `~` constatado; `Grep`/`Glob` sin cubrir según un informe) son parciales; Codex admite perfiles pero con riesgo de arranque (#1794); Qwen Code sería fiable, pero no está disponible en Axiom.
- **Ampliación aditiva.** Las reglas actuales (`~/.aws/credentials`, `~/.config/gh/hosts.yml`, `.env`, `.env.*`) se conservan junto a las nuevas más amplias. Retirarlas obligaría a reescribir las entradas ya instaladas y a ampliar `LegacyOverlay`; la redundancia es inocua y la desinstalación sigue siendo exacta.

## Modo TDD

Sin configuración de TDD en el proyecto ni en la sesión: comprobaciones funcionales. Ejecutor: `go test` localizado con `-run` en `./internal/components/permissions/` y `./internal/components/uninstall/`. La suite entera la pasa la CI.

## Tareas

- [x] T1 — Ampliar las listas de Claude Code y OpenCode, con pruebas de la lista inyectada, de la unión con reglas del usuario y de la desinstalación exacta. Ruta: inline (unidad < 100 líneas). Commit `63e4f0982`.
- [x] T2 — Incorporar los agentes que admitan reglas de denegación de lectura de forma fiable, según la investigación. Resultado: ninguno (ver Decisiones); sin cambios de código, la decisión queda en T3.
- [x] T3 — Documentar en `docs/` la tabla de protección por agente, con fuentes y límites. Ruta: inline. `docs/proteccion-credenciales.md` y enlace desde `docs/components.md`.

## Investigación por agente

Ruta: un investigador delegado (lectura y web), por superar el presupuesto de evidencia inline. Resultado resumido, con fuentes, en `docs/proteccion-credenciales.md`.

## Criterios de aceptación

- La lista inyectada por agente contiene las reglas nuevas.
- La unión con las reglas del usuario conserva las suyas, en orden y sin duplicados.
- La desinstalación retira exactamente lo añadido por Axiom.
- `docs/` tiene la tabla con el límite explícito.

## Entrega

`single-pr`, un commit por tarea.

## Progreso y evidencia

- T1: `go test ./internal/components/permissions/` → ok; `go test ./internal/components/uninstall/ -run TestPermission` → ok (incluye la ida y vuelta Inject → desinstalación para Claude Code y OpenCode).
- No verificado: que Claude Code en Windows expanda `~` en las reglas `Read` (la documentación no lo detalla; queda anotado como límite en la documentación).

## Siguiente paso

PR, CI y fusión.
