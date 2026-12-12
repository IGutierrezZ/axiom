# ODD: specs de la ronda 4 (S51)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/specs-ronda-4.md`.
> Espejo de recuperación en Engram: topic `odd/specs-ronda-4/tasks`, proyecto `axiom`.

Ronda 4 de correcciones tras la prueba F7.3 de migración de KVP25. Hallazgos: **H-166** y **H-173** (`corregir`, P3, solo spec viva).

## Objetivo

Que la spec viva no deje restos ni huecos de rondas anteriores: RF-HUB-11 (`multi-project-hub`) cita el área de preámbulo del plan de áreas, y `spec-baseline-integration` deja de resumir requisitos de la baseline retirada.

## Problema y porqué

- **H-166.** El plan de áreas del alta propone el área `<documento>#:preambulo` (RF-ADP-10 de `openspec-adoption`, que ya cita RF-HUB-11), pero RF-HUB-11, que describe ese plan, solo habla de áreas H2 y de documentos enteros.
- **H-173.** `spec-baseline-integration` conserva la tabla «Requerimientos de un vistazo» con los identificadores heredados de la serie 24 de la baseline retirada; de sus requisitos solo queda RF-BAS-01.

## Exploración

- `openspec/specs/multi-project-hub/spec.md:394-425` (en `7916e301a`, tras #517): RF-HUB-11 con su línea `(Previously: …)` y cinco escenarios; ninguno nombra `#:preambulo`.
- `openspec/specs/openspec-adoption/spec.md:745`: RF-ADP-10 ya exige que el plan de áreas del alta (RF-HUB-11) proponga `<documento>#:preambulo` con el título «Preámbulo» detrás de las áreas H2.
- `openspec/specs/spec-baseline-integration/spec.md:38-58`: la tabla de resumen, con 19 identificadores heredados; el único requisito vivo es RF-BAS-01 (`:74`).
- `internal/idmigration/residues.yaml:226-230`: la entrada de residuos de esa spec declara los 19 tokens con alcance `all`. `checkResidues` (`internal/idmigration/residues_test.go:332-343`) falla si un token declarado deja de aparecer, así que la entrada se reduce a los que siguen citados fuera de la tabla (`Propósito` y `Términos`, `:10`, `:21`, `:26`).
- Mismo patrón en el resto de `openspec/specs/`: ninguna otra spec tiene una tabla «de un vistazo» con identificadores que no existan como requisitos. Las citas heredadas que quedan en `Propósito` y `Términos` de `spec-baseline-integration` van a candidatos (fuera de la decisión del triaje, que solo retira la tabla).

## Decisiones

- Decisiones del usuario (TRIAJE.md › «Ronda 4»): enmendar RF-HUB-11 con «(Previously: …)» y retirar la tabla de resumen.
- RF-HUB-11 se enmienda por la spec viva de este documento (MODIFIED) y `axiom archive integrate --odd`; la tabla, que no es un requisito, se retira con una edición directa de la spec.

## Alcance autorizado

- `openspec/specs/multi-project-hub/spec.md` (vía `axiom archive integrate --odd`), `openspec/specs/spec-baseline-integration/spec.md`, `internal/idmigration/residues.yaml` (solo la entrada de esa spec) y este documento.

## Modo TDD

- Desactivado: cambio solo de spec, sin código de producción. Sin `go test`, `go build` ni `go run` en local (regla del usuario del 2026-12-10). Las guardas (`TestRepositoryLegacyIDResidues` y la validación de la spec viva) se comprueban en la CI de la PR.

## Entrega

- `single-pr`, un commit por tarea. PR a mano (`gh pr create`), `wait`, merge con merge commit y `done`.

## Tareas

- [x] **T1 · H-173: retirar la tabla heredada** — quita «Requerimientos de un vistazo» de `spec-baseline-integration` y reduce su entrada de `residues.yaml` a los tokens que siguen citados. Ruta: inline (unidad pequeña, sin motivo de delegación).
- [x] **T2 · H-166: RF-HUB-11 cita el área de preámbulo** — delta MODIFIED en `## Spec viva`, integrada con `axiom archive integrate --odd specs-ronda-4`. Ruta: inline.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## MODIFIED Requirements

### Requirement: El Alta de Proyecto Muestra el Informe de Adopción y la Instrucción (RF-HUB-11)

Tras el alta de un proyecto (`/api/projects/init` o `axiom init`), el dashboard y la salida de `axiom init` DEBEN mostrar el informe de orígenes de migración y de candidatos a `technical_context` (RF-HUB-10) junto con la instrucción para lanzar la adopción desde el agente. El alta DEBE proponer un área por sección H2 de cada origen Markdown, identificada por `<documento>#<ancla>`, y un área por documento entero cuando el origen no tiene secciones H2 o no es Markdown; cada área lleva su título, su recuento de unidades y el cambio propuesto `adopcion-<sección>` (o `adopcion-<documento>` para un documento entero), con el nombre del documento antepuesto cuando dos áreas darían el mismo cambio. Detrás de las áreas H2 de cada documento que tiene preámbulo (RF-ADP-10 de `openspec-adoption`), el alta DEBE proponer el área `<documento>#:preambulo`, con el título «Preámbulo», su recuento de unidades y su cambio propuesto, de modo que adoptar todas las áreas de un documento cubra todas sus unidades. La instrucción DEBE proponer adoptar **por áreas**, un cambio SDD por área y nunca un único cambio para todo el repositorio: DEBE enumerar las áreas, hasta ocho, con el cambio de cada una, y DEBE dar la orden `axiom archive adopt scan --path <maestra> --source <área> --change <cambio>` con un ejemplo concreto, la comprobación por área con `axiom archive adopt check` y que un documento de los avisos se adopta como área propia con `--source`. El dashboard y `axiom init` DEBEN mostrar las áreas agrupadas por documento, cada una con su cambio. Ni el dashboard ni `axiom init` DEBEN ejecutar modelos ni crear ningún cambio de adopción: solo muestran el informe y la instrucción. Con un informe sin orígenes NO DEBEN mostrar la instrucción de adopción.
(Previously: el plan de áreas solo citaba las áreas H2 y los documentos enteros, sin el área de preámbulo `<documento>#:preambulo`; antes aún, solo el dashboard mostraba el informe, las áreas y la instrucción, y `axiom init` no los imprimía)

#### Scenario: Informe e instrucción por áreas tras el alta
- **DADO** un alta de proyecto cuyo directorio contiene el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard muestra el informe con el origen y una instrucción por áreas con `--source 'docs/requisitos.md#rf-001-alta-de-usuario' --change adopcion-rf-001-alta-de-usuario` (el `#` va entrecomillado para la shell)
- **Y** no se crea ningún cambio de adopción ni se ejecuta ningún modelo

#### Scenario: Varias áreas, un cambio por área
- **DADO** un alta con orígenes en `specs/dominio-a/`, `specs/dominio-b/` y `prd.md` en la raíz
- **CUANDO** el alta termina con éxito
- **ENTONCES** la instrucción enumera las áreas de los tres documentos con su cambio propuesto, sin repetir ningún nombre de cambio
- **Y** no propone un único cambio para todo el repositorio

#### Scenario: El plan propone el área de preámbulo
- **DADO** un alta cuyo origen `docs/requisitos.md` tiene una H1 con introducción antes de sus dos secciones H2
- **CUANDO** el alta termina con éxito
- **ENTONCES** el plan propone las dos áreas H2 y, detrás, `docs/requisitos.md#:preambulo` con el título «Preámbulo» y su cambio propuesto

#### Scenario: El modal agrupa por documento
- **DADO** un informe con áreas de dos documentos
- **CUANDO** el dashboard muestra el modal de adopción
- **ENTONCES** cada documento aparece una vez con sus áreas debajo

#### Scenario: Informe vacío
- **DADO** un alta de proyecto sin orígenes candidatos
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard no muestra la instrucción de adopción

#### Scenario: `axiom init` imprime el plan de áreas
- **DADO** una carpeta con el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** se ejecuta `axiom init` en ella
- **ENTONCES** la salida lista `docs/requisitos.md` con sus áreas, entre ellas las de los cambios `adopcion-rf-001-alta-de-usuario` y `adopcion-rf-002-baja-de-usuario`
- **Y** imprime la instrucción para el agente con `axiom archive adopt scan`
```

## Candidatos a hallazgo

- **Citas heredadas fuera de la tabla en `spec-baseline-integration`.** `Propósito` (`:10`) y `Términos` (`:21`, `:26`) siguen citando cinco requisitos de la serie 24 de la baseline retirada, que ya no existen; el triaje solo decidió retirar la tabla. Decidir si se reescriben esas frases sin las citas (y se retira la entrada de `internal/idmigration/residues.yaml`) o si toda la spec, que solo conserva RF-BAS-01, se reubica.

## Progreso

- 2026-12-12: exploración hecha y documento creado.
- 2026-12-12: T1 hecha (`2b0c38324`): tabla retirada; la entrada de `residues.yaml` queda con los cinco tokens que siguen citados (comprobado con `grep`). La guarda de residuos, en la CI.
- 2026-12-12: T2 hecha: `axiom archive integrate --odd specs-ronda-4` compuso `multi-project-hub` (RF-HUB-11 modificado, con un escenario nuevo del área de preámbulo). Sin identificadores heredados en este documento ni en la delta (`grep`).

## Siguiente paso

- PR, CI, merge y `done`.
