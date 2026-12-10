## Exploración: adopción por secciones (H-18/H-90, H-96, H-75, H-77, H-78, H-65, `unit_already_adopted`, `adopt status`)

Evidencia sobre el worktree `adopcion-secciones` (base `efbc3f6c9`). Rutas relativas a la raíz del repositorio. Ningún dato de KVP25 se copia aquí: los ejemplos son sintéticos.

### Estado actual

- **Alcance (`--source`).** `ScanOptions.Sources` acepta un documento o una carpeta (`internal/adoption/scan.go:54-57`). `resolveSources` (`:164-213`) trata el texto entero como ruta: `doc.md#ancla` falla en `os.Stat` (`:188-191`, «no existe»). `addNamed` (`:252-277`) inventaría todas las unidades del documento con `Units` (`:448-483`). `Inventory.Scope` es `[]string` de rutas (`internal/adoption/inventory.go:37-42`); `SourceFlags` (`:139-149`) lo convierte en banderas `--source` (con `#` el `ShellWord` cita la ruta: `internal/pathquote/quote.go:29-42`).
- **Unidades.** `Units` solo emite encabezados ATX H1-H3 fuera de vallas, con ancla de `slugger` (`internal/adoption/slug.go:32-45`, duplicados con sufijo `-N`). **No guarda el nivel** del encabezado y no hay constructor de «sección con subsecciones».
- **Cobertura.** `checkCoverage` recorre todas las unidades de `inv.Sources` (`internal/adoption/adoptcheck/check.go:419-428`) y exige `Origen:` o `## Descartado`; la vigencia compara el SHA-256 del fichero entero (`:436-453`). `checkProjectIDs` y `checkOriginIDs` también parten de `inv.Sources`/`invUnits` (`check_ids.go:16-32`, `:173-227`). `outsideInventory` (`check_ids.go:47-61`) compara solo la **ruta** de un `Origen:` con `invPaths`, no el ancla.
- **Cambios activos y archivados.** Activos: `<PlanningHome>/changes/<c>/` excluyendo `archive` (`internal/livespec/registry.go:105-113`). Archivados: `<PlanningHome>/changes/archive/<AAAA-MM-DD>-<c>/` (`internal/branch/engine/archive.go:96`; el archivo mueve la carpeta entera, ejercitado en `internal/assets/assets_test.go:723-745`). Hoy nadie lee los inventarios de otros cambios.
- **Inventario del cambio.** `<carpeta del cambio>/adoption-inventory.yaml`, esquema `axiom.openspec-adoption-inventory/v1`: `schema`, `scope[]`, `sources[{path, sha256, kind, units[{anchor,title,line,foreign_ids}]}]`, `context_candidates`, `warnings`, `proposed_id_pattern{template,ids,evidence,conflicts}` (`inventory.go:17-67`). Descartes: `adoption.md`, sección `## Descartado`, viñetas `- <ruta>#<ancla>: <motivo>` (`internal/adoption/discards.go:31-83`). `Origen:` en el cuerpo de cada requisito (`discards.go:111-155`).
- **Legado.** `LegacyIDs` (`internal/adoption/legacy.go:19-44`) llama a `Scan(root, ScanOptions{Sources: sources})`, de modo que hereda el tope de 2000 candidatos (`scan.go:20`, `:336-340`), no recibe `ContextPaths` (`internal/cli/legacy_ids.go:19`) y solo lee los ficheros que `walk` dejó como origen: nombre que casa con `sourceNamePattern` o texto con IDs de la lista cerrada `foreignIDPattern` (`scan.go:341-371`, `:46`). Los binarios no aportan IDs (`legacy.go:27-29`).
- **Propuesta de patrón.** `PatternProposal{Template string,…}` (`internal/adoption/pattern.go:36-41`); con mezcla de prefijo, separador o dominio devuelve conflictos de esquema y **ninguna plantilla** (`:147-157`, `schemeConflicts :198-235`).
- **Avisos.** `workspace validate` los acumula en `cmd/axiom/main.go:515-547` (helpers `workspace.*Warnings`); `doctor` usa solo `workspace.Validate` en `internal/cli/doctor_workspace.go:67-84` (no llama a `ValidateDeclarationPaths`). `sdd.legacy_sources` solo se valida sintácticamente (`internal/workspace/sdd_legacy.go:14-34`).
- **Spec viva de adopción.** Título «RF-ADP-01 a RF-ADP-06» (`openspec/specs/openspec-adoption/spec.md:1`), tabla «Requerimientos de un vistazo» con 6 filas (`:23-32`), pero RF-ADP-07 existe (`:382`). `Compose` conserva literalmente toda sección que no sea `### Requirement:` y ninguna delta puede crearla ni editarla (`internal/openspecdoc/compose.go:89-99`).

### A. Causa confirmada por punto y reproducción

1. **H-18/H-90 (confirmada).** Causas: `resolveSources` no entiende `#` (`scan.go:164-213`); `Unit` sin nivel (`scan.go:448-483`); la cobertura exige todas las unidades del origen (`check.go:419-428`).
   - Pruebas que fallarían hoy:
     - `internal/adoption` · `TestScan_SourceConAnclaAcotaLaSeccionYSusSubsecciones` (en `scan_source_test.go`): documento con `# Doc`, `## Area A`, `### A1`, `#### detalle`, `## Area B`, `### B1`; `Scan{Sources:["docs/req.md#area-a"]}` da unidades `[area-a, a1]` y `Scope == ["docs/req.md#area-a"]`. Hoy falla con «no existe».
     - Casos: `..._AnclaInexistente` (error que lista las anclas válidas), `..._AnclaEnBinarioOCarpeta` (rechazo), `..._DocumentoEntero+Ancla` (el entero absorbe al ancla), `..._DosSeccionesAnidadas` (unión sin duplicados).
     - `internal/adoption/adoptcheck` · `TestCheck_AlcanceDeSeccionSoloExigeEsaSeccion` (en `check_scope_test.go`, sobre `newScopedFixture`): un documento compartido con otra sección con IDs duplicados; la delta migra solo la sección del alcance y pasa. Control: sin ancla falla por `coverage`/`foreign_id_conflict`. Y `TestCheck_OrigenDeOtraSeccionDelMismoDocumentoSeRechaza` (regla `origin`).
     - `internal/cli` · `TestArchiveAdoptScanSourceAnchor…` junto a `archive_adopt_source_test.go:43`.
   - Pruebas cercanas: `scan_source_test.go` (`:21-36` alcance, `:115-122` rutas, `:126` `TestSourceFlags`), `check_scope_test.go:41,59,81`, `archive_adopt_source_test.go:43,170`.
2. **`unit_already_adopted` (nueva).** Añadir `RuleUnitAlreadyAdopted` junto a `check.go:25-36`. Prueba: `internal/adoption/adoptcheck` · `TestCheck_UnidadYaAdoptadaPorOtroCambio` con fixture sintético: un cambio archivado `openspec/changes/archive/2026-12-01-adopcion-a/` (inventario con `docs/req.md#area-a`, delta con `Origen: docs/req.md#area-a`) y otro activo `changes/adopcion-c/` con inventario que incluye `#area-b`; el cambio comprobado con alcance `docs/req.md` entero falla dos veces nombrando cada cambio; con alcance disjunto pasa.
3. **`adopt status` (nuevo).** No existe (`archive_adopt.go:38-45` solo `scan`/`check`). Pruebas: `internal/adoption` `TestStatus_CuentaAdoptadasDescartadasYPendientes` (lógica pura) y `internal/cli` `TestArchiveAdoptStatus…` (texto y `--json`, solo lectura: instantánea del árbol antes y después con el patrón de `snapshotTree`, `helpers_test.go:36`).
4. **H-96 (confirmada, con un defecto adicional).** Causas: tope compartido (`scan.go:336-340`), sin `ContextPaths` (`legacy_ids.go:19`), y el filtro de origen de `walk` (`scan.go:341-371`) descarta documentos sin nombre de requisitos y sin IDs de la lista cerrada, así que un legado con prefijo propio (`KV-001`) no ocupa números.
   - Pruebas: `internal/adoption` · `TestLegacyIDsSinTopeDeCandidatos` (2001 `.md` mínimos + uno con `RF-TIM-009`: hoy `*LimitError`), `TestLegacyIDsExcluyeTechnicalContext` (ruta de `ContextPaths` no cuenta), `TestLegacyIDsLeeTextosSinNombreDeRequisitos` (`notas.md` con `KV-001` y patrón `KV-<NNN>`: hoy no se lee). Aviso: `cmd/axiom/workspace_validate_test.go` y `internal/cli/doctor_workspace_test.go` con carpeta declarada por encima del umbral.
   - Cercanas: `internal/adoption/legacy_test.go:15`, `internal/cli/archive_integrate_legacy_test.go:12-70`.
5. **H-75 (confirmada).** Con IDs `RF-001` y `RNF-001`: `Template == ""` y `mixed_prefixes` (`pattern_test.go:94-124`, `:101`). Prueba nueva en `pattern_test.go`: `TestProposePatternTemplatesCuandoUnOrigenMezclaSeries` (`Templates == ["RF-<NNN>","RNF-<NNN>"]`, orden determinista). Se **cambian** `TestProposePatternSchemeConflicts` (`:94`), `TestCheck_PatternUndeclared_ConflictoDeEsquema` (`check_ids_test.go:219-233`, espera «normaliza a mano») y el texto de `archive_adopt.go:276-325`. `reqid.ParseList` admite la lista (`internal/reqid/list.go:20-50`; rechaza repetidas, no solapes).
6. **H-77 (confirmada).** Literales `--source` en `resolveSources` (`scan.go:169,177,180,185,190,194,202`) y `addNamed` (`:255,258,261`); `legacyRequirementIDs` solo antepone la clave (`legacy_ids.go:21`), así que el error final dice `--source docs/no-existe.md no existe…`. Prueba: ampliar `archive_integrate_legacy_test.go:50` con `!strings.Contains(err.Error(), "--source")` (falla hoy) y `legacy_test.go:44` con `sdd.legacy_sources`. La nueva ruta de lectura del legado reutiliza `resolveSources`: se parametriza con la etiqueta del origen (`--source` / `sdd.legacy_sources`).
7. **H-78 (confirmada).** `LegacyIDs` omite `Kind != markdown` sin decir nada (`legacy.go:27-29`); `addNamed` crea la unidad de fichero (`scan.go:267-270`). Pruebas: `internal/adoption` `TestLegacyAuditAvisaDeBinarios` (fichero `.docx` declarado y carpeta con `.pdf`), `cmd/axiom` (validate) y `internal/cli` (`archive_integrate_legacy_test.go`: el aviso aparece y el archivo no se bloquea).
8. **H-65 (confirmada).** Título (`spec.md:1`) y tabla (`:23-32`) sin RF-ADP-07; la delta no puede editarlos (`compose.go:89-99`). Comprobación: ningún código lee esa tabla (`grep "de un vistazo"` en `*.go` sin resultados), es texto libre.

### B. ¿Dónde más pasa?

| Patrón | Ocurrencias | Alcance |
|---|---|---|
| Literal `--source` en errores reutilizados por otra ruta | `scan.go:169-202,255-261` (llegan a `sdd.legacy_sources` vía `LegacyIDs→Scan`); `LimitError` (`scan.go:74`) y aviso de 2 MiB (`:351`) solo salen de `scan`; comentario obsoleto en `internal/workspace/sdd_legacy.go:13`; `internal/hub/adoption_summary_test.go:29` exige `--source` en el aviso del hub | `resolveSources`/`addNamed`: DENTRO. Comentario de `sdd_legacy.go`: dentro y opcional (no está en la superficie prohibida). Hub: fuera (prohibido) y correcto, allí sí es `scan`. |
| `Scan` sin `Exclude`/`ContextPaths` o sujeto al tope | `internal/adoption/legacy.go:20` (DENTRO); `internal/hub/detector.go:447` (`ScanOptions{}`, tope tratado como aviso en `:448-455`; FUERA, `internal/hub/**`); `archive_adopt.go:207` es correcto | Hub: FUERA; relevante para H-32/H-97 (sesión del hub). |
| Propuesta de un único patrón | `ProposePattern` y sus consumidores: `check_ids.go:229-267`, `archive_adopt.go:168-196,276-325`; el panel no lo consume (sin coincidencias en `internal/dashboard`) | DENTRO. Hay que actualizar `declaredPatternReport` (`MatchesProposal` compara solo `Template`, `:183`). |
| Resúmenes de spec que no se actualizan | `openspec/specs/{change-branch-lifecycle,odd-living-spec-integration,planning-home-resolution,project-technical-context,sdd-iso-evidence}/spec.md` tienen tabla «de un vistazo»; los recuentos de filas frente a `### Requirement:` difieren en cuatro (25/49, 8/10, 12/13, 12/21; las filas pueden agrupar, no verificado) | FUERA (solo se cita). Origen probable: la integración ODD/SDD no mantiene la tabla. |
| H-76 (ADDED definitivo choca con el legado) | `internal/livespec/registry.go:50,82,135-142` | FUERA: superficie prohibida. El triaje lo lleva al «bloque H-95» y la ficha no lo incluye; coordinar con la otra sesión. |

### C. Validez de las decisiones del triaje

Siguen siendo válidas las referencias y las decisiones de H-18, H-96, H-75, H-77, H-78 y H-65 (líneas confirmadas arriba). Sin bloqueos: ninguna pieza exige tocar `internal/workspace/sdd.go`, `internal/livespec/**`, `internal/openspecdoc/**` ni `internal/hub/**`; los avisos se añaden en `cmd/axiom/main.go` y `internal/cli/doctor_workspace.go`.

**DECISIONES A CONSULTAR** (ninguna invalida el triaje; conviene resolverlas antes del diseño):
1. **Vigencia con alcance por sección.** `Source.SHA256` es del fichero entero (`check.go:448-452`): cualquier edición fuera de la sección invalidaría el inventario de las demás áreas del mismo documento. Recomendación: para una fuente con ancla, el SHA cubre solo el texto de la sección (misma función que delimita el alcance). Alternativa: mantener el SHA entero (más simple, falsos «desactualizado»).
2. **Qué cuenta como «ya cubierta por un cambio activo».** El diseño (`DISENO-H95.md` §4) no lo precisa. Recomendación: el inventario del activo (reserva desde `scan`), y para los archivados inventario + `Origen:`/`Descartado`.
3. **`adopt status` y los cambios activos.** La ficha toma solo archivados y spec viva; lo en curso saldría como pendiente. Recomendación: columna informativa «en curso» aparte, sin cambiar la fuente principal.
4. **Umbral de «carpeta grande» en `validate`/`doctor`.** No está definido. Recomendación: constante exportada en `internal/adoption` igual a 2000 ficheros de texto candidatos (el viejo tope), solo aviso.
5. **Canal del aviso de binarios en `archive-integrate`.** Los verbos reciben solo `stdout` (`cmd/axiom/main.go:1567`, `runSimpleCommand :2029`) y los informes viven en `livespec` (prohibido). Recomendación: línea en texto y, con `--json`, `os.Stderr` (hay precedente: `internal/cli/sdd_archive_compose.go`).
6. **Cuando se mezclan series en `scan` (H-75).** Recomendación: una plantilla por esquema (prefijo, separador, presencia de dominio), ordenadas por frecuencia y luego alfabéticamente; `Template` conserva la primera (compatibilidad) y los `mixed_*` solo permanecen si una plantilla no es expresable (`template_invalid`).

### D. Mapa técnico para el diseño

- **Cobertura hoy:** véase «Estado actual». Con el inventario filtrado a las unidades del alcance (enfoque recomendado), `checkCoverage`, `checkProjectIDs` y `checkOriginIDs` quedan acotados sin cambiar su lógica; hay que añadir en `checkOrigin` (`check.go:347-395`) el fallo `origin` para un `Origen:` cuyo documento está en el inventario pero cuyo ancla no es una unidad suya (`invUnits`, `check_ids.go:29`).
- **Resolución de `#<ancla>`:** separar con `LastIndex("#")` (como `splitAnchor`, `discards.go:102-107`), comprobando antes que no exista un fichero con `#` en el nombre. Delimitación: añadir `Level` a `Unit` (no exportado y sin YAML para no alterar los inventarios) y una función `SectionUnits(units, anchor)` en `internal/adoption`; sección = unidad más las siguientes hasta la primera de nivel `<=`; H4+ no son unidades y pertenecen a la sección. Rango de líneas `[Line_i, Line_siguiente-1]` para el SHA de la decisión 1. Binarios y carpetas con ancla: error.
- **Normalización de `Scope`:** `path` o `path#ancla`, sin repetidos, el documento entero absorbe sus anclas; formato `v1` sin subir de versión (aditivo, como RF-ADP-07).
- **`unit_already_adopted`/`adopt status`:** nuevo fichero en `internal/adoption` (p. ej. `adopted.go`) con `AdoptedUnits(planningHome, excludeChange)` sobre: (a) `changes/<c>/adoption-inventory.yaml` de los activos, (b) `changes/archive/<fecha>-<c>/` (inventario, `adoption.md`, `specs/<cap>/spec.md` con `Origen:` y el título del requisito), (c) `Origen:` de `specs/<cap>/spec.md` vía `openspecdoc.ParseCanonical` + `adoption.ParseOrigins` (solo lectura, como `livespec/registry.go:91-99`). `adopt status` necesita además la lista de documentos del legado: `sdd.legacy_sources` (con el recorrido nuevo de H-96) más los documentos que aparecen en inventarios y `Origen:`; unidades totales = `Units` del fichero actual; adoptada = reclamada por archivado/spec viva; descartada = `Descartado` de archivados; pendiente = resto.
- **Registro del subcomando:** `RunArchiveAdopt` (`archive_adopt.go:30-46`: `switch` y mensajes), ayuda (`:48-74`, la prueba `cmd/axiom/archive_help_test.go:111` exige el texto `Uso: axiom archive adopt <scan|check>`), `adoptCommandLine` (`:86-91`), `parseAdoptArgs` (`:93-129`, banderas por verbo y `check` exige `--change`), `locateAdopt` (`:133`), `encodeJSON`; listados de ayuda global `cmd/axiom/main.go:138` y `:1968`; despacho `main.go:1567`.
- **Avisos sin tocar `workspace/sdd.go`:** nueva `adoption.AuditLegacy(root, sources, contextPaths)` (cuenta candidatos de texto sin leer contenido, lista binarios y rutas que faltan) y un ayudante en `internal/cli` que usan `runWorkspaceValidate` (`main.go:515-547`, junto a los `append` de avisos) y `checkWorkspaceConfig` (`doctor_workspace.go:79-82`, dentro de `report.Warnings`). El aviso de binarios de `archive-integrate` se emite en `legacyRequirementIDs` (`legacy_ids.go:15-24`), llamado desde `archive_integrate.go:92` y `sdd_archive_integrate.go:109`.
- **Lectura del legado (H-96):** nuevo recorrido en `internal/adoption/legacy.go`: reutiliza `resolveSources` (parametrizada), `excludedDirs`, directorios ocultos, `defaultExcludedDirs`, `ContextPaths` y `toolingTextNames` (`scan.go:30-45`, `:306-313`, `:333`), sin contador de candidatos, leyendo todos los textos (con el límite de tamaño de `maxFileSize`/`maxSourceFileSize` y aviso, no error) y resolviendo enlaces con `ResolveInside` (`scan.go:385`). Puede compartir el `walk` con una política «sin tope y sin filtro de origen» o ser un recorrido aparte (ver aproximaciones).
- **Tabla «de un vistazo»:** es texto manual del `spec.md` canónico; la delta no puede actualizarla. Hay que editar `openspec/specs/openspec-adoption/spec.md` (título y filas RF-ADP-07, 08) en el commit del cambio; el archivo compone la delta sobre el canónico ya editado sin tocar esas secciones.

### E. Requisitos de `openspec/specs/openspec-adoption/spec.md`

Último número usado: **RF-ADP-07** (`:382`); el siguiente es **RF-ADP-08**.

| Requisito | Acción | Motivo |
|---|---|---|
| RF-ADP-07 (`:382-415`) | MODIFIED | `--source <documento>#<ancla>`, `scope` con anclas, rechazos que nombran la fuente, un `Origen:` de otra sección es fallo `origin` |
| RF-ADP-03 (`:166`) | MODIFIED | regla `unit_already_adopted`; cobertura acotada a las unidades del alcance |
| RF-ADP-01 (`:46-59`) | MODIFIED | la propuesta puede ser una lista (`templates`); el punto 3 («NO se admite» la mezcla) cambia |
| RF-ADP-04 (`:303`) | MODIFIED | la frase «cualquier otra mezcla… NO se admite con el patrón único» pasa a proponer lista |
| RF-ADP-08 | ADDED | `axiom archive adopt status` (solo lectura) |
| `requirement-identifiers` RF-RID-18 (`spec.md:1060-1064`, último número de la serie 18) | MODIFIED | recorrido propio sin tope y con las exclusiones, error que nombra `sdd.legacy_sources`, avisos de `validate`/`doctor`/`archive-integrate` y de binarios |

Un cambio de adopción solo admite ADDED (`check.go:162-174`), pero este cambio es ordinario; sus deltas pueden usar MODIFIED (el formato lo impone `adopt check` solo a los cambios con inventario).

### F. Documentación afectada

- `docs/manual-de-inicio.md:743-758` (adopción por áreas, `adopt check`), `:512-532` (`sdd.legacy_sources`, patrón lista), `:793`.
- `docs/migracion-sdd-propio.md:172-203` (procedimiento por áreas), `:276` (lista de verificación) y `:284` («`--source` no acota una parte de un documento»: se retira).
- `docs/usage.md:464` (clave `sdd.legacy_sources`, comprobar texto), `axiom.example.yaml:164-171` (comentario de `legacy_sources`), `internal/settings/catalog.go:127` (efecto de la clave: tope y avisos).
- Skills (fuente en `internal/assets/skills`): `sdd-spec/references/openspec-adoption.md` (pasos 3-5, descarte, `adopt status`) y `sdd-spec/SKILL.md`, `sdd-propose/SKILL.md`, `sdd-archive/SKILL.md`, `sdd-archive/references/technical-context-integration.md`, `_shared/project-baseline-convention.md` (menciones de `adopt scan|check`). La guía `openspec-adoption.md:20` sobre el glosario pertenece a la sesión de documentos tipados: no tocar aquí.
- Ayuda de la CLI: `archive_adopt.go:48-74`, `cmd/axiom/main.go:138,1968`.

### Aproximaciones

1. **Alcance: filtrar en el escaneo** (recomendada). `Source.Units` solo guarda las unidades de la sección; `Scope` guarda `path#ancla`. Pros: `check` casi no cambia; el inventario es lo que la persona debe cubrir. Contras: `Unit.Level` y función de sección nuevas; la vigencia necesita la decisión 1. Esfuerzo: medio.
2. **Alcance: inventario completo con marca de «dentro del alcance»**. Pros: el inventario sigue mostrando el resto del documento. Contras: cambia el esquema y cada regla de `check` debe filtrar; riesgo de omitir una. Esfuerzo: alto.
3. **Legado: recorrido propio** (recomendada) que comparte con `scan` las constantes de exclusión y `resolveSources` pero no el contador ni el filtro de origen. Pros: sin tope, lee IDs de cualquier texto. Contras: dos recorridos que mantener alineados (una prueba compartida de exclusiones lo cubre). Esfuerzo: medio. Alternativa: parametrizar `walk` con «sin tope/sin filtro»: menos código, pero mezcla dos políticas en un recorrido ya complejo.

### Recomendación

Aproximaciones 1 y 3. Orden de trabajo sugerido: (1) `Unit.Level`, sección y alcance por ancla con sus pruebas; (2) lectura de inventarios ajenos y `unit_already_adopted`; (3) `adopt status`; (4) legado: recorrido, `resolveSources` parametrizada (H-77), auditoría y avisos (H-96, H-78); (5) `Templates` (H-75); (6) deltas, tabla de la spec (H-65), manuales y skills. Un solo cambio (una PR), un commit por tarea.

### Riesgos

- Las anclas dependen del orden de encabezados duplicados (`-1`, `-2`): insertar un encabezado repetido antes de otro desplaza las anclas ya adoptadas; `adopt status` debe tratar una ancla reclamada que ya no existe como aviso, no como fallo.
- Costo de `validate`/`doctor`: recorren la carpeta declarada (solo entradas, sin leer contenido); medir con carpetas de miles de ficheros.
- Cambiar `PatternProposal` y el mensaje `pattern_undeclared` rompe pruebas existentes (`pattern_test.go:94`, `check_ids_test.go:219`, `archive_adopt_ids_test.go`); es esperado.
- Editar a mano `openspec/specs/openspec-adoption/spec.md` (tabla y título) mientras la otra sesión cambia `openspecdoc`/`livespec`: sin conflicto de código, pero comprobar con `axiom sdd archive-integrate --check` al final.
- `requirement-identifiers` entra como segunda capacidad de la delta: comprobar que la otra sesión no la modifique en paralelo.

### Listo para propuesta

Sí. Resolver antes (o fijar en el diseño con la recomendación indicada) las decisiones 1-6 de la sección C.
