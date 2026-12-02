# ODD: ui.log privado y aviso de Antigravity sin captura (uilog-y-aviso-antigravity)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/uilog-y-aviso-antigravity.md`. Espejo Engram: `odd/uilog-y-aviso-antigravity/tasks`.
> Rama: `fix/uilog-y-aviso-antigravity` · worktree `C:\repos\axiom-wt\uilog-y-aviso-antigravity\axiom`.

## Objetivo

Cerrar los dos restos que F1-8 (privacidad de los datos locales, PR #411) dejó fuera de alcance: el registro del panel legible por otros usuarios y el aviso de los *hooks* de Antigravity, que pide `mem_save_prompt` aunque el proyecto apague la captura de prompts.

## Problema y porqué (verificado en `origin/main` `a1af76532`)

- `internal/dashboard/uilog.go`: `UILogPath` crea `<caché de usuario>/axiom` con `0o755` y `OpenUILog` abre `ui.log` con `0o644` (hallazgo L-05 de la auditoría). Un `ui.log` que ya existe conserva su modo al abrirse.
- `internal/components/engram/inject.go`: `antigravityEngramHooksJSON` inyecta `antigravityEngramToolsMessage`, que enumera `mem_save_prompt` entre las herramientas que hay que cargar, sin mirar `InjectOptions.DisablePromptCapture`. El resto de superficies del protocolo ya eligen variante con esa opción (`protocolFor`, `codexInstructions`).

## Decisiones

- **`ui.log`.** El fichero se abre con `0o600` y, si ya existía, se restringe con `Chmod(0o600)` al abrirlo; un fallo del `Chmod` no impide registrar. La carpeta `<caché>/axiom` (solo la usa `ui.log`) se crea con `0o700`; si ya existía conserva su modo, como los directorios de F1-8. En Windows los bits de Go solo controlan la marca de solo lectura: la prueba de modo se salta allí.
- **Aviso de Antigravity.** `antigravityEngramHooksJSON(capture bool)` construye el mensaje con o sin `mem_save_prompt`; con la captura activada el resultado es byte a byte el de hoy. `installAntigravityEngramPlugin` recibe `!opts.DisablePromptCapture`, el mismo mecanismo que F1-8.

## Alcance autorizado

- `internal/dashboard/uilog.go` y su prueba.
- `internal/components/engram/inject.go` y su prueba.
- `docs/privacidad.md` (fila del registro del panel).
- Fuera de alcance: `internal/components/permissions/` y `docs/proteccion-credenciales.md` (otra sesión).

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./<paquete> -run '<pruebas>'` en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Tareas

- [x] **T1 — `ui.log` con `0600`.** Ruta: inline (unas decenas de líneas). Criterio: en Unix, `ui.log` nuevo y uno previo con `0644` quedan en `0600`; la carpeta nueva se crea con `0700`; `docs/privacidad.md` lo dice. Comprobación: `go test ./internal/dashboard -run 'TestOpenUILog'`.
- [x] **T2 — aviso de Antigravity según la captura.** Ruta: inline. Criterio: con la captura apagada, `hooks.json` no menciona `mem_save_prompt`; con ella activada, el mensaje es el de siempre. Comprobación: `go test ./internal/components/engram -run 'Antigravity|PromptCapture'`.

## Criterios de aceptación

- Ningún `ui.log` abierto por Axiom queda legible por otros usuarios en Unix.
- Con `engram.capture_prompts: false`, ninguna superficie inyectada por Axiom en Antigravity pide `mem_save_prompt`.

La spec viva no cambia: son restos de implementación de requisitos que F1-8 ya integró.

## Progreso y evidencias

- T1: `go test ./internal/dashboard -run TestOpenUILog` → ok en Windows (`TestOpenUILogRestrictsPermissions` se salta allí; la ejecuta la CI en Linux).
- T1 cerrada en `5f6277a3e`.
- T2: `go test ./internal/components/engram -run 'Antigravity|PromptCapture'` → ok; `go vet` y `gofmt` limpios.
- T2 cerrada en `11b562916`. `scripts/pre-pr-check.sh` en verde. PR: https://github.com/IGutierrezZ/axiom/pull/414.

## Siguiente paso

Checks obligatorios, merge con merge commit y `done`.
