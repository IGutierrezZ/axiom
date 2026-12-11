# Especificación de Requerimientos: Integración del Carril ODD en la Spec Viva de OpenSpec (RF-OLS-01 a RF-OLS-10)

> **Cambio:** `spec-viva-openspec` · **Tipo:** capacidad nueva (especificación completa, no delta)
> **Idioma:** Español (castellano peninsular)

## Propósito

Definir cómo un incremento o un bug tramitado por el carril ODD integra sus requisitos en la spec viva única del proyecto (`openspec/specs/`) sin pasar por el carril SDD: el formato de las secciones `## Spec viva` e `## Impacto en la spec` del documento `odd/tasks/<feature>.md`, el verbo `axiom archive integrate --odd <feature>`, la comprobación determinista de colisión de identificadores, la obligación de declarar el impacto en la spec de todo bug ODD y la comprobación estructural del contexto técnico.

**Resultado esperado:** al cerrar una feature ODD, su delta OpenSpec queda integrada en `openspec/specs/` con un verbo idempotente y sin compuertas; todo bug ODD declara su impacto en la spec, aunque sea «Sin impacto en la spec» con motivo; y nunca se modifica la documentación de referencia.

## Términos

| Término | Definición |
|---|---|
| Documento ODD | Fichero `odd/tasks/<feature>.md` de la rama actual: el único artefacto de una feature ODD. |
| Sección `## Spec viva` | Sección del documento ODD que contiene, por capacidad, la delta OpenSpec que el incremento aplica a `openspec/specs/`. |
| Marcador de «sin impacto» | Sección `## Impacto en la spec` con la línea literal `Sin impacto en la spec` y una línea `Motivo: <una línea>` no vacía; mismo contrato en ODD y SDD. |
| Bug ODD | Documento ODD cuya cabecera contiene la línea `Tipo: bug`. |
| Spec viva | `openspec/specs/<capacidad>/spec.md`: el único formato de especificación viva del proyecto. |
| Delta activa | Delta de spec de un cambio SDD vigente bajo `openspec/changes/<cambio>/specs/`, excluida la carpeta `archive/`. |

## Requerimientos de un vistazo

| ID | Requerimiento | Garantía principal |
|---|---|---|
| RF-OLS-01 | Sección `## Spec viva` del documento ODD | Un bloque vallado por capacidad con la delta OpenSpec |
| RF-OLS-02 | `axiom archive integrate --odd <feature>` | Compone sobre `openspec/specs/`, todo o nada, sin compuertas |
| RF-OLS-03 | Idempotencia de la integración | Repetirla no cambia nada y termina con éxito |
| RF-OLS-04 | Colisión de identificadores según el patrón declarado | Un identificador ADDED ya usado se rechaza; el provisional se sustituye por el siguiente número libre de la serie |
| RF-OLS-05 | Marcador `Sin impacto en la spec` y bugs ODD | Mismo contrato que el carril SDD; el bug ODD declara delta o marcador |
| RF-OLS-06 | Comprobación estructural del contexto técnico | Rechaza rutas `reference` e informa de las `maintained` |
| RF-OLS-07 | Negativa en proyectos ISO | Remite al carril SDD sin escribir nada |
| RF-OLS-08 | Multirepo | Opera sobre el repositorio de especificaciones |
| RF-OLS-09 | Paridad del marcador y del motivo de «Sin impacto en la spec» | Una única definición compartida entre los carriles SDD y ODD, con la misma interpretación |
| RF-OLS-10 | `integrate --odd --check` | Valida y planifica como la integración real, sin escribir, y proyecta requisitos y mapa previsto |

## No cubre esta capacidad

- Que `axiom branch done` lea el documento ODD o fuerce la ejecución de la integración: ejecutar `integrate --odd` al cerrar es doctrina (capacidad `organic-agent-trigger-rules`, RF-RUT-14).
- Juzgar si la delta describe correctamente el cambio o si la edición del contexto es correcta: lo cubre el modelo y la revisión.
- Identificadores funcionales (`RF-xxx`) como identidad de requisito y asignación de identificadores por Go.
- Push, pull request o merge desde Axiom.

---

## 1. Capacidad: `odd-living-spec-integration`

### Requirement: Sección `## Spec viva` del Documento ODD (RF-OLS-01)

El documento ODD PUEDE contener una sección `## Spec viva` con la delta OpenSpec que el trabajo aplica a la spec viva. La sección DEBE contener un subapartado `### Capacidad: <dominio>` por cada capacidad afectada, y cada subapartado DEBE contener exactamente un bloque de código vallado con la delta en el formato OpenSpec (`## ADDED Requirements`, `## MODIFIED Requirements`, `## REMOVED Requirements` o `## RENAMED Requirements`, con `### Requirement:` y `#### Scenario:`). Los encabezados de la delta van dentro de la valla para que no cierren la sección del documento. El analizador DEBE rechazar con un motivo tipado que nombre el subapartado: un `### Capacidad:` sin bloque vallado, un bloque que no se pueda analizar como delta, dos subapartados de la misma capacidad, y una operación MODIFIED, REMOVED o RENAMED sobre una capacidad que no existe en `openspec/specs/`. Una operación ADDED sobre una capacidad inexistente la crea. Un documento sin la sección no integra nada. La sección NO DEBE alterar el listado ni el recuento de casillas del documento ODD.

#### Scenario: Una delta por capacidad se reconoce
- **DADO** un documento ODD con `## Spec viva` y dos subapartados `### Capacidad:`, cada uno con un bloque vallado con un `## ADDED Requirements`
- **CUANDO** se analiza el documento
- **ENTONCES** se reconocen las dos capacidades y sus deltas
- **Y** el listado de casillas del documento no cambia

#### Scenario: Un subapartado sin bloque vallado se rechaza
- **DADO** un `### Capacidad: facturacion` sin bloque de código vallado
- **CUANDO** se analiza el documento
- **ENTONCES** se rechaza con un motivo tipado que nombra `facturacion`

#### Scenario: Capacidad duplicada
- **DADO** dos subapartados `### Capacidad: facturacion`
- **CUANDO** se analiza el documento
- **ENTONCES** se rechaza nombrando la capacidad repetida

#### Scenario: MODIFIED sobre una capacidad inexistente
- **DADO** un subapartado cuya delta tiene un `## MODIFIED Requirements` sobre una capacidad que no existe en `openspec/specs/`
- **CUANDO** se analiza el documento
- **ENTONCES** se rechaza nombrando la capacidad y la sección

#### Scenario: ADDED crea una capacidad nueva
- **DADO** un subapartado cuya delta solo tiene `## ADDED Requirements` sobre una capacidad inexistente
- **CUANDO** se integra
- **ENTONCES** se crea `openspec/specs/<capacidad>/spec.md` con esos requisitos

#### Scenario: Un documento sin la sección no integra nada
- **DADO** un documento ODD sin `## Spec viva` ni `## Impacto en la spec` y que no es un bug
- **CUANDO** se ejecuta la integración
- **ENTONCES** termina con éxito sin modificar `openspec/specs/`

---

### Requirement: `axiom archive integrate --odd <feature>` Compone la Delta sobre la Spec Viva (RF-OLS-02)

`axiom archive integrate --odd <feature>` DEBE leer `odd/tasks/<feature>.md` de la rama actual, validar sus secciones (RF-OLS-01, RF-OLS-05), comprobar las colisiones de identificadores (RF-OLS-04) y la comprobación estructural del contexto (RF-OLS-06), planificar la asignación de los identificadores provisionales de todas las capacidades del documento en un plan único (RF-RID-11, RF-RID-10) y componer cada delta sobre `openspec/specs/<capacidad>/spec.md` con la misma composición nativa que usa el archivado SDD (RF-ARC-11 de `sdd-archive-lifecycle`), ya con los identificadores definitivos. Todas las composiciones y la reescritura del documento ODD DEBEN validarse y componerse en memoria antes de escribir ninguna: o se aplican todas o ninguna (RF-RID-12). Cuando el documento contiene identificadores provisionales, la orden DEBE reescribirlos al definitivo en el propio documento ODD (la valla `openspec` de `## Spec viva` y sus líneas `Cubre:`) dentro del mismo conjunto atómico de escrituras que la spec viva, y DEBE dejar el mapa de provisional a definitivo en el documento y en el informe (RF-RID-14). La orden NO DEBE tener compuertas: ni paradas, ni preguntas, ni aprobación humana (RF-RUT-18 de `organic-agent-trigger-rules`); NO DEBE crear artefactos SDD (`openspec/changes/<cambio>/`, `kickoff.yaml`, `gates.yaml`), NO DEBE escribir fuera de `openspec/specs/` y el documento ODD, NO DEBE crear ni modificar `openspec/INDEX.md`, y NO DEBE modificar el documento ODD cuando este no contiene provisionales que asignar (conserva sus bytes). Un documento inexistente, una sección inválida, una composición no aplicable o un rechazo de las comprobaciones DEBE finalizar con código distinto de cero y con un motivo tipado que nombre la sección o el requisito y la continuación, sin escribir nada, tampoco en el documento ODD. La opción de solo lectura `--check` se rige por RF-OLS-10.
(Previously: la orden dejaba además `openspec/INDEX.md` coherente con las especificaciones integradas cuando el proyecto lo mantenía y podía escribir en él; Axiom deja de generar ese índice y uno existente conserva sus bytes)

#### Scenario: La delta se integra en la spec viva
- **DADO** un documento ODD con `## Spec viva` que añade un requisito `(REQ-31.1)` a la capacidad `facturacion`, sin colisión
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** `openspec/specs/facturacion/spec.md` contiene el requisito
- **Y** el código de salida es `0`
- **Y** no se crea ninguna carpeta bajo `openspec/changes/`

#### Scenario: Todo o nada entre capacidades
- **DADO** un documento ODD con dos capacidades, la segunda con un MODIFIED sobre un requisito que no existe
- **CUANDO** se ejecuta la integración
- **ENTONCES** finaliza con código distinto de cero nombrando la capacidad, la sección y el requisito
- **Y** ninguna especificación de `openspec/specs/` cambia, tampoco la de la primera capacidad
- **Y** el documento ODD conserva sus bytes

#### Scenario: Sin compuertas ni artefactos SDD
- **DADO** una integración válida de un documento sin provisionales
- **CUANDO** se ejecuta en una rama ODD
- **ENTONCES** no pide confirmación ni se detiene
- **Y** no se crean `kickoff.yaml`, `gates.yaml` ni un cambio SDD
- **Y** el documento ODD no se modifica

#### Scenario: Documento inexistente
- **DADO** una rama sin `odd/tasks/inexistente.md`
- **CUANDO** se ejecuta `axiom archive integrate --odd inexistente`
- **ENTONCES** finaliza con código distinto de cero con un motivo tipado que nombra la ruta esperada

#### Scenario: Se asigna el número y se reescribe el documento ODD
- **DADO** un documento ODD con un ADDED con un provisional con la serie `31` fijada en la capacidad `facturacion`, una spec viva con `REQ-31.1` y una línea `Cubre:` del documento que cita ese provisional
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** `openspec/specs/facturacion/spec.md` contiene el requisito con `REQ-31.2`
- **Y** la valla `openspec` del documento ODD y su línea `Cubre:` citan `REQ-31.2` en lugar del provisional
- **Y** el resto del documento conserva sus bytes
- **Y** ningún provisional queda en `openspec/specs/`

#### Scenario: El documento ODD forma parte del conjunto atómico
- **DADO** un documento ODD con provisionales y un fallo inyectado al escribir el último destino
- **CUANDO** se ejecuta la integración
- **ENTONCES** la spec viva y el documento ODD conservan sus bytes originales

#### Scenario: Se escribe solo en los destinos permitidos
- **DADO** una integración válida con provisionales
- **CUANDO** termina
- **ENTONCES** los únicos ficheros modificados están en `openspec/specs/` y el propio documento ODD

#### Scenario: Integrar no crea ni toca `openspec/INDEX.md`
- **DADO** una integración válida, primero en un proyecto sin `openspec/INDEX.md` y después en uno con un `openspec/INDEX.md` existente
- **CUANDO** termina
- **ENTONCES** en el primero no existe `openspec/INDEX.md`
- **Y** en el segundo `openspec/INDEX.md` conserva sus bytes

### Requirement: Idempotencia de la Integración ODD (RF-OLS-03)

La integración DEBE ser idempotente: si la spec canónica ya contiene cada requisito ADDED o MODIFIED de la delta con el mismo cuerpo, o ya no contiene cada requisito REMOVED, la orden DEBE terminar con éxito sin modificar ningún fichero e informar de que no había nada que integrar. Un requisito ya presente con un cuerpo distinto del de la delta DEBE rechazarse con un motivo tipado que nombre el requisito, sin escribir. Un requisito ya integrado NO DEBE contarse como colisión de identificadores (RF-OLS-04). Con identificadores provisionales, la integración DEBE reconocer lo que ya integró aunque el título haya cambiado, usando el mapa guardado en el documento (RF-RID-14) y la igualdad del cuerpo módulo la sustitución de los provisionales por sus definitivos, y no DEBE volver a asignar un número a un requisito ya integrado. Un requisito de la spec viva es «de esta integración» cuando está en la capacidad de la entrada del mapa, lleva su identificador definitivo y, o bien su cuerpo coincide con el del ADDED módulo la sustitución, o bien su título es el que el mapa guardó al integrar. Si es de esta integración y su cuerpo difiere del del ADDED (el autor editó el requisito después de integrarlo), la orden DEBE rechazarlo con el motivo tipado de requisito ya presente con otro cuerpo, sin reasignar ni escribir, con la continuación de restaurar la especificación de esa capacidad desde la base de la rama y volver a integrar (el mapa conserva el número). Tras un rebase sobre un cambio concurrente, la integración se puede volver a ejecutar: si otro cambio ocupó, con un requisito que no es de esta integración, un identificador definitivo que esta integración había asignado, la orden DEBE reasignar el siguiente número libre a ese requisito, reescribir todos los destinos de forma atómica (RF-RID-12), incluido el propio bloque de la spec viva si ya estaba, y actualizar el mapa con el definitivo anterior, sin que el autor renumere a mano. Si el identificador reasignado pertenece a una serie que esta integración abrió con una etiqueta de serie nueva, se reasigna la etiqueta entera a una serie nueva, con números consecutivos desde `1` en todas las capacidades del documento; con una serie fijada se reasigna solo la entrada afectada. La orden DEBE además detectar los identificadores duplicados entre capacidades de la spec viva que git no marcó como conflicto (RF-RID-13). Si un rebase produce un conflicto de git en `openspec/specs/`, el autor conserva la versión de la base y vuelve a ejecutar la integración, que reasigna lo necesario. Tras un rebase, si el nombre exacto de un requisito MODIFIED, REMOVED o RENAMED ya no casa con la spec canónica, la composición DEBE fallar cerrada y el autor corrige la delta.
(Previously: la idempotencia comparaba el cuerpo bajo el mismo identificador y no contemplaba provisionales, la reasignación de un número ocupado por otro cambio ni los duplicados entre capacidades.)

#### Scenario: Repetir la integración no cambia nada
- **DADO** una integración ya aplicada
- **CUANDO** se repite `axiom archive integrate --odd <feature>`
- **ENTONCES** termina con código `0` informando de que no había nada que integrar
- **Y** `openspec/specs/` no cambia byte a byte

#### Scenario: Un requisito ya presente con otro cuerpo se rechaza
- **DADO** un requisito ADDED `(REQ-31.1)` ya integrado con un cuerpo que difiere del de la delta
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con un motivo tipado que nombra el requisito
- **Y** no se escribe nada

#### Scenario: Un REMOVED ya aplicado es un no-op
- **DADO** una delta con un REMOVED de un requisito que ya no está en la spec canónica
- **CUANDO** se ejecuta la integración
- **ENTONCES** termina con código `0` sin modificar ningún fichero

#### Scenario: Tras un rebase el nombre ya no casa
- **DADO** una delta con un MODIFIED cuyo requisito fue renombrado por un cambio concurrente ya fusionado
- **CUANDO** se ejecuta la integración
- **ENTONCES** falla cerrada nombrando el requisito que no se aplica
- **Y** no se escribe nada

#### Scenario: Repetir una integración con provisionales no reasigna nada
- **DADO** un documento ODD con un ADDED provisional ya integrado, con el documento reescrito y el mapa guardado
- **CUANDO** se repite la integración
- **ENTONCES** termina con código `0` informando de que no había nada que integrar
- **Y** no se asigna ningún número nuevo y ningún fichero cambia

#### Scenario: Un título cambiado no rompe el reconocimiento de lo ya integrado
- **DADO** un ADDED provisional ya integrado y un documento ODD en el que el autor cambió después el título del requisito, con el mismo cuerpo módulo la sustitución del provisional
- **CUANDO** se repite la integración
- **ENTONCES** el requisito se reconoce como ya integrado gracias al mapa guardado
- **Y** no se añade un segundo requisito

#### Scenario: Dos ramas concurrentes reciben números distintos sin renumerar a mano
- **DADO** dos ramas ODD con un ADDED provisional cada una en la misma capacidad `facturacion`, ambas con el mismo máximo previo `REQ-31.1`, de modo que la primera integración asignó `REQ-31.2` y la segunda también
- **Y** la primera rama se fusiona en `main`
- **CUANDO** la segunda rama se rebasa sobre `main` y vuelve a ejecutar `axiom archive integrate --odd <feature>`
- **ENTONCES** `openspec/specs/facturacion/spec.md` contiene ambos requisitos con identificadores distintos, el de la segunda rama con `REQ-31.3`
- **Y** el documento ODD y las líneas `Cubre:` de la segunda rama citan `REQ-31.3`
- **Y** el mapa de la segunda rama refleja `REQ-31.3`
- **Y** ningún identificador queda duplicado en la spec viva

#### Scenario: Un duplicado entre capacidades sin conflicto de git no pasa en silencio
- **DADO** dos ramas que asignaron el mismo número de una serie nueva en capacidades distintas, fusionadas sin conflicto de git
- **CUANDO** se vuelve a ejecutar la integración tras el rebase
- **ENTONCES** se detecta el duplicado con el error tipado de RF-RID-13 o, si el requisito es el de la propia rama, se reasigna el siguiente libre
- **Y** nunca se termina con éxito dejando el mismo identificador en dos capacidades

#### Scenario: Editar el cuerpo de un ADDED ya integrado se rechaza
- **DADO** un ADDED provisional ya integrado como `REQ-31.2`, con el mapa guardado, y un documento ODD en el que el autor cambió después el cuerpo de ese requisito sin cambiar su título
- **CUANDO** se repite la integración
- **ENTONCES** se rechaza con el motivo tipado de requisito ya presente con otro cuerpo, que nombra el requisito y `REQ-31.2`
- **Y** no se reasigna ningún número ni se escribe nada

#### Scenario: Una serie nueva ocupada por otro cambio se reasigna entera
- **DADO** un documento ODD que abrió la serie `REQ-47` con una etiqueta de serie nueva para dos ADDED en dos capacidades, ya integrado, y un cambio concurrente fusionado en `main` que también abrió `REQ-47`
- **CUANDO** la rama se rebasa y vuelve a ejecutar la integración
- **ENTONCES** los dos ADDED reciben `REQ-48.1` y `REQ-48.2`, en el orden del documento
- **Y** el mapa guarda `REQ-47.1` y `REQ-47.2` como definitivos anteriores
- **Y** ningún identificador queda duplicado en la spec viva

---

### Requirement: Comprobación de Colisión de Identificadores de Requisito según el Patrón Declarado (RF-OLS-04)

Todo requisito ADDED de una delta ODD DEBE llevar en su título un identificador válido según el patrón declarado del proyecto (RF-RID-01 de `requirement-identifiers`; con el patrón por defecto, `(REQ-n.m)`), elegido por el autor (el siguiente número libre de la serie), o un identificador provisional (RF-RID-09 de `requirement-identifiers`) que la integración sustituye por el siguiente número libre de la serie (RF-RID-10). La integración DEBE rechazar sin escribir un requisito ADDED con identificador definitivo cuyo identificador ya existe en `openspec/specs/` o en una delta activa de `openspec/changes/<cambio>/specs/` (la carpeta `archive/` queda excluida), así como dos requisitos ADDED con el mismo identificador definitivo dentro del propio documento. Un provisional NO colisiona con la delta de otro cambio activo ni con ningún identificador definitivo: solo es único dentro del propio documento (RF-RID-09). El motivo tipado DEBE nombrar el identificador, dónde colisiona (la capacidad o el cambio) y el siguiente número libre de la serie del identificador, calculada por el patrón (RF-RID-03 de `requirement-identifiers`): `REQ-31.2` tras `REQ-31.1` con el patrón por defecto, `RF-USU-02` tras `RF-USU-01` con `RF-<DOM>-<NN>`. Un requisito ADDED sin identificador válido según el patrón ni provisional en el título DEBE rechazarse nombrando el requisito y el patrón en su texto legible (RF-RID-05). Un MODIFIED o el nombre antiguo de un RENAMED pendientes de integrar cuyo nombre lleva un identificador válido DEBEN citar un identificador definitivo que exista en la especificación canónica de su capacidad: si no existe, se rechaza sin escribir con el error tipado de identificador inexistente (RF-RID-11), que nombra la capacidad, la sección, el requisito y el identificador. Un nombre sin identificador se resuelve por el título exacto (RF-ARC-11 de `sdd-archive-lifecycle`), un REMOVED que ya no se resuelve es lo ya integrado (RF-OLS-03) y una capacidad sin especificación canónica con MODIFIED, REMOVED o RENAMED se rechaza con el error tipado de capacidad inexistente, todo según RF-RID-11. Un provisional en un MODIFIED, un REMOVED o un RENAMED, un provisional repetido en el documento, un nombre con un provisional y otro identificador, y un provisional citado (en `Cubre:` o en el texto que valida RF-RID-12) sin un ADDED que lo declare se rechazan sin escribir con un error tipado propio (RF-RID-09, RF-RID-11). Un requisito que la spec canónica ya contiene con el mismo cuerpo no es una colisión (RF-OLS-03).
(Previously: el ADDED debía llevar siempre un identificador definitivo elegido por el autor, un ADDED sin identificador se rechazaba con `added_without_id` y un MODIFIED con un identificador inexistente solo fallaba con el mensaje genérico de composición; ahora el ADDED admite el provisional, y el identificador inexistente y el uso indebido del provisional son errores tipados propios. Un ADDED con identificador definitivo se acepta con la misma comprobación de colisión de antes.)

Supuestos (propuesta §13, P5): el alcance de la comprobación es `openspec/specs/` y las deltas de los cambios activos, sin `archive/`; la obligación de que todo ADDED lleve identificador es una decisión de esta spec porque el indexador exige identificador (`living-documentation`, RF-LDO-01); un provisional nunca llega al indexador porque se sustituye antes de escribir en `openspec/specs/`.

#### Scenario: Colisión con la spec viva
- **DADO** una delta ODD con un ADDED `(REQ-31.1)` y un `REQ-31.1` ya existente en `openspec/specs/facturacion/spec.md`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando `REQ-31.1`, la capacidad `facturacion` y el siguiente número libre `REQ-31.2`
- **Y** no se escribe nada

#### Scenario: Colisión con la delta de un cambio activo
- **DADO** un ADDED `(REQ-31.2)` y un cambio SDD activo cuya delta ya añade `REQ-31.2`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando `REQ-31.2`, el cambio activo y el siguiente número libre

#### Scenario: Los cambios archivados no cuentan
- **DADO** un `REQ-31.3` presente solo en `openspec/changes/archive/<cambio>/specs/`
- **CUANDO** se integra un ADDED `(REQ-31.3)`
- **ENTONCES** no hay colisión por ese motivo

#### Scenario: Duplicado dentro del documento
- **DADO** dos subapartados con un ADDED `(REQ-31.4)` cada uno
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando `REQ-31.4` y ambas capacidades

#### Scenario: ADDED sin identificador
- **DADO** un ADDED cuyo título no contiene un identificador válido (con el patrón por defecto, `(REQ-n.m)`) ni un provisional
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando el requisito y el patrón

#### Scenario: Una integración ya aplicada no colisiona consigo misma
- **DADO** un ADDED `(REQ-31.1)` ya integrado con el mismo cuerpo
- **CUANDO** se repite la integración
- **ENTONCES** no se reporta colisión y termina con código `0`

#### Scenario: Colisión con un patrón declarado
- **DADO** un proyecto con `sdd: {id_pattern: "RF-<DOM>-<NN>"}`, un `RF-USU-01` ya existente en `openspec/specs/usuarios/spec.md` y una delta ODD con un ADDED `(RF-USU-01)`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando `RF-USU-01`, la capacidad `usuarios` y el siguiente número libre de la serie `USU`, `RF-USU-02`
- **Y** no se escribe nada

#### Scenario: Un ADDED con el formato por defecto se rechaza con un patrón declarado
- **DADO** el mismo proyecto y un ADDED `(REQ-31.1)`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando el requisito y el patrón `RF-<DOM>-<NN>`
- **Y** no se escribe nada

#### Scenario: El siguiente libre no cruza series
- **DADO** el mismo proyecto con `RF-USU-05` en `usuarios` y `RF-FAC-02` en `facturacion`, y un ADDED `(RF-FAC-02)` colisionando
- **CUANDO** se ejecuta la integración
- **ENTONCES** el siguiente libre propuesto es `RF-FAC-03`

#### Scenario: Un ADDED con un provisional se acepta y se asigna
- **DADO** un ADDED con un provisional con la serie `31` fijada y una spec viva con `REQ-31.1`
- **CUANDO** se ejecuta la integración
- **ENTONCES** no se rechaza por falta de identificador
- **Y** el requisito se integra con `REQ-31.2`

#### Scenario: Un provisional no colisiona con otro cambio activo
- **DADO** un ADDED con el provisional `«prov-a»` y un cambio SDD activo cuya delta declara también un provisional `«prov-a»`
- **CUANDO** se ejecuta la integración
- **ENTONCES** no se rechaza por esa coincidencia

#### Scenario: Un MODIFIED con un identificador inexistente se rechaza con un error tipado
- **DADO** un MODIFIED `Cobro con IVA (REQ-31.99)` y una spec viva sin `REQ-31.99`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con el error tipado de identificador inexistente, que nombra la capacidad, la sección MODIFIED y `REQ-31.99`
- **Y** no se escribe nada

#### Scenario: Un provisional fuera de ADDED se rechaza
- **DADO** un REMOVED cuyo nombre lleva `«prov-a»`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con un error tipado que nombra la sección REMOVED y `«prov-a»`
- **Y** no se escribe nada

#### Scenario: Un provisional citado sin ADDED que lo declare se rechaza
- **DADO** un documento ODD cuya línea `Cubre:` cita `«prov-b»` sin ningún ADDED que lo declare
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con un error tipado que nombra `«prov-b»`
- **Y** no se escribe nada

#### Scenario: Un provisional duplicado en el documento se rechaza
- **DADO** dos ADDED del documento con el mismo `«prov-a»`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con un error tipado de provisional duplicado que nombra `«prov-a»` y los dos requisitos
### Requirement: Marcador `Sin impacto en la spec` y Obligación de los Bugs ODD (RF-OLS-05)

El documento ODD PUEDE contener una sección de nivel 2 `## Impacto en la spec` y un bug ODD (cabecera con la línea `Tipo: bug`) DEBE declarar su impacto. El marcador de «sin impacto» es el mismo contrato que el carril SDD (RF-CLI-10 de `axiom-sdd-cli-integration`, segunda enmienda de `carril-sdd-versatil`): una sección de nivel 2 `## Impacto en la spec` que contiene la línea literal `Sin impacto en la spec` y una línea `Motivo: <una línea>` con texto no vacío. La línea del marcador DEBE compararse de forma exacta y sensible a mayúsculas, ignorando únicamente los espacios iniciales y finales: `Sin impacto en la spec.` (con punto final) o `sin impacto en la spec` NO son el marcador. Un `Motivo:` ausente o vacío invalida el marcador. Reglas de `axiom archive integrate --odd`:

- Un bug con una sección `## Spec viva` con contenido (al menos una capacidad) se evalúa como un cambio con delta y se integra (RF-OLS-02); no necesita marcador.
- Un bug sin `## Spec viva` con contenido DEBE llevar el marcador válido; con él, la orden termina con éxito sin modificar la spec viva e informa del motivo. Sin marcador, o con un marcador inválido, DEBE rechazarse con un motivo tipado que nombre la sección y la regla incumplida, sin escribir nada.
- Marcador válido junto con una `## Spec viva` con contenido: el marcador se ignora y el documento se evalúa como un cambio con delta (la misma regla que el carril SDD).
- En un documento que no es un bug, la sección y el marcador son opcionales y NO DEBEN producir rechazo.

Diferencia explícita entre carriles: el bug ODD se señala con `Tipo: bug` en la cabecera y NO DEBE exigir la sección `## Informe de bug` del carril SDD; el contrato del marcador es el mismo en ambos.

Supuestos (propuesta §13, P3): un bug ODD se marca con la línea `Tipo: bug`. La forma «Ver `## Spec viva`» de la versión previa de esta spec desaparece: con delta no hace falta declaración.

#### Scenario: Un bug sin delta ni marcador se rechaza
- **DADO** un documento con `Tipo: bug`, sin `## Spec viva` con contenido y sin `## Impacto en la spec`
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** se rechaza con un motivo tipado que exige la delta o el marcador
- **Y** no se escribe nada

#### Scenario: El marcador con motivo pasa sin cambiar la spec
- **DADO** un bug con `## Impacto en la spec` que contiene la línea `Sin impacto en la spec` y la línea `Motivo: el fallo era un error tipográfico en un mensaje y ningún requisito lo cubre`
- **CUANDO** se ejecuta la integración
- **ENTONCES** termina con código `0` informando del motivo
- **Y** `openspec/specs/` no cambia

#### Scenario: Motivo vacío o ausente invalida el marcador
- **DADO** un bug con la línea `Sin impacto en la spec` y con `Motivo:` sin texto, o sin línea `Motivo:`
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando la sección y la falta de motivo

#### Scenario: La comparación es exacta y sensible a mayúsculas
- **DADO** un bug con la línea `Sin impacto en la spec.` (con punto final) y otro con `sin impacto en la spec`, ambos con `Motivo:` no vacío
- **CUANDO** se ejecuta la integración sobre cada uno
- **ENTONCES** ninguno se reconoce como marcador y ambos se rechazan

#### Scenario: Los espacios iniciales y finales se ignoran
- **DADO** un bug con la línea `  Sin impacto en la spec  ` y `Motivo:` no vacío
- **CUANDO** se ejecuta la integración
- **ENTONCES** el marcador es válido

#### Scenario: Un bug con delta se integra sin marcador
- **DADO** un bug con una `## Spec viva` con una capacidad y sin `## Impacto en la spec`
- **CUANDO** se ejecuta la integración
- **ENTONCES** la delta se integra como en RF-OLS-02

#### Scenario: El marcador junto con una delta con contenido se ignora
- **DADO** un bug con el marcador válido y una `## Spec viva` con contenido
- **CUANDO** se ejecuta la integración
- **ENTONCES** el marcador se ignora y se evalúa como un cambio con delta
- **Y** la delta se integra

#### Scenario: Un bug ODD no exige `## Informe de bug`
- **DADO** un bug ODD con `Tipo: bug`, sin la sección `## Informe de bug`, con delta o con marcador válido
- **CUANDO** se ejecuta la integración
- **ENTONCES** no se rechaza por la falta de esa sección

#### Scenario: Una feature que no es bug no exige la sección
- **DADO** un documento sin `Tipo: bug` y sin `## Impacto en la spec`
- **CUANDO** se ejecuta la integración
- **ENTONCES** no se rechaza por la falta de la sección

---

### Requirement: Comprobación Estructural del Contexto Técnico en la Integración ODD (RF-OLS-06)

Cuando `axiom.yaml` declara `technical_context`, `axiom archive integrate --odd` DEBE calcular los ficheros que la rama cambió frente a su base y: (a) rechazar sin escribir que la rama modifique, cree o elimine ficheros bajo `technical_context.reference.paths` (RF-CTX-05 de `project-technical-context`), nombrando cada fichero; y (b) informar, sin bloquear, de si la rama tocó alguna ruta de `technical_context.maintained.paths`, nombrando las rutas tocadas o indicando que ninguna lo fue. La orden NO DEBE exigir ningún marcador «sin impacto en el contexto» ni juzgar el contenido de la edición. Sin `technical_context` declarado la comprobación NO DEBE producir ni error ni informe. Si la base de la rama no puede determinarse, la orden DEBE rechazar con un motivo tipado que lo indique, porque no puede garantizar la regla de referencia.

Supuestos (propuesta §13, P4): no hay marcador de impacto en el contexto en ODD; el rechazo cuando la base no es determinable (fallo cerrado) es una decisión de esta spec.

#### Scenario: Un cambio en una ruta de referencia se rechaza
- **DADO** un `technical_context.reference.paths` con `docs/referencia.md` y una rama que modifica ese fichero
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza nombrando `docs/referencia.md` y el modo `reference`
- **Y** no se escribe nada

#### Scenario: Rutas mantenidas tocadas se informan sin bloquear
- **DADO** un `technical_context.maintained.paths` con `context/` y una rama que modifica `context/ARQUITECTURA.md`
- **CUANDO** se ejecuta la integración
- **ENTONCES** la salida informa de que se tocó `context/ARQUITECTURA.md`
- **Y** la integración continúa

#### Scenario: Rutas mantenidas sin tocar se informan
- **DADO** el mismo contexto y una rama que no toca `context/`
- **CUANDO** se ejecuta la integración
- **ENTONCES** la salida informa de que no se tocó ninguna ruta mantenida
- **Y** no se bloquea ni se exige ningún marcador

#### Scenario: Sin contexto técnico declarado no hay comprobación
- **DADO** un `axiom.yaml` sin `technical_context`
- **CUANDO** se ejecuta la integración
- **ENTONCES** la salida no contiene informe ni error del contexto

#### Scenario: Base de la rama no determinable
- **DADO** un `technical_context` declarado y una rama cuya base no puede determinarse
- **CUANDO** se ejecuta la integración
- **ENTONCES** se rechaza con un motivo tipado que nombra la causa
- **Y** no se escribe nada

---

### Requirement: Negativa de la Integración ODD en un Proyecto ISO (RF-OLS-07)

Cuando `axiom sdd status` proyecta que el proyecto declara ISO (RF-ISO-02 de `sdd-iso-evidence`), `axiom archive integrate --odd` DEBE negarse con un motivo tipado, sin escribir nada, que remita al carril SDD: los bugs por el perfil de bug y los incrementos como cambio SDD, porque ODD no deja `Cubre:` ni matriz de verify. En un proyecto no ISO la orden NO DEBE verse afectada por esta regla.

Supuesto (propuesta §13, P2): la negativa es obligatoria en proyectos ISO. Este requisito depende de la declaración ISO que introduce `carril-sdd-versatil`; hasta que esa declaración exista en `main` no hay proyecto ISO y el requisito no tiene efecto observable.

#### Scenario: Un proyecto ISO rechaza la integración ODD
- **DADO** un proyecto cuyo status proyecta que declara ISO y un documento ODD válido
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** se rechaza con un motivo tipado que remite al carril SDD (bug con el perfil de bug, incremento como cambio)
- **Y** `openspec/specs/` no cambia

#### Scenario: Un proyecto no ISO no se ve afectado
- **DADO** un proyecto que no declara ISO y un documento ODD válido
- **CUANDO** se ejecuta la integración
- **ENTONCES** se integra con normalidad (RF-OLS-02)

---

### Requirement: En Multirepo la Integración ODD Opera sobre el Repositorio de Especificaciones (RF-OLS-08)

En una topología `multirepo`, `axiom archive integrate --odd` DEBE resolver `workspaceRoot` con el primitivo de la capacidad `planning-home-resolution` y operar sobre él: leer el documento ODD, que en multirepo vive en el repositorio de especificaciones, y escribir `openspec/specs/` de ese repositorio. NO DEBE modificar ningún repositorio de código. En `monorepo-embedded` opera sobre el repositorio actual.

Supuesto (propuesta §13, P6): `workspaceRoot` es la raíz de operación.

#### Scenario: Multirepo escribe en el repositorio de especificaciones
- **DADO** un `multirepo` con `specs_repository: repo-specs`, un documento ODD en ese repositorio y una ejecución desde la carpeta maestra
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature>`
- **ENTONCES** se integra en `repo-specs/openspec/specs/`
- **Y** ningún repositorio de código cambia

#### Scenario: Monorepo embebido opera en el repositorio actual
- **DADO** un `monorepo-embedded` con el documento ODD en la rama actual
- **CUANDO** se ejecuta la integración
- **ENTONCES** se escribe `openspec/specs/` del mismo repositorio
### Requirement: Paridad del Marcador y del Motivo de «Sin impacto en la Spec» entre el Carril SDD y el Carril ODD (RF-OLS-09)

El marcador `Sin impacto en la spec` y la etiqueta `Motivo:` DEBEN tener una única definición compartida (una constante exportada), usada tanto por la evidencia ISO del carril SDD (`ParseBugDeclaration`) como por la interpretación de la sección `## Impacto en la spec` del documento ODD (RF-OLS-05). Ante las mismas líneas de la sección, ambas interpretaciones DEBEN coincidir en si el marcador está presente, en si hay una línea `Motivo:` con texto y en el valor del motivo: se ignoran solo los espacios iniciales y finales de cada línea, solo cuenta la primera línea `Motivo:` (si está vacía, el marcador queda incompleto aunque haya otra con texto) y la línea del marcador debe ser exacta. La paridad DEBE quedar fijada por una prueba tabular que pase las mismas entradas a ambas interpretaciones y compare marcador y motivo. Este requisito no cambia ninguna regla de RF-OLS-05 ni de RF-ISO-10: solo garantiza que no pueden divergir.

#### Scenario: Marcador y motivo completos

- **DADO** una sección con las líneas `Sin impacto en la spec` y `Motivo: solo cambia un mensaje de ayuda`
- **CUANDO** la interpretan `isoevidence` y `livespec`
- **ENTONCES** ambas informan marcador presente y el motivo `solo cambia un mensaje de ayuda`

#### Scenario: Marcador sin línea de motivo

- **DADO** una sección con la línea `Sin impacto en la spec` y sin ninguna línea `Motivo:`
- **CUANDO** la interpretan ambas
- **ENTONCES** ambas informan marcador presente y motivo ausente

#### Scenario: Motivo vacío

- **DADO** una sección con el marcador y la línea `Motivo:` sin texto
- **CUANDO** la interpretan ambas
- **ENTONCES** ambas informan marcador presente y motivo vacío (incompleto)

#### Scenario: Marcador ausente

- **DADO** una sección con `Motivo: algo` y sin la línea del marcador
- **CUANDO** la interpretan ambas
- **ENTONCES** ambas informan marcador ausente

#### Scenario: Espacios iniciales y finales

- **DADO** una sección con las líneas `  Sin impacto en la spec  ` y `   Motivo:   con espacios   `
- **CUANDO** la interpretan ambas
- **ENTONCES** ambas informan marcador presente y el motivo `con espacios`

#### Scenario: Solo cuenta la primera línea de motivo

- **DADO** una sección con el marcador, una primera línea `Motivo:` vacía y una segunda `Motivo: con texto`
- **CUANDO** la interpretan ambas
- **ENTONCES** ambas informan el motivo como vacío (incompleto)

#### Scenario: La etiqueta tiene una única definición

- **DADO** el árbol de código de producción tras este cambio
- **CUANDO** se busca la definición de la etiqueta `Motivo:`
- **ENTONCES** existe una sola constante exportada, usada por `isoevidence` y por `livespec`
- **Y** ninguno de los dos conserva un literal propio de la etiqueta
### Requirement: `axiom archive integrate --odd <feature> --check` Proyecta los Requisitos y el Mapa Previsto sin Escribir (RF-OLS-10)

`axiom archive integrate --odd <feature>` DEBE aceptar una opción de solo lectura `--check` que valide el documento ODD y planifique la integración exactamente como lo haría la integración real (secciones, colisiones, identificadores inexistentes, provisionales mal usados, duplicados entre capacidades, comprobación del contexto), pero NO DEBE escribir ningún fichero: ni la spec viva, ni el documento ODD, ni temporales. La salida JSON del informe (`axiom.odd-integration/v1`) DEBE proyectar, con la opción `--check`, un campo `requirements` con las listas `modifies` (los identificadores existentes que la delta toca: MODIFIED, REMOVED y el nombre antiguo de RENAMED) y `creates` (los requisitos que la delta crea: ADDED), y el mapa previsto de provisional a definitivo con la capacidad de cada entrada (RF-RID-14). El campo `requirements` es aditivo: no cambia ningún campo anterior del informe. Con la opción `--check` el código de salida es `0` si la integración real sería aceptada y distinto de cero, con el mismo motivo tipado, si sería rechazada. Es el equivalente mínimo de `axiom sdd status` para ODD: no existe un status ODD completo.

«Exactamente como la integración real» significa la misma secuencia de comprobaciones: configuración (`baseline:` residual, negativa ISO de RF-OLS-07, patrón accesible de RF-RID-08), documento y secciones (RF-OLS-01, RF-OLS-05), plan único (RF-RID-11), clasificación de lo ya integrado (RF-OLS-03), colisiones (RF-OLS-04), composición en memoria, duplicados entre capacidades (RF-RID-13) y comprobación estructural del contexto técnico de la rama (RF-OLS-06). Solo se omite lo que existe para escribir: la guarda de rama del escritor. Cada entrada del mapa previsto lleva su estado: `assigned` (número nuevo), `kept` (número que el mapa guardado ya asignó y se conserva) o `reassigned` (número ocupado por otro cambio que se sustituiría, con el definitivo anterior). Sobre un documento ya integrado, `--check` termina con `0`, informa de que no hay nada que integrar, proyecta `requirements` con los identificadores que el documento ya lleva y el mapa guardado con todas sus entradas en estado `kept`.
(Previously: `--check` omitía también la regeneración de `openspec/INDEX.md` que hacía la integración real; Axiom deja de generar ese índice)

#### Scenario: `--check` no escribe nada

- **DADO** un documento ODD con un ADDED provisional y un MODIFIED de un requisito existente
- **CUANDO** se ejecuta `axiom archive integrate --odd <feature> --check`
- **ENTONCES** ningún fichero del árbol cambia (spec viva, documento ODD)
- **Y** el código de salida es `0`

#### Scenario: `--check` proyecta `requirements` y el mapa previsto

- **DADO** un documento ODD con un ADDED provisional en `facturacion` y un MODIFIED sobre `REQ-30.1`
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** `requirements.modifies` contiene `REQ-30.1`
- **Y** `requirements.creates` contiene el requisito ADDED
- **Y** el mapa previsto asocia el provisional con el identificador definitivo que se asignaría y la capacidad `facturacion`

#### Scenario: `--check` rechaza lo que la integración rechazaría

- **DADO** un documento ODD con un MODIFIED sobre un identificador inexistente
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con código distinto de cero con el mismo error tipado que la integración real
- **Y** no se escribe nada

#### Scenario: `--check` detecta el duplicado entre capacidades

- **DADO** una spec viva con `REQ-47.1` en dos capacidades y un documento ODD que escribe uno de esos identificadores
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con el error tipado de duplicado entre capacidades (RF-RID-13)

#### Scenario: Sin `--check` el informe conserva sus campos

- **DADO** una integración real sin la opción `--check`
- **CUANDO** se consulta el informe
- **ENTONCES** conserva todos los campos que tenía antes de este cambio

#### Scenario: `--check` sobre un documento ya integrado

- **DADO** un documento ODD con un ADDED provisional ya integrado, con el documento reescrito y el mapa guardado
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** el código de salida es `0` y el informe indica que no hay nada que integrar
- **Y** `requirements.creates` contiene el identificador definitivo que el documento ya lleva
- **Y** el mapa previsto contiene la entrada guardada en estado `kept`

#### Scenario: `--check` distingue una reasignación

- **DADO** un documento ODD ya integrado cuyo definitivo asignado ocupó después otro cambio con un cuerpo distinto, tras un rebase
- **CUANDO** se ejecuta la integración con `--check` y salida JSON
- **ENTONCES** el mapa previsto contiene esa entrada en estado `reassigned`, con el definitivo anterior y el nuevo
- **Y** ningún fichero cambia

#### Scenario: `--check` aplica la comprobación del contexto

- **DADO** un proyecto con `technical_context` cuya rama modifica una ruta de referencia
- **CUANDO** se ejecuta la integración con `--check`
- **ENTONCES** finaliza con el mismo motivo tipado de la comprobación del contexto que la integración real
- **Y** ningún fichero cambia

