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
- [x] T2 · H-15: `sdd.id_pattern` acepta una lista de plantillas (decodificador, errores por elemento y repetidas, mensajes que citan todas), documentación y spec viva (RF-RID-01). Ruta: inline.
  - `internal/workspace/sdd.go`: `sddPattern` acepta el escalar o una lista (`sddPatternList`, `sddTemplate`); lista vacía, elemento que no es texto, plantilla inválida (con la línea del elemento) y repetida son errores.
  - `adopt check` (`check_ids.go`, `failPatternUndeclared`): cita todas las plantillas y, con un patrón ya declarado, propone añadir la del origen a la lista detrás de la canónica en vez de sustituirla. `adopt scan`: `declared_id_pattern.templates` y «coincide con la propuesta» si alguna plantilla de la lista lo es.
  - Documentación: `docs/manual-de-inicio.md` (lista, canónica, errores; corrige de paso que `adopt check` ya mide con el patrón declarado) y `axiom.example.yaml`. Spec viva: MODIFIED RF-RID-01.
  **RED:** `go test ./internal/workspace -run 'TestDecodeSDDIDPattern|TestDeclarationsIDPattern'` falló en `lista_de_una`, `lista_de_varias`, `lista_vacía`, `lista_con_un_mapa`, `lista_con_una_inválida` y `lista_con_una_repetida`; `go test ./internal/adoption/adoptcheck -run TestCheck_PatternUndeclared_ProponeAnadirLaPlantillaALaLista` falló (proponía copiar `id_pattern: "RF-<NNN>"` en lugar de añadirla); `go test ./internal/cli -run TestArchiveAdoptScanShowsTheDeclaredPattern/lista` falló (mostraba solo la canónica).
  **GREEN:** `go test ./internal/workspace ./internal/adoption/...` → `ok`; `go test ./internal/cli -run 'TestArchiveAdopt|IDPattern|TestSddKickoff'` → `ok`; `axiom archive integrate --odd id-pattern-lista --check` compone `requirement-identifiers`.
- [x] T3 · H-15: Ajustes edita `sdd.id_pattern` como lista (una plantilla por línea) y conserva el escalar con una sola. Ruta: inline.
  - `internal/settings`: `sdd.id_pattern` pasa a `TypeStringList` con la marca `oneAsText`; un texto se lee como lista de uno (`document.go`), el parche admite lista o texto y una lista de un elemento se escribe como texto (`patch.go`, `convertValue` y `buildValue`). La pantalla (`settings.js`) ya trata `stringList` con una plantilla por línea; la validación del motor rechaza repetidas e inválidas. `docs/usage.md` lo explica.
  **RED:** `go test ./internal/settings -run TestIDPatternIsAListOfTemplates` falló: `un texto se muestra como lista de una: tipo string`.
  **GREEN:** `go test ./internal/settings` → `ok` (ajustada `TestReadTypedValuesRevisionAndMetadata`, que fijaba el valor como texto); `go test ./internal/dashboard -run Settings` → `ok`.
- [x] T4 · H-24: `sdd.legacy_sources`; sus IDs ocupan números al integrar (ODD y SDD). Documentación y spec viva. Ruta: inline.
  - `internal/workspace/sdd_legacy.go`: la clave `sdd.legacy_sources` (lista no vacía de rutas sin repetir). `internal/adoption/legacy.go`: `LegacyIDs` recorre los orígenes con `Scan(ScanOptions{Sources})` y reconoce con el patrón del proyecto los IDs de los orígenes de texto. `internal/livespec/registry.go`: `RegistryOptions.Legacy` ocupa números en el asignador sin crear apariciones. `internal/cli/legacy_ids.go`: `archive integrate --odd` y `sdd archive-integrate` los pasan al registro y se niegan sin escribir si un origen no se puede leer.
  - Ajustes: entrada `sdd.legacy_sources` (lista). Documentación: `docs/manual-de-inicio.md`, `docs/usage.md`, `axiom.example.yaml`. Spec viva: ADDED `prov:RID:1` (el `--check` la numera `RF-RID-18`).
  **RED:** `go test ./internal/cli -run 'TestArchiveIntegrate(SkipsTheNumbersOfTheDeclaredLegacy|RefusesAMissingLegacySource)'` falló: `clave desconocida 'legacy_sources' en 'sdd'`; con la clave decodificada y sin cablear, el provisional repetía el primer número del legado y el origen inexistente no daba error.
  **GREEN:** `go test ./internal/cli -run 'TestArchiveIntegrate|TestSDDArchiveIntegrate|TestEveryProductionRefusalNamesResolutionOrDeclaresByDesign'` → `ok`; `go test ./internal/adoption ./internal/livespec ./internal/settings ./internal/workspace` → `ok`. `TestSDDArchiveIntegrateSkipsTheNumbersOfTheDeclaredLegacy` se escribió tras el arreglo (comparte el código de la ODD, cuya RED sí se observó).
- [ ] T5 · Cierre: `axiom archive integrate --odd id-pattern-lista`, PR, CI, merge y `done`.
  - Integración hecha en el commit de cierre: `prov:RID:1 → RF-RID-18` en `openspec/specs/requirement-identifiers/spec.md` (con la MODIFIED de RF-RID-01). Pendiente: PR, CI, merge y `done`.

## Spec viva

### Capacidad: requirement-identifiers

```openspec
## MODIFIED Requirements

### Requirement: Declaración del Patrón de Identificador en el Bloque `sdd:` con Decodificador Estricto y Lectura en Vivo (RF-RID-01)

`axiom.yaml` PUEDE declarar el patrón de los identificadores de requisito del proyecto en el bloque de primer nivel `sdd:`, con la clave `id_pattern` (`sdd.id_pattern`), junto a `iso` y sin alterarla. Su valor es una plantilla de texto o una lista no vacía de plantillas de texto; en la lista, la primera es la **canónica**. La declaración es válida en toda topología y no depende de `sdd.iso`: un proyecto que no declara ISO también puede declararla. El bloque `sdd:` sigue decodificándose de forma estricta por lista cerrada de claves (RF-ISO-01 de `sdd-iso-evidence`): una clave desconocida, un valor de `id_pattern` que no sea un escalar de texto ni una lista no vacía de escalares de texto (mapa, nulo, cadena vacía, lista vacía o lista con un elemento que no es un texto no vacío), una plantilla repetida en la lista y un patrón que no cumpla la gramática de RF-RID-03 DEBEN reportarse como error accionable, tanto al cargar la configuración como en `axiom workspace validate`, con código de salida `1`. El mensaje, en español, DEBE nombrar la clave y la línea (la del elemento, en una lista), el valor recibido, el motivo de la regla incumplida, un ejemplo de patrón válido y la salida para volver al patrón por defecto (retirar la clave), con la forma `sdd.id_pattern (línea N): la plantilla "<valor>" no es válida: <motivo>; un ejemplo válido es "RF-<DOM>-<NN>"; para el patrón por defecto (REQ-<n>.<m>) retira la clave`. Un patrón inválido NUNCA DEBE degradarse en silencio al valor por defecto ni ignorarse: la declaración inválida falla cerrada, también al sellar (`axiom sdd kickoff seal`) y en `axiom sdd status`.

Con una lista, un identificador DEBE ser válido si encaja con alguna de sus plantillas, y la primera con la que encaja DEBE fijar su serie, su número y el relleno de su siguiente número libre (`RF-5008-01` con `RF-<n>-<NN>` da `RF-5008-02`), de modo que la adopción, la integración, la búsqueda de repetidos y la trazabilidad reconocen todas las series. Los identificadores nuevos (los provisionales que numera la integración y las series que abre) DEBEN seguir la canónica, y la canónica es la plantilla que citan los mensajes y la que guarda la traza de archivado. Una lista de una sola plantilla DEBE equivaler a declararla como texto.

El patrón se lee **en vivo** de `axiom.yaml` en cada uso y NUNCA de `kickoff.yaml`: el esquema de `kickoff.yaml` no cambia y el sellado no copia el patrón. `sdd.iso` sigue congelándose en la instantánea del cambio (RF-KOF-12 de `sdd-lane-kickoff`) porque decide el proceso del cambio; el patrón define el vocabulario de la spec viva compartida y debe coincidir con el de la canónica contra la que se archiva. Un cambio en curso cuyo proyecto cambia de patrón se revalida contra el patrón vigente. Un `axiom.yaml` sin la clave se valida exactamente como antes de este cambio. El patrón se toma del `axiom.yaml` del workspace del comando.

#### Scenario: Un patrón válido se acepta

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: "RF-<DOM>-<NN>"}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** no se reporta ningún error por el bloque `sdd:`
- **Y** el patrón efectivo del proyecto es `RF-<DOM>-<NN>`

#### Scenario: El patrón es independiente de la declaración ISO

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: "RF-<DOM>-<NN>"}` y sin `iso`, y otro con `sdd: {iso: true, id_pattern: "RF-<DOM>-<NN>"}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** ninguno de los dos reporta error por la combinación de claves

#### Scenario: Una lista declara varias series con la primera como canónica

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: ["RF-<DOM>-<NNN>", "RF-<n>-<NN>", "NFR-<NNN>"]}`
- **CUANDO** se ejecuta `axiom workspace validate` y se integra una delta con `RF-IDT-001`, `RF-5008-01`, `NFR-002` y el provisional `prov:TIM:1`
- **ENTONCES** no se reporta ningún error y los tres identificadores son válidos
- **Y** el provisional se numera con la canónica (`RF-TIM-001`)

#### Scenario: Una lista con una plantilla repetida se rechaza

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: [RF-<m>, HU-<m>, RF-<m>]}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta `sdd.id_pattern` con la línea y la plantilla repetida
- **Y** el código de salida es `1`

#### Scenario: Un patrón inválido es un error accionable y no se ignora

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: "RF-<DOM>-"}` (sin número)
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta en español la clave `sdd.id_pattern` con su línea, el valor recibido y el motivo de la regla incumplida
- **Y** el mensaje incluye un ejemplo de patrón válido y la indicación de retirar la clave para usar el patrón por defecto
- **Y** el código de salida es `1`

#### Scenario: El patrón inválido se reporta también al cargar la configuración

- **DADO** el mismo `axiom.yaml` con el patrón inválido
- **CUANDO** se carga la configuración (por ejemplo, con `axiom sdd status`)
- **ENTONCES** la carga reporta el mismo error accionable
- **Y** no se asume el patrón por defecto

#### Scenario: Un patrón inválido falla cerrado al sellar

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: "<m><m>"}`
- **CUANDO** se ejecuta `axiom sdd kickoff seal` sobre un cambio de ese proyecto
- **ENTONCES** el sellado se rechaza con el error del patrón
- **Y** NO se escribe `kickoff.yaml`

#### Scenario: Un valor que no es texto ni lista de textos se rechaza

- **DADO** un `axiom.yaml` con `sdd: {id_pattern: {a: b}}`, con `sdd: {id_pattern: }` (nulo), con `sdd: {id_pattern: ""}`, con `sdd: {id_pattern: []}` o con una lista que contiene un mapa
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta que `sdd.id_pattern` debe ser un texto no vacío o una lista no vacía de ellos
- **Y** el código de salida es `1`

#### Scenario: Una clave desconocida sigue rechazándose

- **DADO** un `axiom.yaml` con `sdd: {id_patern: "RF-<DOM>-<NN>"}` (clave mal escrita)
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta en español la clave desconocida y las admitidas, entre las que figura `id_pattern`
- **Y** el código de salida es `1`

#### Scenario: Sin declaración la validación no cambia

- **DADO** un `axiom.yaml` sin la clave del patrón
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** el resultado es idéntico al anterior a este cambio

#### Scenario: El patrón se lee en vivo y el sellado no lo copia

- **DADO** un proyecto con `sdd: {id_pattern: "RF-<DOM>-<NN>"}`
- **CUANDO** se sella un cambio con `axiom sdd kickoff seal`
- **ENTONCES** el `kickoff.yaml` resultante no contiene el patrón ni ningún campo nuevo respecto de antes de este cambio

#### Scenario: Un cambio en curso se revalida contra el patrón vigente

- **DADO** un cambio ISO ya sellado cuya delta nombra `Alta de usuario (RF-USU-01)` con el patrón `RF-<DOM>-<NN>`
- **CUANDO** el proyecto cambia `axiom.yaml` a `sdd: {iso: true, id_pattern: "HU-<NNN>"}` y se ejecuta `axiom sdd status <cambio> --json`
- **ENTONCES** el nombre se evalúa con el patrón `HU-<NNN>`, no con el vigente al sellar
- **Y** se proyecta el motivo tipado de identificador nombrando el patrón `HU-<NNN>`

## ADDED Requirements

### Requirement: Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar (`sdd.legacy_sources`) (RF-RID-18)

El bloque `sdd:` de `axiom.yaml` PUEDE declarar la clave `legacy_sources`: una lista no vacía de rutas sin repetir, cada una un documento o una carpeta relativos al workspaceRoot con requisitos del sistema anterior aún no adoptados. Un valor que no sea una lista no vacía de textos no vacíos, o una ruta repetida, DEBE ser un error de `axiom workspace validate` que nombre `sdd.legacy_sources` y la línea.

Con la clave declarada, `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN recorrer esos orígenes con las reglas de `axiom archive adopt scan --source` (mismas exclusiones por defecto, tope y extensiones), reconocer en sus orígenes de texto los identificadores válidos para el patrón del proyecto (todas las plantillas de `sdd.id_pattern`) y darlos por ocupados en la numeración: el siguiente número libre de una serie y la numeración de los provisionales DEBEN saltarlos. Esos identificadores NO DEBEN contar como apariciones de la spec viva: ni rechazan un ADDED que reutiliza el mismo identificador (adoptar un requisito del legado con su identificador es legítimo) ni son repetidos. Los orígenes `.docx`, `.xlsx` y `.pdf` no aportan identificadores. Una ruta que no existe, sale del workspace o hace superar el tope de ficheros DEBE hacer que la integración se niegue sin escribir nada, nombrando `sdd.legacy_sources` y la ruta, con la continuación de corregirla o retirarla si esa área ya se adoptó. Sin la clave, la integración no cambia.

#### Scenario: Un provisional salta los números del legado

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/legado.md]}`, el patrón `RF-<DOM>-<NNN>`, un `docs/legado.md` que usa `RF-TIM-002` y `RF-TIM-003` y una spec viva con `RF-TIM-001`
- **CUANDO** se integra un documento ODD con el provisional `prov:TIM:1`
- **ENTONCES** el provisional se numera `RF-TIM-004`

#### Scenario: El carril SDD también salta los números del legado

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/legado.md]}`, el patrón `RF-<DOM>-<NNN>` y un `docs/legado.md` que usa `RF-PAG-001` a `RF-PAG-004`
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sobre un cambio con el provisional `prov:PAG:1`
- **ENTONCES** el provisional se numera `RF-PAG-005`

#### Scenario: Un origen del legado que no existe niega la integración

- **DADO** un proyecto con `sdd: {legacy_sources: [docs/no-existe.md]}`
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** la orden termina con error que nombra `sdd.legacy_sources` y `docs/no-existe.md`
- **Y** no se escribe nada

#### Scenario: Los identificadores del legado no son repetidos

- **DADO** un legado declarado que usa `RF-TIM-001`
- **CUANDO** se integra la adopción de ese requisito con su mismo identificador
- **ENTONCES** no se rechaza por repetido ni por colisión con el legado
```

## Candidatos a hallazgo

- **`adopt scan` sigue proponiendo una sola plantilla.** `ProposePattern` (`internal/adoption/pattern.go:120`) declara «mezcla de esquemas» y no propone nada cuando un mismo origen trae varias series (`RF-IDT-001` y `RF-5008-01`); con `sdd.id_pattern` como lista podría proponer una plantilla por serie, la mayoritaria primero.
- **El legado no protege de un ADDED definitivo.** Con `sdd.legacy_sources`, un cambio que no es de adopción y añade a mano `(RF-TIM-002)`, ya usado por el legado, no se rechaza: los IDs del legado solo ocupan números (decisión de este cambio, para no romper la adopción). Distinguir el cambio de adopción permitiría avisar en los demás.
- **Mensajes con `--source` fuera de `adopt scan`.** `resolveSources` (`internal/adoption/scan.go:164-210`) nombra `--source` en sus errores; vistos desde `sdd.legacy_sources` (envueltos por `legacyRequirementIDs`) la palabra confunde.
- **Orígenes binarios sin identificadores.** `.docx`, `.xlsx` y `.pdf` no aportan IDs ni al inventario ni al legado (`scan.go:363-367`): un legado solo en Word no protege la numeración.

## Verificación en F7

- Declarar en la copia de KVP25 `sdd.id_pattern` con las dos series (`RF-<DOM>-<NNN>` y `RF-<n>-<NN>`) y comprobar que `adopt check` deja de dar `pattern_undeclared` por la segunda.
- Declarar el documento legado en `sdd.legacy_sources` y repetir el cambio de F5: los provisionales `prov:TIM:*` deben numerarse por encima de `RF-TIM-004`.

## Commits con cambios pedidos

(ninguno)

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:RID:1
    definitive: RF-RID-18
    capability: requirement-identifiers
    requirement: Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar (`sdd.legacy_sources`) (RF-RID-18)
```
