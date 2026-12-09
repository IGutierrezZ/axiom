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

- [x] T1. Guía: alta, versionado tras `sync`, MCP y skills (H-04, H-07, H-12, H-16). Commit `e49996ff7`.
  - Durante la redacción se corrigió con el código: `project:code_workspace` avisa si la maestra no está entre las raíces (no si no es la primera) (`internal/cli/vscode_code_workspace.go:41-72`).
- [x] T2. Guía: ramas, adopción por áreas, conversión al retomar, alias y tareas diferidas (H-17, H-58, H-05, H-59, H-26). Commit `fba533e19`.
  - Corregido con el código: sin work item `{kind}` vale `feature` y no falla (`internal/branch/engine/template_values.go:71-92`); solo `{ref}` y `{task_ref}` se niegan (`internal/branch/template_refusal.go:20-48`). La propuesta de áreas la devuelve el alta en `adoption_instruction` (panel), no la salida de texto de `init` (`internal/hub/init.go:332`, `internal/hub/types.go:120-122`).
- [x] T3. Enlaces desde `README.md` y `docs/manual-de-inicio.md` y corrección de lo que contradiga. Commit `4dc11b7dc` (incluye el cambio de nombres de ejemplo que recordaban a la prueba).
  - `docs/manual-de-inicio.md` («Compatibilidad Directa») decía que Axiom lee de forma nativa cualquier spec en Markdown: solo la de formato OpenSpec. Corregido.
  - Alta multirepo del manual: añadido cómo se incorpora la segunda persona (puntero a mano, no `init`).
  - H-64 ya estaba corregido en `main` (`docs/manual-de-inicio.md:527`); `docs/usage.md` no contradice la guía (`:280-282` coincide con `doctor`).
- [x] T4. Cierre: pruebas localizadas, `archive integrate --odd`, PR.

## Comprobaciones

- Enlaces y anclas de `docs/migracion-sdd-propio.md` con un comprobador en proceso (node, fuera del repositorio, validado con un ancla rota): sin fallos. Los nuevos enlaces del manual y del README apuntan a anclas existentes.
- Búsqueda de `kvp`, `5693`, `5978`, `6780`, nombres de área y títulos reales en la guía: sin resultados.
- `go test ./internal/workspace -run 'TestDocs|Manual|TestExample'` (pines del manual): ok. `go test ./internal/catalog -run TestReadme` (README): ok.
- `axiom archive integrate --odd guia-migracion-sdd-propio --check`: «No había nada que integrar: la spec viva no cambia».
- `scripts/pre-pr-check.sh`: lo ejecuta `pr`.

TDD: desactivado (sin configuración en `axiom.yaml`); trabajo solo de documentación.

## Impacto en la spec

Sin impacto en la spec
Motivo: solo documentación; describe comportamiento ya especificado por S05–S12.

## Progreso

- T1–T4 hechas. Siguiente: PR, CI, merge y `done`.

## Candidatos a hallazgo

- **C1. `axiom init` de la segunda persona sobrescribe el `axiom.yaml` versionado.** Sin puntero en la maestra, `inspectOwnMarkers` solo mira `.axiom-workspace` y `<maestra>/axiom.yaml` (`internal/hub/init.go:99-119`); con `--specs-repo repo-specs` y el `repo-specs/axiom.yaml` ya clonado, `willWriteConfig` da `true` (`internal/hub/init_validate.go:164-168`) y `Init` escribe un `axiom.yaml` regenerado en el repositorio de specs, sin `--force` (`init.go:248-253`). La guía lo esquiva con el puntero a mano; lo correcto sería que `init` detecte el `axiom.yaml` del repositorio de specs y solo escriba el puntero. Reproducido con una prueba en proceso temporal (no versionada) en `internal/hub`: con un `repo-specs/axiom.yaml` previo y sin puntero, `Init` devuelve `AlreadyExisted=false`, lo lista en `CreatedFiles` y el contenido del equipo desaparece. Git lo recupera si estaba commiteado, pero el alta no avisa.
- **C2. La adopción por áreas no baja de un documento.** `--source` acepta documento o carpeta; un documento grande con varios dominios (el caso de F4) se adopta entero o se parte antes a mano. F7 prevé adoptar solo el área RF-DOC de ese documento: con `--source <documento>`, `adopt check` exigirá la cobertura de todo el documento o su `## Descartado`.
- **C3. La nota de `skill_roots` no ve el repositorio del SDD previo.** Solo busca en el repositorio de specs y en los de rol (`internal/cli/project_skill_hints.go:73-78`) y un nivel por carpeta (`holdsSkills`, `:108-122`): las skills por categorías (`skills/back/<skill>`) de un repositorio que no es de rol nunca se proponen.
- **C4. `{kind}` sin work item vale siempre `feature`.** Con el plugin desactivado, un bug convertido no puede dar `fix/…` por plantilla; solo con `--branch`.

## Verificación en F7

- Segunda persona: clonar, escribir el puntero, `axiom project add`, `axiom setup` y `axiom doctor` sin avisos de proyecto, sin ejecutar `init`.
- Seguir la guía de punta a punta en la copia (pasos 1–9) y anotar cada paso que no coincida con lo que hace Axiom.
- BUG en vuelo: adopción del área antes de convertir, `ensure --branch` antes de sellar, `--legacy-ref` y marca del original.
- Alias del contexto técnico reescritos (H-26) y QA diferida con la marca.
