# ODD: Documentación al día, idioma de los mensajes y política de versionado (f2-documentacion)

> Rama: `inc/f2-documentacion` · worktree `C:\repos\axiom-wt\f2-documentacion\axiom`. Una PR, un commit por acción.

## Objetivo

Dejar la documentación viva coherente con el producto, fijar por escrito el idioma de los mensajes de Axiom y publicar una política de versionado con notas de release agrupadas por tipo de cambio.

## Problema y porqué

- El README da cifras de agentes distintas (16 en la insignia y en el apartado de agentes; 11 en la lista de integraciones) y nada impide que vuelvan a divergir.
- Quedan menciones a gentle-ai en documentos vivos que no son rutas heredadas ni migraciones, y `odd/tasks/windows-lock-autoridad-concurrente.md` describe pruebas de `internal/reviewtransaction`, un paquete que ya no existe.
- La CLI mezcla inglés y español y ninguna norma dice en qué idioma se escribe un mensaje nuevo.
- Las notas de release salen sin agrupar: un cambio incompatible no se distingue de una corrección, y no hay una política escrita de versionado, de retirada ni de soporte.

## Decisiones

- **Cifra del README.** Axiom conoce 12 agentes (`knownAgentIDs`), pero Qwen Code no se puede elegir al instalar (`catalog.unselectableAgents`) y el README ya lo presenta como «no disponible de momento». La cifra que se anuncia es la de los agentes seleccionables: **11**. La prueba compara las cuatro cifras del README (insignia, apartado de agentes, lista de integraciones y tabla de documentación) y los enlaces de la lista con `catalog.SelectableAgents()`, que deriva de `allAgents`, y una prueba existente de `catalog` ya ata `allAgents` a `knownAgentIDs`. (Adaptación: el diseño hablaba de comparar con `knownAgentIDs` y de la línea 50 con «10»; en `main` la línea 50 ya dice 11 y la cifra correcta excluye a Qwen.)
- **gentle-ai.** Se conservan las menciones legítimas: rutas heredadas y migraciones de `~/.gentle-ai` (`docs/agents.md`, `docs/usage.md`, como `docs/rollback.md:3`), los ficheros antiguos que `sync` retira (`gentle-ai.mdc`, `gentle-ai.instructions.md`) y las rutas que escribe el paquete externo `gentle-pi` (`.pi/gentle-ai/`). Se corrigen las que presentan Axiom como versión paralela de Gentle-AI o apuntan a un clon local del original (`GEMINI.md` y la cabecera de `AGENTS.md`, que es su gemelo) y la nota de `brew` de `docs/usage.md`. `PRD.md` es el PRD del producto original, ya marcado como histórico: pasa a `docs/archive/PRD.md`, junto al `ROADMAP.md` histórico, para que la raíz del repositorio no presente otro producto.
- **L-07 (pendiente, fuera de esta PR).** El documento pertenece a otra rama; se cierra en su propia rama. `axiom branch guard` deniega editar `odd/tasks/windows-lock-autoridad-concurrente.md` desde `inc/f2-documentacion` (lo asigna a `inc/windows-lock-autoridad-concurrente`), y el coordinador de la fase 2 decidió no sortear la guarda (2026-12-04). Se cerrará con un cambio aparte sobre su propia rama (`axiom branch ensure --lane odd --change windows-lock-autoridad-concurrente`) que lo marque «Descartado: el paquete se retiró»; esa decisión es del coordinador y del usuario.
- **Idioma (F2-16).** Norma en `AGENTS.md`: los mensajes nuevos o tocados del producto (CLI, panel, errores, avisos) van en español; los códigos estables, las claves JSON, los nombres de comandos y flags y los valores de opción siguen siendo tokens en inglés. Sin migración masiva.
- **Versionado (F2-13).** Notas agrupadas por goreleaser, sin `CHANGELOG.md` versionado. El plazo de las lápidas es el que decidió P20 («Sí, borrarlas ya»): lo retirado sale sin lápidas y la limpieza manual va en una nota de retirada. Los grupos de goreleaser solo ven el asunto del commit: un cambio incompatible se marca con `!` en el asunto. Hay 5 notas de retirada (el diseño contaba 4: se añadió la de RDD).

## Alcance autorizado

- `README.md`, prueba de la cifra en `internal/catalog`.
- `GEMINI.md`, cabecera de `AGENTS.md`, `docs/usage.md`, `PRD.md` → `docs/archive/PRD.md`.
- Norma de idioma en `AGENTS.md`.
- `.goreleaser.yaml` (`changelog.groups`), prueba de los grupos en `internal/releasepolicy`, `docs/versionado.md`, `docs/releases/notas-retirada-*.md` (5).

Fuera de alcance: traducir mensajes existentes, `upgrade --to` (PR 9), los históricos (`docs/plan`, `openspec/changes/archive`, `odd/tasks/` cerrados).

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `go test ./internal/catalog -run <prueba>` y `go test ./internal/releasepolicy -run <prueba>`, `go vet` de esos paquetes.

## Entrega

`single-pr`: una PR con un commit por acción. Previsión: unas 300 líneas de autor (sin contar el traslado de `PRD.md`).

## Tareas

- [x] T1 · F2-1: cifra del README y su prueba, limpieza de gentle-ai y `PRD.md` al archivo. Commit `9f508f02d`. L-07 queda pendiente (véase Decisiones).
- [x] T2 · F2-16: norma de idioma de los mensajes en `AGENTS.md`. Commit `18365b953`.
- [x] T3 · F2-13: `changelog.groups` en goreleaser con su prueba, `docs/versionado.md` y notas de retirada alineadas. Commit `5c58af4c2`.

Ruta: T1, T2 y T3 en línea (documentación y configuración acotadas, sin decisiones abiertas).

## Criterios de aceptación

- La prueba de la cifra falla si una de las cuatro cifras del README difiere de `len(catalog.SelectableAgents())`.
- `rg -i gentle-ai GEMINI.md docs/agents.md docs/usage.md` solo devuelve rutas heredadas, migraciones o rutas del paquete `gentle-pi`; `PRD.md` ya no está en la raíz.
- `AGENTS.md` contiene la norma de idioma de los mensajes.
- La prueba de los grupos clasifica `feat!:`, `feat:` y `fix:` en el grupo esperado y `goreleaser` acepta la configuración (la valida la CI de release en `windows-artifact.yml`).
- `docs/versionado.md` enlaza las releases de GitHub y la versión mínima de `docs/manual-de-inicio.md`; cada nota de retirada indica su versión y remite a la política.

## Progreso

- 2026-12-04: revalidado contra `main` (`b99d5ae26`; la rama se rebasó después sobre `24f4875f5`). Diferencias con el diseño: la cifra es 11 y no 12 (Qwen Code no seleccionable), había un cuarto «16» en la tabla de documentación del README, y hay 5 notas de retirada. P20 (en `odd/tasks/retirar-*.md`): sin lápidas, limpieza manual en las notas de retirada.
- T1, T2 y T3 hechas. Comprobaciones: `go test ./internal/catalog -run 'TestReadmeAgentCount|TestModelKnownAgentsMatchCatalog'`, `go test ./internal/releasepolicy -run 'TestChangelogGroups|TestRepository'` y `go test ./internal/update -run 'TestGoReleaser|TestOfficialReleasePublishesWindowsZip|TestReleaseDistributionPolicy'`, en verde; `go vet` de `internal/catalog` e `internal/releasepolicy` limpio. La prueba de la cifra falla con una insignia en 16 (comprobado). `rg -i gentle-ai` en `GEMINI.md`, `docs/agents.md` y `docs/usage.md`: solo migraciones, rutas heredadas y rutas de `gentle-pi`.
- Pendiente: L-07 (otra rama).

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr f2-documentacion -Lane odd`; tras la fusión, `done`.
