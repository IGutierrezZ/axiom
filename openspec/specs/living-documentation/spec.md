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

El comando `axiom archive list [--path <dir>]` DEBE presentar una tabla formateada con las especificaciones vivas activas, sus títulos, cantidad de requerimientos y escenarios BDD.

#### Scenario: Listado de especificaciones en consola
- **DADO** un workspace con especificaciones vivas
- **CUANDO** el usuario ejecuta `axiom archive list`
- **ENTONCES** se imprime una tabla con las columnas DOMINIO, REQUISITOS, ESCENARIOS y TÍTULO

---

### Requirement: Comando `axiom archive show` (RF-LDO-08)

El comando `axiom archive show <dominio> [--path <dir>]` DEBE mostrar en consola el detalle completo de la especificación viva para el dominio solicitado, incluyendo su propósito, lista de requerimientos y escenarios.

#### Scenario: Consulta de una especificación viva por dominio
- **DADO** una especificación viva existente para `workspace-topology`
- **CUANDO** el usuario ejecuta `axiom archive show workspace-topology`
- **ENTONCES** la CLI imprime el detalle estructurado de la especificación y sus requerimientos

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
- `GET /api/archive/specs`: Retorna el catálogo completo `LivingCatalog` serializado en JSON.
- `GET /api/archive/specs/{domain}`: Retorna el contenido estructurado y texto Markdown de la spec viva del dominio solicitado.

El servidor NO DEBE exponer ninguna ruta que genere o sincronice `openspec/INDEX.md`.

(Previously: el servidor exponía también `POST /api/archive/sync`, que re-indexaba y sincronizaba `openspec/INDEX.md`; Axiom deja de generar ese índice)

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

### Requirement: Interfaz Web SPA con Explorador de Documentación Viva (RF-LDO-11)

La interfaz SPA embebida (`assets/index.html`, `app.js`, `style.css`) DEBE incluir una nueva pestaña de navegación **"Especificaciones Vivas"** que permita:
1. Visualizar tarjetas de resumen con el total de especificaciones vivas, requerimientos y escenarios BDD consolidados en el sistema.
2. Navegar interactivamente por los dominios de especificación y leer su contenido formateado con visor de requerimientos y escenarios.

(Previously: la pestaña ofrecía además un botón de acción rápida para re-sincronizar el catálogo (`↻ Sincronizar Catálogo`), que regeneraba `openspec/INDEX.md`; Axiom deja de generar ese índice)

#### Scenario: Exploración de especificaciones vivas en el navegador
- **DADO** el usuario con el Dashboard abierto en la pestaña "Especificaciones Vivas"
- **CUANDO** selecciona una especificación de la lista
- **ENTONCES** se carga el detalle del dominio con su propósito, requerimientos y escenarios BDD
- **Y** la pestaña no ofrece ningún botón para sincronizar un índice

