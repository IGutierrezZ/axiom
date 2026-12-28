<!-- Especificación Viva generada a partir de '2026-09-22-inc-21-upfront-flow-governance' -->

# Especificación de Requerimientos: Cuestionario Pre-Vuelo de SDD, Modalidad de Avance y Asignación Obligatoria de Roles (INC-21)

## Propósito

Definir de forma rigurosa, ejecutable y verificable los requerimientos funcionales y escenarios BDD para el cuestionario de pre-vuelo que sella, antes de crear la propuesta SDD, la modalidad de avance del cambio (continua o con paradas y reviews por bloque) y la asignación de roles, incluyendo la asignación obligatoria del rol `fullstack` cuando no existe subdivisión de roles especializados.

---

## 1. Capacidad: `sdd-preflight-configuration`

El cuestionario de pre-vuelo sella, antes de crear la propuesta, la modalidad de avance del cambio SDD, su política de relevos y la asignación de roles.

### Requirement: Bloqueo de Avance sin Modalidad Sellada (RF-PRE-01)

Al entrar en el carril SDD, el orquestador DEBE bloquear la creación de `proposal.md` hasta que se defina la modalidad de avance (`continuo` o `con paradas y reviews por bloque`), y su origen depende de la topología (`workspace.topology` de `axiom.yaml`):

- En `monorepo-embedded` la modalidad DEBE definirse explícitamente: el pre-vuelo pregunta el ritmo de la sesión y el sellado exige `--execution-style` o `--from-session-pace`.
- En `multirepo` la modalidad NO se pregunta: la topología la fija y el cambio se sella siempre `checkpointed`. El sellado sin `--execution-style` ni `--from-session-pace` deriva `checkpointed` sin error, y `continuous` se rechaza (RF-PRE-11).

El orquestador DEBE persistir la modalidad de forma sellada para el cambio activo y NO DEBE volver a preguntarla mientras el cambio permanezca activo, salvo lo indicado en RF-KOF-04. El orquestador NO DEBE preguntar ni exigir ninguna política de relevos: la entrega del trabajo a otra persona se decide en cada parada con las tres salidas (RF-GAT-07 de `sdd-block-review-gates`), no en el pre-vuelo.
(Previously: la modalidad debía definirse explícitamente en cualquier topología; en `multirepo` ahora la fija la topología y no se pregunta)

#### Scenario: Modalidad de avance sellada antes de crear la propuesta en monorepo

- **DADO** que el usuario ha elegido el carril SDD en un proyecto `monorepo-embedded`
- **CUANDO** responde explícitamente el ritmo de la sesión
- **ENTONCES** el orquestador sella la modalidad para el cambio
- **Y** procede a crear `proposal.md`
- **Y** no ha formulado ninguna pregunta sobre política de relevos

#### Scenario: En multirepo la modalidad se sella `checkpointed` sin preguntarla

- **DADO** que el usuario ha elegido el carril SDD en un proyecto `multirepo`
- **CUANDO** el orquestador sella el kickoff sin `--execution-style` ni `--from-session-pace`
- **ENTONCES** el sellado se completa con `execution_style: checkpointed`
- **Y** el orquestador no ha formulado ninguna pregunta sobre el ritmo

#### Scenario: Respuesta ambigua o ausente no crea la propuesta ni asume un valor por defecto en monorepo

- **DADO** un proyecto `monorepo-embedded` en el que el usuario no responde con una modalidad reconocible entre las opciones válidas
- **CUANDO** el orquestador evalúa la respuesta
- **ENTONCES** no crea `proposal.md`
- **Y** vuelve a presentar la pregunta pendiente hasta obtener una respuesta válida, sin asumir un valor por defecto no confirmado

#### Scenario: En monorepo el sellado sin modalidad se rechaza

- **DADO** un proyecto `monorepo-embedded` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal` sin `--execution-style` ni `--from-session-pace`
- **ENTONCES** el sellado se rechaza por falta de modalidad
- **Y** no se escribe `kickoff.yaml`

#### Scenario: El sellado funciona sin política de relevos

- **DADO** un cambio SDD con la modalidad y los roles definidos
- **CUANDO** se ejecuta `axiom sdd kickoff seal` sin `--handoff-policy`
- **ENTONCES** el sellado se completa y se escribe `kickoff.yaml`


---

### Requirement: Asignación Obligatoria del Rol `fullstack` sin Subdivisión Especializada (RF-PRE-02)

Si, al concluir el cuestionario de pre-vuelo, ni el usuario ni el diseño previsto subdividen el trabajo en roles especializados (por ejemplo `core`, `web`, `qa`), el orquestador DEBE asignar obligatoriamente el rol único `fullstack`, con política de compuerta `blocking`, fichero de tareas `tasks.md` y fichero de verificación `verify-report.md`. El orquestador NO DEBE dejar un cambio SDD sin al menos un rol informado en su configuración de kickoff.

Los roles especializados solo existen en `multirepo`. En `monorepo-embedded` el rol de un cambio es siempre `fullstack`: el orquestador NO DEBE proponer ni declarar roles especializados y el sellado rechaza cualquier rol distinto (RF-PRE-11). Por tanto, en un monorepo no hay `tasks.<rol>.md` por rol, ni parada `role-apply` por rol, ni ramas por rol.
(Previously: los roles especializados se admitían en cualquier topología; ahora solo en `multirepo`, y en `monorepo-embedded` el rol es siempre `fullstack`)

#### Scenario: Sin roles declarados, se asigna fullstack por defecto

- **DADO** un cuestionario de pre-vuelo en el que el usuario no declara ningún rol especializado, en cualquier topología
- **CUANDO** concluye el cuestionario
- **ENTONCES** el orquestador asigna el rol único `fullstack` con política `blocking`, `tasks.md` y `verify-report.md`
- **Y** el cambio queda con exactamente un rol informado

#### Scenario: En monorepo no se proponen roles especializados

- **DADO** un proyecto `monorepo-embedded` y un diseño previsto que tocaría varias áreas de código
- **CUANDO** el orquestador sella el kickoff
- **ENTONCES** sella el rol único `fullstack`
- **Y** no ha propuesto ni declarado ningún rol especializado

#### Scenario: Un único rol especializado declarado no se combina con fullstack en multirepo

- **DADO** un proyecto `multirepo` y un cuestionario de pre-vuelo en el que el usuario declara exactamente un rol especializado (por ejemplo, únicamente `core`)
- **CUANDO** concluye el cuestionario
- **ENTONCES** el orquestador respeta ese único rol declarado como el rol activo del cambio
- **Y** no asigna adicionalmente el rol `fullstack` junto al rol ya declarado

#### Scenario: Varios roles especializados declarados en multirepo tampoco activan fullstack

- **DADO** un proyecto `multirepo` y un cuestionario de pre-vuelo en el que el usuario declara varios roles especializados (por ejemplo `core`, `web` y `qa`)
- **CUANDO** concluye el cuestionario
- **ENTONCES** el orquestador no asigna el rol `fullstack`
- **Y** cada rol declarado conserva su propia política de compuerta

---

### Requirement: `handoff_policy` Deprecado: se Acepta, se Ignora y se Fija a `none` (RF-PRE-03)

El campo `handoff_policy` de `kickoff.yaml` y el flag `--handoff-policy` de `axiom sdd kickoff seal` quedan deprecados y SIN efecto:

- `axiom sdd kickoff seal` NO DEBE exigir `--handoff-policy`. Si se pasa con `none` o `per_checkpoint`, DEBE aceptarse sin error e ignorarse: su valor NO DEBE llegar a `kickoff.yaml`. Un valor fuera de esos dos (supuesto A-6) sigue rechazándose.
- Un `kickoff.yaml` nuevo, del sellado o del retro-sello `seal --infer`, DEBE contener `handoff_policy: none`, con independencia del flag. Es un valor de compatibilidad: los binarios anteriores a este cambio rechazan un kickoff sin la clave, y con `none` su `verify` no consulta `handoff.md`. La retirada de la clave queda para un cambio posterior.
- Un `kickoff.yaml` existente con `handoff_policy: none` o `per_checkpoint` DEBE leerse y validarse sin error; un `kickoff.yaml` sin la clave, también (la validación acepta el valor vacío).
- Ningún comportamiento DEBE depender del valor del campo: en particular, `per_checkpoint` NO DEBE hacer que `verify` consulte `handoff.md` ni que se genere ningún relevo intermedio.
- El texto de `kickoff seal` y `kickoff show` NO DEBE mencionar la política de relevos. El JSON de `kickoff seal`, `kickoff show` y `axiom sdd status` (`governance.kickoff`) PUEDE emitir el valor leído y NO DEBE emitir el campo cuando está vacío.
- El texto de ayuda y los mensajes de error NO DEBEN sugerir `--handoff-policy`.

Supuesto A-6 (a confirmar en design): un valor fuera de `none|per_checkpoint` se rechaza como hoy, porque los orquestadores sincronizados solo pasan esos dos y el rechazo protege de erratas sin riesgo de compatibilidad.

#### Scenario: Sellar sin la política de relevos funciona

- **DADO** un cambio SDD sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style checkpointed` con los roles y sin `--handoff-policy`
- **ENTONCES** el sellado se completa
- **Y** `kickoff.yaml` contiene `handoff_policy: none`

#### Scenario: Un orquestador antiguo que pasa el flag sigue funcionando

- **DADO** un orquestador con instrucciones sincronizadas antes de este cambio
- **CUANDO** ejecuta `axiom sdd kickoff seal ... --handoff-policy per_checkpoint`
- **ENTONCES** el sellado se completa sin error
- **Y** `kickoff.yaml` contiene `handoff_policy: none`, no `per_checkpoint`, y el flag no tiene ningún efecto

#### Scenario: Un binario anterior lee un kickoff nuevo

- **DADO** un `kickoff.yaml` sellado por esta versión, con o sin `seal --infer`
- **CUANDO** un binario anterior a este cambio lo carga y lo valida
- **ENTONCES** la validación tiene éxito, porque la clave está presente con un valor que ese binario reconoce
- **Y** su `verify` no consulta `handoff.md`, porque el valor es `none`

#### Scenario: Un valor desconocido del flag se rechaza

- **DADO** una ejecución de `axiom sdd kickoff seal` con `--handoff-policy otra`
- **CUANDO** se validan los argumentos
- **ENTONCES** se rechaza como valor no válido y no se escribe `kickoff.yaml`

#### Scenario: Un kickoff antiguo con la clave se lee sin error

- **DADO** un `kickoff.yaml` existente con `handoff_policy: per_checkpoint`
- **CUANDO** se carga y se valida
- **ENTONCES** la carga tiene éxito
- **Y** el valor no altera ninguna proyección de `axiom sdd status`

#### Scenario: Un kickoff sin la clave valida

- **DADO** un `kickoff.yaml` sin `handoff_policy`
- **CUANDO** se valida
- **ENTONCES** la validación acepta el valor vacío

#### Scenario: per_checkpoint no hace que verify consulte handoff.md

- **DADO** un cambio de un solo rol sellado antiguamente con `handoff_policy: per_checkpoint` y sin `handoff.md`
- **CUANDO** se evalúa la dependencia `verify`
- **ENTONCES** es idéntica a la de un cambio sellado con `none`

#### Scenario: La salida de kickoff y status no emite el campo vacío

- **DADO** un `kickoff.yaml` sin la clave `handoff_policy`
- **CUANDO** se ejecuta `axiom sdd kickoff show --json` y `axiom sdd status --json`
- **ENTONCES** ni `handoffPolicy` ni su equivalente aparecen en el JSON

#### Scenario: El texto de kickoff no menciona la política de relevos

- **DADO** un cambio sellado por esta versión, con `handoff_policy: none`
- **CUANDO** se ejecuta `axiom sdd kickoff seal` o `axiom sdd kickoff show` sin `--json`
- **ENTONCES** el texto no menciona la política de relevos

#### Scenario: Ningún asset nombra el flag como obligatorio

- **DADO** el conjunto de assets del producto (orquestadores, contrato de status, convención de openspec, skills)
- **CUANDO** se inspecciona (prueba de pin)
- **ENTONCES** ninguno prescribe `--handoff-policy` como argumento de `kickoff seal`
- **Y** el mensaje de error que guía a sellar el kickoff no lo incluye

### Requirement: `continuous` Solo se Sella con el Rol `fullstack` (RF-PRE-04)

`axiom sdd kickoff seal` con `--execution-style continuous` DEBE rechazarse salvo que el roster sea exactamente `[fullstack]`: un único rol cuya identidad es `fullstack`. La regla compara la **identidad** de los roles y NO su política de compuerta: `continuous` no tiene compuertas, así que `fullstack:blocking`, `fullstack:deferred` y `fullstack:optional` se aceptan por igual. Un roster con roles repetidos (por ejemplo, `fullstack` dos veces) NO es exactamente `[fullstack]` y se rechaza con el mismo mensaje. Un único rol especializado (por ejemplo, solo `backend`) y cualquier roster con varios roles, incluso si uno es `fullstack`, también se rechazan. El rechazo DEBE ocurrir antes de escribir nada, NO DEBE crear ni modificar `kickoff.yaml`, y su mensaje DEBE nombrar las dos salidas: sellar con `--execution-style checkpointed`, o quitar los roles especializados para sellar con el rol único `fullstack`. La regla es una validación de **sellado**: NO DEBE aplicarse al leer ni al validar un `kickoff.yaml` ya existente. Un `kickoff.yaml` existente (sellado o archivado) con `continuous` y un roster distinto de `[fullstack]` DEBE seguir leyéndose sin error y conservar su comportamiento. El retro-sello `seal --infer` (`sealed_by: inferred`) queda exento (RF-KOF-04 de `sdd-lane-kickoff`). El estilo `checkpointed` admite cualquier roster válido, incluido `[fullstack]`.

La regla es independiente de la topología y se conserva como red de seguridad de RF-PRE-11. En un proyecto con `axiom.yaml` la comprobación por topología se evalúa antes (orden en el sellado: topología, modalidad obligatoria y esta regla) y su mensaje, que nombra la topología, gana: en `multirepo`, `continuous` se rechaza siempre; en `monorepo-embedded` (también cuando la topología no está declarada, es desconocida o el `axiom.yaml` no se puede cargar, RF-PRE-14), un roster distinto de `[fullstack]` se rechaza siempre. Por tanto esta regla es inalcanzable por la vía normal; solo se ejercita sin `axiom.yaml` (donde no se aplica ninguna regla de topología) y en las pruebas de la regla de roster. NO se relaja: sigue siendo condición necesaria de `continuous` en cualquier caso.
(Previously: la regla era la única que rechazaba `continuous` con un roster distinto de `[fullstack]`; ahora RF-PRE-11 la precede por topología y ella queda como red de seguridad)

#### Scenario: `continuous` con el rol fullstack sella

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style continuous --role fullstack:blocking`
- **ENTONCES** el sellado se completa
- **Y** `kickoff.yaml` contiene `execution_style: continuous` y el rol único `fullstack`

#### Scenario: La política de compuerta de fullstack no se comprueba

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con el rol `fullstack:deferred` (o `fullstack:optional`)
- **ENTONCES** el sellado se completa
- **Y** `kickoff.yaml` conserva la política indicada para `fullstack`

#### Scenario: Un roster con fullstack repetido se rechaza

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con `--role fullstack --role fullstack`
- **ENTONCES** se rechaza con el mismo mensaje que el resto de rechazos de la regla
- **Y** no se escribe `kickoff.yaml`

#### Scenario: Un roster con fullstack y otro rol se rechaza

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con los roles `fullstack` y `qa`
- **ENTONCES** se rechaza con el mismo mensaje
- **Y** no se escribe `kickoff.yaml`

#### Scenario: `continuous` con varios roles se rechaza con la salida

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style continuous` con los roles `core` y `web`
- **ENTONCES** el sellado se rechaza sin escribir `kickoff.yaml`
- **Y** el mensaje nombra la salida `--execution-style checkpointed` y la de quitar los roles especializados

#### Scenario: `continuous` con un único rol especializado se rechaza

- **DADO** un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con el único rol `backend`
- **ENTONCES** se rechaza con el mismo mensaje
- **Y** no se escribe nada

#### Scenario: `continuous` sin ningún rol declarado sella con fullstack

- **DADO** un cambio sin roles declarados por el usuario ni por el diseño previsto
- **CUANDO** se sella con `--execution-style continuous`
- **ENTONCES** se asigna el rol `fullstack` conforme a RF-PRE-02 y el sellado se completa

#### Scenario: `checkpointed` admite varios roles y también fullstack

- **DADO** un proyecto `multirepo` y el sellado `checkpointed` con `core` y `web`, y otro con solo `fullstack`
- **CUANDO** se ejecutan
- **ENTONCES** ambos se completan
- **Y** esta regla no limita a `checkpointed`: la limitación de roles de un `monorepo-embedded` es la de RF-PRE-11

#### Scenario: Con topología declarada el rechazo por topología precede y nombra la topología

- **DADO** un proyecto `monorepo-embedded` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con los roles `core` y `web`
- **ENTONCES** se rechaza con el mensaje de RF-PRE-11, que nombra la topología `monorepo-embedded`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: Un kickoff existente que incumple la regla se sigue leyendo

- **DADO** un `kickoff.yaml` existente con `execution_style: continuous` y los roles `core` y `web`
- **CUANDO** se carga con la lectura habitual (`ParseKickoff`) y se ejecuta `axiom sdd status`
- **ENTONCES** la carga tiene éxito sin error ni aviso bloqueante
- **Y** el cambio conserva el comportamiento de un cambio `continuous` (sin paradas)

#### Scenario: Un kickoff archivado que incumple la regla no se reescribe

- **DADO** un cambio archivado cuyo `kickoff.yaml` incumple la regla
- **CUANDO** se consulta
- **ENTONCES** se lee igual que antes de este cambio
- **Y** ninguna operación de este cambio lo migra ni lo reescribe


---

### Requirement: `--from-session-pace auto` con Roles Distintos de `fullstack` se Rechaza sin Derivar `checkpointed` (RF-PRE-05)

`axiom sdd kickoff seal` con `--from-session-pace auto` deriva hoy `continuous`. Cuando el roster no es exactamente `[fullstack]` (RF-PRE-04: se compara la identidad de los roles, no su política de compuerta), DEBE rechazarse con el mismo mensaje y las mismas salidas de RF-PRE-04, sin escribir `kickoff.yaml`. NO DEBE derivar `checkpointed` en silencio, porque la modalidad de avance no puede asumirse (RF-PRE-01). Con el rol único `fullstack`, o sin roles declarados (se asigna `fullstack`), el comportamiento NO cambia: deriva `continuous`. `--from-session-pace interactive` NO cambia.

La regla es independiente de la topología y se conserva como red de seguridad de RF-PRE-11, con la misma precedencia que RF-PRE-04: con `axiom.yaml`, el rechazo por topología se evalúa primero y gana (en `multirepo`, `--from-session-pace auto` se rechaza siempre y el ritmo derivado es `interactive`; en `monorepo-embedded`, los roles distintos de `fullstack` se rechazan siempre) y nombra la topología. Esta regla es inalcanzable por la vía normal: solo se ejercita sin `axiom.yaml` y en las pruebas de la regla de roster.
(Previously: la regla era la única que rechazaba `--from-session-pace auto` con roles distintos de `fullstack`; ahora RF-PRE-11 la precede por topología)

#### Scenario: Ritmo automático con fullstack deriva continuous

- **DADO** una sesión con ritmo `auto` y un cambio con el rol único `fullstack`
- **CUANDO** se ejecuta `seal --from-session-pace auto`
- **ENTONCES** se sella `continuous` con `fullstack`

#### Scenario: Ritmo automático con varios roles se rechaza

- **DADO** una sesión con ritmo `auto` y un cambio con los roles `core` y `web`
- **CUANDO** se ejecuta `seal --from-session-pace auto`
- **ENTONCES** se rechaza con el mensaje de RF-PRE-04
- **Y** no se escribe `kickoff.yaml` ni se deriva `checkpointed`

#### Scenario: Ritmo automático con un único rol especializado se rechaza

- **DADO** una sesión con ritmo `auto` y un cambio con el único rol `backend`
- **CUANDO** se ejecuta `seal --from-session-pace auto`
- **ENTONCES** se rechaza

#### Scenario: Ritmo interactivo no cambia

- **DADO** una sesión con ritmo `interactive`
- **CUANDO** se ejecuta `seal --from-session-pace interactive` con roles especializados
- **ENTONCES** se sella `checkpointed` como antes de este cambio

#### Scenario: Tras el rechazo el usuario puede elegir y repetir

- **DADO** un sellado rechazado por RF-PRE-05
- **CUANDO** el usuario elige `checkpointed` y se repite el sellado con los mismos roles
- **ENTONCES** el sellado se completa
- **Y** el orquestador no vuelve a preguntar nada ajeno a esa elección


---

### Requirement: La Preferencia de Revisión Independiente se Recoge en una Interacción Propia Tras el Pre-Vuelo, sin Reutilizar sus Marcadores ni sus Grupos (RF-PRE-06)

Tras validar los grupos requeridos del pre-vuelo según la topología (RF-PRE-07), o tras suprimirse el cuestionario por no requerir ninguno (RF-PRE-10), y antes del primer lanzamiento de fase de la sesión, el orquestador DEBE presentar **una única interacción propia** con dos preguntas de selección única: (1) revisión tras el apply de cada rol, con las opciones de token canónico `verify`, `verify-judgment` y `none`; (2) revisión de cobertura tras spec y design, con las opciones `yes` y `no`. Las preguntas tienen los tokens canónicos `after_apply` y `coverage`. Las etiquetas visibles PUEDEN traducirse al idioma de la conversación junto con las descripciones; los tokens canónicos no se traducen y son los que el orquestador cachea. Cada opción DEBE llevar una descripción que declare su efecto y su coste; la de `verify-judgment` DEBE declarar que en modalidad `continuous` incluye las correcciones acotadas del juicio dentro de las raíces de edición autorizadas.

La preferencia NO DEBE presentarse como un grupo más del pre-vuelo ni reutilizar sus marcadores: el texto de la interacción NO DEBE contener el prefijo `Axiom SDD preflight`, ningún marcador nominal del pre-vuelo (`pace`, `pr-strategy`) ni un marcador numerado heredado (`N/3`, `4/…`). Los marcadores nominales del pre-vuelo (RF-PRE-08), sus etiquetas y mapeos canónicos, y la corroboración que hace el hook del runtime no cambian por esta interacción; una respuesta con exactamente una opción por cada grupo requerido sigue estableciendo la autoridad del pre-vuelo. La preferencia NO establece autoridad de despacho: solo decide si el orquestador lanza diagnósticos informativos. Ninguna de las dos preguntas ofrece un presupuesto de líneas ni una estrategia de entrega.

En runtimes con interfaz nativa de preguntas se usa esa interfaz; en los demás, el orquestador DEBE presentar el contenido completo en texto (ambas preguntas, todas sus opciones y descripciones) con la sintaxis de respuesta `After apply: <label>; Coverage: <label>`, y detenerse hasta recibir una respuesta válida. La respuesta se acepta solo si cada parte coincide con exactamente una opción presentada de su propia pregunta (insensible a mayúsculas y tras recortar espacios). Una respuesta ausente, ambigua o fuera del dominio NO DEBE sustituirse por un valor por defecto: se vuelve a presentar la interacción completa. La preferencia se cachea en la sesión, sin campo nuevo en `kickoff.yaml` ni en `gates.yaml` y sin observación de memoria persistente (RF-REV-02).
(Previously: el texto declaraba que la política de revisión de 400 líneas «sigue sin preguntarse» y que el pre-vuelo «sigue declarando la política fija», y cacheaba la preferencia «como la estrategia de entrega»; ahora el pre-vuelo no declara ninguna política de revisión ni número, y la entrega es `single-pr` sin pregunta)

#### Scenario: La interacción presenta dos preguntas con sus opciones y descripciones

- **DADO** una sesión SDD cuyo pre-vuelo ya está validado
- **CUANDO** el orquestador presenta la preferencia
- **ENTONCES** la interacción tiene dos preguntas de selección única: `after_apply` con `verify`, `verify-judgment` y `none`, y `coverage` con `yes` y `no`
- **Y** cada opción lleva una descripción de efecto y coste
- **Y** la de `verify-judgment` declara que en `continuous` incluye las correcciones acotadas del juicio

#### Scenario: Las etiquetas se pueden traducir y el token canónico se conserva

- **DADO** una conversación en español y una etiqueta visible traducida para `verify-judgment`
- **CUANDO** el usuario la elige
- **ENTONCES** el orquestador cachea el token canónico `verify-judgment`
- **Y** ninguna etiqueta en un idioma concreto forma parte del dominio canónico de respuesta

#### Scenario: Los grupos requeridos siguen estableciendo la autoridad del pre-vuelo

- **DADO** una respuesta con exactamente una opción para cada grupo requerido por la topología (por ejemplo, `pace` en `monorepo-embedded`)
- **CUANDO** el hook del runtime corrobora el pre-vuelo
- **ENTONCES** la autoridad del pre-vuelo se establece
- **Y** la interacción de la preferencia no ha alterado los marcadores, las etiquetas ni los mapeos de esos grupos

#### Scenario: La interacción de la preferencia no reutiliza los marcadores del pre-vuelo

- **DADO** el texto de la interacción de la preferencia
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** no contiene `Axiom SDD preflight`, ni los marcadores nominales `pace` y `pr-strategy`, ni un marcador numerado heredado como `1/3` o `4/`
- **Y** el hook ignora esa interacción al corroborar el pre-vuelo

#### Scenario: Se presenta después del pre-vuelo y antes de la primera fase

- **DADO** un pre-vuelo validado en una sesión nueva, o suprimido por no requerir ningún grupo (RF-PRE-10)
- **CUANDO** el orquestador va a lanzar la primera fase de la sesión
- **ENTONCES** ya ha recogido la preferencia en su interacción propia
- **Y** no ha incluido su pregunta dentro de la llamada agrupada del pre-vuelo

#### Scenario: Un runtime sin interfaz nativa usa la sintaxis de texto

- **DADO** un runtime sin interfaz de preguntas nativa
- **CUANDO** el orquestador presenta la preferencia
- **ENTONCES** muestra ambas preguntas con todas sus opciones y descripciones y la sintaxis `After apply: <label>; Coverage: <label>`
- **Y** se detiene hasta recibir una respuesta válida

#### Scenario: Una respuesta de texto válida se acepta

- **DADO** la respuesta `After apply: verify; Coverage: no` en un runtime sin interfaz nativa
- **CUANDO** el orquestador la valida
- **ENTONCES** cachea `after_apply = verify` y `coverage = no`

#### Scenario: Una respuesta fuera del dominio vuelve a preguntarse

- **DADO** una respuesta en la que una parte no coincide con exactamente una opción de su pregunta, o en la que falta una de las dos partes
- **CUANDO** el orquestador la valida
- **ENTONCES** la rechaza
- **Y** vuelve a presentar la interacción completa sin asumir ningún valor por defecto

#### Scenario: Una opción de la preferencia en un grupo del pre-vuelo se rechaza

- **DADO** una respuesta del pre-vuelo en la que un grupo lleva una opción de la preferencia (por ejemplo, `verify` como ritmo)
- **CUANDO** se valida
- **ENTONCES** se rechaza como fuera del dominio de ese grupo

#### Scenario: La preferencia se cachea sin escribir en el kickoff

- **DADO** una preferencia respondida
- **CUANDO** se sella el kickoff del cambio
- **ENTONCES** `kickoff.yaml` no contiene la preferencia
- **Y** el orquestador la aplica durante la sesión según RF-REV-02

#### Scenario: La interacción no ofrece presupuesto de líneas ni estrategia de entrega

- **DADO** el pre-vuelo y la interacción de la preferencia
- **CUANDO** se inspecciona su contenido
- **ENTONCES** ninguno ofrece un presupuesto de líneas seleccionable ni una estrategia de entrega seleccionable
- **Y** ninguno contiene un número de líneas como umbral de entrega

#### Scenario: Una sesión nueva vuelve a preguntar la preferencia una vez

- **DADO** un cambio con kickoff ya sellado reanudado en una sesión nueva
- **CUANDO** el orquestador ejecuta el pre-vuelo de esa sesión
- **ENTONCES** recoge la preferencia una vez en su interacción propia, porque es de sesión y no del cambio
- **Y** no repite el cuestionario de sellado del kickoff (RF-KOF-04)

#### Scenario: Una sesión sin la preferencia deja su ausencia tratada por RF-REV-02

- **DADO** una sesión cuyo pre-vuelo se estableció sin la preferencia (orquestador anterior a este cambio)
- **CUANDO** concluye un `apply`
- **ENTONCES** se aplica el tratamiento de preferencia ausente de RF-REV-02

---

### Requirement: Los Grupos del Pre-Vuelo Dependen de la Topología y los Valores No Preguntados se Derivan (RF-PRE-07)

El cuestionario de pre-vuelo SDD DEBE preguntar solo los grupos que la topología del proyecto (`workspace.topology` de `axiom.yaml`) requiere. El conjunto de grupos requeridos es variable por topología y PUEDE ser vacío (RF-PRE-10): este requisito fija la tabla vigente, pero el contrato NO DEBE suponer un número fijo de grupos, de modo que otro cambio pueda añadir o retirar un grupo sin alterar el tratamiento de los demás. El identificador estable de grupo requerido es `pace` (ritmo: `Interactive` → `interactive`, `Automatic` → `auto`); `artifacts` (almacén) y `pr-strategy` (estrategia de PR: `Ask me`, `Single PR`, `Auto`) solo existen como grupos heredados (RF-PRE-08). Tabla vigente:

- `multirepo`: ningún grupo. El ritmo NO se pregunta: se deriva `interactive` (RF-PRE-01).
- `monorepo-embedded`: solo `pace`.

Ni el almacén de artefactos ni la estrategia de entrega se preguntan en ninguna topología: la política de sesión de almacén es siempre `hybrid` y la entrega es siempre `single-pr` (decisión P10). El bloque derivado que el runtime antepone al prompt de cada fase DEBE tener siempre las mismas **cinco** líneas (cabecera, confirmación del padre, `Pace`, `Artifact store` y `Delivery strategy`) y el valor de cada una DEBE ser el respondido para un grupo requerido o el derivado para uno no requerido: `Pace` es `interactive` en `multirepo`, `Artifact store` es siempre `hybrid` y `Delivery strategy` es siempre `single-pr`. El bloque NO DEBE contener ninguna línea de política de revisión. El texto del cuestionario que se proyecta a los orquestadores es global (el mismo para todo proyecto): DEBE ordenar al agente leer `workspace.topology` de `axiom.yaml` antes de preguntar y presentar únicamente los grupos requeridos por esa topología, en una sola llamada, sin ofrecer estrategia de PR.
(Previously: la tabla era `multirepo` → `pr-strategy` y `monorepo-embedded` → `pace` y `pr-strategy`; el bloque derivado tenía seis líneas, con la política de revisión de 400 líneas, y la estrategia de entrega reflejaba la respuesta del grupo `pr-strategy`)

#### Scenario: En multirepo no se pregunta nada

- **DADO** un proyecto `multirepo`
- **CUANDO** el hook evalúa el despacho de una fase SDD
- **ENTONCES** no exige ninguna respuesta de preguntas
- **Y** el bloque derivado dice `Pace: interactive`, `Artifact store: hybrid` y `Delivery strategy: single-pr`

#### Scenario: En monorepo solo se pregunta el ritmo

- **DADO** un proyecto `monorepo-embedded` y un pre-vuelo respondido con el grupo `pace` (`Automatic`)
- **CUANDO** el hook corrobora el pre-vuelo
- **ENTONCES** el bloque derivado dice `Pace: auto`, `Artifact store: hybrid` y `Delivery strategy: single-pr`

#### Scenario: El bloque derivado tiene cinco líneas y ninguna política de revisión

- **DADO** el bloque derivado que el hook antepone al prompt de una fase
- **CUANDO** se inspecciona
- **ENTONCES** tiene exactamente cinco líneas: cabecera, confirmación del padre, `Pace`, `Artifact store` y `Delivery strategy`
- **Y** no contiene `Review policy` ni ningún número de líneas como umbral

#### Scenario: Ni el almacén ni la estrategia de PR se preguntan en ninguna topología

- **DADO** el texto del cuestionario proyectado a cada runtime
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** no presenta ningún grupo de almacén de artefactos ni de estrategia de PR, ni las opciones `OpenSpec`, `Engram`, `Both`, `Ask me`, `Single PR` o `Auto` como pregunta
- **Y** no contiene el mapeo `Both -> hybrid` ni los mapeos `Ask me`, `Single PR` o `Auto` como respuesta elegible

#### Scenario: El texto proyectado manda leer la topología antes de preguntar

- **DADO** el texto del cuestionario proyectado a un orquestador
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** ordena leer `workspace.topology` de `axiom.yaml` antes de preguntar
- **Y** declara los grupos de `multirepo` (ninguno) y de `monorepo-embedded` (solo `pace`)
- **Y** declara la entrega `single-pr` fija sin preguntarla y no contiene ningún número de líneas como umbral

#### Scenario: La sintaxis de respuesta sin interfaz nativa solo cubre el ritmo

- **DADO** el texto proyectado para un runtime sin interfaz de preguntas nativa
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** la sintaxis de respuesta es `Pace: <label>`
- **Y** no menciona `PR strategy`

#### Scenario: Un conjunto variable de grupos no rompe a los demás

- **DADO** una tabla de topologías a la que se añade o de la que se retira un grupo
- **CUANDO** el hook calcula los grupos requeridos y valida la respuesta
- **ENTONCES** exige exactamente un marcador por cada grupo requerido, sea cual sea su número
- **Y** el resto de grupos conserva su marcador, sus etiquetas y su mapeo canónico

#### Scenario: Un bloque con un almacén distinto de `hybrid` no es válido

- **DADO** un bloque derivado cuya línea `Artifact store` declara `engram`, `none` u `openspec`
- **CUANDO** el hook valida el bloque que va a anteponer
- **ENTONCES** lo considera inválido

#### Scenario: Un bloque con una entrega distinta de `single-pr` no es válido

- **DADO** un bloque derivado cuya línea `Delivery strategy` declara `ask-on-risk`, `auto-chain`, `exception-ok` o `chained`
- **CUANDO** el hook valida el bloque que va a anteponer
- **ENTONCES** lo considera inválido

---

### Requirement: Cada Pregunta del Pre-Vuelo Lleva un Marcador por Nombre de Grupo y se Toleran los Marcadores Numerados Heredados (RF-PRE-08)

El marcador de cada pregunta del pre-vuelo DEBE ser nominal: `<prefijo> <id de grupo>:`, con el id estable en minúsculas (`pace` para el único grupo requerido vigente) y el prefijo `Axiom SDD preflight`; el prefijo anterior `Gentle AI SDD preflight` ya no se acepta. Durante la transición, hasta que la persona ejecute `axiom sync`, el hook del runtime DEBE seguir aceptando los marcadores numerados heredados (`N/3`), con el mapeo posicional heredado 1 → `pace`, 2 → `artifacts` y 3 → `pr-strategy`; un cuestionario heredado puede mezclarse con marcadores nominales siempre que cada grupo requerido tenga exactamente un marcador. Las respuestas de los grupos heredados `artifacts` (almacén) y `pr-strategy` (estrategia de PR: `Ask me`, `Single PR`, `Auto`) DEBEN aceptarse e ignorarse: nunca determinan el almacén ni la estrategia de entrega del bloque derivado, y no se valida su contenido. Un grupo requerido con más de un marcador, o con ninguno, DEBE denegarse con una causa que nombre el grupo.
(Previously: `pr-strategy` era un grupo requerido y solo `artifacts` era heredado; ahora ambos son heredados, tolerados e ignorados)

#### Scenario: Marcador nominal aceptado con cualquiera de los dos prefijos

- **DADO** un pre-vuelo cuyas preguntas llevan el marcador nominal `pace` con el prefijo vigente, y otro con el prefijo heredado
- **CUANDO** el hook los corrobora
- **ENTONCES** ambos establecen la autoridad del pre-vuelo

#### Scenario: Los marcadores numerados heredados toleran un cuestionario antiguo de tres preguntas

- **DADO** un proyecto `monorepo-embedded` y una llamada heredada con los marcadores `1/3` (ritmo), `2/3` (almacén) y `3/3` (estrategia de entrega) y sus tres respuestas
- **CUANDO** el hook la corrobora
- **ENTONCES** la autoridad se establece
- **Y** las respuestas de almacén y de estrategia de PR se ignoran y el bloque derivado dice `Artifact store: hybrid` y `Delivery strategy: single-pr`

#### Scenario: Una respuesta heredada `Ask me` o `Auto` no produce una entrega distinta de `single-pr`

- **DADO** un proyecto `monorepo-embedded` y una llamada con el grupo `pace` y el grupo heredado `pr-strategy` respondido `Ask me` (y otra con `Auto`)
- **CUANDO** el hook las corrobora
- **ENTONCES** ambas establecen la autoridad
- **Y** el bloque derivado de ambas dice `Delivery strategy: single-pr`, nunca `ask-on-risk` ni `auto-chain`

#### Scenario: Un cuestionario heredado en multirepo ignora ritmo, almacén y estrategia

- **DADO** un proyecto `multirepo` y una llamada heredada con los tres grupos respondidos, entre ellos el ritmo `Automatic`, el almacén `Engram` y la estrategia `Auto`
- **CUANDO** el hook la corrobora
- **ENTONCES** el despacho se permite
- **Y** el bloque derivado dice `Pace: interactive`, `Artifact store: hybrid` y `Delivery strategy: single-pr`

#### Scenario: Un grupo requerido con el marcador repetido se deniega nombrándolo

- **DADO** un proyecto `monorepo-embedded` y un pre-vuelo en el que el marcador del grupo `pace` aparece en dos preguntas
- **CUANDO** el hook lo evalúa
- **ENTONCES** deniega el despacho
- **Y** la causa nombra el grupo `pace` y que su marcador aparece más de una vez

#### Scenario: Un grupo requerido sin marcador se deniega nombrándolo

- **DADO** un proyecto `monorepo-embedded` y una llamada con solo el marcador heredado `pr-strategy`
- **CUANDO** el hook la evalúa
- **ENTONCES** deniega el despacho
- **Y** la causa nombra el grupo `pace` como el requerido que falta

#### Scenario: La interacción de la preferencia de revisión no se confunde con un grupo

- **DADO** una llamada de la interacción de la preferencia de revisión independiente (RF-PRE-06)
- **CUANDO** el hook busca marcadores de grupo
- **ENTONCES** no encuentra ninguno y la ignora
(Previously: se aceptaban el prefijo `Axiom SDD preflight` y el heredado `Gentle AI SDD preflight`.)

### Requirement: El Hook Valida el Significado del Pre-Vuelo según la Topología, no su Presentación (RF-PRE-09)

El hook de despacho del runtime DEBE leer la topología con el workspace del directorio de trabajo del payload, calcular los grupos requeridos (RF-PRE-07) y exigir exactamente una respuesta válida para cada uno: enlazada por etiqueta de opción y no por posición, dentro del dominio cerrado del grupo y con selección única. DEBE tolerar e ignorar los grupos que la topología no requiere y los heredados (`artifacts` y `pr-strategy`, y por ejemplo un ritmo respondido en `multirepo`), el orden de las preguntas y las diferencias de presentación. Cuando falte o sea inválida la respuesta de un grupo requerido, DEBE denegar el despacho con una causa que nombre el grupo. Mientras haya al menos un grupo requerido se conservan todas las protecciones de autoridad: un agente hijo NO despacha, el texto del modelo NO crea autoridad, el payload queda enlazado a la transcripción, solo una respuesta corroborada con su `tool_result` cuenta y, si hay varias, gana la última válida. Fuera de un proyecto Axiom (sin `axiom.yaml`) el hook NO interviene.
(Previously: el grupo `pr-strategy` era requerido en toda topología; ahora se tolera e ignora como heredado)

#### Scenario: Un grupo heredado o extra se ignora

- **DADO** un proyecto `monorepo-embedded` y una llamada con los grupos `pace` y el heredado `pr-strategy`
- **CUANDO** el hook la corrobora
- **ENTONCES** la autoridad se establece usando solo `pace`
- **Y** la estrategia respondida se ignora

#### Scenario: Falta un grupo requerido y la causa lo nombra

- **DADO** un proyecto `monorepo-embedded` y una llamada de preguntas sin respuesta del grupo `pace`
- **CUANDO** el hook la evalúa
- **ENTONCES** deniega el despacho
- **Y** la causa nombra el grupo `pace`

#### Scenario: El orden de las preguntas y de las opciones no importa

- **DADO** una llamada con las preguntas en orden distinto del canónico y con las opciones de un grupo en otro orden
- **CUANDO** el hook la corrobora
- **ENTONCES** enlaza cada respuesta por etiqueta de opción y establece la autoridad

#### Scenario: Una respuesta fuera del dominio o de selección múltiple se deniega

- **DADO** una respuesta del grupo requerido `pace` con una etiqueta que no pertenece a su dominio, o con más de una opción
- **CUANDO** el hook la evalúa
- **ENTONCES** deniega el despacho nombrando el grupo

#### Scenario: Un agente hijo no despacha

- **DADO** un proyecto con al menos un grupo requerido y un despacho originado en un agente hijo
- **CUANDO** el hook lo evalúa
- **ENTONCES** lo deniega

#### Scenario: El texto del modelo no crea autoridad

- **DADO** un proyecto con al menos un grupo requerido y una transcripción en la que el modelo escribe las respuestas pero no hay `tool_result` de la llamada de preguntas
- **CUANDO** el hook evalúa el despacho
- **ENTONCES** lo deniega

#### Scenario: Un payload sin transcripción enlazada se deniega

- **DADO** un proyecto con al menos un grupo requerido y un payload sin transcripción enlazada
- **CUANDO** el hook evalúa el despacho
- **ENTONCES** lo deniega

#### Scenario: Gana la última respuesta válida

- **DADO** dos respuestas válidas del pre-vuelo en la misma sesión, con ritmos distintos
- **CUANDO** el hook corrobora el despacho
- **ENTONCES** el bloque derivado usa el ritmo de la última

#### Scenario: Fuera de un proyecto Axiom el hook no interviene

- **DADO** un directorio de trabajo sin `axiom.yaml`
- **CUANDO** se despacha una fase SDD
- **ENTONCES** el hook no deniega ni antepone ningún bloque

---

### Requirement: Sin Grupos Requeridos el Cuestionario se Suprime y el Bloque es Enteramente Derivado (RF-PRE-10)

Si la topología no requiere ningún grupo (conjunto vacío, RF-PRE-07), el hook DEBE suprimir el cuestionario: DEBE permitir el despacho y anteponer el bloque enteramente derivado (`Pace` y `Artifact store` derivados por topología y `Delivery strategy` con su valor derivado `single-pr`, sin preguntar, decisión P10), sin exigir interacción de preguntas ni autoridad de transcripción, y el texto del orquestador NO DEBE lanzar la herramienta de preguntas. `multirepo` entra siempre por esta ruta. Una respuesta de grupos heredados que llegue en una transcripción se ignora y no altera el bloque. Con al menos un grupo requerido NO DEBE aplicarse ninguna relajación (RF-PRE-09). Un prompt que ya traiga el bloque sigue sin duplicarse.
(Previously: la ruta sin grupos solo se alcanzaba con una topología de conjunto vacío; `multirepo` exigía el grupo `pr-strategy`)

#### Scenario: Cero grupos requeridos permite el despacho con el bloque derivado

- **DADO** una topología cuyo conjunto de grupos requeridos es vacío y una transcripción sin ninguna llamada de preguntas
- **CUANDO** el hook evalúa el despacho de una fase SDD
- **ENTONCES** lo permite
- **Y** antepone un bloque con `Pace` y `Artifact store: hybrid` derivados y `Delivery strategy: single-pr`

#### Scenario: Multirepo entra siempre por la ruta sin grupos

- **DADO** un proyecto `multirepo` y una transcripción sin ninguna llamada de preguntas
- **CUANDO** el hook evalúa el despacho de una fase SDD
- **ENTONCES** lo permite sin exigir autoridad de transcripción
- **Y** antepone el bloque derivado con `Pace: interactive`

#### Scenario: El orquestador no lanza la herramienta de preguntas con cero grupos

- **DADO** el texto del cuestionario proyectado
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** indica que, si la topología no requiere ningún grupo, no se lanza la herramienta de preguntas

#### Scenario: Con un grupo requerido no hay relajación

- **DADO** una topología con al menos un grupo requerido (`monorepo-embedded`) y una transcripción sin llamada de preguntas
- **CUANDO** el hook evalúa el despacho
- **ENTONCES** lo deniega con la causa del grupo que falta

#### Scenario: El prompt que ya trae el bloque no se duplica

- **DADO** el conjunto vacío y un prompt que ya contiene el bloque derivado
- **CUANDO** el hook evalúa el despacho
- **ENTONCES** no antepone un segundo bloque

---

### Requirement: El Sellado del Kickoff Aplica la Topología al Estilo de Ejecución y a los Roles (RF-PRE-11)

`axiom sdd kickoff seal` DEBE comprobar la topología del workspace resuelto antes de escribir nada, y la comprobación NO DEBE crear ni modificar `kickoff.yaml` cuando rechaza:

- `multirepo`: DEBE rechazar `--execution-style continuous` y `--from-session-pace auto` con un mensaje que nombre la topología `multirepo` y la salida (sellar `checkpointed`). Sin `--execution-style` ni `--from-session-pace`, DEBE derivar `checkpointed` sin error. `--execution-style checkpointed` y `--from-session-pace interactive` se aceptan.
- `monorepo-embedded`: DEBE rechazar cualquier `--role` distinto de `fullstack` con un mensaje que nombre la topología `monorepo-embedded` y la salida (quitar el rol, o declarar `multirepo`). Sin `--role`, DEBE sellar el rol único `fullstack`. La modalidad sigue exigiéndose explícita (RF-PRE-01) y `continuous` con `fullstack` se acepta (RF-PRE-04).

El retro-sellado `seal --infer` queda exento de esta comprobación (RF-KOF-04 de `sdd-lane-kickoff`), y un `kickoff.yaml` ya existente (sellado o archivado) NO DEBE revalidarse ni reescribirse por ella. El orden de evaluación del sellado es: (1) la regla de topología, que gana y cuyo mensaje nombra la topología; (2) la modalidad obligatoria (RF-PRE-01), que solo se exige donde la topología no la deriva; (3) la regla de RF-PRE-04 y RF-PRE-05, que se conserva como red de seguridad. El análisis de los argumentos del sellado es una función pura que no consulta la topología: la comprobación se hace después de resolver el workspace.

#### Scenario: En multirepo `continuous` se rechaza nombrando la topología

- **DADO** un proyecto `multirepo` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style continuous`
- **ENTONCES** se rechaza con un mensaje que nombra `multirepo` y la salida `checkpointed`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: En multirepo `--from-session-pace auto` se rechaza nombrando la topología

- **DADO** un proyecto `multirepo` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --from-session-pace auto`
- **ENTONCES** se rechaza con un mensaje que nombra `multirepo`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: En multirepo sin estilo explícito se deriva `checkpointed`

- **DADO** un proyecto `multirepo` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal` sin `--execution-style` ni `--from-session-pace`
- **ENTONCES** el sellado se completa con `execution_style: checkpointed`

#### Scenario: En multirepo `checkpointed` e `interactive` se aceptan con roles especializados

- **DADO** un proyecto `multirepo`
- **CUANDO** se sella con `--execution-style checkpointed` y los roles `core` y `web`, y otro cambio con `--from-session-pace interactive`
- **ENTONCES** ambos sellados se completan con `execution_style: checkpointed`

#### Scenario: En monorepo un rol especializado se rechaza nombrando la topología

- **DADO** un proyecto `monorepo-embedded` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style checkpointed --role core`
- **ENTONCES** se rechaza con un mensaje que nombra `monorepo-embedded` y el rol `core`
- **Y** no se escribe `kickoff.yaml`

#### Scenario: En monorepo `fullstack` con otro rol se rechaza

- **DADO** un proyecto `monorepo-embedded`
- **CUANDO** se ejecuta el sellado con `--role fullstack --role qa`
- **ENTONCES** se rechaza con el mismo mensaje y no se escribe `kickoff.yaml`

#### Scenario: En monorepo sin `--role` se sella `fullstack`

- **DADO** un proyecto `monorepo-embedded` y un cambio sin `kickoff.yaml`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --execution-style checkpointed` sin `--role`
- **ENTONCES** `kickoff.yaml` contiene el rol único `fullstack` con política `blocking`

#### Scenario: En monorepo `continuous` con `fullstack` se acepta

- **DADO** un proyecto `monorepo-embedded`
- **CUANDO** se ejecuta el sellado `continuous` con `--role fullstack`
- **ENTONCES** el sellado se completa

#### Scenario: El retro-sellado queda exento

- **DADO** un cambio preexistente con artefactos y sin kickoff, con `execution_style` `continuous` inferido y roles `core` y `web`, en un proyecto `monorepo-embedded` o `multirepo`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --infer`
- **ENTONCES** el retro-sellado se completa conservando lo inferido
- **Y** no se aplica la comprobación por topología

#### Scenario: Un kickoff existente que incumple la topología se sigue leyendo

- **DADO** un `kickoff.yaml` existente, sellado o archivado, con roles especializados en un proyecto `monorepo-embedded`
- **CUANDO** se carga y se ejecuta `axiom sdd status`
- **ENTONCES** la carga tiene éxito y el cambio conserva su comportamiento
- **Y** ninguna operación de este cambio lo reescribe

---

### Requirement: La Doctrina del Orquestador Fija el Almacén `hybrid` y Hace que la Topología Decida el Ritmo (RF-PRE-12)

La doctrina de los orquestadores SDD de todos los runtimes (incluidas las reescrituras que hace el instalador para los runtimes de reserva) y el contrato de persistencia compartido DEBEN declarar el almacén de artefactos `hybrid` como fijo: NO DEBEN indicar al orquestador que pregunte el almacén, ni que elija `engram` o `none` según la disponibilidad de Engram. Del mismo modo DEBEN declarar la estrategia de entrega `single-pr` como fija en el pre-vuelo: NO DEBEN indicar al orquestador que pregunte la estrategia de PR. La sección «Execution Mode» NO DEBE decir que por defecto el ritmo es automático: DEBE indicar que lo decide la topología (en `multirepo`, con paradas y reviews por bloque; en `monorepo-embedded`, el ritmo elegido en el pre-vuelo). El texto DEBE ser idéntico en todos los runtimes que lo proyectan. Los artefactos SDD se guardan siempre en OpenSpec y en Engram. Las fases SDD usan el almacén que devuelve `axiom sdd status` (autoridad nativa del binario), y `status` DEBE informar `hybrid` cuando el proyecto no declara `artifact_store` y cuando declara `openspec`, también en un estado bloqueado o archivado; las instrucciones de fase (`--instructions`) DEBEN nombrar ese mismo almacén. Informar `hybrid` NO cambia de dónde lee `status`: en esos dos casos resuelve el cambio desde sus ficheros, y con `openspec` declarado NO DEBE consultar Engram. Un cambio que solo existe en Engram, en un proyecto sin declaración que lo tiene habilitado, se sigue informando como `engram`. Si Engram no está disponible, la fase DEBE conservar los ficheros, declarar pendiente la copia de Engram y continuar.
(Previously: el valor por defecto de `status` sin `artifact_store` declarado era `openspec`, y las fases guardaban solo ficheros)

#### Scenario: La doctrina no pregunta el almacén ni elige `engram` o `none`

- **DADO** la doctrina proyectada a cada runtime y el contrato de persistencia compartido
- **CUANDO** se inspeccionan (pin de texto)
- **ENTONCES** declaran el almacén `hybrid` como fijo
- **Y** no contienen la instrucción de preguntar el almacén ni la de usar `engram` o `none` por defecto

#### Scenario: La doctrina no pregunta la estrategia de PR

- **DADO** la doctrina proyectada a cada runtime
- **CUANDO** se inspecciona (pin de texto)
- **ENTONCES** declara la entrega `single-pr` como fija en el pre-vuelo
- **Y** no contiene la instrucción de preguntar la estrategia de PR ni ofrece `ask-on-risk`, `auto-chain` o `exception-ok` como elección del pre-vuelo

#### Scenario: El ritmo por defecto ya no es automático

- **DADO** la sección «Execution Mode» de cada runtime
- **CUANDO** se inspecciona
- **ENTONCES** no contiene la frase que fija por defecto el ritmo automático
- **Y** dice que el ritmo lo decide la topología

#### Scenario: Todos los runtimes proyectan el mismo texto

- **DADO** los goldens de proyección de la doctrina de todos los runtimes
- **CUANDO** se regeneran y se comparan
- **ENTONCES** el texto de almacén, de entrega y de ritmo es el mismo en todos

#### Scenario: Sin declaración, `status` informa `hybrid` y lee los ficheros

- **DADO** un proyecto sin `artifact_store` declarado en `openspec/config.yaml` y con un cambio activo en `openspec/changes`
- **CUANDO** se ejecuta `axiom sdd status --json --instructions`
- **ENTONCES** el almacén informado es `hybrid`, también en las instrucciones de fase
- **Y** las rutas de los artefactos son las de los ficheros del cambio
- **Y** no se consulta Engram

#### Scenario: `openspec` declarado también se informa como `hybrid`

- **DADO** un proyecto con `artifact_store: openspec`, una carpeta `.engram` y datos del mismo cambio en Engram
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el almacén informado es `hybrid`
- **Y** el cambio se resuelve desde sus ficheros, sin consultar Engram

#### Scenario: Un `none` declarado no se convierte en `hybrid`

- **DADO** un proyecto con `artifact_store: none`
- **CUANDO** se ejecuta `axiom sdd status --json`
- **ENTONCES** el almacén informado no es `hybrid`

---

### Requirement: El Plugin de OpenCode Aplica el Mismo Contrato de Grupos que el Hook (RF-PRE-13)

El plugin de OpenCode que corrobora el pre-vuelo (en sus dos copias) DEBE aplicar el mismo contrato que el hook: DEBE leer la topología del proyecto (`workspace.topology` de `axiom.yaml`, con el mismo tratamiento de RF-PRE-14) y exigir los mismos grupos requeridos; marcadores nominales y numerados heredados, número variable de grupos, enlace de cada respuesta por etiqueta de opción (no por posición, y sin asignar preguntas sin marcador a un grupo), tolerancia de los grupos heredados `artifacts` y `pr-strategy` (aceptados e ignorados) y bloque derivado con las mismas cinco líneas, `Artifact store: hybrid` y `Delivery strategy: single-pr`, sin línea de política de revisión. Con cero grupos requeridos (siempre en `multirepo`) antepone el bloque derivado sin exigir pregunta (RF-PRE-10). La lectura de la topología del plugin DEBE coincidir con la del binario para los mismos `axiom.yaml` (prueba de paridad). Cuando un plugin reciba una nueva revisión, el digest de la revisión que sustituye DEBE quedar registrado para que la actualización reconozca el plugin anterior.
(Previously: el contrato exigía los grupos de la topología con `pr-strategy` requerido y un bloque con la política de revisión; ahora solo `pace` es requerido y el bloque tiene cinco líneas)

#### Scenario: El plugin acepta el marcador nominal y el heredado

- **DADO** una llamada de preguntas con marcadores nominales, y otra con marcadores numerados heredados
- **CUANDO** el plugin las corrobora
- **ENTONCES** ambas establecen el bloque derivado

#### Scenario: El plugin enlaza por etiqueta y no por posición

- **DADO** una llamada con las opciones de un grupo en un orden distinto del canónico
- **CUANDO** el plugin construye el bloque
- **ENTONCES** cada respuesta se asocia a su token por la etiqueta elegida

#### Scenario: El plugin exige los grupos de la topología que lee

- **DADO** un proyecto `multirepo` sin ninguna llamada de preguntas, y otro `monorepo-embedded` con una llamada que solo responde el grupo heredado `pr-strategy`
- **CUANDO** el plugin las corrobora
- **ENTONCES** la de `multirepo` establece el bloque con `Pace: interactive`, `Artifact store: hybrid` y `Delivery strategy: single-pr`
- **Y** la de `monorepo-embedded` se deniega nombrando el grupo `pace`

#### Scenario: El plugin con topología ilegible usa los grupos de monorepo

- **DADO** un `axiom.yaml` cuya topología el plugin no puede leer (valor desconocido o fichero no cargable)
- **CUANDO** corrobora una llamada con solo `pr-strategy`
- **ENTONCES** se deniega nombrando el grupo `pace`, como en `monorepo-embedded`

#### Scenario: La lectura de topología del plugin coincide con la del binario

- **DADO** un conjunto de `axiom.yaml` (estilo de bloque, comillas, comentarios, puntero a otro `axiom.yaml`, valor desconocido y sin fichero)
- **CUANDO** se compara la topología que lee el plugin con la del binario
- **ENTONCES** coinciden en todos los casos

#### Scenario: El plugin ignora los grupos de almacén y de estrategia heredados

- **DADO** una llamada heredada con el grupo de almacén respondido `Engram` y el de estrategia respondido `Auto`
- **CUANDO** el plugin construye el bloque
- **ENTONCES** el bloque dice `Artifact store: hybrid` y `Delivery strategy: single-pr`

#### Scenario: El bloque del plugin no contiene política de revisión

- **DADO** el bloque que construye cada copia del plugin
- **CUANDO** se inspecciona
- **ENTONCES** tiene cinco líneas y no contiene `Review policy` ni ningún número de líneas como umbral

#### Scenario: La revisión anterior del plugin queda registrada

- **DADO** el plugin con una nueva revisión en sus dos copias
- **CUANDO** se ejecutan las pruebas de digests del instalador
- **ENTONCES** el digest de la revisión sustituida figura entre los digests conocidos

---

### Requirement: Topología Efectiva: una Topología No Gobernable se Trata como `monorepo-embedded` y sin `axiom.yaml` no se Aplica Ninguna Regla (RF-PRE-14)

El hook de despacho, el plugin de OpenCode y el sellado del kickoff DEBEN usar la misma topología efectiva, la que resuelve el workspace del proyecto. Dentro de un proyecto Axiom (con `axiom.yaml`), si la topología no está declarada, es desconocida o el `axiom.yaml` no se puede cargar, la topología efectiva es `monorepo-embedded` (el conjunto de preguntas más amplio: se pregunta de más, nunca de menos). Sin `axiom.yaml` NO se aplica ninguna regla de topología: el hook y el plugin no intervienen y el sellado se comporta como antes de este cambio (modalidad obligatoria y regla de RF-PRE-04 y RF-PRE-05). El bloque derivado conserva siempre sus cinco líneas (cabecera, confirmación del padre, `Pace`, `Artifact store` y `Delivery strategy`).
(Previously: el bloque derivado conservaba seis líneas, con la política de revisión)

#### Scenario: Topología desconocida en el hook se trata como monorepo

- **DADO** un `axiom.yaml` con una topología desconocida y una llamada que solo responde el grupo heredado `pr-strategy`
- **CUANDO** el hook la evalúa
- **ENTONCES** deniega el despacho nombrando el grupo `pace`

#### Scenario: Un `axiom.yaml` no cargable en el hook se trata como monorepo

- **DADO** un directorio con `axiom.yaml` que no se puede cargar y una llamada con `pace` respondido
- **CUANDO** el hook la evalúa
- **ENTONCES** establece la autoridad con el grupo `pace`

#### Scenario: Sin `axiom.yaml` el hook y el plugin no intervienen

- **DADO** un directorio sin `axiom.yaml`
- **CUANDO** se despacha una fase SDD
- **ENTONCES** ni el hook ni el plugin deniegan ni anteponen ningún bloque

#### Scenario: El sellado con topología desconocida aplica las reglas de monorepo

- **DADO** un `axiom.yaml` con topología desconocida
- **CUANDO** se ejecuta el sellado con `--role core`
- **ENTONCES** se rechaza con el mensaje de `monorepo-embedded`

#### Scenario: El sellado sin `axiom.yaml` no aplica la regla de topología

- **DADO** un workspace sin `axiom.yaml` y un sellado sin `--execution-style` ni `--from-session-pace`
- **CUANDO** se ejecuta `axiom sdd kickoff seal`
- **ENTONCES** se rechaza por falta de modalidad (RF-PRE-01)

#### Scenario: Sin `axiom.yaml` sigue rigiendo la regla de roster

- **DADO** un workspace sin `axiom.yaml`
- **CUANDO** se ejecuta el sellado `continuous` con los roles `core` y `web`
- **ENTONCES** se rechaza con el mensaje de RF-PRE-04 y no se escribe `kickoff.yaml`

#### Scenario: Con `monorepo-embedded` y `continuous` con rol especializado gana la topología

- **DADO** un proyecto `monorepo-embedded`
- **CUANDO** se ejecuta el sellado `continuous` con `--role core`
- **ENTONCES** el mensaje nombra la topología y no es el de RF-PRE-04

### Requirement: El Pre-Vuelo y su Bloque Derivado no Contienen Ningún Umbral Numérico de Entrega (RF-PRE-15)

El texto del cuestionario de pre-vuelo proyectado a los orquestadores, el bloque derivado que el hook y el plugin de OpenCode (en sus dos copias) anteponen al prompt de cada fase y los comandos `sdd-*` de OpenCode que describen el contenido exigido del pre-vuelo NO DEBEN contener ningún número de líneas como umbral, presupuesto o política de revisión de la entrega, ni la expresión «chained PR strategy and review budget». La entrega del pre-vuelo es siempre `single-pr`: `chained` solo se activa cuando la persona lo pide durante la sesión, fuera del pre-vuelo, y no altera la línea `Delivery strategy` del bloque (la precedencia de un `delivery_strategy: chained` reenviado por el orquestador se fija en `sdd-orchestrator-assets`). Quedan fuera de este requisito, por no ser umbrales de entrega, los literales de migración de prompts antiguos de OpenCode de `internal/components/sdd/inject.go`, el umbral de barrido de los agentes `jd-judge-a` y `jd-judge-b` de judgment-day.
(Previously: la lista de exclusiones citaba también las lentes `review-*` de RDD y el umbral de riesgo del paquete de revisión de RDD; RDD se retira (C-01-e, P20).)

#### Scenario: El texto y el bloque del pre-vuelo no contienen un umbral de entrega

- **DADO** el texto del cuestionario proyectado, el bloque derivado del hook y el de cada copia del plugin
- **CUANDO** se inspeccionan (pin de texto)
- **ENTONCES** ninguno contiene `400` como umbral de líneas ni la expresión `Review policy`
- **Y** el bloque contiene `Delivery strategy: single-pr`

#### Scenario: Los comandos de OpenCode no exigen presupuesto de revisión en el pre-vuelo

- **DADO** los nueve comandos `sdd-*` de OpenCode
- **CUANDO** se inspecciona el contenido exigido del pre-vuelo
- **ENTONCES** piden modo de ejecución y almacén de artefactos
- **Y** no exigen estrategia de PR encadenada ni presupuesto de revisión

#### Scenario: Un valor heredado de entrega en un bloque no se acepta como bloque derivado

- **DADO** un prompt que ya trae un bloque con `Delivery strategy: ask-on-risk`
- **CUANDO** el hook evalúa el despacho
- **ENTONCES** no lo trata como un bloque derivado válido ya presente
- **Y** antepone el bloque derivado vigente con `Delivery strategy: single-pr`
### Requirement: La Pregunta del HTML Explicativo es una Interacción Propia de Marcador `Axiom SDD kickoff explainer:`, Una Vez por Cambio y Solo con `ask` (RF-PRE-16)

Cuando el valor de proyecto `sdd.explainer_html` es `ask` (RF-KOF y su proyección en el status, capacidad `sdd-lane-kickoff`), el orquestador DEBE formular una única pregunta de selección única, con las opciones `yes` y `no` (etiquetas y descripciones traducidas al idioma de la conversación; los tokens canónicos no se traducen), una sola vez al iniciar el cambio: después de `axiom branch ensure` y antes de `axiom sdd kickoff seal`. La respuesta DEBE pasarse al sellado con `--explainer-html` y quedar en `kickoff.yaml`.

La pregunta DEBE ser una interacción propia, nunca un grupo del pre-vuelo: su marcador DEBE ser `Axiom SDD kickoff explainer:`, distinto del prefijo `Axiom SDD preflight ` de los grupos y distinto de los marcadores de la preferencia de revisión (RF-PRE-06). Por lo tanto el hook de validación del pre-vuelo y el plugin de OpenCode (RF-PRE-13) DEBEN ignorarla: ni la cuentan como grupo ni la rechazan, y no altera el número ni el significado de los grupos exigidos por topología (RF-PRE-07, RF-PRE-09, RF-PRE-10).

La pregunta NO DEBE formularse: con `always` o `never` (se sella `yes` o `no` sin preguntar); en el carril ODD ni en ninguna conversación que no esté iniciando un cambio SDD; ni de nuevo para un cambio ya sellado, con o sin el campo, ni al reanudarlo. Es independiente de la topología y del estilo de ejecución.

#### Scenario: Con `ask` se pregunta una sola vez al iniciar el cambio

- **DADO** un proyecto con `sdd.explainer_html: ask` y un cambio SDD recién nombrado, con `axiom branch ensure` ya ejecutado
- **CUANDO** el orquestador prepara el sellado
- **ENTONCES** formula una única pregunta con marcador `Axiom SDD kickoff explainer:` y opciones `yes` y `no`
- **Y** la formula antes de `axiom sdd kickoff seal`
- **Y** tras la respuesta `seal` se ejecuta con `--explainer-html` y `kickoff.yaml` contiene el valor elegido

#### Scenario: Con `always` o `never` no se pregunta

- **DADO** un proyecto con `sdd.explainer_html: always` o `never`
- **CUANDO** se inicia un cambio SDD
- **ENTONCES** no se formula la pregunta
- **Y** el sellado resuelve `yes` o `no` respectivamente

#### Scenario: En ODD nunca aparece

- **DADO** trabajo tramitado por el carril ODD, con cualquier valor de `sdd.explainer_html`
- **CUANDO** se ejecuta el protocolo ODD completo
- **ENTONCES** no se formula la pregunta
- **Y** no se escribe ningún `kickoff.yaml`

#### Scenario: Un cambio ya sellado no se vuelve a preguntar

- **DADO** un cambio ya sellado, con `explainer_html` o sin él, en un proyecto con `ask`
- **CUANDO** el orquestador reanuda el cambio
- **ENTONCES** no se formula la pregunta
- **Y** el valor sellado no cambia

#### Scenario: El hook del pre-vuelo ignora la pregunta

- **DADO** una invocación de la herramienta de preguntas con un único elemento cuyo texto de pregunta empieza por `Axiom SDD kickoff explainer:`
- **CUANDO** el hook de validación del pre-vuelo la evalúa
- **ENTONCES** la ignora sin denegarla ni contarla como grupo
- **Y** el resultado es el mismo que para la pregunta de preferencia de revisión (RF-PRE-06)

#### Scenario: El plugin de OpenCode también la ignora

- **DADO** la misma pregunta en el plugin de OpenCode
- **CUANDO** el plugin evalúa la invocación
- **ENTONCES** la ignora sin tratarla como grupo del pre-vuelo

#### Scenario: No cambia los grupos del pre-vuelo

- **DADO** cualquier topología con o sin pregunta del HTML explicativo
- **CUANDO** se validan los grupos del pre-vuelo
- **ENTONCES** los grupos exigidos y su validación son idénticos a los de antes de este cambio
- **Y** la pregunta del HTML explicativo nunca se presenta como cuarto grupo
### Requirement: Rol Reservado `spec-only` para Cambios sin Código en `multirepo` (RF-PRE-17)

`axiom sdd kickoff seal --role spec-only` DEBE sellar un cambio que solo modifica la spec (por ejemplo, una adopción de spec por áreas) sin rol de código. `spec-only` es una identidad reservada, válida sin declararla en `axiom.yaml`, y DEBE ser el único rol del roster: combinarla con cualquier otro rol, `fullstack` incluido, DEBE rechazarse sin escribir nada. Solo se admite en la topología `multirepo`; en `monorepo-embedded` el sellado DEBE seguir admitiendo solo `fullstack` (RF-PRE-11). El rol no toca ningún repositorio de código: el plan de ramas y la instantánea de política git del kickoff DEBEN contener solo el repositorio de specs, sin ramas de código y sin aviso de rol sin repositorios. Como `fullstack`, su plan es `tasks.md` y su informe `verify-report.md`, y su compuerta es `role-apply:spec-only`.

#### Scenario: Un cambio de adopción en multirepo no planifica ramas de código

- **DADO** un workspace `multirepo` con tres repositorios de código declarados por roles
- **CUANDO** se sella el cambio con `axiom sdd kickoff seal --role spec-only`
- **ENTONCES** el kickoff lleva el rol único `spec-only` con `tasks.md` y `verify-report.md`
- **Y** ni el plan de `axiom branch ensure` ni la instantánea del kickoff incluyen repositorios de código

#### Scenario: `spec-only` combinado o fuera de multirepo se rechaza

- **DADO** un workspace `multirepo`, o uno `monorepo-embedded`
- **CUANDO** se sella con `--role spec-only --role backend`, o con `--role spec-only` en `monorepo-embedded`
- **ENTONCES** el sellado falla con un mensaje que nombra la regla y no escribe `kickoff.yaml`

### Requirement: `sdd-init` No Cambia un `config.yaml` Existente sin la Aprobación de la Persona (RF-PRE-18)

Cuando `openspec/config.yaml` ya existe y su contenido cambiaría, la fase `sdd-init` NO DEBE escribir ninguna copia: DEBE devolver `blocked` con cada clave afectada, su valor actual y el propuesto. El orquestador DEBE presentar ese cambio completo a la persona y esperar su respuesta, también con ritmo automático, y relanzar `sdd-init` citándola. El encargo del orquestador, el ritmo de la sesión y una aprobación anterior NO DEBEN valer como aprobación. Si la persona lo rechaza, `sdd-init` DEBE dejar el fichero como está y escribir lo demás. Crear un `config.yaml` que no existe no requiere aprobación. Esta regla DEBE estar en la guarda de inicio de todos los runtimes, en los comandos `sdd-init` y en la skill.

#### Scenario: Un dato desactualizado se propone, no se escribe
- **DADO** un `openspec/config.yaml` cuyo comando de pruebas no coincide con el repositorio
- **CUANDO** la persona lanza `/sdd-init`
- **ENTONCES** la persona recibe la clave, el valor actual y el propuesto, con la pregunta
- **Y** ni el fichero ni Engram cambian hasta que responde

#### Scenario: La persona rechaza el cambio
- **DADO** un cambio propuesto por `sdd-init`
- **CUANDO** la persona responde que no
- **ENTONCES** `openspec/config.yaml` queda igual
- **Y** se escriben las demás copias que falten

### Requirement: Inicialización y TDD se Resuelven con las Dos Copias (RF-PRE-19)

Con el almacén `hybrid`, `sdd-init` DEBE guardar las capacidades de prueba en Engram y en la sección `testing:` de `openspec/config.yaml`; si falta una de las dos, DEBE tratarla como escritura pendiente aunque la otra esté completa. La guarda de inicio DEBE aplicarse antes de lanzar una fase, también cuando la persona escribe el comando de esa fase, y los límites de ficheros de un comando de fase NO DEBEN impedir la recuperación con `sdd-init`. El orquestador DEBE resolver `strict_tdd` y el comando de pruebas leyendo primero `openspec/config.yaml` con `openspec` e `hybrid`, y Engram con `engram` o para lo que el fichero no declare. Una búsqueda fallida en Engram NO DEBE desactivar el TDD que declara el fichero.

#### Scenario: Falta `config.yaml` y la persona escribe `/sdd-explore`
- **DADO** un proyecto con las observaciones de `sdd-init` en Engram y sin `openspec/config.yaml`
- **CUANDO** la persona escribe `/sdd-explore <cambio>`
- **ENTONCES** el orquestador lanza `sdd-init`, que crea el fichero
- **Y** después lanza la exploración

#### Scenario: Engram no responde y el fichero declara TDD estricto
- **DADO** un `openspec/config.yaml` con `strict_tdd: true` y Engram no disponible
- **CUANDO** el orquestador lanza `sdd-apply`
- **ENTONCES** reenvía el modo TDD estricto con el comando de pruebas del fichero

#### Scenario: Falta la sección `testing:`
- **DADO** un `openspec/config.yaml` sin `testing:` y Engram con las capacidades de prueba
- **CUANDO** se ejecuta `sdd-init`
- **ENTONCES** propone añadir la sección y no informa de que no hay nada que cambiar

### Requirement: El Progreso de `sdd-apply` se Guarda y se Busca en las Dos Copias (RF-PRE-20)

Con el almacén `hybrid`, `sdd-apply` DEBE guardar el progreso acumulado en la observación `sdd/<cambio>/apply-progress` de Engram y en `openspec/changes/<cambio>/apply-progress.md`, lo lance el comando de la fase o el orquestador; con `openspec`, solo en el fichero; con `engram`, solo en la observación; con `none`, en ninguno. DEBE haber un único `apply-progress` por cambio, también con varios roles. Tras guardar, DEBE releer cada copia. Si una falla, DEBE conservar la otra, declarar la que falta como copia pendiente y terminar la fase con normalidad.

El progreso anterior DEBE buscarse en el almacén informado: el fichero de `artifactPaths.applyProgress` con `openspec` e `hybrid`, y la observación con `engram` e `hybrid`. En `hybrid`, si falta una copia vale la que exista, y la otra DEBE completarse al guardar; si difieren, DEBEN conservarse las tareas completadas y las evidencias de ambas. Una búsqueda vacía o fallida en Engram NO DEBE tratarse como ausencia de progreso cuando el fichero existe. Lo guardado DEBE incluir siempre el progreso de las tandas anteriores. Esta regla DEBE estar en la skill, los agentes y los comandos `sdd-apply`, y en los orquestadores de todos los runtimes.

#### Scenario: Un ciclo lanzado por el orquestador deja las dos copias
- **DADO** un cambio con el almacén `hybrid` iniciado con `/sdd-new`
- **CUANDO** el orquestador lanza `sdd-apply` y la fase termina
- **ENTONCES** existen `openspec/changes/<cambio>/apply-progress.md` y la observación `sdd/<cambio>/apply-progress`
- **Y** `axiom sdd status` informa de `applyProgress: done`

#### Scenario: Una segunda tanda sin Engram retoma el fichero
- **DADO** un cambio `hybrid` con `apply-progress.md` y Engram no disponible
- **CUANDO** se lanza otra tanda de `sdd-apply`
- **ENTONCES** la fase lee el fichero, omite las tareas completadas y guarda en él el progreso de las dos tandas
- **Y** declara la copia de Engram como pendiente sin detenerse

#### Scenario: Solo existe la copia de Engram
- **DADO** un cambio `hybrid` con la observación de progreso y sin `apply-progress.md`
- **CUANDO** se lanza otra tanda de `sdd-apply`
- **ENTONCES** la fase parte de la observación
- **Y** al guardar crea el fichero con el progreso acumulado

#### Scenario: Un almacén de una sola copia no escribe en el otro
- **DADO** un cambio cuyo almacén informado es `openspec`
- **CUANDO** `sdd-apply` guarda el progreso
- **ENTONCES** escribe `apply-progress.md` y no llama a Engram

### Requirement: La Comprobación entre Fases Exige Todas las Copias del Almacén (RF-PRE-21)

Cuando termina una fase que guarda un artefacto en el cambio, y antes de mostrar su resultado o lanzar la siguiente, el orquestador SDD DEBE comprobar que existe cada copia que guarda el almacén que informa `axiom sdd status` y que es la de esa ejecución: el fichero con `openspec` e `hybrid`, y la observación con `engram` e `hybrid`. Con `hybrid`, una sola copia NO DEBE bastar. La comprobación DEBE hacerse en los dos ritmos, automático e interactivo, y NO DEBE exigir cargar los dos cuerpos para compararlos.

Si Engram no está disponible o la fase declaró su copia como pendiente, el orquestador DEBE nombrar la copia pendiente y seguir; eso por sí solo NO DEBE contar como un fallo de la fase, aunque esta termine en `partial` solo por ese motivo. Si falta una copia que la fase no declaró, DEBE relanzar la fase una sola vez para completarla desde la que existe, sin rehacer el trabajo. Si después sigue faltando el fichero, DEBE detenerse e informar; si solo falta la de Engram, DEBE declararla pendiente y seguir. Si no existe ninguna copia, la fase DEBE tratarse como fallida. Las referencias de los artefactos que recibe cada fase DEBEN salir del almacén y las rutas que informa el estado, nunca solo de Engram. Esta regla DEBE estar en los orquestadores de todos los runtimes.

#### Scenario: Una fase deja una sola copia sin avisar
- **DADO** un cambio `hybrid` cuya fase terminó con éxito y guardó el artefacto solo en Engram
- **CUANDO** el orquestador la comprueba, en cualquiera de los dos ritmos
- **ENTONCES** relanza la fase una vez para escribir el fichero desde la observación, sin rehacer el trabajo
- **Y** no lanza la fase siguiente mientras falte el fichero

#### Scenario: Engram no está disponible
- **DADO** un cambio `hybrid` y una fase que guardó el fichero y declaró pendiente la copia de Engram
- **CUANDO** el orquestador la comprueba
- **ENTONCES** nombra la copia pendiente y sigue
- **Y** no repite la fase ni la da por fallida

#### Scenario: Un proyecto multirepo, siempre interactivo
- **DADO** un proyecto `multirepo`
- **CUANDO** termina una fase
- **ENTONCES** el orquestador comprueba las dos copias antes de mostrar el resultado y preguntar si se continúa

