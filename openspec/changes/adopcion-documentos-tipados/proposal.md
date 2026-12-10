# Propuesta: adopción del legado a documentos de spec tipados (H-95, adopción)

## Intención

La ola 1 de H-95 dejó dos piezas separadas: los documentos de spec tipados en la spec viva (`spec-typed-documents`, RF-SPD-01 a RF-SPD-05, clave `sdd.spec_documents`) y la adopción por secciones (`--source documento#ancla`, `unit_already_adopted`, `adopt status`, RF-ADP-07 y RF-ADP-08). Falta unirlas: hoy un cambio de adopción solo admite `## ADDED Requirements` (`internal/adoption/adoptcheck/check.go:162-174`), y lo que no es un requisito (un glosario, el modelo de datos, los flujos) solo se puede descartar, cosa que la guía de la skill pide para el glosario (`internal/assets/skills/sdd-spec/references/openspec-adoption.md`, paso 4).

Este cambio aplica el diseño aprobado (diseño H-95, §3.2 y §3.4): el `Origen:` de una entrada de un documento tipado es un destino de adopción, la delta de adopción admite `## ADDED Entries` en los documentos tipados, y el escaneo propone un tipo (`kind`) por unidad, solo como propuesta.

## Alcance

1. **Formato.** Un cambio de adopción PUEDE traer, por capacidad, deltas `specs/<capacidad>/<tipo>.md` de los tipos activados en `sdd.spec_documents`, con solo `## ADDED Entries`. Cada entrada lleva al menos una línea `Origen:`, sin identificador ni escenario. Un `spec.md` deja de ser obligatorio cuando el cambio trae alguna delta tipada.
2. **`adopt check`.** Reconoce las deltas tipadas: formato (solo `ADDED Entries`, tipo activado), unicidad del título dentro del documento y frente a la spec viva, procedencia (`Origen:` resoluble dentro del alcance) y cobertura (una unidad citada por una entrada cuenta como cubierta). Las unidades migradas solo a entradas no exigen declarar `sdd.id_pattern`.
3. **Reclamaciones.** `unit_already_adopted` y `adopt status` cuentan también los `Origen:` de las entradas tipadas (deltas de cambios activos y archivados, y documentos tipados de la spec viva), y nombran la entrada y su documento.
4. **`kind` por unidad.** `adopt scan` sugiere en el inventario un campo aditivo `kind` por unidad (`requisito` o uno de los seis tipos) según los identificadores, el título y el nombre del fichero. `check` no lo impone.
5. **Skills.** `sdd-spec` aprende los documentos tipados (cuándo escribir una delta `<tipo>.md`) y su guía de adopción deja de pedir que se descarte el glosario; `sdd-archive` sabe que `archive-integrate` integra los documentos tipados.
6. **Documentación.** Manual de inicio y guía de migración: adopción con documentos tipados.

## Fuera de alcance

- Visualización en el panel (S26) y plan de áreas desde `legacy_sources` (S25).
- H-121 (`sdd status` solo cuenta `spec.md` como delta), H-123 (`archive-compose` no compone documentos tipados) y H-127 (un `Origen:` sin ancla no reclama secciones): conocidos, sin triar; se anotan si se rozan.
- Que `check` imponga el `kind` propuesto o juzgue si una unidad es glosario o requisito: es la compuerta `spec` humana.

## Enfoque

- `adoptcheck` generaliza lo que hoy es «requisito ADDED» a «bloque que adopta» (requisito o entrada) para la procedencia y la cobertura; las reglas de identificador y escenario siguen siendo solo de requisitos.
- `adoption.ReadClaims` lee los documentos tipados de la lista cerrada además de `spec.md`; `Claim` y `UnitAdoption` ganan el tipo del documento (`document`), aditivo en JSON.
- `adoption.Units` (o el escaneo) asigna `Unit.Kind` con una heurística determinista.

## Riesgos

- **Compatibilidad.** Sin deltas tipadas, `adopt check` se comporta igual; el campo `kind` es aditivo al formato `v1` (omitido cuando no hay propuesta) y no entra en la vigencia del inventario. Un inventario anterior sin `kind` se sigue leyendo.
- **Sin `go test` local (decisión del usuario del 2026-12-10, Cortex XDR).** RED y GREEN se observan en la CI de la PR.
