# Especificación Viva: Despliegue Multi-Rol y Barrera de Sincronización en SDD

## Propósito

Definir de forma rigurosa, ejecutable y verificable los requerimientos funcionales y escenarios BDD para la declaración de responsabilidades concurrentes en `design.md` mediante políticas de compuerta (`gate_policy`), el desglose de tareas por rol (`tasks.<rol>.md`), el reporte de verificación independiente (`verify-report.<rol>.md`), la barrera de sincronización en `Archive`, la trazabilidad y migración de tareas diferidas (ej. E2E) a un incremento acumulativo, y los subcomandos de la CLI `axiom role`.

---

## 1. Capacidad: `multi-role-fan-out-engine`

El paquete `internal/multirole` provee la detección de roles en el diseño, la gobernanza de políticas de compuerta y la gestión del ciclo de tareas desacoplado.

### Requirement: Declaración y Detección de Roles con Políticas de Compuerta en Design (RF-FAN-01)

El motor DEBE ser capaz de parsear el documento `design.md` del cambio activo y extraer la lista de roles asignados a la implementación, identificando:
- Identificador del rol (`role`).
- Política de compuerta (`gate_policy`: uno de `blocking`, `deferred`, `optional`; por defecto `blocking`).
- Repositorios asociados (`repositories`: lista de rutas relativas).
- Entregables esperados (`deliverables`: lista de archivos o módulos).

Si `design.md` no contiene una declaración explícita de roles, el motor DEBE operar en modo de compatibilidad unificada asumiendo el rol principal del workspace con política `blocking`.

#### Scenario: Detección exitosa de múltiples roles con distintas políticas
- **DADO** un archivo `design.md` con una sección `## Roles Participantes` declarando los roles `backend` (`gate_policy: blocking`) y `e2e` (`gate_policy: deferred`)
- **CUANDO** el extractor analiza el documento
- **ENTONCES** se identifican ambos roles con sus respectivas políticas
- **Y** no se reporta ningún error

#### Scenario: Validación cruzada de roles contra axiom.yaml
- **DADO** un diseño que declara el rol `database`
- **Y** una configuración `axiom.yaml` que no incluye dicho rol
- **CUANDO** se ejecuta la validación de coherencia
- **ENTONCES** se retorna un error indicando que el rol no existe en el espacio de trabajo

#### Scenario: Modo retrocompatible para diseño de rol único
- **DADO** un archivo `design.md` estándar sin sección explícita de roles
- **CUANDO** el detector procesa el cambio
- **ENTONCES** genera una asignación única con política `blocking` para el rol principal del workspace
- **Y** asocia el archivo canónico `tasks.md`

---

### Requirement: Desglose Desacoplado de Tareas por Rol (RF-FAN-02)

El motor DEBE soportar la lectura y cómputo de progreso de tareas atomizadas por rol en archivos independientes con nomenclatura `tasks.<rol>.md` (ej. `tasks.backend.md`, `tasks.frontend.md`, `tasks.e2e.md`).

#### Scenario: Cómputo de progreso por rol
- **DADO** un archivo `tasks.backend.md` con 5 tareas totales y 3 marcadas con `[x]`
- **CUANDO** se calcula el progreso del rol
- **ENTONCES** el motor reporta 5 tareas totales, 3 completadas, 2 pendientes y porcentaje de avance del 60%

---

### Requirement: Informes de Verificación Aislados por Rol (RF-FAN-03)

Cada rol participante DEBE emitir su informe de verificación independiente bajo la nomenclatura `verify-report.<rol>.md` (ej. `verify-report.backend.md`, `verify-report.frontend.md`). El veredicto del informe que leen la barrera, `axiom role status` y `GET /api/roles` sale de la primera línea que empieza por `verdict:`; si el informe no tiene ninguna, sale de su última línea `**Estado:**`, la que escribe el verify por rol: `**Estado:** limpio` equivale al veredicto `pass` y cualquier otro valor (`**Estado:** no limpio — <motivo>`) al veredicto `fail`. Un informe sin ninguna de las dos líneas deja el rol sin verificar.
(Previously: el veredicto solo se leía de una línea `verdict:`, que el verify por rol no escribe, así que un informe `**Estado:** limpio` dejaba el rol sin verificar)

#### Scenario: Verificación individual de rol
- **DADO** un archivo `verify-report.frontend.md` con veredicto `pass`
- **CUANDO** el motor inspecciona la evidencia del rol
- **ENTONCES** el rol `frontend` es evaluado como verificado exitosamente

#### Scenario: Informe de verify por rol con estado limpio
- **DADO** un rol `backend` (`blocking`) con sus tareas completadas y un `verify-report.backend.md` sin línea `verdict:` cuya última línea de estado es `**Estado:** limpio`
- **CUANDO** se evalúa la barrera de sincronización
- **ENTONCES** el rol `backend` cuenta como verificado con veredicto `pass`
- **Y** la barrera no lo reporta como bloqueo

#### Scenario: Informe de verify por rol con estado no limpio
- **DADO** un `verify-report.backend.md` sin línea `verdict:` con `**Estado:** no limpio — faltan pruebas`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el rol `backend` tiene veredicto `fail` y no cuenta como verificado

#### Scenario: La línea verdict manda sobre el estado
- **DADO** un informe con `verdict: fail` y `**Estado:** limpio`
- **CUANDO** el motor inspecciona la evidencia del rol
- **ENTONCES** el veredicto es `fail`

---

## 2. Capacidad: `sdd-synchronization-barrier`

El evaluador de barrera garantiza la coherencia arquitectónica y funcional antes de autorizar el cierre del cambio en la fase `Archive` y la apertura de PRs.

### Requirement: Evaluación de la Barrera de Sincronización con Gate Policy (RF-FAN-04)

El motor DEBE evaluar la barrera de sincronización (*Fan-In*) examinando el estado de todos los roles participantes declarados en el diseño:
1. Para que la barrera sea superada (`Satisfied = true`), TODOS los roles con `gate_policy: blocking` DEBEN tener sus tareas al 100% completadas y su informe de verificación con veredicto `pass`.
2. Los roles con `gate_policy: deferred` (ej. `e2e`) NO bloquean la barrera si tienen tareas pendientes, pero se reportan como advertencia (`Warning`).
3. Los roles con `gate_policy: optional` NO bloquean la barrera.

La barrera solo lee el fichero de tareas y el informe de verificación de cada rol; NO DEBE leer las decisiones de las compuertas (`gates.yaml`). Una compuerta `role-apply:<rol>` aprobada no sustituye al informe: un rol `blocking` con su `role-apply` aprobada y sin informe con veredicto `pass` sigue bloqueando la barrera, aunque fuera de un cambio ISO la compuerta `integration` ya pueda abrirse sin verify.
(Previously: no decía que la barrera ignora las compuertas, así que una compuerta `role-apply` aprobada parecía bastar)

#### Scenario: Barrera superada con roles bloqueantes conformes y rol diferido en progreso
- **DADO** un cambio con roles `backend` (`blocking`) y `frontend` (`blocking`) con 100% tareas y verificación `pass`
- **Y** un rol `e2e` (`deferred`) con 2 de 5 tareas completadas
- **CUANDO** se evalúa la barrera de sincronización
- **ENTONCES** el resultado es aprobado (`Satisfied: true`)
- **Y** se emite una advertencia indicando que `e2e` tiene tareas diferidas pendientes

#### Scenario: Barrera denegada por rol bloqueante con tareas pendientes
- **DADO** un cambio donde el rol `backend` (`blocking`) completó todo pero `frontend` (`blocking`) tiene tareas incompletas
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** el informe detalla que `frontend` no ha concluido sus tareas obligatorias

#### Scenario: Barrera denegada por verificación fallida en rol bloqueante
- **DADO** un rol `backend` (`blocking`) cuyo `verify-report.backend.md` tiene veredicto `fail`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** se reporta el fallo de verificación del rol

#### Scenario: Una compuerta role-apply aprobada no sustituye al informe de verify
- **DADO** un rol `backend` (`blocking`) con sus tareas completadas, su compuerta `role-apply:backend` aprobada en `gates.yaml` y sin `verify-report.backend.md`
- **CUANDO** se evalúa la barrera
- **ENTONCES** el resultado es rechazado (`Satisfied: false`)
- **Y** se reporta que `backend` no tiene informe de verificación

---

### Requirement: Trazabilidad y Migración de Tareas Diferidas (RF-FAN-05)

El motor DEBE ser capaz de extraer las tareas no concluidas de roles con política `deferred` al momento de archivar y formatearlas para su migración al incremento acumulativo continuo (`openspec/changes/e2e-cumulative/tasks.md`), preservando el vínculo de trazabilidad con el incremento de origen (`[Ref: <cambio>]`). Solo se extraen y migran las tareas pendientes corrientes: una tarea marcada `[diferida: <motivo>]` NO DEBE extraerse ni migrarse, ni por la barrera ni por la migración del panel, y su línea de origen NO DEBE cambiar, porque sigue en su plan hasta que `integration` se aprueba con evidencia `deployment` (RF-ARC-20). Las casillas se reconocen con la misma gramática que `axiom sdd status`, así que una casilla dentro de un bloque de código no es una tarea.
(Previously: se extraía y migraba toda casilla sin marcar, también una tarea diferida, que en el origen quedaba marcada como completada)

#### Scenario: Formateo de tarea diferida con referencia al incremento archivado
- **DADO** un rol `e2e` en el cambio `inc-02-auth` con una tarea pendiente `- [ ] Probar flujo OAuth2 con Google`
- **CUANDO** el motor extrae las tareas diferidas
- **ENTONCES** la tarea generada incluye la referencia `[Ref: inc-02-auth] Probar flujo OAuth2 con Google`
- **Y** vincula la ruta de la especificación archivada correspondiente

#### Scenario: Una tarea diferida no se migra al acumulativo
- **DADO** un rol `qa` con `- [ ] 1.2 pendiente` y `- [ ] QA-10 E2E en pre [diferida: despliegue]` en su plan
- **CUANDO** se migran sus tareas no concluidas al acumulativo
- **ENTONCES** solo `1.2 pendiente` pasa al acumulativo y queda marcada como migrada en el origen
- **Y** la línea de `QA-10` sigue sin cambios en el plan de origen

---

## 3. Capacidad: `axiom-cli-role`

La interfaz CLI de Axiom proporciona los comandos para inspeccionar, operar y consultar la ejecución de los roles concurrentes.

### Requirement: Subcomando axiom role list (RF-FAN-06)

El comando `axiom role list [--change <nombre>]` DEBE listar en terminal los roles asignados a la implementación del cambio, indicando su política de compuerta (`gate_policy`) y sus repositorios asignados.

#### Scenario: Listado de roles participantes
- **DADO** un cambio activo con roles declarados
- **CUANDO** se ejecuta `axiom role list`
- **ENTONCES** la terminal imprime la tabla de roles participantes con su política (`blocking`, `deferred`, `optional`) y finaliza con código `0`

---

### Requirement: Subcomando axiom role status (RF-FAN-07)

El comando `axiom role status [--change <nombre>]` DEBE mostrar el resumen del avance de cada rol (`Tareas completadas / totales`, estado de `Apply` y veredicto de `Verify`).

#### Scenario: Consulta de estado de roles
- **DADO** un cambio con ejecución multi-rol en marcha
- **CUANDO** se ejecuta `axiom role status`
- **ENTONCES** la salida muestra el desglose por cada rol y finaliza con código `0`

---

### Requirement: Subcomando axiom role barrier (RF-FAN-08)

El comando `axiom role barrier [--change <nombre>] [--migrate-deferred]` DEBE evaluar la barrera de sincronización en terminal y retornar el código de salida correspondiente (`0` si está superada, `1` si hay bloqueos en roles `blocking`), reportando advertencias para tareas diferidas.

#### Scenario: Barrera aprobada en terminal con advertencia diferida
- **DADO** un cambio con roles bloqueantes verificados y un rol diferido con tareas pendientes
- **CUANDO** se ejecuta `axiom role barrier`
- **ENTONCES** la terminal imprime `BARRIER SATISFIED: All blocking roles verified`
- **Y** detalla las advertencias de tareas diferidas pendientes
- **Y** el código de salida es `0`

#### Scenario: Barrera denegada en terminal por bloqueo
- **DADO** un cambio con roles bloqueantes pendientes
- **CUANDO** se ejecuta `axiom role barrier`
- **ENTONCES** la terminal imprime `BARRIER BLOCKED` listando los roles y motivos de bloqueo
- **Y** el código de salida es `1`
