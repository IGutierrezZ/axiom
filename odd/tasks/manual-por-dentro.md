# Manual: apartado «Por dentro»

Rama: `inc/manual-por-dentro` (worktree `axiom-wt/manual-por-dentro/axiom`).

## Objetivo

Añadir al manual interactivo (`docs/manual/index.html`) un apartado corto, «Por dentro», que explique lo que Axiom hace sin que se vea y el valor que aporta: aislamiento de cambios, hooks en los agentes, compuertas, respaldos, instalación firmada, panel local blindado, conocimiento persistente y lo que siempre decide la persona.

## Por qué

El manual explica el uso, pero no qué protege Axiom ni por qué el agente a veces se detiene o pregunta. Es lo que justifica adoptarlo en un equipo.

## Alcance y restricciones

- Solo `docs/manual/index.html` (apartado nuevo en Referencia, entrada en el menú, buscador y chuleta si aplica) y este documento.
- Cada afirmación verificada en el código con `ruta:línea` antes de escribirla; lo que no se sostenga, fuera.
- Sin vídeo por ahora (decisión del usuario del 2026-12-13: primero el texto).
- El manual embebido se sirve desde el panel con CSP por hash del script: cambiar el script en línea no requiere tocar Go (el hash se calcula al arrancar).

## Tareas

- [x] **T1 · Verificar las garantías en el código.** Explorador de solo lectura. Confirmado: ramas/worktrees (`internal/cli/branch.go:71-98`); guarda de rama solo en `pre` y solo para documentos de Axiom, aviso en `post`, falla en abierto, sin Kiro y de mejor esfuerzo en OpenCode (`internal/branch/engine/guard.go:16-117`, `internal/components/sdd/inject.go:1419-1426`); preflight SDD en Claude Code (`internal/cli/sdd_preflight_hook.go:99-176`); respaldos antes de install/sync, 5 sin fijar (`internal/cli/backup_step.go:15-60`, `internal/backup/retention.go:15`, comprobado por el padre); firma minisign + SHA-256 en instaladores y `upgrade`, salvo beta y `go install` (`scripts/install.ps1:234-371`, `internal/update/upgrade/download.go:98-165`); panel en 127.0.0.1, código de 60 s, cookie HttpOnly SameSite=Strict de 30 días (`internal/dashboard/session.go:36-38,445-447`, comprobado por el padre), Host/Origin y CSP (`server.go:282-360`); secretos en Credential Manager o llavero, variable de entorno en Linux (`internal/cli/integrations.go:100-125`); `sdd publish` solo sube documentos del cambio (`internal/cli/sdd_publish.go:27-50`). Matiz que cambia la redacción: una aprobación NO se invalida si el documento cambia (`internal/kickoff/machine.go:233-272`); solo el panel rechaza aprobar si cambió desde que se vio (`internal/sddgate/sddgate.go:28-50`).
- [x] **T2 · Escribir el apartado.** `#dentro` en Referencia, con nueve tarjetas (aislamiento, guarda de rama, cuestionario SDD, constancia de decisiones, respaldos, firmas, panel, conocimiento, lo que decides tú), una nota de que no es un sandbox, icono `i-shield` y tarjeta en Bienvenida.
- [x] **T3 · Revisión en el navegador.** Servido en 127.0.0.1 y revisado en el navegador de la app: aparece como 10 en el menú, progreso 1/12, el buscador lo encuentra («minisign»), sin errores de consola. El script en línea no cambia, así que el hash de la CSP del panel tampoco necesita nada.

## Criterios de aceptación

- Cada bloque cita solo comportamiento confirmado en el código.
- El apartado aparece en el menú y en el buscador, y la numeración del progreso sigue cuadrando.

## Ruta y verificación

T1 delegada a un explorador (`odd-explorer`, sonnet) por el disparador de mapeo: ocho áreas del código, más que el presupuesto de evidencia. T2 y T3 en línea (cambio de documentación, menos de ~150 líneas). Verificación: lectura estructural y navegador; sin pruebas Go afectadas.

## Progreso

- 2026-12-13: worktree creado y documento registrado.

## Siguiente paso

PR a decisión del usuario. Vídeo del apartado, si se quiere, más adelante.
