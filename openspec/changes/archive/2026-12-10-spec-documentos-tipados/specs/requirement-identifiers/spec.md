## MODIFIED Requirements

### Requirement: Los Identificadores del Legado Aún no Adoptado Ocupan Números al Integrar (`sdd.legacy_sources`) (RF-RID-18)

El bloque `sdd:` de `axiom.yaml` PUEDE declarar la clave `legacy_sources`: una lista no vacía de rutas sin repetir, cada una un documento o una carpeta relativos al workspaceRoot con requisitos del sistema anterior aún no adoptados. Un valor que no sea una lista no vacía de textos no vacíos, o una ruta repetida, DEBE ser un error de `axiom workspace validate` que nombre `sdd.legacy_sources` y la línea.

Con la clave declarada, `axiom archive integrate --odd` y `axiom sdd archive-integrate` DEBEN recorrer esos orígenes con las reglas de `axiom archive adopt scan --source` (mismas exclusiones por defecto, tope y extensiones), reconocer en sus orígenes de texto los identificadores válidos para el patrón del proyecto (todas las plantillas de `sdd.id_pattern`) y darlos por ocupados en la numeración: el siguiente número libre de una serie y la numeración de los provisionales DEBEN saltarlos. Esos identificadores NO DEBEN contar como apariciones de la spec viva ni ser repetidos. Un requisito ADDED con identificador definitivo que coincide, por identidad, con uno del legado DEBE ser una adopción: su cuerpo DEBE tener al menos una línea `Origen:` fuera de vallas de código. Con ella, la integración lo admite; sin ella, DEBE negarse sin escribir nada con el código `id_collision`, nombrando el identificador y `sdd.legacy_sources`, con la continuación de añadir la línea `Origen: <ruta>#<ancla> (<ID original>)` si adopta ese requisito o de usar el siguiente número libre de la serie si es un requisito nuevo. Los orígenes `.docx`, `.xlsx` y `.pdf` no aportan identificadores. Una ruta que no existe, sale del workspace o hace superar el tope de ficheros DEBE hacer que la integración se niegue sin escribir nada, nombrando `sdd.legacy_sources` y la ruta, con la continuación de corregirla o retirarla si esa área ya se adoptó. Sin la clave, la integración no cambia.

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
- **CUANDO** se integra la adopción de ese requisito con su mismo identificador y una línea `Origen:` en su cuerpo
- **ENTONCES** no se rechaza por repetido ni por colisión con el legado

#### Scenario: Reutilizar un identificador del legado sin Origen es una colisión

- **DADO** un legado declarado que usa `RF-TIM-001` y `RF-TIM-002`
- **CUANDO** se integra un requisito ADDED `RF-TIM-001` cuyo cuerpo no tiene ninguna línea `Origen:` fuera de vallas
- **ENTONCES** la integración se niega con `id_collision`, nombra `RF-TIM-001` y `sdd.legacy_sources`
- **Y** la continuación propone añadir una línea `Origen:` o usar `RF-TIM-003`
- **Y** no se escribe nada
