# ODD: `sdd.id_pattern` como lista y numeración que respeta el legado (id-pattern-lista)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/id-pattern-lista.md`. Espejo Engram: `odd/id-pattern-lista/tasks`, proyecto `axiom`.
> Rama: `inc/id-pattern-lista` · worktree `C:\repos\axiom-wt\id-pattern-lista\axiom`.

## Objetivo

Que un proyecto con varias series de identificadores vivas (por ejemplo `RF-<DOM>-<NNN>` de dominio y `RF-<n>-<NN>` por historia) las declare todas en `sdd.id_pattern`, con la primera como patrón canónico de los identificadores nuevos, y que la numeración al integrar no reutilice los números que el legado aún no adoptado ya usa. Hallazgos H-15 y H-24 de la prueba de migración (unidad U4b del triaje, sesión S12).

## Problema y porqué

- **H-15.** `sdd.id_pattern` admite una única plantilla: con dos series vivas, una queda sin reconocer (4261 identificadores sin cubrir en la prueba), y `adopt check` da `pattern_undeclared` y `foreign_id_conflict` por la otra.
- **H-24.** `nextFree` (y la asignación de provisionales) solo ve `openspec/specs/` y las deltas activas. Mientras un área del legado no se adopta, un cambio nuevo numera `prov:TIM:1..6` desde `RF-TIM-01` aunque el documento legado ya use `RF-TIM-001..004`.

## Decisiones

- Del triaje (`C:\repos\kvp25-migracion\TRIAJE.md`, decisión 2026-12-08 sobre H-15): `sdd.id_pattern` admite una lista; se reconocen todas las series al adoptar y al buscar repetidos, y los identificadores nuevos siguen el patrón canónico, el primero de la lista.
- **Patrón compuesto en `reqid`.** `reqid.ParseList(plantillas)` devuelve un único `reqid.Pattern` con alternativas: reconoce un identificador si casa con cualquiera (la primera que case fija su serie y su número), y todo lo que fabrica (plantilla, notaciones, provisionales, series nuevas) usa la canónica. `Format` compone con el relleno de la alternativa de la serie. Así los once consumidores de `Declarations.IDPattern()` reconocen todas las series sin cambiar de firma, y `Template()` sigue siendo estable (la traza de `livespec/trace.go:83` compara con ella).
- **H-24: se leen los IDs del origen declarado, no se reservan rangos.** Reservar rangos exige que la persona conozca y mantenga a mano los números de cada serie; leerlos del legado es automático. El inventario de adopción no basta: con la adopción por áreas (S05) un área sin empezar no tiene inventario. Nueva clave `sdd.legacy_sources` (lista de documentos o carpetas, relativas al workspaceRoot) con el legado aún no adoptado. Al integrar (`archive integrate --odd` y `sdd archive integrate`), sus identificadores válidos para el patrón **ocupan números** en el asignador: los provisionales y el «siguiente número libre» los saltan. No cuentan como identidad ni como repetidos: adoptar un requisito del legado con su mismo ID sigue siendo legítimo.
- La lectura del legado reutiliza las reglas de `adopt scan --source` (mismas exclusiones, tope y extensiones; solo los orígenes de texto aportan identificadores), con el patrón del proyecto en lugar de la expresión fija de identificadores ajenos.

## Alcance autorizado

- `internal/reqid/`, `internal/workspace/` (bloque `sdd:`), `internal/livespec/registry.go`, `internal/adoption/` (lectura de IDs del legado), `internal/cli/archive_integrate.go`, `internal/cli/sdd_archive_integrate.go`, `internal/settings/` y `internal/dashboard/assets/js/core/settings.js` (edición de la lista en Ajustes), con sus pruebas.
- Documentación: `docs/manual-de-inicio.md`, `docs/usage.md`, `axiom.example.yaml`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false` y no hay configuración de sesión: comprobaciones funcionales con `go test` localizado (`-run`) en los paquetes tocados; `scripts/pre-pr-check.sh` antes de la PR; la suite entera, en la CI. Cada hallazgo se reproduce primero con una prueba que falla (RED), como pide el encargo. No se compilan binarios sueltos (Cortex).

## Entrega

`single-pr`, un commit por tarea. Previsión: unas 900 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Exploración (código de `main` `881ed7e2e`)

- **H-15 confirmado.** `internal/workspace/sdd.go:107-117` (`sddPattern`) rechaza todo lo que no sea un escalar de texto, y RF-RID-01 (`openspec/specs/requirement-identifiers/spec.md:26`) lo exige: «un valor de `id_pattern` que no sea un escalar de texto (lista, …) DEBEN reportarse como error». `SDDConfig.IDPattern` (`sdd.go:19`) y `Declarations.IDPattern()` (`declarations.go:63-74`) llevan un solo `reqid.Pattern`. `reqid.Pattern` (`internal/reqid/reqid.go:18`) envuelve una única plantilla compilada; `Valid`, `Series`, `Number`, `InTitle`, `Scan`, `TrailingCandidate` y `Format` (`reqid.go:73-201`) solo miran esa.
- **H-24 confirmado.** `internal/livespec/plan.go:364-379` (`nextFree`) parte de `reg.NextFree(series)`; el registro (`internal/livespec/registry.go:75-126`, `LoadRegistry`) solo indexa `<planningHome>/specs/*/spec.md` y las deltas de `changes/*`. Nada lee el legado.
- **¿Dónde más pasa? (patrón único).** Consumidores de `IDPattern()`: `internal/cli/idpattern.go:17`, `internal/sddstatus/requirements.go`, `internal/cli/archive_adopt.go`, `internal/cli/sdd_archive_check.go`, `internal/sddstatus/acceptance_tests.go` y otros; todos reciben un `reqid.Pattern`, así que un patrón compuesto los cubre a la vez. Mensajes que citan `Template()`: `internal/adoption/adoptcheck/check_ids.go:234` (`pattern_undeclared`), `check.go:211,221`, `internal/livespec/plan.go:359`, `internal/isoevidence/reqid.go:60,127`, `internal/reqtrace/id.go:49`. Ajustes: `internal/settings/catalog.go:123` declara `sdd.id_pattern` como `TypeString`; con una lista, `valueOf` (`internal/settings/document.go:228-258`) la muestra en crudo y la pantalla no la puede editar.
- **¿Dónde más pasa? (numeración).** Los asignadores que fabrican números son los de `archive integrate --odd` (`internal/cli/archive_integrate.go:92`) y `sdd archive integrate` (`internal/cli/sdd_archive_integrate.go:109`); los otros `LoadRegistry` (`archive_check_ids.go:61`, `sdd_archive_integrate.go:133`, `adoptcheck/check.go:260`) solo comprueban. El escaneo de adopción extrae los IDs ajenos con una expresión fija (`internal/adoption/scan.go:46`, `foreignIDPattern`) que corta `RF-5008-01` en `RF-5008`: no sirve para numerar; hay que usar el patrón del proyecto sobre el texto.
- **Restricciones.** `compileTemplate` está en la línea base de tamaños con 151 líneas (`.size-baseline.txt:45`): no puede crecer. `provisional.go:295` y `allocate.go` (`buildSeries`) recorren `p.get().segs`: con la canónica en el compuesto, los provisionales y las series nuevas siguen la canónica sin tocarlos.
- **Validez del triaje.** Se mantiene: la lista resuelve H-15 sin unificar series, y con el patrón compuesto la lectura del legado reconoce todas sus series (H-24).

## Tareas

- [x] T1 · H-15: patrón compuesto en `reqid` (`ParseList`), con reconocimiento de todas las alternativas y fabricación con la canónica. Ruta: inline.
  - `reqid.ParseList` y `Pattern.Templates` (`internal/reqid/list.go`); `compiled.alts` guarda las plantillas, la canónica primero, y los demás campos son los de la canónica, así que provisionales (`provisional.go:295`), series nuevas (`allocate.go`, `buildSeries`), `Template`, `Compact` y `SeriesCompact` siguen la canónica sin tocarlos.
  - `Valid`, `Series` y `Number` usan la primera plantilla que encaja; `InTitle` toma el último `(ID)` válido de cualquiera; `Scan` reúne los candidatos de todas (en una posición gana el válido, y un candidato dentro de otro no cuenta); `TrailingCandidate` prueba cada una; `Format` usa el relleno de la primera plantilla cuyo identificador pertenece a la serie.
  **RED:** `go test ./internal/reqid -run TestParseList` no compilaba (`undefined: reqid.ParseList`, `p.Templates undefined`).
  **GREEN:** `go test ./internal/reqid` → `ok` (incluidas las pruebas de arquitectura del paquete).
- [ ] T2 · H-15: `sdd.id_pattern` acepta una lista de plantillas (decodificador, errores por elemento y repetidas, mensajes que citan todas), documentación y spec viva (RF-RID-01). Ruta: inline.
- [ ] T3 · H-15: Ajustes edita `sdd.id_pattern` como lista (una plantilla por línea) y conserva el escalar con una sola. Ruta: inline.
- [ ] T4 · H-24: `sdd.legacy_sources`; sus IDs ocupan números al integrar (ODD y SDD). Documentación y spec viva. Ruta: inline.
- [ ] T5 · Cierre: `axiom archive integrate --odd id-pattern-lista`, PR, CI, merge y `done`.

## Candidatos a hallazgo

(ninguno todavía)

## Verificación en F7

- Declarar en la copia de KVP25 `sdd.id_pattern` con las dos series (`RF-<DOM>-<NNN>` y `RF-<n>-<NN>`) y comprobar que `adopt check` deja de dar `pattern_undeclared` por la segunda.
- Declarar el documento legado en `sdd.legacy_sources` y repetir el cambio de F5: los provisionales `prov:TIM:*` deben numerarse por encima de `RF-TIM-004`.

## Commits con cambios pedidos

(ninguno)
