# Delta para `openspec-adoption`

## MODIFIED Requirements

### Requirement: `axiom archive adopt scan` Inventaría los Orígenes (RF-ADP-01)

`axiom archive adopt scan [--path <dir>] [--change <cambio>] [--json]` DEBE producir un inventario de solo lectura de los orígenes candidatos del proyecto (ficheros de requisitos fuera de `openspec/specs/` y de `openspec/changes/`) y de sus unidades: para cada origen, sus ficheros, sus encabezados, los identificadores ajenos reconocidos por patrón (por ejemplo `RF-120`), los candidatos a `technical_context` (documentación mantenida y de referencia) propuestos para declarar en `axiom.yaml` y, cuando los identificadores ajenos lo permiten, una propuesta de patrón de identificadores (`sdd.id_pattern`). El inventario DEBE ser determinista: el mismo árbol produce el mismo inventario con el mismo orden y las mismas anclas. Sin `--change`, la orden NO DEBE escribir ningún fichero. Con `--change <cambio>`, DEBE escribir únicamente el inventario en la carpeta del cambio (`adoption-inventory.yaml`, formato `axiom.openspec-adoption-inventory/v1`) y nada más. Como escritor Go de la carpeta del cambio, DEBE consultar la guarda A de RF-BRA-20 (`change-branch-lifecycle`) en el contexto ordinario antes de escribir y, ante `wrong_branch`, DEBE negarse sin escribir nada y devolver la continuación de `axiom branch ensure`. Sin ningún origen candidato, la orden DEBE informarlo y finalizar con código `0`. La orden NO DEBE requerir que exista `openspec/`.

**Propuesta de patrón.** A partir de los identificadores ajenos de TODAS las unidades de todos los orígenes, `scan` DEBE calcular una propuesta de patrón con su evidencia y sus conflictos, y mostrarla en el informe de texto junto a los candidatos a `technical_context`. La propuesta es una lista de plantillas, una por esquema de identificador (prefijo, separador y presencia de dominio), y en el inventario JSON se expresa como los campos aditivos `proposed_id_pattern` (omitido cuando no hay identificadores ajenos) y, dentro de él, `templates`; el campo `template` conserva la primera plantilla de la lista por compatibilidad con los lectores anteriores. El formato `axiom.openspec-adoption-inventory/v1` NO sube de versión y la propuesta no interviene en la detección de inventario desactualizado. La propuesta DEBE cumplir:

1. Cada plantilla propuesta es un patrón válido según `reqid`, y entre todas reconocen como válidos TODOS los identificadores ajenos de los que se derivan; un esquema para el que no existe plantilla válida NO recibe plantilla y se informa como conflicto nombrado.
2. Con un único prefijo, un único separador y el mismo ancho con ceros iniciales (`RF-001`…`RF-120`), propone `RF-<NNN>`; con un único esquema de ancho mixto (`RF-1`, `RF-001`), propone `RF-<m>`; con dominio en todos los identificadores del esquema, usa `<DOM>`.
3. Con varios esquemas (varios prefijos como `RF` y `RNF`, con y sin dominio, separadores distintos), `scan` DEBE proponer una plantilla por esquema, ordenadas por frecuencia descendente (número de identificadores del esquema) y, a igualdad, alfabéticamente. Solo quedan como conflicto nombrado, con el recuento por prefijo, separador, dominio y ancho como evidencia, los esquemas que ninguna plantilla válida puede expresar. Axiom NO normaliza ni reescribe los identificadores del cliente: normalizarlos es tarea de la persona.
4. La propuesta es determinista: el mismo árbol produce la misma propuesta, las mismas evidencias y el mismo orden de plantillas.
5. `scan` NO DEBE escribir `axiom.yaml` ni ofrecer una opción que lo escriba, con o sin `--change`; la persona declara el patrón.

**Tipo propuesto por unidad.** `scan` DEBE sugerir para cada unidad un tipo de destino en el campo aditivo `kind` de la unidad (omitido cuando no hay propuesta; el formato `v1` no sube de versión y el campo no interviene en la vigencia del inventario). La propuesta es determinista y se decide en este orden:

1. `requisito` cuando el título de la unidad lleva un identificador ajeno;
2. si no, el tipo de la lista cerrada de documentos tipados (`glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones`, `seguridad`; RF-SPD-01) cuyas palabras clave aparecen en el título de la unidad, sin distinguir mayúsculas ni tildes;
3. si no, el tipo cuyas palabras clave aparecen en el nombre del fichero;
4. si no, `requisito` cuando la sección de la unidad trae identificadores ajenos;
5. si no, ninguna propuesta.

El tipo es solo una propuesta para quien redacta la migración: `scan` lo propone aunque el proyecto no active ese tipo en `sdd.spec_documents`, y `adopt check` NO DEBE imponerlo. El informe de texto muestra el tipo propuesto junto a cada unidad.

Supuesto: el inventario con `--change` es la referencia de cobertura de RF-ADP-03; sin esa opción, el detector del hub lo reutiliza sin escribir (RF-HUB-10 de `multi-project-hub`). Los identificadores ajenos que `scan` reconoce son los de su lista cerrada de prefijos; con un prefijo fuera de ella no hay propuesta y la persona puede declarar el patrón a mano.
(Previously: la propuesta era un patrón candidato único (`template`); cualquier mezcla de series, como `RF` y `RNF`, quedaba como conflicto sin plantilla. Antes de los documentos tipados, la unidad no llevaba ningún tipo propuesto.)

#### Scenario: El inventario lista orígenes y unidades sin escribir
- **DADO** un proyecto con `docs/requisitos.md` con dos encabezados que contienen `RF-001` y `RF-002`
- **CUANDO** se ejecuta `axiom archive adopt scan`
- **ENTONCES** el inventario lista el origen, sus dos unidades con su ruta y ancla, y los identificadores `RF-001` y `RF-002`
- **Y** no se crea ni se modifica ningún fichero

#### Scenario: El inventario es determinista
- **DADO** el mismo árbol de ficheros
- **CUANDO** se ejecuta `adopt scan --json` dos veces
- **ENTONCES** las dos salidas son idénticas, incluido `proposed_id_pattern`

#### Scenario: Con `--change` solo se escribe el inventario
- **DADO** un cambio `adopcion-requisitos`
- **CUANDO** se ejecuta `axiom archive adopt scan --change adopcion-requisitos`
- **ENTONCES** la carpeta del cambio contiene el inventario
- **Y** ningún otro fichero del proyecto cambia, `axiom.yaml` incluido

#### Scenario: `adopt scan --change` se niega fuera de rama
- **DADO** un cambio `adopcion-requisitos` con instantánea y el repositorio desplegado en la rama de integración
- **CUANDO** se ejecuta `axiom archive adopt scan --change adopcion-requisitos`
- **ENTONCES** se niega con `wrong_branch` y la continuación de `axiom branch ensure`
- **Y** no se crea el inventario ni ningún otro fichero de la carpeta del cambio

#### Scenario: Sin orígenes candidatos
- **DADO** un proyecto sin documentación de requisitos fuera de `openspec/`
- **CUANDO** se ejecuta `adopt scan`
- **ENTONCES** informa de que no hay orígenes candidatos y el código de salida es `0`
- **Y** no hay propuesta de patrón

#### Scenario: Candidatos a `technical_context`
- **DADO** un proyecto con documentación técnica y de requisitos sin bloque `technical_context:`
- **CUANDO** se ejecuta `adopt scan`
- **ENTONCES** el informe propone candidatos a `maintained` y a `reference` sin modificar `axiom.yaml`

#### Scenario: Se propone `RF-<NNN>` para `RF-001`…`RF-120`
- **DADO** un origen cuyas unidades llevan los identificadores `RF-001` a `RF-120`
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** `proposed_id_pattern` propone la plantilla `RF-<NNN>` con la evidencia de 120 identificadores del prefijo `RF` con ancho 3
- **Y** `templates` contiene solo `RF-<NNN>` y `template` es igual a esa plantilla
- **Y** no informa ningún conflicto
- **Y** la plantilla reconoce como válidos los 120 identificadores

#### Scenario: Anchos mixtos del mismo esquema proponen `RF-<m>`
- **DADO** un origen con `RF-1`, `RF-2` y `RF-010`
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** `proposed_id_pattern` propone la plantilla `RF-<m>`
- **Y** no informa ningún conflicto

#### Scenario: Prefijos distintos proponen una lista de plantillas
- **DADO** un origen con `RF-001`, `RF-002` y `RNF-001`
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** `templates` es `["RF-<NNN>", "RNF-<NNN>"]`, con la evidencia del recuento por prefijo
- **Y** `template` conserva la primera plantilla, `RF-<NNN>`
- **Y** no se informa ningún conflicto `mixed_*`
- **Y** no se modifica ningún fichero

#### Scenario: El orden de las plantillas es por frecuencia y después alfabético
- **DADO** un origen con tres identificadores `RNF-001` a `RNF-003`, tres `RF-001` a `RF-003` y uno `HU-001`
- **CUANDO** se ejecuta `adopt scan --json` dos veces
- **ENTONCES** `templates` es `["RF-<NNN>", "RNF-<NNN>", "HU-<NNN>"]` en las dos salidas
- **Y** la igualdad de frecuencia entre `RF` y `RNF` se resuelve alfabéticamente

#### Scenario: Un esquema que ninguna plantilla válida expresa es un conflicto
- **DADO** un origen cuyos identificadores de un esquema no admiten ninguna plantilla válida según `reqid`
- **CUANDO** se ejecuta `adopt scan`
- **ENTONCES** el informe nombra el conflicto de ese esquema con su evidencia (prefijo, separador, dominio y ancho)
- **Y** ese esquema no recibe plantilla, y los demás esquemas del origen sí la reciben

#### Scenario: Sin identificadores ajenos no hay propuesta
- **DADO** un origen sin ningún identificador ajeno reconocido
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** el inventario NO contiene el campo `proposed_id_pattern`
- **Y** un lector del formato `v1` anterior lo procesa sin cambios

#### Scenario: Un lector anterior ignora `templates`
- **DADO** un inventario con `proposed_id_pattern` que trae `templates`
- **CUANDO** lo lee un lector del formato `v1` que no conoce ese campo
- **ENTONCES** lo procesa sin cambios y usa `template`

#### Scenario: `scan` nunca escribe `axiom.yaml`
- **DADO** un proyecto con identificadores ajenos y un cambio de adopción
- **CUANDO** se ejecuta `adopt scan --change <cambio>`, con o sin opciones adicionales
- **ENTONCES** `axiom.yaml` queda byte a byte igual
- **Y** la orden no admite ninguna opción que escriba el patrón

#### Scenario: El escaneo propone el tipo de cada unidad
- **DADO** un `docs/00_Glosario.md` con las unidades `Glosario`, `Paciente` y `Cita`, y un `docs/requisitos.md` con `## Alta de paciente (RF-001)` y `## Modelo de datos`
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** las tres unidades del glosario llevan `kind: glosario`
- **Y** la unidad `Alta de paciente (RF-001)` lleva `kind: requisito` y `Modelo de datos` lleva `kind: modelo-datos`

#### Scenario: El título con identificador manda sobre el nombre del fichero
- **DADO** un `docs/glosario.md` con una unidad `## Término RF-010` y otra `## Cita` cuya sección menciona `RF-001`
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** la primera unidad lleva `kind: requisito` y la segunda `kind: glosario`

#### Scenario: Sin propuesta no hay campo `kind`
- **DADO** un `docs/requisitos.md` con una unidad `## Introducción` sin identificadores ni palabras clave
- **CUANDO** se ejecuta `adopt scan --json`
- **ENTONCES** esa unidad no lleva el campo `kind`
- **Y** un lector del formato `v1` anterior lee el inventario sin cambios

#### Scenario: `check` no impone el tipo propuesto
- **DADO** una unidad con `kind: glosario` migrada a un requisito con su escenario y su `Origen:`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta ningún fallo por el tipo


### Requirement: Formato del Cambio de Adopción (RF-ADP-02)

Un cambio de adopción es un cambio SDD ordinario (kickoff, compuertas y archivado normales) cuya delta de spec DEBE contener únicamente `## ADDED Requirements` en `specs/<capacidad>/spec.md` y, en los documentos de spec tipados (`specs/<capacidad>/<tipo>.md`, RF-SPD-02 y RF-SPD-03), únicamente `## ADDED Entries`. El cambio DEBE traer al menos una de esas deltas; una capacidad PUEDE traer solo deltas tipadas. Cada requisito DEBE llevar en su título exactamente un identificador: o bien un identificador definitivo válido según el patrón declarado (`(RF-001)` con `RF-<NNN>`; `(REQ-n.m)` con el patrón por defecto), o bien un identificador provisional de RF-RID-09 (`(prov:<series>:<ordinal>)`). Cada requisito DEBE llevar en su cuerpo al menos una línea `Origen: <ruta>#<ancla> (<ID original>)`, donde `<ID original>` es el identificador de la unidad en el origen cuando existe y se omite cuando la unidad no tiene identificador. Las unidades del inventario que no se migran DEBEN figurar en una lista `Descartado:` del cambio, cada una con su motivo (`<ruta>#<ancla>: <motivo>`, no vacío); la ubicación exacta de la lista dentro de la carpeta del cambio la fija el diseño. La composición al archivar conserva el texto `Origen:` del cuerpo sin tratamiento especial.

**Entradas de documentos tipados.** Una unidad que no es un requisito (un término de glosario, una entidad del modelo de datos, un flujo, una pantalla, un sistema externo o un control de seguridad) PUEDE migrarse a una entrada `### <Título>` de la delta `<tipo>.md` de un tipo activado en `sdd.spec_documents`. Cada entrada DEBE llevar en su cuerpo al menos una línea `Origen: <ruta>#<ancla> (<ID original>)`, con la misma forma que en un requisito, y NO lleva identificador ni escenario: su clave es el título. Así lo que no es un requisito se migra en lugar de descartarse; `Descartado:` queda para lo que de verdad no aporta, como una portada, un índice o un historial de versiones. La guía de adopción de la skill `sdd-spec` NO DEBE pedir que se descarte un glosario.
(Previously: la delta solo admitía `## ADDED Requirements` y lo que no era un requisito, como un glosario, solo se podía descartar; la guía pedía descartarlo. Antes: el título llevaba un identificador `(REQ-n.m)` fijo del patrón por defecto, sin identificadores del cliente ni provisionales.)

#### Scenario: Requisito migrado con su procedencia
- **DADO** un proyecto con `sdd.id_pattern: RF-<NNN>` y un requisito `(RF-001)` con `Origen: docs/requisitos.md#rf-001 (RF-001)` y un escenario
- **CUANDO** se analiza el cambio de adopción
- **ENTONCES** el requisito se reconoce con su identificador `RF-001`, su procedencia y su identificador original `RF-001`

#### Scenario: Requisito con patrón por defecto
- **DADO** un proyecto sin `sdd.id_pattern` y un requisito `(REQ-40.1)` con `Origen: docs/requisitos.md#rf-001`
- **CUANDO** se analiza el cambio de adopción
- **ENTONCES** el requisito se reconoce con el identificador `REQ-40.1` y su procedencia

#### Scenario: Requisito de un origen sin identificador con provisional
- **DADO** un requisito con título `(prov:30:<k>)` y `Origen: docs/vision.md#alcance` sin identificador original
- **CUANDO** se analiza el cambio de adopción
- **ENTONCES** el requisito se reconoce con su provisional y su procedencia

#### Scenario: Una unidad descartada con motivo
- **DADO** una lista `Descartado:` con `docs/requisitos.md#glosario: no es un requisito`
- **CUANDO** se analiza el cambio
- **ENTONCES** la unidad se reconoce como descartada con su motivo

#### Scenario: Un requisito puede citar varios orígenes
- **DADO** un requisito con dos líneas `Origen:` que apuntan a dos unidades
- **CUANDO** se analiza el cambio
- **ENTONCES** ambas unidades cuentan como cubiertas por ese requisito

#### Scenario: Un término de glosario se migra a una entrada
- **DADO** un proyecto con `sdd.spec_documents: [glosario]` y una delta `specs/proyecto/glosario.md` con `## ADDED Entries` y `### Paciente` que lleva `Origen: docs/00_Glosario.md#paciente`
- **CUANDO** se analiza el cambio de adopción
- **ENTONCES** la entrada se reconoce con su procedencia, sin identificador ni escenario
- **Y** la unidad `docs/00_Glosario.md#paciente` cuenta como cubierta por esa entrada

#### Scenario: La guía no pide descartar el glosario
- **DADO** el texto de la guía de adopción de `sdd-spec`
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** propone migrar el glosario, el modelo de datos y el resto de información no normativa a entradas de documentos tipados
- **Y** no menciona el glosario entre lo que se descarta


### Requirement: `axiom archive adopt check --change <cambio>` Verifica el Cambio de Adopción (RF-ADP-03)

`axiom archive adopt check --change <cambio> [--path <dir>] [--json]` DEBE verificar de forma determinista, sin modelo y sin escribir ningún fichero, midiendo con el patrón efectivo del proyecto (el declarado en `axiom.yaml`, `sdd.id_pattern`, o el por defecto; el mismo que usan `archive-integrate` y el resto de verbos): (a) formato: la delta solo contiene `## ADDED Requirements` en `spec.md` y `## ADDED Entries` en los documentos tipados, y cada requisito tiene en su título un identificador definitivo conforme al patrón efectivo o un provisional válido (RF-RID-09); (b) unicidad: ningún identificador se repite dentro del cambio ni coincide con uno de `openspec/specs/` o de otro cambio activo, comparando por clave de identidad (serie, número entero) y no por cadena, de modo que `RF-1` y `RF-001` cuentan como el mismo identificador y por tanto duplicado; (c) escenarios: cada requisito tiene al menos un `#### Scenario:`; (d) procedencia: cada requisito, y cada entrada tipada, tiene al menos una línea `Origen:` y cada `Origen:` resuelve a un fichero y a un ancla existentes; (e) cobertura: cada unidad del alcance del inventario (todas las del inventario cuando este no lleva alcance) figura en algún `Origen:` (de un requisito o de una entrada tipada) o en `Descartado:` con motivo no vacío; las unidades de un documento compartido que quedan fuera del alcance NO se exigen ni fallan; (f) coincidencia del identificador original: cuando el título lleva un identificador definitivo, y alguna línea `Origen:` trae `<ID original>`, el identificador del título DEBE coincidir con el `<ID original>` de al menos una de esas líneas (comparando por clave de identidad); un título con identificador provisional cuyo `Origen:` trae `<ID original>` se rechaza, porque el identificador del cliente se conserva; (g) patrón declarado (`pattern_undeclared`): cuando el inventario guardado trae identificadores ajenos en las unidades del alcance y el patrón efectivo no los reconoce como válidos (no hay `sdd.id_pattern` y el por defecto no los cubre, o el declarado no los cubre), la orden DEBE rechazar con un motivo que cite las líneas exactas de `sdd:` / `id_pattern:` que hay que copiar en `axiom.yaml`, y que sea la lista de plantillas propuestas cuando el origen mezcla series; (h) unidad ya adoptada (`unit_already_adopted`): por cada unidad del alcance que otro cambio activo o un cambio archivado ya cubre, la orden DEBE fallar nombrando la unidad y ese cambio. Otro cambio cubre una unidad cuando la cita en una línea `Origen:` de su delta (de un requisito o de una entrada ADDED o MODIFIED de un documento tipado) o la lista en `## Descartado` de su `adoption.md`; para los cambios archivados cuentan además los `Origen:` de la spec viva (`openspec/specs/`), tanto de los requisitos de `spec.md` como de las entradas de los documentos tipados; el fallo nombra la entrada y su documento cuando la reclama una entrada. El mero inventario de otro cambio NO reclama ninguna unidad. El cambio que se comprueba se excluye a sí mismo. La regla se deriva de los identificadores ajenos del inventario guardado, de modo que también funciona con inventarios escritos antes de este cambio. La regla de serie única por cambio ya NO existe: un cambio de adopción PUEDE usar la serie, el prefijo o el dominio que el patrón declarado admita. La orden DEBE reportar todos los fallos, no solo el primero, cada uno con un motivo tipado que nombre el requisito o la unidad y la regla incumplida, y finalizar con código distinto de cero si hay alguno. Sin inventario en la carpeta del cambio, DEBE rechazar con un motivo tipado que remita a `axiom archive adopt scan --change <cambio>`. Un patrón declarado inaccesible o inválido DEBE dar el mismo error accionable que el resto de verbos.

**Documentos tipados.** La orden DEBE leer, en cada `specs/<capacidad>/` del cambio, la delta `<tipo>.md` de cada tipo de la lista cerrada de RF-SPD-01, y DEBE aplicarle:

1. Formato: un fichero de un tipo que el proyecto no activa en `sdd.spec_documents` es un fallo `format` que nombra el fichero y la clave; una sección `## MODIFIED Entries`, `## REMOVED Entries` o `## RENAMED Entries`, un encabezado `## ` que no es una sección de entradas o una delta tipada sin ninguna entrada ADDED es un fallo `format`. Un cambio sin ninguna delta, de requisitos ni tipada, es un fallo `format`.
2. Unicidad: dos entradas con el mismo título en la misma delta tipada, o una entrada ADDED cuyo título ya existe en `openspec/specs/<capacidad>/<tipo>.md`, son un fallo `uniqueness` que nombra el título y el documento.
3. Procedencia: cada entrada DEBE llevar al menos un `Origen:`, y cada `Origen:` se resuelve con las mismas reglas que el de un requisito, alcance del inventario incluido; los fallos nombran la entrada.
4. Las reglas de identificador del título, de escenario y de coincidencia del identificador original (`origin_id`) NO se aplican a las entradas; el `<ID original>` de su `Origen:` se conserva como texto.
5. `pattern_undeclared` y `foreign_id_conflict` NO cuentan las unidades del alcance que solo cubren entradas tipadas (ningún requisito del cambio las cita), igual que no cuentan las descartadas: sus identificadores no pasan a ser identificadores de la spec viva.

Sin ninguna delta tipada, la orden se comporta exactamente igual que antes.
(Previously: la delta tipada no se leía, lo que no era un requisito solo se cubría descartándolo y las reclamaciones de `unit_already_adopted` solo leían los `Origen:` de requisitos. Antes: la cobertura exigía todas las unidades de los documentos del inventario, sin distinguir el alcance, y no existía la regla `unit_already_adopted`: nada comprobaba que dos cambios adoptaran la misma unidad. Antes: formato y unicidad se medían con el patrón por defecto fijo `REQ-n.m`, no admitía provisionales, comparaba la unicidad por cadena, no comparaba el identificador original con el del título, no existía `pattern_undeclared` y una regla de serie única rechazaba mezclas y series existentes.)

#### Scenario: Un cambio válido pasa
- **DADO** un cambio de adopción con solo ADDED, identificadores únicos conformes al patrón efectivo, escenarios, `Origen:` resolubles y todas las unidades cubiertas o descartadas con motivo
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** finaliza con código `0`

#### Scenario: Identificadores del cliente con el patrón declarado pasan
- **DADO** `sdd.id_pattern: RF-<NNN>` y requisitos `(RF-001)`…`(RF-120)` cada uno con `Origen:` que trae su mismo `<ID original>`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta ningún fallo de formato, unicidad ni coincidencia de identificador original

#### Scenario: Un MODIFIED se rechaza
- **DADO** una delta de adopción con un `## MODIFIED Requirements`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando la sección y la regla de formato

#### Scenario: Identificador fuera del patrón declarado
- **DADO** `sdd.id_pattern: RF-<NNN>` y un requisito `(REQ-40.1)` o `(RF-USU-01)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla de formato nombrando el requisito, su identificador y el patrón declarado

#### Scenario: Identificador duplicado dentro del cambio
- **DADO** dos requisitos `(RF-001)` en el cambio
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el identificador y los dos requisitos

#### Scenario: Colisión con la spec viva o con otro cambio activo
- **DADO** un requisito `(RF-001)` y un `RF-001` ya presente en `openspec/specs/` o en un cambio activo
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el identificador y dónde ya existe

#### Scenario: Anchos distintos del mismo número son duplicado
- **DADO** `sdd.id_pattern: RF-<m>` y requisitos `(RF-1)` y `(RF-001)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla como duplicado nombrando ambos requisitos y la clave (serie `RF`, número `1`)

#### Scenario: Una mezcla que no cubre el patrón declarado se rechaza
- **DADO** `sdd.id_pattern: RF-<NNN>` y requisitos `(RF-001)` y `(RNF-001)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla de formato en el requisito `RNF-001`
- **Y** la orden no reescribe ningún identificador

#### Scenario: Coincidencia del identificador original con el del título
- **DADO** un requisito `(RF-001)` con `Origen: docs/requisitos.md#rf-002 (RF-002)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el requisito, el identificador del título y el `<ID original>` de su `Origen:`

#### Scenario: Con varios orígenes basta que el título coincida con alguno
- **DADO** un requisito `(RF-001)` con dos líneas `Origen:`, una con `(RF-001)` y otra con `(RF-002)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta fallo de coincidencia de identificador original

#### Scenario: Con varios orígenes ninguno coincide
- **DADO** un requisito `(RF-001)` con dos líneas `Origen:` con `(RF-002)` y `(RF-003)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el requisito y los dos identificadores originales

#### Scenario: Un provisional cuyo `Origen:` trae identificador se rechaza
- **DADO** un requisito titulado con un provisional y `Origen: docs/requisitos.md#rf-001 (RF-001)`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el requisito e indicando que debe conservar el identificador del cliente `RF-001`

#### Scenario: Un provisional con origen sin identificador pasa
- **DADO** un requisito titulado con un provisional válido y `Origen:` sin `<ID original>`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta fallo de formato ni de coincidencia de identificador original

#### Scenario: `pattern_undeclared` sin patrón declarado
- **DADO** un inventario con identificadores ajenos `RF-001`…`RF-120`, un proyecto sin `sdd.id_pattern` y un cambio válido en lo demás
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla con la regla `pattern_undeclared`
- **Y** el motivo cita las líneas exactas `sdd:` e `id_pattern: "RF-<NNN>"` para copiar en `axiom.yaml`

#### Scenario: `pattern_undeclared` con un origen de varias series cita la lista
- **DADO** un inventario con identificadores ajenos `RF-001` y `RNF-001` y un proyecto sin `sdd.id_pattern`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla con la regla `pattern_undeclared`
- **Y** el motivo cita la lista de plantillas propuestas, `RF-<NNN>` y `RNF-<NNN>`, para copiar en `axiom.yaml` en lugar de pedir normalizar a mano

#### Scenario: `pattern_undeclared` con un patrón declarado que no cubre el origen
- **DADO** el mismo inventario y `sdd.id_pattern: HU-<NNN>`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla con la regla `pattern_undeclared` citando el patrón propuesto

#### Scenario: `pattern_undeclared` con un inventario anterior a este cambio
- **DADO** un inventario sin el campo `proposed_id_pattern` pero con identificadores ajenos que el patrón efectivo no cubre
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla con la regla `pattern_undeclared`

#### Scenario: Origen sin identificadores no exige declarar patrón
- **DADO** un inventario sin identificadores ajenos y un proyecto sin `sdd.id_pattern`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta `pattern_undeclared`

#### Scenario: Ya no hay regla de serie única
- **DADO** un cambio con requisitos `(REQ-40.1)` y `(REQ-41.1)`, o con una serie `28` ya presente en `openspec/specs/` y un número libre dentro de ella
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta ningún fallo de serie
- **Y** la unicidad se evalúa solo por clave de identidad (serie, número)

#### Scenario: Requisito sin escenario
- **DADO** un requisito sin ningún `#### Scenario:`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando el requisito

#### Scenario: `Origen:` que no resuelve
- **DADO** un `Origen:` con una ruta inexistente y otro con un ancla que no existe en el fichero
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando cada `Origen:`, la ruta o el ancla que no resuelve

#### Scenario: Unidad sin cubrir ni descartar
- **DADO** una unidad del alcance del inventario ausente de todo `Origen:` y de `Descartado:`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando la unidad

#### Scenario: Solo se exige la cobertura de las unidades del alcance
- **DADO** un inventario con `scope: [docs/req.md#area-a]` y un `docs/req.md` con otra sección `area-b` sin migrar ni descartar
- **CUANDO** se ejecuta `adopt check` con la delta que migra `area-a`
- **ENTONCES** no se reporta ningún fallo de cobertura por `area-b`
- **Y** la verificación finaliza con código `0` sin que el cambio descarte nada ajeno a su sección

#### Scenario: Descartado sin motivo
- **DADO** una unidad en `Descartado:` sin motivo
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla nombrando la unidad y la falta de motivo

#### Scenario: Unidad ya adoptada por un cambio archivado
- **DADO** un cambio archivado cuya delta cita `Origen: docs/req.md#area-a (RF-001)` y un cambio con alcance `docs/req.md` entero que incluye `area-a`
- **CUANDO** se ejecuta `adopt check` sobre este último
- **ENTONCES** falla con la regla `unit_already_adopted` nombrando la unidad `docs/req.md#area-a` y el cambio archivado

#### Scenario: Unidad ya adoptada por un cambio activo
- **DADO** un cambio activo cuya delta cita `Origen: docs/req.md#area-b` y otro cambio con alcance que incluye `area-b`
- **CUANDO** se ejecuta `adopt check` sobre el segundo
- **ENTONCES** falla con la regla `unit_already_adopted` nombrando la unidad y el cambio activo

#### Scenario: Una unidad descartada por otro cambio también cuenta como cubierta
- **DADO** un cambio activo que lista `docs/req.md#portada` en el `## Descartado` de su `adoption.md` y otro cambio con alcance que incluye `portada`
- **CUANDO** se ejecuta `adopt check` sobre el segundo
- **ENTONCES** falla con la regla `unit_already_adopted` nombrando la unidad y el cambio que la descarta

#### Scenario: Los `Origen:` de la spec viva cuentan para los cambios archivados
- **DADO** un requisito de `openspec/specs/<capacidad>/spec.md` con `Origen: docs/req.md#area-a` cuyo cambio de origen ya se archivó
- **CUANDO** se ejecuta `adopt check` sobre un cambio cuyo alcance incluye `area-a`
- **ENTONCES** falla con la regla `unit_already_adopted` nombrando la unidad

#### Scenario: El mero inventario de otro cambio no reclama nada
- **DADO** un cambio activo con un inventario que incluye `docs/req.md#area-b` pero sin delta ni `adoption.md` que la cite o la descarte
- **CUANDO** se ejecuta `adopt check` sobre otro cambio cuyo alcance incluye `area-b`
- **ENTONCES** no se reporta `unit_already_adopted`

#### Scenario: Alcances disjuntos pasan
- **DADO** un cambio archivado que adoptó `docs/req.md#area-a` y un cambio con alcance `docs/req.md#area-b`
- **CUANDO** se ejecuta `adopt check` sobre este último
- **ENTONCES** no se reporta `unit_already_adopted`

#### Scenario: El cambio comprobado se excluye a sí mismo
- **DADO** un cambio cuya delta cita `Origen: docs/req.md#area-a`
- **CUANDO** se ejecuta `adopt check` sobre ese mismo cambio
- **ENTONCES** no se reporta `unit_already_adopted` por sus propias citas

#### Scenario: Se reportan todos los fallos
- **DADO** un cambio con un requisito sin escenario, una unidad sin cubrir y un identificador duplicado
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** el informe contiene los tres fallos

#### Scenario: Sin inventario
- **DADO** un cambio de adopción sin inventario en su carpeta
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** se rechaza remitiendo a `axiom archive adopt scan --change <cambio>`

#### Scenario: `check` no escribe
- **DADO** cualquier cambio de adopción, válido o no
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se crea ni se modifica ningún fichero, `axiom.yaml` incluido

#### Scenario: Un glosario y una sección del modelo de datos se adoptan sin descartar nada
- **DADO** un proyecto con `sdd.spec_documents: [glosario, modelo-datos]`, un inventario con alcance `docs/00_Glosario.md` y `docs/funcional.md#modelo-de-datos`, y un cambio con `specs/proyecto/glosario.md` y `specs/proyecto/modelo-datos.md` cuyas entradas ADDED citan cada unidad del alcance en un `Origen:`
- **CUANDO** se ejecuta `adopt check` sin `adoption.md`
- **ENTONCES** finaliza con código `0`
- **Y** el cambio no trae `spec.md`

#### Scenario: Una delta tipada con MODIFIED se rechaza
- **DADO** una delta `specs/proyecto/glosario.md` con `## MODIFIED Entries`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla `format` nombrando el fichero y la sección

#### Scenario: Un tipo no activado se rechaza
- **DADO** un proyecto con `sdd.spec_documents: [glosario]` y una delta `specs/proyecto/seguridad.md`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla `format` nombrando `specs/proyecto/seguridad.md` y `sdd.spec_documents`

#### Scenario: Una entrada sin `Origen:` se rechaza
- **DADO** una entrada ADDED `### Paciente` de una delta de glosario sin línea `Origen:`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla `origin` nombrando la entrada

#### Scenario: Un título de entrada repetido o ya integrado se rechaza
- **DADO** una delta de glosario con dos entradas `### Paciente`, o con `### Cita` cuando `openspec/specs/proyecto/glosario.md` ya tiene `### Cita`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** falla la regla `uniqueness` nombrando el título y el documento

#### Scenario: Una unidad con identificadores migrada a una entrada no exige patrón
- **DADO** un proyecto sin `sdd.id_pattern` y una unidad de glosario cuya sección menciona `RF-001`, migrada solo a una entrada
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** no se reporta `pattern_undeclared` ni `origin_id`

#### Scenario: Una unidad citada por una entrada de otro cambio ya está adoptada
- **DADO** un cambio archivado cuya delta `specs/proyecto/glosario.md` cita `Origen: docs/00_Glosario.md#paciente` y un cambio con alcance `docs/00_Glosario.md`
- **CUANDO** se ejecuta `adopt check` sobre este último
- **ENTONCES** falla con la regla `unit_already_adopted` nombrando la unidad, el cambio archivado, la entrada `Paciente` y el documento `glosario`

#### Scenario: Sin deltas tipadas el comportamiento no cambia
- **DADO** un cambio de adopción con solo `specs/<capacidad>/spec.md`
- **CUANDO** se ejecuta `adopt check`
- **ENTONCES** el informe es el mismo que antes de este cambio

### Requirement: `axiom archive adopt status` Informa el Avance de la Adopción por Documento (RF-ADP-08)

`axiom archive adopt status [--path <dir>] [--json]` DEBE informar, de solo lectura y de forma informativa, el avance de la adopción del proyecto por cada documento del legado. Los documentos del legado son los declarados en `sdd.legacy_sources` (recorridos con las reglas de RF-RID-18) más los documentos citados en los inventarios y en los `Origen:` de los cambios archivados. Para cada documento, DEBE contar sus unidades (las del fichero actual) como adoptadas, descartadas o pendientes:

- **Adoptada:** la unidad se cita en una línea `Origen:` de la delta de un cambio archivado (de un requisito o de una entrada de un documento tipado) o de un requisito o una entrada tipada de la spec viva; el informe DEBE nombrar el cambio y el requisito o, para una entrada, su título y el tipo de su documento (`document` en JSON, aditivo y omitido para los requisitos).
- **Descartada:** la unidad figura en el `## Descartado` de un cambio archivado; el informe DEBE nombrar el cambio.
- **Pendiente:** el resto de las unidades. Lo que un cambio activo está adoptando aparece como pendiente: la orden no tiene columna de cambios activos.

La orden DEBE ofrecer salida de texto y `--json`, NO DEBE escribir ningún fichero, y lo pendiente es progreso, nunca un fallo: DEBE finalizar con código `0` aunque haya unidades pendientes. Un ancla reclamada por un cambio archivado o por la spec viva que ya no existe en el documento actual DEBE informarse como aviso, sin cambiar el código de salida. La orden NO DEBE requerir que exista `openspec/` y, en `multirepo`, DEBE operar sobre el repositorio de especificaciones como RF-ADP-06.
(Previously: solo contaban como adoptadas las unidades citadas por un `Origen:` de un requisito.)

#### Scenario: Una entrada tipada de la spec viva cuenta como adoptada
- **DADO** un `openspec/specs/proyecto/glosario.md` con la entrada `### Paciente` y `Origen: docs/00_Glosario.md#paciente`
- **CUANDO** se ejecuta `adopt status --json`
- **ENTONCES** la unidad `docs/00_Glosario.md#paciente` consta como adoptada con la capacidad `proyecto`, el requisito `Paciente` y `document: glosario`
- **Y** la salida de texto nombra la entrada y su documento

#### Scenario: Cuenta adoptadas, descartadas y pendientes por documento
- **DADO** un `docs/req.md` con cuatro unidades, una cubierta por un `Origen:` del cambio archivado `adopcion-a` en el requisito `RF-001`, una descartada en el `## Descartado` de `adopcion-a` y dos sin reclamar
- **CUANDO** se ejecuta `axiom archive adopt status`
- **ENTONCES** el informe de `docs/req.md` cuenta 1 adoptada (con el cambio `adopcion-a` y el requisito `RF-001`), 1 descartada y 2 pendientes

#### Scenario: La spec viva cuenta como adoptada
- **DADO** un requisito de `openspec/specs/<capacidad>/spec.md` con `Origen: docs/req.md#area-a` cuyo cambio de origen ya no está en el archivo
- **CUANDO** se ejecuta `adopt status`
- **ENTONCES** la unidad `docs/req.md#area-a` consta como adoptada con ese requisito

#### Scenario: Lo pendiente no es un fallo
- **DADO** un documento con unidades pendientes
- **CUANDO** se ejecuta `adopt status`
- **ENTONCES** la orden finaliza con código `0`
- **Y** el informe lista las unidades pendientes como progreso

#### Scenario: Un cambio activo aparece como pendiente
- **DADO** un cambio activo cuya delta cita `Origen: docs/req.md#area-b` y que aún no se ha archivado
- **CUANDO** se ejecuta `adopt status`
- **ENTONCES** la unidad `docs/req.md#area-b` consta como pendiente
- **Y** el informe no muestra ninguna columna de cambios activos

#### Scenario: Un ancla reclamada que ya no existe es un aviso
- **DADO** un `Origen: docs/req.md#area-c` en la spec viva y un `docs/req.md` actual sin esa sección
- **CUANDO** se ejecuta `adopt status`
- **ENTONCES** el informe incluye un aviso que nombra `docs/req.md#area-c`
- **Y** el código de salida es `0`

#### Scenario: Salida `--json`
- **DADO** un proyecto con adoptadas, descartadas y pendientes
- **CUANDO** se ejecuta `adopt status --json`
- **ENTONCES** la salida JSON lista por documento sus unidades con su estado, el cambio y el requisito cuando existen, y los avisos
- **Y** dos ejecuciones sobre el mismo árbol dan la misma salida

#### Scenario: `adopt status` no escribe
- **DADO** cualquier proyecto, con o sin pendientes
- **CUANDO** se ejecuta `adopt status`, con o sin `--json`
- **ENTONCES** no se crea ni se modifica ningún fichero, `axiom.yaml` incluido

#### Scenario: Sin documentos del legado
- **DADO** un proyecto sin `sdd.legacy_sources` y sin cambios archivados ni `Origen:` que citen documentos
- **CUANDO** se ejecuta `adopt status`
- **ENTONCES** informa de que no hay documentos del legado y finaliza con código `0`
