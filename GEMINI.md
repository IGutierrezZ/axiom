# Axiom — Reglas Maestras del Proyecto y Guía de Agentes

> **Proyecto:** Axiom  
> **Propósito:** Evolución y desarrollo de flujos avanzados de IA, orquestación SDD y herramientas para agentes de codificación.  
> **Stack Técnico:** Go 1.25+ (Go 1.27.0 en entorno local), panel web local (`axiom ui`), arquitectura de paquetes en `internal/`, arnés SDD nativo de Axiom y memoria persistente Engram MCP.

---

## 0. REGLA SUPREMA: IDIOMA OBLIGATORIO — ESPAÑOL (CASTELLANO)

- **TODO EN ESPAÑOL:** Todas las respuestas del agente, mensajes de chat, explicaciones, resúmenes, razonamientos dirigidos al usuario y **TODOS los artefactos de SDD** (`proposal.md`, `spec.md`, `design.md`, `tasks.md`, `verify-report.md`, `archive-report.md`, `walkthrough.md`, etc.) DEBEN generarse y redactarse estrictamente en **español (castellano)**.
- **PROHIBIDO EL INGLÉS EN DOCUMENTACIÓN Y ARTEFACTOS:** Queda terminantemente prohibido generar propuestas, especificaciones, diseños o informes en inglés. La única excepción son los identificadores técnicos de código (nombres de paquetes, funciones, structs, interfaces y variables en Go) y palabras clave del lenguaje.
- **MENSAJES DEL PRODUCTO EN ESPAÑOL:** todo mensaje nuevo o que se toque de Axiom (CLI, errores, avisos, panel) se escribe en español; los códigos estables, las claves JSON y YAML, los comandos, los flags y los valores de opción siguen siendo tokens en inglés. Detalle en `AGENTS.md`.
- **PRECEDENCIA:** Si cualquier skill, prompt o plantilla externa menciona "default to English", esta regla del proyecto TIENE PRECEDENCIA ABSOLUTA y la sobreescribe: genera SIEMPRE el contenido en español castellano.

---

## 1. Filosofía de Desarrollo: Flujo Dual ODD (Cotidiano) y SDD (Formal)

Axiom incorpora las mejores prácticas del flujo de trabajo moderno, ofreciendo dos vías complementarias según el alcance de la tarea:

### A. ODD (Organic Driven Development) — Vía Cotidiana y Ágil
Para el trabajo habitual, refactorizaciones y funcionalidades directas sin sobrecarga burocrática de fases:
1. **Documento Único de Tarea:** Se crea y mantiene un único archivo vivo `odd/tasks/<nombre-feature>.md` y su réplica sincronizada en Engram MCP bajo el tópico `odd/<nombre-feature>/tasks`.
2. **Ciclo Ágil:** `Exploración proporcional ➔ Implementación autorizada ➔ Comprobación funcional / TDD`.
3. **Control y Evidencia:** El archivo de tarea registra objetivos, restricciones, lista de tareas accionables con IDs estables, progreso y comandos de prueba ejecutados.
4. **Comandos canónicos ya operativos:** `axiom odd create <nombre>`, `axiom odd status [--json] [--check-mirror]` y `axiom odd promote <feature> [--dry-run] [--name <nombre>]`, con superficie reactiva en `axiom ui` (pestaña ODD).

### B. SDD (Spec-Driven Development) — Vía Formal de Arquitectura
Reservado para grandes incrementos del sistema, cambios estructurales profundos o cuando el usuario pida explícitamente *"usa SDD"* o lo fije el carril del proyecto (`workflow.lane` de `axiom.yaml`):
```
[ sdd-explore ] ➔ [ sdd-propose ] ➔ [ sdd-spec ] ➔ [ sdd-design ] ➔ [ sdd-tasks ] ➔ [ sdd-apply ] ➔ [ sdd-verify ] ➔ [ sdd-archive ]
```
1. **File-System como Fuente de la Verdad:** El estado de las fases reside en `openspec/` y `.openspec/`.
2. **Lossless Blocking Prompts:** Antes de pasar de propuesta a especificación o de diseño a implementación, presentar las decisiones al usuario en español y esperar confirmación.
3. **Determinación temprana de carril y cuestionario de pre-vuelo (INC-21):** antes de crear `proposal.md`, sellar la modalidad de avance (continua o con paradas), la política de relevos y el roster de roles con `axiom sdd kickoff seal`; sin subdivisión de roles se asigna obligatoriamente el rol único `fullstack`. En modalidad con paradas, cuatro compuertas de bloque (`spec`, `design`, `tasks`, `apply` por rol) exigen una decisión explícita con `axiom sdd gate record --gate <clave> --decision approved|rejected --reason "<motivo>"` antes de avanzar a la siguiente fase o rol; un rechazo exige remediación y vuelve a presentar la misma compuerta. Una compuerta aprobada nunca autoriza la entrega por sí misma.
4. **Comandos Canónicos de Axiom:** Utilizar los comandos integrados en la CLI `axiom`:
   - `axiom sdd kickoff seal|show [cambio]`
   - `axiom sdd gate record|show [cambio]`
   - `axiom sdd status [cambio]`
   - `axiom sdd continue [cambio]`
   - `axiom sdd archive-compose [cambio]`
   - O bien gestionar el ciclo interactivamente desde el Dashboard Web local: `axiom ui`.
5. **Verificación Formal Obligatoria:** En Axiom la verificación con tests automatizados y reporte formal (`verify-report.md`) es un pilar innegociable antes del archivado.
6. **Precondición de integración o despliegue para `archive` (INC-21):** `archive` no procede como paso inmediato tras `verify-report.md` favorable; exige evidencia de integración o despliegue registrada con `axiom sdd gate record --gate integration --decision approved --evidence-kind pr_merged|deployment|attestation [--commit <sha>]`. Un incremento ya archivado queda congelado: cualquier corrección posterior se gestiona mediante un ticket de bug o un nuevo incremento, nunca modificando directamente `openspec/changes/archive/`.

### C. Política Git Diferencial, Worktrees y Ciclo de PRs (ODD-5)
1. **Repositorio de Especificaciones (Directo a Main):** Cuando las especificaciones viven en un repositorio separado (multirepo), el repositorio `specs_repository` opera SIEMPRE en la rama principal (`main`/`master`), sin ramas ni worktrees. En este repositorio (`monorepo-embedded`, `specs_repository: openspec`) `openspec/` comparte repositorio con el código: sus artefactos van en el worktree del cambio desde la primera escritura y se integran por PR. Cada parada (las compuertas de SDD en modalidad `checkpointed`; ODD no tiene paradas) ofrece tres salidas: iterar, aprobar-publicar-y-parar y aprobar-publicar-y-seguir. «Publicar» es `axiom sdd publish`: confirma solo los documentos del cambio y sube la rama a `origin` sin forzar, y la aprobación es la autorización explícita de esa subida y de nada más (el push de código, la PR y el merge siguen siendo de la persona). Quien continúa ejecuta `git fetch origin` y `axiom branch ensure`, que adopta la rama publicada, sin PR fusionada. En el repositorio de specs de un multirepo se publica la rama de integración, sin PR.
2. **Sincronización al Inicio de Sesión del Agente:** El agente ejecuta `git fetch` en el repositorio de specs solo con autorización de la persona, salvo que haya activado `axiom autofetch enable` (interruptor personal por proyecto, apagado por defecto); con él encendido, el hook de sesión lo hace y nunca avanza ramas de cambio ni de código, ni hace push ni prune. Sin él, nunca lo hace por su cuenta al iniciar la sesión. Si la persona lo autoriza y detecta commits remotos entrantes (`behind > 0`), avisa al usuario y solicita autorización para ejecutar `git pull` antes de operar.
3. **Aislamiento Obligatorio en Worktrees (`C:\repos\axiom-wt\<slug>\axiom`):** Todo incremento o feature de código se desarrolla en un **worktree propio** fuera del repositorio principal sobre una rama nueva (`feat/<slug>` o `inc/<slug>`), y se integra exclusivamente vía **Pull Request**. Prohibido commitear o pushear directo a `main`.
4. **Mecanismo Único (`axiom branch`) y Envoltorio Local (`scripts/axiom-worktree.ps1` / `.sh`):** Las ramas y los worktrees los prepara y retira SIEMPRE el verbo del producto, nunca a mano; el script del repositorio es un envoltorio fino de `axiom branch` (necesita un `axiom` con `axiom branch` en el `PATH`: `go install ./cmd/axiom`):
   - `axiom branch ensure --cwd <checkout principal> --change <slug> --mode worktree --json` (o `scripts/axiom-worktree.ps1 new <slug>`): crea la rama `<prefijo>/<slug>` desde `origin/main` y su worktree en `axiom-wt/<slug>/axiom`, sin red; usa las rutas absolutas de su JSON como `--cwd` y con `git -C`. Un cambio ODD (documento en `odd/tasks/`) usa `-Lane odd` en `new`, `pr`, `wait` y `done`.
   - `scripts/axiom-worktree.ps1 pr <slug>`: valida cambios limpios, pushea la rama y abre el PR hacia el `prTarget` de `axiom branch status --json` con `gh pr create --fill`, sin etiquetas. La PR está lista cuando GitHub la deja fusionar: `scripts/axiom-worktree.ps1 wait <slug>` lo espera (`gh pr checks --required` no ve el obligatorio `Unit Tests` hasta que terminan los jobs que agrega); el resto es informativo y no se reejecuta. Publicar es decisión de la persona.
   - `axiom branch done --cwd <checkout principal> --change <slug>` (o `scripts/axiom-worktree.ps1 done <slug>`, que además sincroniza `main` local por `fast-forward`): confirma la fusión, desmonta el worktree y borra la rama local; nunca toca ramas remotas. Tras la PR de archivo de un cambio SDD se repite con el mismo `<slug>`, nunca con `<slug>-archive`. La rama de archivado la crean, publican y esperan `new <slug> -Archive`, `pr <slug> -Archive` y `wait <slug> -Archive`.
   En Windows el envoltorio se invoca con `powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/axiom-worktree.ps1 <verbo> <slug>`.
5. **Prohibición de Worktrees Nativos de Cliente:** Queda terminantemente prohibido usar `EnterWorktree` / `ExitWorktree` efímeros de Claude Code: crean rutas en `.claude/worktrees/`, dejan procesos huérfanos entre sesiones y no son interoperables con Antigravity, Gemini CLI u OpenCode.

---

## 2. Protocolo de Memoria Persistente (Engram MCP)

El proyecto cuenta con el servidor MCP de **Engram** conectado bajo el espacio de proyecto `axiom`.
- **Cuándo guardar (`mem_save`):** Inmediatamente tras resolver un bug, tomar una decisión de diseño, aprender una regla interna de Go/Axiom o establecer un patrón.
- **Cuándo consultar (`mem_context` / `mem_search`):** Al inicio de sesión o al retomar una funcionalidad para no perder el contexto previo.
- **Cierre de sesión (`mem_session_summary`):** Obligatorio antes de finalizar la sesión de trabajo.

---

## 3. Estándares Técnicos (Go & Arquitectura)

- **Estructura del Proyecto:**
  - `cmd/`: Puntos de entrada ejecutables (CLI de la herramienta).
  - `internal/`: Paquetes y lógica interna del sistema (agentes, modelo, pipeline, catálogo, verificadores, etc.).
  - `openspec/`: Especificaciones vivas, cambios en curso (`openspec/changes/`) y cambios archivados (`openspec/changes/archive/`).
  - `skills/`: Skills de desarrollo y flujos de trabajo de Axiom.
- **Pruebas y Calidad:**
  - `go test ./...` para pruebas unitarias.
  - `go vet ./...` para validación estática.
  - `gofmt` para formateo estándar de Go.
