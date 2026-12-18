# Especificación Viva: Documentos de Spec Tipados

> **Cambio:** `spec-documentos-tipados` (H-95, modelo y composición). **Idioma:** castellano de España; identificadores, comandos y claves en inglés.
> Capacidad nueva, dominio `RF-SPD`. Amplía OpenSpec, de forma opcional por proyecto, con documentos tipados junto a `spec.md`: glosario, modelo de datos, flujos de negocio, interfaces de usuario, integraciones y seguridad.
> Una **entrada** es un bloque `### <Título>` de un documento tipado: un término, una entidad, un flujo, una pantalla, un sistema externo o un control. Su clave es el título; no lleva identificador ni escenario obligatorios.
> Fuera de alcance: la adopción del legado a documentos tipados, el panel y las skills.

## ADDED Requirements

### Requirement: Clave `sdd.spec_documents` con la Lista Cerrada de Seis Tipos (RF-SPD-01)

El bloque `sdd:` de `axiom.yaml` PUEDE declarar la clave `spec_documents`: una lista no vacía, sin repetidos, de tipos de documento de spec. Los únicos tipos válidos DEBEN ser, en este orden, `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones` y `seguridad`. Un valor que no sea una lista no vacía de textos, un tipo fuera de la lista cerrada o un tipo repetido DEBE ser un error de `axiom workspace validate` que nombre `sdd.spec_documents`, la línea y los tipos válidos.

Sin la clave, la composición, la integración en el archivo (SDD y ODD), el registro de identificadores y `axiom archive check-ids` DEBEN comportarse exactamente como sin esta capacidad: mismas escrituras y mismos informes, byte a byte. La única excepción es una valla `openspec <tipo>` de un documento ODD con un tipo de la lista cerrada, que se rechaza con `spec_document_disabled` (RF-SPD-05) en lugar de leerse como la delta de requisitos.

#### Scenario: Una lista con los tipos válidos se acepta

- **DADO** un `axiom.yaml` con `sdd: {spec_documents: [glosario, modelo-datos]}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** la configuración es válida y el proyecto activa los documentos `glosario` y `modelo-datos`

#### Scenario: Un tipo fuera de la lista cerrada es un error

- **DADO** un `axiom.yaml` con `sdd: {spec_documents: [glosario, casos-de-uso]}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** el error nombra `sdd.spec_documents`, el valor `casos-de-uso`, la línea y los seis tipos válidos

#### Scenario: Un tipo repetido es un error

- **DADO** un `axiom.yaml` con `sdd: {spec_documents: [glosario, glosario]}`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** el error nombra `sdd.spec_documents` y el tipo repetido

### Requirement: Documento de Spec Tipado con Entradas `### <Título>` (RF-SPD-02)

Un documento tipado DEBE vivir en `openspec/specs/<dominio>/<tipo>.md`, junto a `spec.md`, con `<tipo>` uno de los activados en `sdd.spec_documents`. Su contenido DEBE ser una lista de entradas `### <Título>` con cuerpo libre (texto, tablas o diagramas en bloques de código) y líneas `Origen:` opcionales; el texto anterior a la primera entrada (título, propósito) y las secciones `## ` se conservan tal cual. La clave de una entrada DEBE ser su título exacto, y un encabezado dentro de un bloque de código vallado NO DEBE contar como entrada.

Una capacidad PUEDE tener documentos tipados sin `spec.md`. Las entradas tipadas NO DEBEN ser requisitos: el registro de identificadores y `axiom archive check-ids` NO DEBEN indexarlas ni contarlas como apariciones, aunque su título lleve un texto con la forma de un identificador.

#### Scenario: El registro ignora una entrada cuyo título parece un identificador

- **DADO** una capacidad `pagos` con `spec.md` que contiene `RF-PAG-01` y un `glosario.md` con la entrada `### RF-PAG-01`
- **CUANDO** se ejecuta `axiom archive check-ids`
- **ENTONCES** `RF-PAG-01` aparece una sola vez y no hay duplicados

#### Scenario: Una capacidad solo con documentos tipados

- **DADO** una capacidad `proyecto` cuya carpeta solo contiene `glosario.md`
- **CUANDO** se integra un cambio que añade entradas a ese glosario
- **ENTONCES** la integración compone `openspec/specs/proyecto/glosario.md` y no crea `spec.md`

### Requirement: Deltas `## ADDED|MODIFIED|REMOVED|RENAMED Entries` Compuestas por Título (RF-SPD-03)

La delta de un documento tipado DEBE usar las secciones `## ADDED Entries`, `## MODIFIED Entries`, `## REMOVED Entries` y `## RENAMED Entries`, con un bloque `### <Título>` por entrada. La composición DEBE seguir la misma mecánica que la de los requisitos, emparejando por título exacto:

1. Se aplican RENAMED, MODIFIED, REMOVED y ADDED, por ese orden. RENAMED usa `### Antiguo → Nuevo` (o `->`) y exige una nota `(Reason: ...)`; REMOVED exige la nota `(Reason: ...)`.
2. Toda entrada de la canónica que la delta no toca, y todo texto que no es una entrada, se conserva byte a byte. MODIFIED conserva el separador que cerraba la entrada sustituida.
3. Un ADDED cuyo título ya existe, un MODIFIED, REMOVED o RENAMED cuyo título no existe, un RENAMED hacia un título existente, una entrada con un identificador provisional o una delta sin ninguna entrada DEBEN rechazar la composición entera, nombrando la sección y la entrada; nunca se devuelve una composición parcial.
4. Un ADDED se inserta tras la última entrada; una canónica sin entradas lo añade al final.

La composición de `spec.md` NO DEBE cambiar: sigue exigiendo requisitos `### Requirement:` en la canónica y secciones `Requirements` en la delta.

#### Scenario: ADDED, MODIFIED, REMOVED y RENAMED sobre un glosario

- **DADO** un `glosario.md` con las entradas `### Cita`, `### Paciente` y `### Turno`
- **CUANDO** se compone una delta que renombra `Turno → Franja` con su nota, modifica `Paciente`, retira `Cita` con su nota y añade `### Sala`
- **ENTONCES** el resultado tiene, por este orden, `Paciente` (cuerpo nuevo), `Franja` y `Sala`, y el texto previo a las entradas no cambia

#### Scenario: Un MODIFIED de una entrada que no existe rechaza la composición

- **DADO** un `glosario.md` sin la entrada `### Sala`
- **CUANDO** se compone una delta con `## MODIFIED Entries` y `### Sala`
- **ENTONCES** la composición se rechaza nombrando la sección MODIFIED y la entrada `Sala`, sin resultado parcial

### Requirement: Integración de los Documentos Tipados en el Archivo SDD (RF-SPD-04)

Con `sdd.spec_documents` declarada, `axiom sdd archive-integrate --change <c>` DEBE leer, en cada `openspec/changes/<c>/specs/<dominio>/`, el fichero `<tipo>.md` de cada tipo activado y planificar su documento tipado:

1. Si `openspec/specs/<dominio>/<tipo>.md` no existe, la delta solo PUEDE tener ADDED, que crea el documento; un MODIFIED, REMOVED o RENAMED DEBE rechazar la integración con el código `document_missing`. Un fichero sin secciones `Entries` y con entradas cuenta como el documento completo y se copia.
2. Si existe, la delta se compone sobre él (RF-SPD-03). Una entrada ya integrada con el mismo cuerpo normalizado no se vuelve a aplicar: repetir la integración DEBE dar `already_integrated` sin escribir, y una integración parcial se reanuda con lo pendiente. Un ADDED cuyo título ya está integrado con otro cuerpo DEBE rechazarse con el código `entry_diverged`.
3. El mapa de provisionales del cambio se sustituye también en las deltas tipadas.
4. Los documentos tipados se escriben en el mismo conjunto atómico que los `spec.md`: todo o nada.
5. El informe `axiom.sdd-archive-integrate/v1` DEBE añadir `documents`, con la capacidad, el tipo, la ruta y el resultado (`created`, `composed`, `resumed` o `already_integrated`) de cada documento, solo cuando el cambio trae documentos tipados; la salida de texto los lista en un apartado propio.

Un fichero de un tipo de la lista cerrada que el proyecto no activa DEBE rechazar la integración con el código `spec_document_disabled`, nombrando el fichero y la clave `sdd.spec_documents`. Sin la clave, esos ficheros no se leen.

#### Scenario: Un cambio añade entradas de glosario y de modelo de datos

- **DADO** un proyecto con `sdd: {spec_documents: [glosario, modelo-datos]}` y un cambio con `specs/pagos/glosario.md` y `specs/pagos/modelo-datos.md`, ambos con `## ADDED Entries`
- **CUANDO** se ejecuta `axiom sdd archive-integrate --change c`
- **ENTONCES** se escriben `openspec/specs/pagos/glosario.md` y `openspec/specs/pagos/modelo-datos.md`
- **Y** el informe lista los dos documentos con el resultado `created`
- **Y** una segunda ejecución da `already_integrated` y no escribe nada

#### Scenario: Un tipo no activado rechaza la integración

- **DADO** un proyecto con `sdd: {spec_documents: [glosario]}` y un cambio con `specs/pagos/seguridad.md`
- **CUANDO** se ejecuta `axiom sdd archive-integrate --change c`
- **ENTONCES** la orden se niega con `spec_document_disabled`, nombra `specs/pagos/seguridad.md` y `sdd.spec_documents`, y no escribe nada

### Requirement: Integración de los Documentos Tipados desde el Documento ODD (RF-SPD-05)

En la sección `## Spec viva` de `odd/tasks/<feature>.md`, cada `### Capacidad: <dominio>` PUEDE traer, además de su valla `openspec` con la delta de requisitos, una valla `openspec <tipo>` por documento tipado, con `<tipo>` de la lista cerrada y su delta `Entries` dentro. Una capacidad PUEDE traer solo vallas tipadas. Dos vallas del mismo tipo en una capacidad, o una valla tipada que no se puede analizar como delta `Entries` o que contiene secciones que no son una operación, DEBEN ser defectos del documento con la línea y la capacidad. Una casilla (`- [ ]`, `- [x]`) dentro de una valla, tipada o de requisitos, es texto de la delta y no un defecto: el listado del documento ODD no cuenta las casillas de los bloques vallados.

`axiom archive integrate --odd <feature>` DEBE integrar cada valla tipada con las mismas reglas que el archivo SDD (RF-SPD-04): crear el documento con un título y su origen cuando no existe, componer, reanudar o dar `already_integrated`, y escribirlo en el mismo conjunto atómico que las capacidades y el documento ODD. Una valla de un tipo que el proyecto no activa DEBE rechazar la integración con el código `spec_document_disabled`. El informe `axiom.odd-integration/v1` DEBE añadir `documents` solo cuando el documento trae vallas tipadas.
(Previously: una casilla `- [ ]` dentro de una valla tipada era un defecto del documento, porque el listado la contaba como tarea; tras H-154 el listado salta las vallas)

#### Scenario: Una feature ODD añade una entrada de glosario

- **DADO** un proyecto con `sdd: {spec_documents: [glosario]}` y un documento ODD con `### Capacidad: pagos` y una valla `openspec glosario` con `## ADDED Entries` y `### Recibo`
- **CUANDO** se ejecuta `axiom archive integrate --odd f`
- **ENTONCES** se crea `openspec/specs/pagos/glosario.md` con la entrada `Recibo`
- **Y** el informe lista el documento con el resultado `created`

#### Scenario: Dos vallas del mismo tipo son un defecto del documento

- **DADO** un documento ODD con `### Capacidad: pagos` y dos vallas `openspec glosario`
- **CUANDO** se ejecuta `axiom archive integrate --odd f`
- **ENTONCES** la orden se niega con un defecto que nombra la capacidad `pagos`, el tipo `glosario` y la línea, sin escribir nada

#### Scenario: Una casilla dentro de la valla no es un defecto

- **DADO** un documento ODD con `### Capacidad: pagos` y una valla `openspec glosario` cuya entrada `### Recibo` contiene la línea `- [ ] pendiente`
- **CUANDO** se analiza el documento
- **ENTONCES** el documento es válido y la entrada conserva la línea como texto
- **Y** el listado de tareas del documento no la cuenta

### Requirement: Un Documento Tipado Activado Es Artefacto de la Spec del Cambio (RF-SPD-06)

Con `sdd.spec_documents` declarada, en cualquier cambio, el fichero `openspec/changes/<c>/specs/<dominio>/<tipo>.md` de un tipo activado DEBE contar como artefacto de spec junto a cada `spec.md`, con la misma regla en todos sus lectores: `axiom sdd status` (el estado `specs`, las rutas de `artifactPaths.specs` y los motivos), la apertura y la evidencia de la compuerta `spec`, la huella que guarda `axiom sdd gate record`, el detalle del cambio en el panel y el artefacto que exige `axiom integrations summary push` en un cambio `continuous`. Un cambio cuyos únicos artefactos de spec son documentos tipados activados DEBE tener su artefacto de spec hecho y su compuerta `spec` abierta sin ningún `spec.md`. Un fichero de un tipo de la lista cerrada que el proyecto no activa NO DEBE contar; si es el único contenido de `specs/`, el estado queda `partial` y el motivo DEBE nombrar `sdd.spec_documents`. Un documento tipado no declara requisitos: las reglas ISO, la proyección `requirements` del estado y el cruce de `pruebas.md` solo leen los `spec.md`.

#### Scenario: Un cambio de adopción solo con glosario aprueba `spec`

- **DADO** un proyecto con `sdd: {spec_documents: [glosario]}` y un cambio `checkpointed` con solo `specs/identidad/glosario.md`
- **CUANDO** se ejecuta `axiom sdd gate record --gate spec --decision approved`
- **ENTONCES** la aprobación se registra sin ningún `spec.md`
- **Y** `axiom sdd status` proyecta `specs: done` y la compuerta `spec` aprobada

#### Scenario: Corregir el documento tipado reabre un rechazo

- **DADO** un cambio con `specs/identidad/spec.md` y `specs/identidad/glosario.md`, y la compuerta `spec` rechazada
- **CUANDO** se edita solo `glosario.md`
- **ENTONCES** la huella de `spec` cambia y la compuerta vuelve a `pending`

#### Scenario: Un tipo no activado no cuenta

- **DADO** un proyecto con `sdd: {spec_documents: [modelo-datos]}` y un cambio con solo `specs/identidad/glosario.md`
- **CUANDO** se consulta `axiom sdd status`
- **ENTONCES** `specs` queda `partial` y el motivo nombra `sdd.spec_documents`
- **Y** `axiom sdd gate record --gate spec --decision approved` se rechaza con `gate_not_open`

### Requirement: Final de Línea de los Documentos Tipados (RF-SPD-07)

Un documento de spec tipado DEBE quedar, tras integrarlo (RF-SPD-04, RF-SPD-05), con un único final de línea: el de su canónica si ya existe y el de su delta si es nuevo (un documento ODD aporta el suyo a lo que crea). El final de línea de un texto es el de su primer salto de línea, CRLF si es `\r\n` y LF en otro caso; una canónica sin ningún salto toma el de la delta. Las entradas insertadas o sustituidas, la cabecera de un documento nuevo y el encabezado de una entrada renombrada DEBEN emitirse con ese final de línea, de modo que, partiendo de un documento uniforme, uno CRLF no tenga ningún `\n` sin `\r` y uno LF no tenga ningún `\r`. Lo que la delta no toca se conserva byte a byte (RF-SPD-03), aunque el documento mezcle finales de línea. Una delta CRLF DEBE componer igual que la misma delta en LF, sin recurrir a la reanudación.

#### Scenario: Una delta CRLF compone sobre una canónica CRLF

- **DADO** un `glosario.md` en CRLF con la entrada `### Recibo` y una delta CRLF con `## MODIFIED Entries` de `Recibo` y `## ADDED Entries` de `Remesa`
- **CUANDO** se integra el cambio
- **ENTONCES** el resultado es `composed`, no `resumed`
- **Y** el documento no contiene ningún `\n` sin `\r`

#### Scenario: Una delta LF sobre una canónica CRLF no mezcla finales de línea

- **DADO** un `modelo-datos.md` en CRLF y una delta en LF con una entrada ADDED
- **CUANDO** se integra el cambio
- **ENTONCES** la entrada entra con CRLF y el documento no contiene ningún `\n` sin `\r`

#### Scenario: Un documento nuevo toma el final de línea de su delta

- **DADO** un cambio con `specs/pagos/glosario.md` en CRLF y sin `openspec/specs/pagos/glosario.md`
- **CUANDO** se integra el cambio
- **ENTONCES** el documento creado está en CRLF de principio a fin, cabecera incluida

#### Scenario: Una canónica LF no gana ningún CR

- **DADO** un `glosario.md` en LF y una delta CRLF con una entrada ADDED
- **CUANDO** se integra el cambio
- **ENTONCES** el documento resultante no contiene ningún `\r`

