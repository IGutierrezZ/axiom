# ODD: las dos copias de los artefactos SDD se comprueban y se actualizan (sdd-copias-engram)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/sdd-copias-engram.md`. Espejo Engram: `odd/sdd-copias-engram/tasks`, proyecto `axiom`.
> Rama: `fix/sdd-copias-engram` · worktree `C:\repos\axiom-wt\sdd-copias-engram\axiom`.

Tipo: bug

## Objetivo

Que ningún texto SDD deje sin crear o sin actualizar una de las dos copias (OpenSpec y Engram): la guarda de inicio comprueba las dos (H-255) y `mem_update` lleva el campo que Engram exige (H-256).

## Problema y porqué (verificado en `main` `a5716d709`)

- **H-255.** «SDD Init Guard» de Claude (`internal/assets/claude/sdd-orchestrator-workflow.md`), de OpenCode (`internal/assets/opencode/sdd-orchestrator.md`) y del texto compartido que recibe Trae busca `sdd-init/{project}` solo en Engram. Si esa copia existe y falta `openspec/config.yaml`, da el proyecto por inicializado.
- Los otros ocho agentes reciben un texto que sí mira los dos almacenes, porque `composeFallbackSessionPreflight` (`internal/components/sdd/orchestrator.go`) lo reescribe al instalar. Ese texto no dice qué hacer si solo falta una copia y manda parar si Engram no está disponible. RF-PRE-12 manda conservar los ficheros, declarar pendiente la copia de Engram y continuar.
- **H-256.** El esquema de `mem_update` de Engram exige `expected_project`. No lo pasan `skills/_shared/engram-convention.md`, `claude/commands/sdd-apply.md` ni `skills/sdd-apply/SKILL.md`: la actualización de las tareas en Engram puede fallar.

## Alcance

- La guarda en sus cuatro fuentes: `skills/_shared/sdd-orchestrator-sections.md`, `claude/`, `opencode/` y `antigravity/`. La reescritura de `orchestrator.go` se borra, porque la fuente ya dice lo correcto.
- Las tres llamadas a `mem_update`.
- Pruebas de contrato y los golden que incrustan esos textos.
- Fuera: `engram/protocol.md` y `generic/sdd-orchestrator.md`, que nombran `mem_update` sin escribir la llamada; «Strict TDD Forwarding», que también busca solo en Engram (candidato a hallazgo).

## Decisiones

- Con `hybrid`, si falta cualquiera de las dos copias se lanza `sdd-init`, que ya conserva un `openspec/config.yaml` existente y solo actualiza sus campos de pruebas.
- El texto es el mismo en todos los agentes; solo cambia cómo lanza Antigravity el subagente.
- `expected_project` se omite si un esquema antiguo de Engram no lo expone, igual que `capture_prompt`.

## Impacto en la spec

Sin impacto en la spec
Motivo: RF-PRE-12 ya exige guardar siempre en OpenSpec y en Engram y continuar sin Engram; se corrige la doctrina que no lo cumplía.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas de contrato las valida la CI de la PR. En local, el rojo y el verde se comprueban buscando en los textos las mismas frases que exigen las pruebas, junto con `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea (unidades de menos de 100 líneas, sin disparadores de delegación). Previsión: unas 200 líneas, una PR.

- [ ] **T1.** Guarda de inicio con las dos copias, en todos los agentes (H-255).
- [ ] **T2.** `expected_project` en las llamadas a `mem_update` (H-256).
- [ ] **T3.** Cierre: `axiom archive integrate --odd`, comprobaciones y evidencia.

## Criterios de aceptación

- Ningún orquestador decide si el proyecto está inicializado mirando solo Engram.
- Con `hybrid`, falta una copia → se lanza `sdd-init`; Engram no disponible → se siguen usando los ficheros, la copia queda pendiente y el trabajo continúa.
- Toda llamada escrita a `mem_update` en los textos instalados lleva `expected_project`.

## Progreso

- 2026-12-22: worktree creado sobre `main` `a5716d709`; documento creado.
