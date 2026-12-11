# Especificación Viva: Motor de Documentación Viva y Adopción Orgánica en Archive (INC-07)

## Propósito

Definir de forma ejecutable, determinista y verificable los requerimientos funcionales, no funcionales y escenarios BDD para transformar la fase de cierre (`Archive`) en un mantenedor continuo de especificaciones vivas y en un motor de adopción orgánica (*Zero-Doc Cold Start*) en Axiom: indexador canónico de especificaciones vivas (`openspec/specs/`), catálogo de solo lectura que se consulta con `axiom archive list` y en el panel, sin ningún índice versionado, sintetizador orgánico para proyectos legados, subcomandos CLI `axiom archive` y la extensión visual del Dashboard Web local (`axiom ui`).

---

## 1. Capacidad: `livingdoc-spec-indexer`

El paquete `internal/livingdoc` provee capacidades de inspección, parseo y catalogación continua de todas las especificaciones vivas consolidadas en el workspace (`openspec/specs/`).

### Requirement: Escaneo y Extracción de Especificaciones Vivas (RF-LDO-01)

El indexador DEBE recorrer recursivamente el directorio `<planning home>/specs/` (`openspec/specs/`; el planning home lo resuelve el primitivo de la capacidad `planning-home-resolution`, RF-PLH-01 y RF-PLH-10), localizando todos los archivos `spec.md`. Para cada archivo DEBE extraer:
- Identificador de dominio (nombre de la subcarpeta).
- Título principal de la especificación (encabezado `# `).
- Propósito o descripción introductoria.
- Lista completa de requerimientos canónicos (`### Requirement: ...`).
- Lista de escenarios BDD vinculados (`#### Scenario: ...`).

Cuando en un proyecto `monorepo-embedded` con `specs_repository` distinto de `""`, `.` y `openspec` existe `<raíz>/<specs_repository>/specs` y difiere de `<planning home>/specs`, el indexador DEBE leer solo `<planning home>/specs` y emitir un aviso que nombre ambas rutas.
(Previously: además, con una baseline del proyecto declarada, el indexador no indexaba sus documentos e informaba de que era externa; la baseline ajena se retira)

#### Scenario: Indexación exitosa de especificaciones vivas existentes
- **DADO** un directorio `openspec/specs/` con especificaciones vivas (`workspace-topology`, `structured-handoffs`, `multi-role-fan-out`, etc.)
- **CUANDO** el indexador procesa el repositorio de especificaciones
- **ENTONCES** genera una estructura `LivingCatalog` con una entrada `LivingSpecEntry` por cada dominio
- **Y** cada entrada reporta su recuento exacto de requerimientos y escenarios BDD

#### Scenario: Directorio de especificaciones vacío o inexistente
- **DADO** un proyecto que parte de cero sin la carpeta `openspec/specs/`
- **CUANDO** se invoca el indexador
- **ENTONCES** retorna un catálogo vacío con 0 especificaciones sin generar errores fatales

#### Scenario: Raíz resuelta en el workspace canónico
- **DADO** el workspace canónico con `<maestra>/repo-specs/openspec/specs/workspace-topology/spec.md`
- **CUANDO** el indexador procesa el workspace desde `<maestra>`
- **ENTONCES** el catálogo incluye el dominio `workspace-topology` leído desde el planning home resuelto

#### Scenario: Ubicación antigua divergente emite un aviso
- **DADO** un proyecto `monorepo-embedded` con `specs_repository: specs`, un `specs/specs/antiguo/spec.md` y un `openspec/specs/vigente/spec.md`
- **CUANDO** el indexador procesa el proyecto
- **ENTONCES** el catálogo incluye `vigente` y no incluye `antiguo`
- **Y** se emite un aviso que nombra `specs/specs` y `openspec/specs`

---

### Requirement: Detección de Inconsistencias o Requerimientos Huérfanos (RF-LDO-03)

Al indexar, el motor DEBE advertir si alguna especificación carece de título, contiene requerimientos sin escenarios BDD asociados o tiene identificadores de requerimiento duplicados.
(Previously: la advertencia se añadía al informe de sincronización del índice (`SyncReport`), que se retira con `openspec/INDEX.md`; ahora viaja en los avisos del catálogo)

#### Scenario: Advertencia ante requerimiento sin escenarios
- **DADO** un archivo `spec.md` con un encabezado `### Requirement: ...` que no contiene ningún `#### Scenario:`
- **CUANDO** se ejecuta la indexación
- **ENTONCES** el catálogo registra el requerimiento pero añade una advertencia en sus avisos (`warnings`)

## 2. Capacidad: `livingdoc-organic-coldstart`

El motor de adopción orgánica permite introducir SDD en proyectos existentes sin documentación previa (*Zero-Doc Cold Start*).

### Requirement: Síntesis de Especificación Viva a partir de un Cambio Archivado (RF-LDO-04)

Cuando un incremento concluye en un proyecto donde el dominio correspondiente aún no cuenta con especificación viva en `<planning home>/specs/<dominio>/` (`openspec/specs/<dominio>/`), el sintetizador DEBE tomar los artefactos del incremento (`spec.md`, `proposal.md`, `verify-report.md`) y generar de forma determinista la especificación viva inicial en `<planning home>/specs/<dominio>/spec.md`.
(Previously: con una baseline del proyecto declarada, el sintetizador rechazaba la operación; la baseline ajena se retira)

#### Scenario: Adopción orgánica de un nuevo dominio
- **DADO** un cambio archivado o en fase de cierre para el dominio `billing-service`
- **Y** que no existe previamente `openspec/specs/billing-service/spec.md`
- **CUANDO** se invoca la operación de *Cold Start*
- **ENTONCES** se crea la carpeta `openspec/specs/billing-service/`
- **Y** se genera el archivo `spec.md` inicial con los requerimientos y contratos validados en el cambio

---

### Requirement: Preservación de Especificaciones Existentes (RF-LDO-05)

El sintetizador de adopción orgánica NO DEBE sobreescribir una especificación viva previamente consolidada si ya existe en `openspec/specs/<dominio>/spec.md`, devolviendo un error controlado salvo que se solicite explícitamente su actualización.

#### Scenario: Protección contra sobreescritura de specs vivas existentes
- **DADO** una especificación viva que ya existe en `openspec/specs/workspace-topology/spec.md`
- **CUANDO** se intenta ejecutar *Cold Start* apuntando a dicho dominio
- **ENTONCES** la operación es rechazada con un mensaje de protección de especificación existente

---

## 3. Capacidad: `axiom-cli-archive`

La CLI de Axiom en `cmd/axiom/main.go` expone el grupo de comandos `axiom archive`.

### Requirement: Comando `axiom archive list` (RF-LDO-07)

El comando `axiom archive list [--path <dir>]` DEBE presentar una tabla formateada con las especificaciones vivas activas, sus títulos, cantidad de requerimientos y escenarios BDD. Cuando alguna capacidad lista documentos tipados (RF-LDO-12), la tabla DEBE añadir la columna DOCUMENTOS con los tipos de cada capacidad (un guion si no tiene ninguno); sin documentos tipados la tabla es la de siempre. Los avisos del catálogo DEBEN imprimirse antes de la tabla.
(Previously: la tabla no mostraba los documentos tipados y una capacidad solo tipada aparecía con cero requisitos y escenarios sin más)

#### Scenario: Listado de especificaciones en consola
- **DADO** un workspace con especificaciones vivas
- **CUANDO** el usuario ejecuta `axiom archive list`
- **ENTONCES** se imprime una tabla con las columnas DOMINIO, REQUISITOS, ESCENARIOS y TÍTULO

#### Scenario: El listado muestra los documentos tipados
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md`
- **CUANDO** el usuario ejecuta `axiom archive list`
- **ENTONCES** la tabla tiene la columna DOCUMENTOS
- **Y** la fila de `datos` lista `glosario`

---

### Requirement: Comando `axiom archive show` (RF-LDO-08)

El comando `axiom archive show <dominio> [--path <dir>]` DEBE mostrar en consola el detalle completo de la especificación viva para el dominio solicitado, incluyendo su propósito, lista de requerimientos y escenarios. Tras el contenido de `spec.md` DEBE mostrar cada documento tipado de la capacidad (RF-LDO-12) con su título, su ruta, su número de entradas y su Markdown íntegro; una capacidad que solo tiene documentos tipados (RF-LDO-13) muestra solo sus documentos. Los avisos del detalle (RF-LDO-14) DEBEN imprimirse antes de la cabecera.
(Previously: `show` imprimía solo `spec.md`, y el de una capacidad solo tipada salía con el cuerpo vacío)

#### Scenario: Consulta de una especificación viva por dominio
- **DADO** una especificación viva existente para `workspace-topology`
- **CUANDO** el usuario ejecuta `axiom archive show workspace-topology`
- **ENTONCES** la CLI imprime el detalle estructurado de la especificación y sus requerimientos

#### Scenario: Consulta de una capacidad que solo tiene documentos tipados
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md` (entradas `### Cliente` y `### Pedido`)
- **CUANDO** el usuario ejecuta `axiom archive show datos`
- **ENTONCES** la CLI imprime el título del documento `glosario`, su ruta y sus dos entradas
- **Y** el Markdown íntegro de `glosario.md`

---

### Requirement: Comando `axiom archive coldstart` (RF-LDO-09)

El comando `axiom archive coldstart --change <nombre> [--domain <dominio>] [--path <dir>]` DEBE promover un cambio verificado a especificación viva cuando no existía previamente, en el planning home resuelto. NO DEBE crear ni modificar `openspec/INDEX.md`.
(Previously: tras consolidar la especificación viva, el comando sincronizaba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Ejecución de coldstart para un cambio nuevo
- **DADO** un cambio completado con sus artefactos `spec.md` y `verify-report.md`
- **CUANDO** el usuario ejecuta `axiom archive coldstart --change 2026-09-14-inc-01-axiom-identity-workspace-topology`
- **ENTONCES** se consolida la especificación viva en `openspec/specs/`
- **Y** no se crea `openspec/INDEX.md`

## 4. Capacidad: `axiom-dashboard-living-specs`

El Dashboard Web local (`internal/dashboard/`) expone la documentación viva a través de su API REST JSON y la renderiza en una nueva vista de la interfaz SPA.

### Requirement: Endpoints REST para Especificaciones Vivas (RF-LDO-10)

El servidor web DEBE exponer las siguientes rutas REST:
- `GET /api/archive/specs`: Retorna el catálogo completo `LivingCatalog` serializado en JSON. Con `sdd.spec_documents` declarada, cada capacidad añade, de forma aditiva, la lista `documents` de sus documentos tipados activados (tipo, título del tipo, ruta y entradas por título), y el catálogo incluye las capacidades que solo tienen documentos tipados.
- `GET /api/archive/specs/{domain}`: Retorna el contenido estructurado y texto Markdown de la spec viva del dominio solicitado, conservando `entry` y `content`, y añade el Markdown de cada documento tipado activado de la capacidad. Una capacidad sin `spec.md` pero con documentos tipados activados responde 200.
- `GET /api/archive/adoption`: Retorna el avance de la adopción del legado, de solo lectura (ver «Avance de la adopción de solo lectura (RF-LDO-15)»).

El servidor NO DEBE exponer ninguna ruta que genere o sincronice `openspec/INDEX.md`.

El detalle DEBE aceptar el nombre de capacidad como un único componente de ruta y NO DEBE leer ningún documento tipado cuyo tipo no pertenezca a la lista cerrada de RF-SPD-01.

(Previously: el servidor exponía solo `GET /api/archive/specs` y `GET /api/archive/specs/{domain}`, ambos limitados a `spec.md`; antes aún exponía también `POST /api/archive/sync`, que re-indexaba y sincronizaba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Petición HTTP a `/api/archive/specs`
- **DADO** el servidor del Dashboard Web en ejecución
- **CUANDO** se efectúa una petición `GET` a `/api/archive/specs`
- **ENTONCES** responde con código HTTP 200 y cabecera `Content-Type: application/json`
- **Y** el cuerpo contiene la lista de especificaciones vivas con sus requerimientos

#### Scenario: La ruta de sincronización ya no existe
- **DADO** el servidor del Dashboard Web en ejecución
- **CUANDO** se efectúa una petición `POST` a `/api/archive/sync`
- **ENTONCES** no responde con código HTTP 200
- **Y** no se crea `openspec/INDEX.md`

#### Scenario: Detalle con documentos tipados
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs/proyecto`
- **ENTONCES** responde HTTP 200 y conserva `entry` y `content` de `spec.md`
- **Y** incluye el Markdown íntegro de `glosario.md` con su tipo y su ruta

#### Scenario: Nombre de capacidad con más de un componente
- **DADO** el servidor en ejecución
- **CUANDO** se efectúa `GET /api/archive/specs/a/b` o con un componente `..`
- **ENTONCES** no responde con código HTTP 200
- **Y** no se lee ningún fichero fuera de `openspec/specs/`

#### Scenario: Ruta de avance responde por GET
- **DADO** el servidor del Dashboard Web en ejecución
- **CUANDO** se efectúa una petición `GET` a `/api/archive/adoption`
- **ENTONCES** responde con código HTTP 200 y cabecera `Content-Type: application/json`

### Requirement: Interfaz Web SPA con Explorador de Documentación Viva (RF-LDO-11)

La interfaz SPA embebida (`assets/index.html`, `app.js`, `style.css`) DEBE incluir una nueva pestaña de navegación **"Especificaciones Vivas"** que permita:
1. Visualizar tarjetas de resumen con el total de especificaciones vivas, requerimientos y escenarios BDD consolidados en el sistema.
2. Navegar interactivamente por los dominios de especificación y leer su contenido formateado con visor de requerimientos y escenarios, y, con `sdd.spec_documents` declarada, los documentos tipados de la capacidad con sus entradas.
3. Abrir un panel plegable de avance de la adopción, de solo lectura (ver RF-LDO-15, RF-LDO-16 y RF-LDO-17).

(Previously: la pestaña ofrecía además un botón de acción rápida para re-sincronizar el catálogo (`↻ Sincronizar Catálogo`), que regeneraba `openspec/INDEX.md`; Axiom deja de generar ese índice. El visor listaba solo requerimientos y escenarios, sin documentos tipados ni panel de avance)

#### Scenario: Exploración de especificaciones vivas en el navegador
- **DADO** el usuario con el Dashboard abierto en la pestaña "Especificaciones Vivas"
- **CUANDO** selecciona una especificación de la lista
- **ENTONCES** se carga el detalle del dominio con su propósito, requerimientos y escenarios BDD
- **Y** la pestaña no ofrece ningún botón para sincronizar un índice

#### Scenario: El visor lista los documentos tipados y sus entradas
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `glosario.md` con las entradas `Cliente` y `Pedido`
- **CUANDO** el usuario selecciona `proyecto`
- **ENTONCES** el visor muestra, además de requerimientos y escenarios, el documento `glosario` con las entradas `Cliente` y `Pedido`
- **Y** puede ver el Markdown del documento

#### Scenario: Capacidad con solo documentos tipados en el visor
- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md`
- **CUANDO** el usuario la selecciona en la lista
- **ENTONCES** el visor muestra el documento `glosario` y sus entradas
- **Y** no muestra ningún error de capacidad no encontrada

#### Scenario: Sin la clave el visor no muestra documentos tipados
- **DADO** un proyecto sin `sdd.spec_documents`
- **CUANDO** el usuario selecciona una capacidad
- **ENTONCES** el visor es idéntico al previo a este cambio y no muestra ninguna sección de documentos tipados

#### Scenario: Panel de avance plegado por defecto
- **DADO** el usuario en la pestaña "Especificaciones Vivas"
- **CUANDO** se carga la pestaña
- **ENTONCES** el panel de avance de la adopción aparece plegado
- **Y** no ha solicitado el avance al servidor
### Requirement: Activación de los documentos tipados en el panel (RF-LDO-12)

El catálogo y el detalle de las especificaciones vivas DEBEN regirse por la clave `sdd.spec_documents` de `axiom.yaml`:

- Sin la clave, el catálogo y el detalle DEBEN ser idénticos a los previos a este cambio: el servidor NO DEBE leer ningún `<tipo>.md` ni emitir ningún aviso nuevo.
- Con la clave, el servidor DEBE listar solo los documentos de los tipos activados, tomados de la lista cerrada de tipos de RF-SPD-01.
- Cada documento listado en el catálogo DEBE llevar su tipo, el título del tipo, su ruta relativa a la carpeta maestra del workspace (en un multirepo empieza por el repositorio de specs) y sus entradas por título (los encabezados `### ` del documento), sin el cuerpo de las entradas.
(Previously: la ruta era relativa al padre del planning home, que en un multirepo es el repositorio de specs y no la carpeta maestra)

#### Scenario: Sin la clave el catálogo no cambia

- **DADO** un proyecto sin `sdd.spec_documents` en `axiom.yaml`, con la capacidad `proyecto` que contiene `spec.md` y un `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la respuesta es idéntica a la que produce el catálogo sin documentos tipados
- **Y** no incluye `glosario.md` entre los documentos de la capacidad
- **Y** `warnings` no contiene ningún aviso nuevo

#### Scenario: Sin la clave el detalle no cambia

- **DADO** el mismo proyecto sin `sdd.spec_documents`
- **CUANDO** se efectúa `GET /api/archive/specs/proyecto`
- **ENTONCES** la respuesta conserva `entry` y `content` y no incluye ningún documento tipado

#### Scenario: Con la clave se listan los tipos activados con sus entradas

- **DADO** `sdd.spec_documents: [glosario, flujos]` y la capacidad `proyecto` con `spec.md`, `glosario.md` (entradas `### Cliente` y `### Pedido`) y `flujos.md` (entrada `### Alta`)
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la capacidad `proyecto` lista dos documentos: `glosario` con las entradas `Cliente` y `Pedido`, y `flujos` con la entrada `Alta`
- **Y** cada documento lleva su tipo, el título del tipo y su ruta
- **Y** ninguna entrada incluye el cuerpo

#### Scenario: Un tipo activado cuyo fichero no existe no se lista

- **DADO** `sdd.spec_documents: [glosario, flujos]` y la capacidad `proyecto` con solo `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la capacidad lista únicamente el documento `glosario`
- **Y** no se emite ningún aviso por la ausencia de `flujos.md`

#### Scenario: Un documento sin entradas se lista vacío

- **DADO** `sdd.spec_documents: [glosario]` y un `glosario.md` sin ningún encabezado `### `
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** el documento `glosario` se lista con una lista de entradas vacía

#### Scenario: En un multirepo la ruta parte de la carpeta maestra

- **DADO** un multirepo con el repositorio de specs `repo-specs`, `sdd.spec_documents: [glosario]` y la capacidad `datos` con `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** la ruta del documento es `repo-specs/openspec/specs/datos/glosario.md`

---

### Requirement: Capacidades que solo tienen documentos tipados (RF-LDO-13)

Con `sdd.spec_documents` declarada, una capacidad que no tiene `spec.md` pero sí al menos un documento tipado de un tipo activado DEBE aparecer en el catálogo, sin requisitos ni escenarios, y su detalle NO DEBE responder 404. Una capacidad sin `spec.md` y sin documentos tipados activados NO DEBE aparecer y su detalle DEBE seguir respondiendo 404.

#### Scenario: Capacidad con solo glosario aparece en el catálogo

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `datos` con solo `glosario.md` (entradas `### Cliente` y `### Pedido`), sin `spec.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** el catálogo incluye la capacidad `datos` con cero requisitos y cero escenarios
- **Y** con el documento `glosario` y sus dos entradas

#### Scenario: El detalle de una capacidad sin `spec.md` devuelve el Markdown del documento

- **DADO** la misma capacidad `datos`
- **CUANDO** se efectúa `GET /api/archive/specs/datos`
- **ENTONCES** responde con código HTTP 200
- **Y** la respuesta incluye el Markdown íntegro de `glosario.md`

#### Scenario: Sin la clave una capacidad con solo documentos tipados sigue sin aparecer

- **DADO** un proyecto sin `sdd.spec_documents` y la capacidad `datos` con solo `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs` y `GET /api/archive/specs/datos`
- **ENTONCES** `datos` no figura en el catálogo
- **Y** el detalle responde 404 como antes de este cambio

#### Scenario: Capacidad sin `spec.md` ni documentos activados no aparece

- **DADO** `sdd.spec_documents: [flujos]` y la capacidad `datos` con solo `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/specs/datos`
- **ENTONCES** responde 404

### Requirement: Avisos de documentos tipados informativos (RF-LDO-14)

Con `sdd.spec_documents` declarada, un fichero `<tipo>.md` cuyo nombre pertenece a la lista cerrada de RF-SPD-01 pero cuyo tipo no está activado NO DEBE listarse, y el catálogo DEBE añadir a `warnings` un aviso que nombre el fichero y la clave `sdd.spec_documents`. Un `<tipo>.md` de un tipo activado que no se pueda leer DEBE producir un aviso que nombre el fichero. Ninguno de estos casos DEBE hacer fallar el catálogo ni el detalle (RF-LDO-03: la comprobación es informativa). El detalle de una capacidad (`GET /api/archive/specs/<dominio>`) DEBE llevar en `entry.warnings` los avisos de lectura de su `spec.md` (RF-LDO-03), los de sus documentos tipados y el del patrón de identificadores inaccesible, y el visor del panel y `axiom archive show` DEBEN mostrarlos; sin avisos el campo se omite. Un fichero `.md` cuyo nombre no pertenece a la lista cerrada NO DEBE listarse ni producir aviso.
(Previously: el detalle descartaba los avisos; solo el catálogo los emitía)

#### Scenario: Tipo presente pero no activado

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `flujos.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** `flujos.md` no figura entre los documentos de `proyecto`
- **Y** `warnings` contiene un aviso que nombra `flujos.md` y `sdd.spec_documents`
- **Y** la respuesta es HTTP 200

#### Scenario: El detalle lleva los avisos de la capacidad

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `flujos.md`
- **CUANDO** se efectúa `GET /api/archive/specs/proyecto`
- **ENTONCES** responde HTTP 200
- **Y** `entry.warnings` contiene un aviso que nombra `flujos.md` y `sdd.spec_documents`

#### Scenario: Documento ilegible

- **DADO** `sdd.spec_documents: [glosario]` y un `glosario.md` que no se puede leer
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** responde HTTP 200 con el resto del catálogo
- **Y** `warnings` contiene un aviso que nombra `glosario.md`

#### Scenario: Un `.md` fuera de la lista cerrada se ignora

- **DADO** `sdd.spec_documents: [glosario]` y la capacidad `proyecto` con `spec.md` y `notas.md`
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** `notas.md` no se lista
- **Y** no se emite ningún aviso sobre `notas.md`

### Requirement: Avance de la adopción de solo lectura (RF-LDO-15)

El servidor DEBE exponer `GET /api/archive/adoption`, que retorna el avance de la adopción del legado con la misma forma y el mismo esquema versionado (`axiom.openspec-adoption-status/v1`) que `axiom archive adopt status` (RF-ADP-08), sin invocar la CLI. Por cada documento del legado la respuesta DEBE indicar las unidades adoptadas (con el cambio de origen, la capacidad y el requisito o la entrada que las cubre, y el tipo de documento tipado de destino cuando aplique), las descartadas (con el cambio y el motivo) y las pendientes. La respuesta NO DEBE incluir la configuración del proyecto, en particular el bloque `integrations:`. La ruta DEBE aceptar solo `GET`, NO DEBE escribir ningún fichero ni modificar ningún estado, y en multirepo DEBE resolver el workspace por el mismo puntero que el resto de rutas (RF-WEB-62).

#### Scenario: Unidad adoptada en un requisito

- **DADO** un documento del legado con una unidad cubierta por un requisito de un cambio archivado
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** responde HTTP 200 con `schema` igual a `axiom.openspec-adoption-status/v1`
- **Y** la unidad figura como adoptada con su cambio, su capacidad y su requisito

#### Scenario: Unidad adoptada en un documento tipado

- **DADO** una unidad del legado adoptada en una entrada de `glosario.md`
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** la unidad figura como adoptada con su capacidad, su entrada y el tipo de documento `glosario`

#### Scenario: Unidad descartada

- **DADO** una unidad del legado descartada en un cambio archivado con un motivo
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** la unidad figura como descartada con el cambio y el motivo

#### Scenario: Unidad pendiente

- **DADO** un documento del legado con una unidad que ningún cambio ha adoptado ni descartado
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** la unidad figura como pendiente
- **Y** el documento cuenta sus unidades adoptadas, descartadas y pendientes

#### Scenario: Sin legado ni archivados

- **DADO** un proyecto sin `sdd.legacy_sources` y sin cambios archivados
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** responde HTTP 200 con `documents` igual a una lista vacía (no nula)

#### Scenario: La respuesta no expone configuración

- **DADO** un `axiom.yaml` con un bloque `integrations:`
- **CUANDO** se efectúa `GET /api/archive/adoption`
- **ENTONCES** el cuerpo no contiene ninguna clave del bloque `integrations:`

#### Scenario: Solo lectura

- **DADO** el servidor en ejecución
- **CUANDO** se efectúa `POST` a `/api/archive/adoption`
- **ENTONCES** no responde con código HTTP 200
- **Y** una petición `GET` no crea ni modifica ningún fichero del workspace

### Requirement: El avance de la adopción se calcula solo bajo demanda (RF-LDO-16)

El servidor DEBE calcular el avance de la adopción únicamente cuando se recibe una petición a `GET /api/archive/adoption`. La carga del catálogo (`GET /api/archive/specs`), el detalle y cualquier sondeo periódico NO DEBEN recorrer `sdd.legacy_sources` ni calcular el avance. La vista DEBE hacer esa petición solo cuando la persona abre el panel de avance.

#### Scenario: El catálogo no calcula el avance

- **DADO** un proyecto con `sdd.legacy_sources` declarada
- **CUANDO** se efectúa `GET /api/archive/specs`
- **ENTONCES** no se recorre el legado ni se calcula el avance de adopción

#### Scenario: Abrir el panel dispara la petición

- **DADO** la pestaña «Especificaciones Vivas» cargada con el panel de avance plegado
- **CUANDO** la persona abre el panel
- **ENTONCES** la vista efectúa una única petición `GET /api/archive/adoption`
- **Y** no la había efectuado antes de abrirlo

#### Scenario: Cargar la pestaña no pide el avance

- **DADO** el Dashboard abierto
- **CUANDO** se carga la pestaña «Especificaciones Vivas» sin abrir el panel de avance
- **ENTONCES** no se efectúa ninguna petición a `/api/archive/adoption`

### Requirement: Lo pendiente se presenta como progreso (RF-LDO-17)

La vista del avance de la adopción DEBE presentar las unidades pendientes como avance de la adopción y NO DEBE presentarlas como fallo, error ni alerta. Por cada documento del legado DEBE mostrar los recuentos de adoptadas, descartadas y pendientes y el detalle de cada unidad con su estado; para una unidad adoptada DEBE mostrar el cambio y el requisito o la entrada, y el tipo de documento tipado cuando aplique. Cuando la respuesta no contiene ningún documento, la vista DEBE pintar un estado vacío explícito que indique que no hay documentos del legado. La vista NO DEBE ofrecer ninguna acción de adopción (escanear, adoptar, descartar).

#### Scenario: Documento con unidades pendientes

- **DADO** un documento del legado con 3 unidades adoptadas, 1 descartada y 2 pendientes
- **CUANDO** la persona abre el panel de avance
- **ENTONCES** la vista muestra los recuentos 3, 1 y 2 para ese documento
- **Y** las unidades pendientes se presentan con la etiqueta de pendiente, sin estilo ni texto de error

#### Scenario: Unidad adoptada en un documento tipado

- **DADO** una unidad adoptada en una entrada de `glosario.md`
- **CUANDO** la persona abre el panel de avance
- **ENTONCES** la vista muestra el cambio, la entrada y el tipo de documento `glosario`

#### Scenario: Estado vacío explícito

- **DADO** una respuesta de avance con `documents` vacío
- **CUANDO** la persona abre el panel de avance
- **ENTONCES** la vista muestra un mensaje que indica que no hay documentos del legado
- **Y** no muestra ningún error

#### Scenario: Fallo de la petición

- **DADO** una petición a `/api/archive/adoption` que falla
- **CUANDO** la persona abre el panel de avance
- **ENTONCES** la vista muestra el error dentro del panel
- **Y** el resto de la pestaña sigue operativa

#### Scenario: Sin acciones de adopción

- **DADO** el panel de avance abierto
- **CUANDO** se inspecciona su contenido
- **ENTONCES** no ofrece ningún botón ni enlace que escanee, adopte o descarte unidades

