# ODD: guía de migración desde un SDD propio (guia-migracion-sdd-propio)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/guia-migracion-sdd-propio.md`. Espejo Engram: `odd/guia-migracion-sdd-propio/tasks`, proyecto `axiom`.
> Rama: `inc/guia-migracion-sdd-propio` · worktree `C:\repos\axiom-wt\guia-migracion-sdd-propio\axiom`.

Tipo: incremento

## Objetivo

Escribir en `docs/` una guía para migrar a Axiom un proyecto que ya tiene su propio SDD (agentes y skills propios, incrementos y bugs en carpetas con estados, un registro maestro y una spec en documentos), con el comportamiento corregido que ya está en `main` tras las olas 1 y 2 del plan KVP25. Sesión S13 (ola 3, documentación): H-04, H-07, H-12, H-16, H-17, H-58, H-05, H-26 y H-59.

## Problema y porqué

- **H-04.** `archive adopt` cubre requisitos sueltos en documentos, pero no hay un camino para un SDD previo completo.
- **H-07.** No se dice qué se versiona de lo que genera `sync`; en multirepo todo va a la maestra, que no se versiona, y `.mcp.json` lleva rutas absolutas de cada persona.
- **H-12, H-16, H-17, H-26.** Aprobación de MCP de proyecto, skills de dominio y coexistencia con el SDD previo, modelo de ramas del equipo con `{task_ref}`, alias lógicos del contexto técnico: cada uno es un paso que la persona descubre a tropiezos.
- **H-58, H-05, H-59.** Orden de la adopción (el área antes que sus bugs) y conversión del trabajo en vuelo al retomarlo, con su rama.

## Alcance autorizado

- Documento nuevo en `docs/` y enlaces desde `README.md` y `docs/manual-de-inicio.md`.
- Correcciones de `docs/manual-de-inicio.md` y `docs/usage.md` si contradicen la guía.
- Sin código de producción. Ningún dato real de la prueba: los nombres de repositorios, work items y áreas son sintéticos.

## Exploración (código de `main` `76bf71f1e`)

- **Sitio.** Las guías temáticas en castellano viven en la raíz de `docs/` (`docs/privacidad.md`, `docs/versionado.md`) y se enlazan desde la tabla «Documentation» de `README.md:164-178`. La migración de requisitos se cuenta en `docs/manual-de-inicio.md:693-699` («Compatibilidad y Migración») y `:730-755` («Adopción de Requisitos Previos»). La guía va en `docs/migracion-sdd-propio.md` y enlaza a esas secciones en vez de repetirlas.
- **Alta multirepo por CLI (S06).** Banderas `--specs-repo`, `--integration-branch`, `--role`, `--role-tech` (`cmd/axiom/main.go:1709-1713`), documentadas en `docs/manual-de-inicio.md:149-167`, con el commit local de `axiom.yaml` y el aviso de `status`/`doctor` mientras siga sin versionar. `.gates.lock` va a `.git/info/exclude` (`internal/state/project_ignore.go:59-68`).
- **Qué se versiona (H-07).** En multirepo `setup` escribe en la maestra (`.claude/`, `.github/`, `.agents/`, `.mcp.json`, `.axiom/`, `.engram/config.json`), que no es un repositorio (`docs/manual-de-inicio.md:190-200`, `:228-236`). La entrada MCP `azure-devops` es `node <~/.axiom/mcp/azure-devops/<versión>/…> <organización> -d …` (`internal/components/mcp/azuredevops.go:37-52`, `azuredevops_install.go:171`): ruta absoluta del HOME de cada persona. `.axiom/state.json` va a `info/exclude` (`project_ignore.go:149-153`); `.claude/settings.local.json` es personal (`docs/manual-de-inicio.md:235`).
- **Aprobación de MCP (H-12, S07).** `doctor` comprueba `project:mcp_approval` solo con Claude Code instalado; avisa con los servidores sin aprobar y el remedio `/mcp` o `enabledMcpjsonServers` en `.claude/settings.local.json` (`internal/cli/doctor_engram_approval.go:96-120`, `internal/doctor/doctor.go:22-24`, también `project:git_identity` y `project:code_workspace`).
- **Skills de dominio (H-16, S10).** `workspace.skill_roots` relativas a la maestra (`docs/manual-de-inicio.md:342`). El registro solo lee un nivel, `<raíz>/<skill>/SKILL.md` (`internal/skillregistry/registry.go:416-435`): una carpeta por categorías (`skills/back/<skill>`) se declara categoría a categoría. La nota de `setup`/`sync` solo busca en el repositorio de specs y en los de rol (`internal/cli/project_skill_hints.go:65-105`): el repositorio del SDD previo no aparece si no es de rol. `go-testing` se filtra por `roles.*.tech` (`docs/manual-de-inicio.md:344`).
- **Ramas (H-17).** `branch_template` y sus siete variables en `docs/usage.md:534-573`. `{task_ref}` exige la Task vinculada (`internal/branch/template_refusal.go:28-38`), y `integrations tasks create|bind` exige el plugin activo (`internal/cli/integrations_tasks.go:45`): con el plugin desactivado la rama de rol queda pendiente y la salida es `axiom branch ensure --branch <rama>` (`docs/usage.md:567`).
- **Adopción por áreas (S05, S12).** `adopt scan --source`, exclusiones por defecto y tope de 2000 ficheros (`docs/manual-de-inicio.md:740-744`); `adopt check` acotado al alcance (`:751`); `sdd.id_pattern` como lista y `sdd.legacy_sources` (`:512-525`). En multirepo, el cambio de adopción se sella con `--role spec-only` (`internal/kickoff/args.go:658-683`, `docs/manual-de-inicio.md:838`). El aviso de `init` propone un cambio por área (`internal/hub/init.go:455-470`).
- **Bugs tras adoptar (H-58).** La ruta «requisito existente» del perfil de bug cita un requisito de `openspec/specs/` (`docs/manual-de-inicio.md:532-538`): sin el área adoptada solo queda la ruta con delta, que crea requisitos duplicados del legado.
- **Conversión al retomar (H-05, H-23, H-59, S08).** `--legacy-ref` en `kickoff seal` (`internal/kickoff/args.go:138`, `:713-715`), aviso de marcar el original como migrado (`docs/manual-de-inicio.md:838`). Adopción de rama con `ensure --branch` antes de sellar, o `git cherry-pick -x` si arrastra commits ajenos; sin `--adopt-branch` (`docs/manual-de-inicio.md:256`; búsqueda de `adopt-branch` en `internal`, `cmd` y `docs`: sin resultados).
- **Alias del contexto técnico (H-26).** No hay forma de declarar alias: cada modo solo tiene `entry` y `paths` (`internal/workspace/declarations.go:16-25`). Las rutas de `technical_context` son relativas al `axiom.yaml` (`docs/manual-de-inicio.md:759`). La reescritura es un cambio de la documentación mantenida, a mano.
- **Tareas diferidas (S09).** Marca `[diferida: <motivo>]` sin quitar la casilla; cierre con `integration` y `--evidence-kind deployment` (`docs/usage.md:730-738`, nota de S09).
- **¿Contradicciones con la guía?** H-64 (`docs/manual-de-inicio.md:494` sobre `adopt check` y el patrón) ya está corregido en `main`: la frase actual está en `docs/manual-de-inicio.md:527` y coincide con `internal/cli/archive_adopt.go:391` (`projectIDPattern`). `docs/manual-de-inicio.md:693-699` («Compatibilidad y Migración») no menciona la adopción ni el SDD previo: se completa con el enlace a la guía.

## Decisiones

- Guía nueva `docs/migracion-sdd-propio.md`, en castellano, con forma de recorrido: camino rápido, una sección por fase de la migración y una lista de comprobación final. Cada sección remite al manual para el detalle en vez de duplicarlo.
- Ejemplo sintético inspirado en la prueba: maestra `proyecto/`, repositorio de specs `repo-specs`, código `repo-api` y `repo-web`, repositorio del SDD previo `repo-sdd-previo`, work items `US-1001` y `BUG-2002`.

## Tareas

Ruta: inline en todas (documentación, sin disparador de delegación: lectura dentro del presupuesto y unidades pequeñas).

- [ ] T1. Guía: alta, versionado tras `sync`, MCP y skills (H-04, H-07, H-12, H-16).
- [ ] T2. Guía: ramas, adopción por áreas, conversión al retomar, alias y tareas diferidas (H-17, H-58, H-05, H-59, H-26).
- [ ] T3. Enlaces desde `README.md` y `docs/manual-de-inicio.md` y corrección de lo que contradiga.
- [ ] T4. Cierre: pruebas localizadas, `archive integrate --odd`, PR.

## Comprobaciones

- Revisión de enlaces relativos de la guía (que cada ancla exista en el fichero destino).
- Búsqueda de datos reales de la prueba en lo escrito (nombres, IDs, correos).
- `scripts/pre-pr-check.sh` (lo ejecuta `pr`).

TDD: desactivado (sin configuración en `axiom.yaml`); trabajo solo de documentación.

## Impacto en la spec

Sin impacto en la spec
Motivo: solo documentación; describe comportamiento ya especificado por S05–S12.

## Progreso

- Exploración hecha. Siguiente: T1.

## Candidatos a hallazgo

## Verificación en F7
