# ODD: la spec viva y la documentación dejan de describir `openspec/INDEX.md` (f2-spec-sin-index)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/f2-spec-sin-index.md`. Espejo Engram: `odd/f2-spec-sin-index/tasks`.
> Rama: `fix/f2-spec-sin-index` · worktree `C:\repos\axiom-wt\f2-spec-sin-index\axiom`.

## Objetivo

Que ningún texto vigente de la spec viva ni de la documentación diga que Axiom genera, sincroniza o mantiene `openspec/INDEX.md`, retirado junto con `axiom archive sync`.

## Problema y porqué

La retirada del catálogo dejó textos que lo siguen describiendo como si existiera:

- El Propósito de `living-documentation` presenta un «generador determinista del catálogo maestro `openspec/INDEX.md`».
- RF-RID-06 (`requirement-identifiers`) cita los sintéticos de `openspec/INDEX.md` como caso real y lleva el aviso del patrón al «informe de sincronización», que ya no existe: el aviso viaja en `LivingCatalog.Warnings` (`internal/livingdoc/service.go:99`).
- RF-UPS-04 (`upstream-absorption-protocol`) protege una ruta que Axiom ya no escribe.
- `docs/plan/backlog-2026-11/` indica que `INDEX.md` «se regenera con `axiom archive sync`».

## Decisiones

- **Requisitos por delta:** RF-RID-06 y RF-UPS-04 se modifican en `## Spec viva` y se integran con `axiom archive integrate --odd f2-spec-sin-index`.
- **Propósito a mano, como en los precedentes** `5c4e6ace7` y `deca09561`: el delta solo compone bloques `### Requirement:` y no puede reescribir el Propósito.
- **Se quedan:** las líneas `(Previously: …)`, los requisitos que dicen que no se crea ni modifica `openspec/INDEX.md` y `docs/manual-de-inicio.md:657`, que ya describe la retirada.
- **Historia intacta:** `openspec/changes/archive/**`, `docs/archive/**` y `docs/audits/**`. `docs/upstream-absorption-ledger.md` es el registro durable de la absorción y no se tocó cuando RF-UPS-04 retiró `bench/`; se mantiene igual.
- **`docs/plan/`:** el plan es histórico; se anotan las menciones con la retirada sin reescribir sus decisiones.

## Alcance autorizado

`openspec/specs/living-documentation/spec.md` (Propósito), RF-RID-06, RF-UPS-04, `docs/plan/backlog-2026-11/` y este documento.

## Modo TDD

No aplica: cambio solo de documentación y spec viva. Comprobaciones: `axiom archive integrate --odd f2-spec-sin-index --check` y `go test ./internal/livingdoc/ ./internal/openspecdoc/ -count=1`.

## Tareas

- [x] T1 · Propósito de `living-documentation` sin el catálogo maestro y anotaciones en `docs/plan/backlog-2026-11/`. Ruta: inline.
- [x] T2 · Delta de RF-RID-06 y RF-UPS-04 integrada en la spec viva. Ruta: inline.

## Criterios de aceptación

- `grep -rn "INDEX.md" openspec/specs docs README.md skills` fuera de la historia solo devuelve líneas `(Previously: …)`, requisitos de no creación, el manual y anotaciones de retirada.
- La integración pasa sin errores y las pruebas de los paquetes citados siguen en verde.

## Progreso y evidencia

- T1: el Propósito de `living-documentation` nombra el catálogo de solo lectura (`axiom archive list` y el panel) en lugar del catálogo maestro; cuatro menciones de `docs/plan/backlog-2026-11/` anotadas con la retirada. `go test ./internal/livingdoc/ ./internal/openspecdoc/ -count=1` ok.
- T2: `axiom archive integrate --odd f2-spec-sin-index` compone RF-RID-06 y RF-UPS-04; una segunda pasada con `--check` da `already_integrated` en ambas. Se conserva la salida del compositor (quita el separador `---` tras RF-RID-06): restaurarlo a mano rompería la idempotencia. La búsqueda de `INDEX.md` en `openspec/specs`, `docs`, `README.md` y `skills` solo deja `(Previously: …)`, requisitos de no creación, el manual, las anotaciones del plan y el registro histórico de absorción. Pruebas de `livingdoc` y `openspecdoc` ok.

## Commits

- T1: `3f60d9c60` docs(spec): quitar openspec/INDEX.md del propósito de living-documentation y del plan
- T2: `91d716a69` docs(spec): integrar la spec viva sin openspec/INDEX.md en RF-RID-06 y RF-UPS-04 (incluye el residuo `REQ-30.1` de la delta en `internal/idmigration/residues.yaml`)

## Siguiente paso

PR y cierre.

## Spec viva

### Capacidad: requirement-identifiers

```openspec
## MODIFIED Requirements

### Requirement: El Identificador Sintético de la Documentación Viva Nunca se Confunde con un Identificador Válido (RF-RID-06)

Cuando un requisito indexado por la documentación viva (`internal/livingdoc`) no lleva identificador válido en su encabezado, el índice DEBE asignarle un identificador sintético que NO sea un identificador válido de ningún patrón declarable (RF-RID-03). El sintético es `REQ-<capacidad>-<ordinal>` cuando el nombre de la capacidad contiene al menos una letra minúscula ASCII (todos los casos reales) y `req-<capacidad>-<ordinal>` en otro caso. Como todo identificador válido carece de minúsculas (RF-RID-03, regla 3) y todo sintético contiene al menos una, ambos espacios son disjuntos por construcción, sin depender del patrón del proyecto. La lectura del identificador del encabezado DEBE hacerse por el puerto con el patrón efectivo, y la lectura laxa del identificador final `(<literal inicial>…)` de un título no valida, como hoy. Un requisito con identificador válido conserva ese identificador en el índice. Con el patrón por defecto y las specs actuales, los identificadores del índice no cambian. `livingdoc` obtiene el patrón del workspace; sin workspace usa el defecto. Si el patrón no es accesible (`SDDErr` o `ParseErr`), `livingdoc`, que es informativo, usa el defecto y añade un aviso a los avisos del catálogo (RF-LDO-03 de `living-documentation`) en lugar de fallar.
(Previously: el requisito citaba como caso real los sintéticos de `openspec/INDEX.md` y llevaba el aviso del patrón al informe de sincronización; Axiom deja de generar ese índice y el aviso viaja en los avisos del catálogo)

#### Scenario: Un encabezado con identificador válido lo conserva

- **DADO** un requisito `### Requirement: Cobro con IVA (REQ-30.1)` en la capacidad `facturacion` y el patrón por defecto
- **CUANDO** se indexa
- **ENTONCES** el identificador del índice es `REQ-30.1`

#### Scenario: Un encabezado con identificador del patrón declarado lo conserva

- **DADO** el patrón `RF-<DOM>-<NN>` y un requisito `### Requirement: Alta de usuario (RF-USU-01)` en la capacidad `usuarios`
- **CUANDO** se indexa
- **ENTONCES** el identificador del índice es `RF-USU-01`

#### Scenario: Un encabezado sin identificador recibe uno sintético no válido

- **DADO** un requisito `### Requirement: Cobro con IVA` en la capacidad `facturacion`, con el patrón por defecto
- **CUANDO** se indexa
- **ENTONCES** el identificador sintético es `REQ-facturacion-<ordinal>`
- **Y** no es válido según el patrón por defecto

#### Scenario: El sintético no es válido con un patrón declarado

- **DADO** el patrón `RF-<DOM>-<NN>` y un requisito sin identificador en la capacidad `usuarios`
- **CUANDO** se indexa
- **ENTONCES** el identificador sintético no es válido según `RF-<DOM>-<NN>`
- **Y** no es igual a ningún identificador válido existente del proyecto

#### Scenario: Una capacidad sin minúsculas recibe un sintético con prefijo en minúsculas

- **DADO** un requisito sin identificador en una capacidad llamada `USU`
- **CUANDO** se indexa
- **ENTONCES** el identificador sintético empieza por `req-` y no es válido según ningún patrón declarable

#### Scenario: El sintético es estable entre ejecuciones

- **DADO** el mismo documento indexado dos veces
- **CUANDO** se comparan los identificadores sintéticos
- **ENTONCES** son idénticos

#### Scenario: Un identificador de otro patrón en el encabezado recibe un sintético

- **DADO** el patrón `RF-<DOM>-<NN>` y un requisito `### Requirement: Cobro (REQ-30.1)` en la capacidad `facturacion`
- **CUANDO** se indexa
- **ENTONCES** el identificador del índice es un sintético y no `REQ-30.1`

#### Scenario: El sintético no se confunde en la comprobación de identificadores

- **DADO** un índice con un identificador sintético
- **CUANDO** `isoevidence` o `livespec` consultan su validez
- **ENTONCES** ninguno lo considera un identificador válido ni lo cuenta en una serie

#### Scenario: Un patrón inaccesible solo avisa en `livingdoc`

- **DADO** un `axiom.yaml` con un bloque `sdd:` inválido
- **CUANDO** se lee el catálogo de la documentación viva
- **ENTONCES** se indexa con el patrón por defecto
- **Y** los avisos del catálogo llevan uno que nombra el error del patrón
- **Y** la lectura no falla por ese motivo
```

### Capacidad: upstream-absorption-protocol

```openspec
## MODIFIED Requirements

### Requirement: Rutas protegidas fuera de alcance (RF-UPS-04)

Ninguna tanda de absorción DEBE contener ficheros bajo `internal/hub/` u `openspec/config.yaml`. Un diff que toque cualquiera de esas rutas DEBE rechazarse y detener el incremento hasta el último estado verde.
(Previously: el segundo párrafo prohibía ficheros bajo `bench/` salvo una tanda de reconciliación del corpus; el módulo `bench/` se retira (C-01-e, P21).)
(Previously: la lista protegía también `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Diff que toca una ruta protegida rechazado
- **DADO** una tanda cuyo diff incluye un fichero bajo `internal/hub/`
- **CUANDO** se evalúa la tanda para su cierre
- **ENTONCES** se rechaza
- **Y** se revierte hasta el último estado verde
```
