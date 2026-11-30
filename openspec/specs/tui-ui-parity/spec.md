# Especificación Viva: Gestión del Ecosistema desde la Web UI (antes, paridad entre TUI y Web UI)

> **Dominio:** `tui-ui-parity`  
> **Versión Canónica:** 1.0.0  
> **Estado:** Vigente  
> **Idioma:** Español (Castellano peninsular)

---

## 1. Capacidad: `dashboard-ecosystem-management`

Permite a los usuarios operar las tareas de mantenimiento, diagnóstico y configuración del ecosistema de desarrollo de Axiom directamente desde el Dashboard Web SPA (`axiom ui`).

### Requirement: Diagnóstico de Salud del Sistema (Axiom Doctor) en Web UI (RF-UIP-01)
El servidor HTTP local DEBE exponer el endpoint `GET /api/ecosystem/doctor` que recopila y retorna el estado de salud de los agentes compatibles (Claude Code, OpenCode, Codex, Pi), herramientas del sistema (Git, Go, Node.js), permisos del directorio de usuario (`~/.axiom/`) y configuración general. El frontend web DEBE renderizar estos diagnósticos en tarjetas con indicadores visuales claros (verde: saludable, amarillo: advertencia, rojo: error).
(Previously: la lista de agentes incluía Kiro, retirado por C-08-d.)

#### Scenario: Consulta de diagnóstico de salud del sistema
- **DADO** el servidor del Dashboard Web activo
- **CUANDO** se realiza una petición `GET /api/ecosystem/doctor`
- **ENTONCES** el servidor responde con código `200 OK`
- **Y** el cuerpo JSON contiene la lista de diagnósticos con campos `name`, `status` (`ok`, `warning`, `error`), `details` y `recommendation`

### Requirement: Sincronización y Actualización Reactiva de Herramientas en Web UI (RF-UIP-02)

El servidor HTTP local DEBE exponer los endpoints `POST /api/ecosystem/sync` y `POST /api/ecosystem/upgrade`. El endpoint `POST /api/ecosystem/upgrade` DEBE ejecutar secuencialmente la cadena `upgrade` ➔ `sync` en segundo plano, con reporte estructurado por fases (`phases.upgrade`, `phases.sync`) disponible en el estado del trabajo, omitiendo `sync` de forma segura si `upgrade` exige reinicio del proceso (`restart_required: true`). El frontend web DEBE ofrecer botones de acción interactiva en la pestaña `⚙️ Ecosistema & Herramientas`, seguir el avance del trabajo y mostrar un registro de salida con los resultados detallados de la operación.

#### Scenario: Ejecución de sincronización de configuraciones
- **DADO** la pestaña de Ecosistema en el Dashboard Web
- **CUANDO** el usuario pulsa el botón "Sincronizar Configuraciones"
- **Y** se envía una petición `POST /api/ecosystem/sync`
- **ENTONCES** el servidor ejecuta la sincronización de archivos gestionados y reglas de agentes
- **Y** responde con código `200 OK` y el resumen de archivos sincronizados en formato JSON

#### Scenario: Ejecución de actualización encadenada a sincronización
- **DADO** la pestaña de Ecosistema en el Dashboard Web
- **CUANDO** el usuario pulsa el botón "Actualizar Herramientas"
- **Y** se envía una petición `POST /api/ecosystem/upgrade`
- **ENTONCES** el servidor responde `202 Accepted` y, en segundo plano, comprueba versiones, actualiza binarios y encadena la sincronización de agentes si no se requiere reinicio
- **Y** la interfaz muestra el informe consolidado por fases cuando el trabajo termina

### Requirement: Gestión Visual de Respaldos en Web UI (RF-UIP-03)
El servidor HTTP local DEBE exponer los endpoints `GET /api/ecosystem/backups`, `POST /api/ecosystem/backups/create`, `POST /api/ecosystem/backups/restore` y `POST /api/ecosystem/backups/pin`, integrados con el paquete `internal/backup`. Un respaldo creado bajo demanda desde el dashboard DEBE guardarse con origen `manual` y fijado, de modo que la rotación de respaldos (que conserva los más recientes no fijados) no lo borre. `POST /api/ecosystem/backups/pin` con `{ "name": "<id>", "pinned": true|false }` DEBE fijar o soltar el respaldo con ese identificador reescribiendo solo su manifiesto, DEBE responder `400 Bad Request` sin identificador y `404 Not Found` si no existe. La lista DEBE incluir el origen de cada respaldo. El frontend web DEBE presentar la lista cronológica de snapshots en `~/.axiom/backups/`, permitir crear un respaldo con una descripción opcional, restaurar uno con confirmación previa y fijar o soltar cada uno, y DEBE mostrar el resultado de esas acciones en la propia tarjeta de respaldos.

#### Scenario: Listado y creación de un respaldo desde el navegador
- **DADO** el servidor activo con respaldos existentes en `~/.axiom/backups/`
- **CUANDO** se realiza una petición `GET /api/ecosystem/backups`
- **ENTONCES** el servidor retorna la lista de respaldos con fecha, identificador, origen y lista de archivos
- **CUANDO** se envía `POST /api/ecosystem/backups/create` con `{ "description": "pre-migracion" }`
- **ENTONCES** el servidor crea el nuevo snapshot con origen `manual` y fijado, y responde con `201 Created`

#### Scenario: Un respaldo manual sobrevive a la rotación
- **DADO** un respaldo creado desde el dashboard y cinco respaldos automáticos más recientes
- **CUANDO** una instalación, sincronización o actualización poda los respaldos
- **ENTONCES** el respaldo manual se conserva

#### Scenario: Soltar un respaldo lo devuelve a la rotación
- **DADO** un respaldo fijado
- **CUANDO** se envía `POST /api/ecosystem/backups/pin` con `{ "name": "<id>", "pinned": false }`
- **ENTONCES** su manifiesto queda sin fijar y la siguiente poda lo trata como uno más

#### Scenario: Fijar un respaldo inexistente
- **CUANDO** se envía `POST /api/ecosystem/backups/pin` con un identificador que no existe
- **ENTONCES** el servidor responde `404 Not Found` y no escribe nada

### Requirement: Inspección y Configuración de Modelos de IA en Web UI (RF-UIP-04)
El servidor HTTP local DEBE exponer el endpoint `GET /api/ecosystem/models` para consultar la asignación vigente de modelos de IA y configuraciones por rol para los agentes soportados.

#### Scenario: Consulta de modelos asignados en el Dashboard
- **DADO** una configuración activa de modelos en el proyecto o usuario
- **CUANDO** se realiza una petición `GET /api/ecosystem/models`
- **ENTONCES** el servidor responde con `200 OK` y el mapa de asignaciones de modelos y niveles de esfuerzo de razonamiento

---

### Requirement: Ecosistema por pestañas con los resultados junto a su acción (RF-UIP-05)
La pantalla Ecosistema del dashboard DEBE mostrar una franja fija con la salud de Axiom y cinco pestañas: Estado (operaciones de sincronizar y actualizar, y topología), Agentes, Modelos, Respaldos y Diagnóstico (Axiom Doctor). Cada pestaña DEBE tener su ruta (`#/ecosistema` para Estado y `#/ecosistema/<pestaña>` para las demás), de modo que atrás y adelante cambien de pestaña. El resultado o el error de una acción DEBE aparecer en la tarjeta o en la fila desde la que se lanzó. La pestaña Diagnóstico DEBE indicar cuántos avisos y errores hay. Los modelos por fase de cada adaptador DEBEN agruparse por etapa: Planificación, Implementación, Revisión y Otros.

#### Scenario: Pestaña por ruta
- **DADO** el dashboard en `#/ecosistema/respaldos`
- **CUANDO** el usuario pulsa la pestaña Agentes y después atrás
- **ENTONCES** se muestra la pestaña Agentes y después de nuevo Respaldos, con la franja de salud visible en ambas

#### Scenario: Error de instalación en la fila del agente
- **DADO** la pestaña Agentes
- **CUANDO** falla la instalación de un agente
- **ENTONCES** bajo la fila de ese agente aparece la causa, con el detalle completo desplegable

#### Scenario: Modelos agrupados por etapa
- **DADO** un adaptador con modelo por fase
- **CUANDO** se abre la pestaña Modelos
- **ENTONCES** sus fases aparecen bajo Planificación, Implementación, Revisión y Otros, en el orden de siempre dentro de cada grupo

## 2. Capacidad: `tui-hub-and-sdd-governance`

Permite a los desarrolladores operar la gobernanza Spec-Driven Development y la gestión multi-proyecto directamente desde la interfaz interactiva de terminal Bubbletea.

