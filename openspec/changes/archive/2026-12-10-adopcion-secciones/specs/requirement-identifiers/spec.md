# Delta para `requirement-identifiers`

## MODIFIED Requirements

### Requirement: Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar (`sdd.legacy_sources`) (RF-RID-18)

El bloque `sdd:` de `axiom.yaml` PUEDE declarar la clave `legacy_sources`: una lista no vacía de rutas sin repetir, cada una un documento o una carpeta relativos al workspaceRoot con requisitos del sistema anterior aún no adoptados. Un valor que no sea una lista no vacía de textos no vacíos, o una ruta repetida, DEBE ser un error de `axiom workspace validate` que nombre `sdd.legacy_sources` y la línea.

Con la clave declarada, `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN leer esos orígenes con un recorrido propio, distinto del de `axiom archive adopt scan`, que solo lee identificadores: recorre todos los ficheros de texto del origen sin tope de ficheros candidatos y sin el filtro de nombre de requisitos del escaneo (un documento cuyo nombre no casa con el patrón de requisitos también se lee), con las mismas exclusiones que el escaneo (directorios por defecto, ocultos, de dependencias y las rutas declaradas en `technical_context`). Reconocen en esos orígenes los identificadores válidos para el patrón del proyecto (todas las plantillas de `sdd.id_pattern`) y los dan por ocupados en la numeración: el siguiente número libre de una serie y la numeración de los provisionales DEBEN saltarlos. Esos identificadores NO DEBEN contar como apariciones de la spec viva: ni rechazan un ADDED que reutiliza el mismo identificador (adoptar un requisito del legado con su identificador es legítimo) ni son repetidos. Un fichero de texto por encima del límite de tamaño del escaneo se omite con aviso, nunca con error. Los orígenes `.docx`, `.xlsx` y `.pdf` no aportan identificadores. El archivo NUNCA DEBE bloquearse por el tamaño de una carpeta del legado. Una ruta que no existe o sale del workspace DEBE hacer que la integración se niegue sin escribir nada, nombrando la clave `sdd.legacy_sources` de `axiom.yaml` y la ruta (y nunca la bandera `--source`), con la continuación de corregirla o retirarla si esa área ya se adoptó.

**Avisos, sin fallo.** `axiom workspace validate` y `axiom doctor` DEBEN avisar, sin fallar, cuando una ruta declarada en `sdd.legacy_sources` alcanza el tope de 2000 ficheros candidatos del escaneo (el recuento no lee el contenido) y cuando incluye binarios (`.docx`, `.xlsx`, `.pdf`) cuyos identificadores no se leen. `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN avisar también de los binarios: como línea de texto, y con `--json` por la salida de errores (stderr), de modo que la salida JSON no cambie. Estos avisos NO DEBEN cambiar el código de salida ni impedir el archivo. Sin la clave, la integración no cambia.
(Previously: los orígenes se recorrían con las reglas de `adopt scan --source` (mismas exclusiones, tope y extensiones): el tope de 2000 ficheros hacía que la integración se negara, las rutas de `technical_context` no se excluían, solo se leían documentos cuyo nombre casaba con la lista de requisitos del escaneo, los binarios se ignoraban sin aviso y un error de un origen podía nombrar `--source`.)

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

#### Scenario: Una carpeta de más de 2000 ficheros no bloquea el archivo

- **DADO** un proyecto con `sdd: {legacy_sources: [legado]}`, una carpeta `legado/` con más de 2000 ficheros de texto y `RF-PAG-009` en uno de ellos
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sobre un cambio con el provisional `prov:PAG:1`
- **ENTONCES** la integración se completa y el provisional se numera tras `RF-PAG-009`
- **Y** ningún error menciona el tope de ficheros

#### Scenario: Se leen los identificadores de un documento sin nombre de requisitos

- **DADO** un `legado/notas-de-cliente.md` cuyo nombre no casa con el patrón de requisitos del escaneo y que usa `RF-PAG-007`
- **CUANDO** se integra un cambio con el provisional `prov:PAG:1`
- **ENTONCES** el provisional se numera tras `RF-PAG-007`

#### Scenario: Se leen los identificadores de un prefijo propio

- **DADO** `sdd.id_pattern: HU-<NNN>`, un legado declarado que usa `HU-004` y un provisional de la serie `HU`
- **CUANDO** se integra el cambio
- **ENTONCES** el provisional se numera `HU-005`

#### Scenario: Las rutas de `technical_context` quedan excluidas del legado

- **DADO** `legacy_sources: [docs]` y `technical_context` que declara `docs/tecnico` con un documento que usa `RF-PAG-050`
- **CUANDO** se integra un cambio con el provisional `prov:PAG:1`
- **ENTONCES** `RF-PAG-050` NO ocupa número y el provisional se numera sin saltarlo por esa causa

#### Scenario: Un fichero demasiado grande se omite con aviso

- **DADO** un origen del legado con un fichero de texto por encima del límite de tamaño
- **CUANDO** se integra un cambio
- **ENTONCES** el fichero se omite con un aviso, sin error
- **Y** la integración se completa

#### Scenario: El error de un origen nombra la clave y no `--source`

- **DADO** `sdd: {legacy_sources: [../fuera]}` con una ruta que sale del workspace
- **CUANDO** se ejecuta `axiom sdd archive-integrate`
- **ENTONCES** la orden termina con error que nombra `sdd.legacy_sources` y la ruta
- **Y** el texto del error NO contiene `--source`
- **Y** no se escribe nada

#### Scenario: `validate` y `doctor` avisan de una carpeta grande

- **DADO** `sdd: {legacy_sources: [legado]}` y una carpeta `legado/` que alcanza 2000 ficheros candidatos
- **CUANDO** se ejecutan `axiom workspace validate` y `axiom doctor`
- **ENTONCES** cada una emite un aviso que nombra `sdd.legacy_sources` y la ruta `legado`
- **Y** ninguna falla por ese motivo

#### Scenario: `validate` y `doctor` avisan de los binarios del legado

- **DADO** `sdd: {legacy_sources: [legado]}` y un `legado/requisitos.docx`
- **CUANDO** se ejecutan `axiom workspace validate` y `axiom doctor`
- **ENTONCES** cada una emite un aviso que indica que los identificadores de `legado/requisitos.docx` no se leen
- **Y** el código de salida no cambia por el aviso

#### Scenario: `archive-integrate` avisa de los binarios sin alterar la salida JSON

- **DADO** el mismo legado con un `.docx` y un cambio con un provisional
- **CUANDO** se ejecuta `axiom sdd archive-integrate` sin `--json`
- **ENTONCES** la salida incluye una línea de aviso sobre el binario y la integración se completa
- **Y** con `--json`, el aviso sale por stderr y la salida JSON por stdout es idéntica a la de un legado sin binarios

#### Scenario: Sin la clave, la integración no cambia

- **DADO** un proyecto sin `sdd.legacy_sources`
- **CUANDO** se integra un cambio con un provisional
- **ENTONCES** la numeración y la salida son las de siempre y no se emite ningún aviso del legado
