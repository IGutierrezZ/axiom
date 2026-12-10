# Propuesta: adopción por secciones de un documento compartido y lectura completa del legado

## Intención

Hacer posible la adopción por áreas que fija el diseño H-95 aprobado (§3 «Cómo se adopta por áreas sin descartar lo ajeno» y §4 «Cómo cuenta `adopt check` la cobertura de un documento compartido»): varias áreas de un mismo documento de requisitos se adoptan en cambios distintos, cada cambio responde solo de su sección y ninguna unidad se adopta dos veces. A la vez, se corrige la lectura de `sdd.legacy_sources`, que hoy deja números del legado sin ocupar.

Hoy no es posible:

- **H-18/H-90.** `--source` solo admite un documento o una carpeta: `doc.md#ancla` falla con «no existe» (`internal/adoption/scan.go:164-213`). `Unit` no guarda el nivel del encabezado (`scan.go:448-483`) y `adopt check` exige la cobertura de todas las unidades del documento (`internal/adoption/adoptcheck/check.go:419-428`). Adoptar un área obliga a descartar el resto del documento con motivos ficticios.
- **Doble adopción.** Nadie lee los demás cambios: dos áreas pueden migrar la misma unidad sin que `check` lo detecte.
- **Progreso.** No hay forma de ver, por documento del legado, qué está adoptado, descartado o pendiente.
- **H-96.** `LegacyIDs` reutiliza `Scan` (`internal/adoption/legacy.go:19-44`): hereda el tope de 2000 candidatos (`scan.go:336-340`), no recibe `ContextPaths` (`internal/cli/legacy_ids.go:19`) y solo lee documentos cuyo nombre o IDs casan con la lista cerrada de `scan` (`scan.go:341-371`). Un legado con prefijo propio no ocupa números y una carpeta grande bloquea el archivo.
- **H-75.** Con varias series (`RF-001`, `RNF-001`) `scan` no propone plantilla (`internal/adoption/pattern.go:147-157`), aunque `sdd.id_pattern` ya admite una lista (`internal/reqid/list.go:20-50`).
- **H-77.** Un error de `sdd.legacy_sources` dice `--source …` porque `resolveSources` y `addNamed` tienen ese literal (`scan.go:169-202`, `:255-261`).
- **H-78.** Un binario declarado en `legacy_sources` se ignora sin aviso (`legacy.go:27-29`).
- **H-65.** El título y la tabla «Requerimientos de un vistazo» de `openspec/specs/openspec-adoption/spec.md` (`:1`, `:23-32`) no incluyen RF-ADP-07.

Por qué ahora: es la sesión de la ola 1 «Alcance por sección y cobertura por área» del diseño H-95. La ola 2 (adopción a documentos tipados, `kind` por unidad) y el plan de áreas (H-32/H-97) dependen de ella.

## Alcance

### Dentro del alcance

1. **Alcance por sección (H-18/H-90).**
   - `axiom archive adopt scan --source <documento>#<ancla>`, repetible y combinable con documentos y carpetas. Inventaría la sección de esa ancla y sus subsecciones, hasta el siguiente encabezado de nivel igual o superior; los encabezados H4 o inferiores pertenecen a la sección.
   - `Inventory.Scope` guarda `ruta` o `ruta#ancla`, ordenados y sin repetir. El documento entero absorbe sus anclas, y dos anclas anidadas dan la unión sin duplicados. El formato `axiom.openspec-adoption-inventory/v1` no sube de versión.
   - Rechazos que nombran la fuente y no escriben nada: ancla inexistente (el error lista las anclas válidas), ancla sobre un binario o sobre una carpeta.
   - **Vigencia (decisión 1).** Con ancla, el `sha256` de la unidad de origen cubre solo el texto de la sección: el encabezado incluido, hasta el siguiente de nivel igual o superior. Editar otra sección del documento no invalida el inventario de esta área. Sin ancla, igual que hoy (fichero entero).
   - `adopt check` exige la cobertura, los identificadores propios y la vigencia solo de las unidades del alcance. Un `Origen:` que cita un documento del inventario con un ancla que no es una unidad del alcance es un fallo `origin`. Las continuaciones que regeneran el inventario repiten los `--source` con su ancla.
2. **Regla nueva `unit_already_adopted` en `adopt check`.**
   - Falla por cada unidad del alcance que ya cubre otro cambio activo o un cambio archivado, y nombra ese cambio.
   - **«Cubre» se lee literal (decisión 2), como en la cobertura:** otro cambio cubre una unidad si la cita en un `Origen:` de su delta o la lista en `## Descartado` de su `adoption.md`. Para los archivados cuentan, además, los `Origen:` de la spec viva. El mero inventario de otro cambio no reclama nada.
   - El cambio comprobado se excluye a sí mismo.
3. **Verbo nuevo `axiom archive adopt status` (RF-ADP-08), de proyecto, solo lectura e informativo.**
   - Por cada documento del legado: unidades adoptadas (con el cambio y el requisito), descartadas y pendientes, en texto y con `--json`.
   - **Fuente (decisión 3):** los cambios archivados y los `Origen:` de la spec viva. Sin columna de cambios activos: lo que está en curso aparece como pendiente.
   - Lo pendiente es progreso, no fallo: la orden termina con código `0` aunque haya pendientes. Un ancla reclamada que ya no existe en el documento actual se informa como aviso.
   - No escribe ningún fichero; se registra en la ayuda de `archive adopt` y en las listas de ayuda global.
4. **Lectura propia del legado (H-96).**
   - Recorrido de `sdd.legacy_sources` sin tope de candidatos, con las mismas exclusiones que el escaneo (directorios por defecto, ocultos, de dependencias, `technical_context`). Lee los IDs de cualquier texto, aunque su nombre no case con el patrón de requisitos.
   - Un fichero por encima del límite de tamaño se omite con aviso, no con error. El archivo (`archive-integrate`) nunca se bloquea por el tamaño de la carpeta.
   - **Aviso de «carpeta grande» (decisión 4)** en `axiom workspace validate` y en `axiom doctor`: una entrada de `legacy_sources` alcanza el tope existente de ficheros candidatos del escaneo (2000). Solo aviso; el recuento no lee el contenido.
5. **Error que nombra la clave (H-77).** La resolución de orígenes se parametriza con la etiqueta de la fuente: los errores de `legacy_sources` nombran `sdd.legacy_sources` y nunca `--source`.
6. **Aviso de binarios en `legacy_sources` (H-78)** en `workspace validate` y en `archive-integrate` (`axiom archive-integrate` y `axiom sdd archive-integrate`). En `archive-integrate` sale como línea de texto y, con `--json`, por stderr (decisión 5; precedente: `internal/cli/sdd_archive_compose.go`). El archivo no se bloquea.
7. **Lista de plantillas (H-75).** `PatternProposal.Templates []string` y campo aditivo `templates` en `proposed_id_pattern`.
   - Una plantilla por esquema (prefijo, separador, presencia de dominio), ordenadas por frecuencia y luego alfabéticamente (decisión 6).
   - `Template` conserva la primera por compatibilidad. Los conflictos `mixed_*` solo quedan cuando un esquema no es expresable.
   - El informe de `scan`, el aviso `pattern_undeclared` de `check` y la comparación del patrón declarado (`declaredPatternReport`) usan la lista.
8. **Spec viva (H-65).** Edición a mano, en el commit del cambio, del título y de la tabla «Requerimientos de un vistazo» de `openspec/specs/openspec-adoption/spec.md` para incluir RF-ADP-07 y RF-ADP-08. Una delta no puede tocar esa tabla (`internal/openspecdoc/compose.go:89-99`).
9. **Documentación y guía.** `docs/manual-de-inicio.md`, `docs/migracion-sdd-propio.md` (se retira «`--source` no acota una parte de un documento»), `docs/usage.md`, `axiom.example.yaml`, `internal/settings/catalog.go` y las skills de `internal/assets/skills` que citan `adopt scan|check` (pasos de alcance por ancla, `unit_already_adopted`, `adopt status`). Se excluye la línea del glosario de `sdd-spec/references/openspec-adoption.md:20`.
10. **Pruebas** de los paquetes tocados: las nuevas que enumera la exploración y las que fijan el comportamiento viejo y cambian de semántica (`pattern_test.go:94`, `check_ids_test.go:219-233`, `archive_adopt_ids_test.go`, `cmd/axiom/archive_help_test.go:111`).

### Fuera del alcance

- **Documentos tipados de la spec viva (H-95, modelo y composición):** los lleva la otra sesión de la ola 1 (`internal/openspecdoc`, `internal/livespec`, `internal/workspace/sdd.go`).
- **Ola 2 del diseño:** el `Origen:` de una entrada de documento tipado como destino de una unidad y el `kind` propuesto por unidad. `adopt status` informa el requisito; las entradas llegarán con esa ola.
- **H-32/H-97** (plan de áreas desde `legacy_sources`, alta y UI) y cualquier cambio en `internal/hub/**`, incluido su uso de `Scan` con tope (`internal/hub/detector.go:447`).
- **H-76** (un ADDED definitivo que choca con el legado, `internal/livespec/registry.go`): superficie prohibida en esta sesión.
- Panel y dashboard (avance de la adopción, ola 3).
- La línea del glosario de `internal/assets/skills/sdd-spec/references/openspec-adoption.md:20` (sesión de documentos tipados).
- Las tablas «de un vistazo» desfasadas de otras capacidades (`change-branch-lifecycle`, `odd-living-spec-integration`, `planning-home-resolution`, `project-technical-context`, `sdd-iso-evidence`): solo se citan.
- Subir la versión del formato del inventario, ampliar la lista cerrada de prefijos de `foreignIDPattern` y normalizar o reescribir IDs del cliente.

## Capacidades

### Nuevas capacidades

Ninguna.

### Capacidades modificadas

| Capacidad | Cambio |
|---|---|
| `openspec-adoption` | MODIFIED RF-ADP-01 (la propuesta de patrón puede ser una lista `templates`; el punto 3, «NO se admite» la mezcla, cambia). MODIFIED RF-ADP-03 (cobertura, identificadores y vigencia acotados a las unidades del alcance; regla `unit_already_adopted`). MODIFIED RF-ADP-04 (la mezcla de series propone una lista en lugar de rechazarse con el patrón único). MODIFIED RF-ADP-07 (`--source <documento>#<ancla>`, `scope` con anclas, vigencia por sección, rechazos que nombran la fuente, `Origen:` de otra sección como fallo `origin`). ADDED RF-ADP-08 (`axiom archive adopt status`). Edición manual del título y de la tabla «Requerimientos de un vistazo» (H-65), fuera de la delta. |
| `requirement-identifiers` | MODIFIED RF-RID-18 (recorrido propio sin tope y con las exclusiones del escaneo; lectura de cualquier texto; error que nombra `sdd.legacy_sources`; avisos de carpeta grande en `validate`/`doctor` y de binarios en `validate`/`archive-integrate`; el archivo no se bloquea). |

**Numeración:** RF-ADP-08 es el siguiente libre de la serie (último usado: RF-ADP-07, `spec.md:382`). Este cambio es ordinario: sus deltas admiten MODIFIED.

## Enfoque

Aproximaciones 1 y 3 de la exploración.

1. **Alcance filtrado en el escaneo.** `Unit` gana un nivel no exportado y sin YAML (los inventarios no cambian). Una función de sección en `internal/adoption` delimita la sección y su rango de líneas, que sirve a la vez para el alcance y para el `sha256` por sección. `Source.Units` guarda solo las unidades del alcance, así que `checkCoverage`, `checkProjectIDs` y `checkOriginIDs` quedan acotados sin cambiar su lógica. `checkOrigin` añade el fallo por ancla ajena. El ancla se separa con `LastIndex("#")`, como `splitAnchor` (`internal/adoption/discards.go:102-107`), después de comprobar que no existe un fichero con `#` en el nombre.
2. **Lectura de otros cambios.** Un fichero nuevo en `internal/adoption` reúne las unidades reclamadas: deltas y `adoption.md` de los cambios activos, los mismos ficheros de `changes/archive/<fecha>-<c>/` y los `Origen:` de la spec viva. Lo usan `unit_already_adopted` (activos y archivados) y `adopt status` (solo archivados y spec viva). La spec viva se lee con los analizadores públicos existentes, sin modificarlos.
3. **`adopt status`.** Documentos del legado: `sdd.legacy_sources` (con el recorrido nuevo) más los documentos citados en inventarios y `Origen:` archivados. Unidades totales: `Units` del fichero actual. Adoptada: reclamada por un archivado o por la spec viva. Descartada: `## Descartado` de un archivado. Pendiente: el resto.
4. **Legado.** Recorrido propio en `internal/adoption/legacy.go`, que comparte con `scan` las constantes de exclusión y la resolución de orígenes parametrizada con su etiqueta, pero no el contador ni el filtro de origen. Una auditoría que cuenta entradas sin leer contenido y lista binarios y rutas ausentes alimenta los avisos de `cmd/axiom/main.go` (validate), `internal/cli/doctor_workspace.go` (doctor) e `internal/cli/legacy_ids.go` (archive-integrate). No se toca `internal/workspace/sdd.go`.
5. **`Templates`** en `internal/adoption/pattern.go` y sus consumidores (`adoptcheck/check_ids.go`, `internal/cli/archive_adopt.go`).
6. **Orden de trabajo:** (1) nivel, sección y alcance por ancla; (2) lectura de otros cambios y `unit_already_adopted`; (3) `adopt status`; (4) legado, H-77, auditoría y avisos (H-96, H-78); (5) `Templates` (H-75); (6) deltas, tabla de la spec (H-65), manuales y skills. Una PR, un commit por tarea.

## Áreas afectadas

| Área | Impacto | Descripción |
|---|---|---|
| `internal/adoption/scan.go`, `slug.go`, `inventory.go` | Modificado | Ancla en `--source`, nivel de la unidad, sección, `scope` con anclas, `sha256` por sección, resolución parametrizada por etiqueta (H-77) |
| `internal/adoption/legacy.go` | Modificado | Recorrido propio sin tope ni filtro de origen, exclusiones, auditoría (carpeta grande, binarios, ausentes) |
| `internal/adoption/pattern.go` | Modificado | `Templates []string` (H-75) |
| `internal/adoption` (fichero nuevo, p. ej. `adopted.go`, `status.go`) | Nuevo | Unidades reclamadas por otros cambios y cálculo de `adopt status` |
| `internal/adoption/adoptcheck/check.go`, `check_ids.go` | Modificado | `RuleUnitAlreadyAdopted`, `origin` por ancla ajena, vigencia por sección, mensaje `pattern_undeclared` con lista |
| `internal/cli/archive_adopt.go` | Modificado | Subcomando `status`, ayuda, banderas, texto y JSON, informe de plantillas |
| `internal/cli/legacy_ids.go`, `archive_integrate.go`, `sdd_archive_integrate.go` | Modificado | Aviso de binarios (texto o stderr con `--json`) y etiqueta `sdd.legacy_sources` |
| `internal/cli/doctor_workspace.go` | Modificado | Avisos de carpeta grande y de binarios |
| `cmd/axiom/main.go` | Modificado | Avisos de `workspace validate`; listas de ayuda global con `adopt status` |
| `internal/workspace/sdd_legacy.go` | Modificado (opcional) | Solo el comentario obsoleto de `:13` |
| `internal/settings/catalog.go`, `axiom.example.yaml` | Modificado | Efecto de `legacy_sources` (sin tope, avisos) |
| `internal/assets/skills/**` (`sdd-spec`, `sdd-propose`, `sdd-archive`, `_shared/project-baseline-convention.md`) | Modificado | Flujo por áreas, `unit_already_adopted`, `adopt status`; excluida la línea `openspec-adoption.md:20` |
| `docs/manual-de-inicio.md`, `docs/migracion-sdd-propio.md`, `docs/usage.md` | Modificado | Procedimiento por áreas, `legacy_sources`, patrón como lista |
| `openspec/specs/openspec-adoption/spec.md` | Modificado a mano | Título y tabla «de un vistazo» con RF-ADP-07 y RF-ADP-08 (H-65) |
| Pruebas de `internal/adoption`, `internal/adoption/adoptcheck`, `internal/cli`, `cmd/axiom` | Modificado/Nuevo | Casos de la exploración y semántica reescrita de las pruebas del patrón único |

**Paquetes `internal/` afectados:** `internal/adoption`, `internal/adoption/adoptcheck`, `internal/cli`, `internal/settings`, `internal/assets` (skills y, si cambian, sus goldens) y, solo en un comentario, `internal/workspace` (`sdd_legacy.go`). Sin cambios: `internal/workspace/sdd.go`, `internal/livespec/**`, `internal/openspecdoc/**`, `internal/hub/**`.

## Riesgos

| Riesgo | Prob. | Mitigación |
|---|---|---|
| Las anclas de encabezados duplicados (`-1`, `-2`) se desplazan si se inserta un encabezado repetido antes: un ancla adoptada deja de existir | Media | `adopt status` lo informa como aviso, no como fallo; la guía recomienda no reordenar el legado durante la adopción. |
| Un documento entero inventariado tras adoptar ya algunas de sus secciones falla `unit_already_adopted` en masa | Media | Comportamiento buscado por el diseño; la continuación propone acotar con `--source <documento>#<ancla>`. |
| `sha256` por sección: dos anclas del mismo documento en un alcance, o un inventario escrito antes del cambio | Baja | El diseño fija cómo se calcula con varias secciones; sin ancla el hash no cambia, así que los inventarios existentes siguen vigentes. |
| Dos recorridos (escaneo y legado) que divergen en sus exclusiones | Media | Constantes compartidas y una prueba común de exclusiones. |
| Coste de `validate` y `doctor` al contar carpetas grandes | Baja | Solo se recorren entradas, sin leer contenido; se mide con miles de ficheros. |
| Pruebas verdes que fijan el patrón único o la ayuda `<scan\|check>` | Alta | Las tareas las nombran para reescribirlas; es esperado. |
| `adopt status` lee la spec viva con los analizadores de `internal/openspecdoc`, que la otra sesión modifica en paralelo | Media | Solo se consumen funciones públicas existentes; al rebasar sobre `main`, se recompila y se repiten las pruebas de `adopt status`. |
| Edición a mano de `openspec/specs/openspec-adoption/spec.md` mientras otra sesión toca `openspecdoc`/`livespec` | Baja | Sin conflicto de código; se comprueba al final con `axiom sdd archive-integrate --check`. |
| La otra sesión modifica `requirement-identifiers` en paralelo | Baja | Se comprueba antes de archivar; los MODIFIED tocan solo RF-RID-18. |
| La guía de adopción queda sin requisito que fije los pasos nuevos: RF-ORQ-19 (`sdd-orchestrator-assets`) no los exige, aunque sigue siendo compatible | Baja | Pendiente de decisión del orquestador (ver resultado); recomendación: no ampliar la ficha. |

## Plan de reversión

- Revertir el merge de la PR de código. `scan` vuelve a rechazar `#ancla`, desaparecen `unit_already_adopted`, `adopt status`, los avisos y `templates` (campo `omitempty`, que los lectores v1 ignoran).
- **Efecto residual:** un inventario de un cambio en curso escrito con anclas en `scope` no se puede regenerar con el código viejo (`--source doc.md#ancla` vuelve a fallar). Hay que regenerarlo sin ancla (documento entero) y cubrir o descartar el resto. Los `Origen:` con ancla ya archivados siguen siendo válidos: el formato `ruta#ancla` existía antes.
- La edición manual de la tabla de la spec viva se revierte con la misma PR. Si la delta ya se archivó, la PR de archivo se revierte aparte.
- Volver a la lectura vieja del legado puede hacer que un `archive-integrate` vuelva a fallar por el tope o deje números sin ocupar; no corrompe ninguna spec ya integrada.

## Dependencias

- Base `efbc3f6c9` en `main`; diseño H-95 aprobado (§3 y §4), sin desviaciones.
- Sesión paralela de documentos tipados: sin ficheros compartidos (superficie prohibida respetada). Se coordina el orden de merge si toca `requirement-identifiers` o las funciones públicas de `internal/openspecdoc` que lee `adopt status`.
- Sin dependencias externas.

## Criterios de éxito

- [ ] `adopt scan --source docs/req.md#area-a` (ejemplo sintético) inventaría solo `area-a` y sus subsecciones, con `scope: [docs/req.md#area-a]`; un ancla inexistente falla con la lista de anclas válidas, sin escribir nada.
- [ ] `adopt check` de un cambio con alcance por sección pasa sin descartar las demás secciones del documento; editar otra sección no lo deja desactualizado; un `Origen:` a otra sección del mismo documento es un fallo `origin`.
- [ ] `adopt check` falla con `unit_already_adopted`, nombrando el cambio, cuando otra delta activa o archivada cita la unidad en un `Origen:` o la descarta, y pasa con alcances disjuntos; el mero inventario de otro cambio no reclama nada.
- [ ] `axiom archive adopt status` (texto y `--json`) cuenta adoptadas (cambio y requisito), descartadas y pendientes por documento, termina con `0` con pendientes y no modifica el árbol.
- [ ] `archive-integrate` ocupa los números de un legado de más de 2000 ficheros, excluye `technical_context` y lee IDs de documentos sin nombre de requisitos; `validate` y `doctor` avisan de la carpeta grande; los binarios se avisan en `validate` y `archive-integrate`; ningún error de `legacy_sources` dice `--source`.
- [ ] `scan` con `RF-001` y `RNF-001` propone `templates: [RF-<NNN>, RNF-<NNN>]` en orden determinista, y `Template` conserva la primera.
- [ ] El título y la tabla «de un vistazo» de `openspec-adoption` incluyen RF-ADP-07 y RF-ADP-08.
- [ ] Pruebas de los paquetes tocados y `go vet` en verde; la batería completa la pasa la CI.

## Estimación de tamaño

**L.** Entrega única (`single-pr`): una PR de código con un commit por tarea y, después, la PR del archivo aparte.
