# Especificación Viva: Hub Multi-Proyecto, Selector Dinámico en Dashboard Web y CLI axiom init (INC-08)

## Propósito

Definir formal y deterministamente los requerimientos funcionales, no funcionales y escenarios BDD para dotar a Axiom de una arquitectura multi-proyecto de nivel empresarial: registro global central de workspaces (`~/.axiom/workspaces.json`), comando CLI `axiom init` con auto-detección tecnológica, comandos CLI `axiom project`, y un Dashboard Web (`axiom ui`) transformado en Hub con selector dinámico de workspaces en tiempo real y pantalla de bienvenida para repositorios sin inicializar.

---

## 1. Capacidad: `multi-project-hub`

El paquete `internal/hub` provee persistencia, auditoría y gestión de múltiples workspaces en la máquina del desarrollador.

### Requirement: Registro Global Centralizado de Workspaces (RF-HUB-01)

El sistema DEBE persistir la lista de proyectos conocidos en un archivo JSON ubicado en el perfil de usuario: `$HOME/.axiom/workspaces.json` (o `%USERPROFILE%\.axiom\workspaces.json` en Windows). El archivo DEBE almacenar:
- Versión del esquema (`"1.0"`).
- ID o ruta del proyecto activo por defecto (`active_workspace`).
- Lista de proyectos registrados (`workspaces`), donde cada entrada contiene:
  - `id`: Identificador alfanumérico único derivado del nombre o slug del directorio.
  - `name`: Nombre descriptivo del proyecto.
  - `path`: Ruta absoluta canónica en el sistema de archivos local.
  - `topology`: Tipo de topología (`monorepo-embedded`, `multirepo`, o `unconfigured`).
  - `registered_at`: Timestamp RFC3339 de registro.
  - `last_accessed`: Timestamp RFC3339 del último acceso.

Cada mutación del registro (alta, baja, purga, proyecto activo, preferencias de worktree y autofetch) DEBE leer, modificar y escribir el fichero bajo un bloqueo de fichero entre procesos (`workspaces.json.lock`), con un reintento acotado si otro proceso lo tiene, de modo que la CLI y el panel no pierdan cambios al coincidir. El alta con preferencias de worktree DEBE escribirse en una sola escritura. La escritura DEBE ser atómica: un temporal privado en la misma carpeta, sincronizado y que reemplaza el fichero sin borrarlo antes, con permisos `0600`. Si el fichero declara una versión mayor de esquema superior a la soportada, el sistema DEBE fallar cerrado con un mensaje que pide actualizar Axiom y NO DEBE sobrescribirlo.

#### Scenario: Creación del archivo de registro en el primer uso
- **DADO** que no existe el directorio ni el archivo `~/.axiom/workspaces.json`
- **CUANDO** se invoca cualquier operación del gestor de Hub
- **ENTONCES** crea automáticamente el directorio `.axiom` y el archivo `workspaces.json` inicial con un array vacío de proyectos
- **Y** no produce ningún fallo de ejecución

#### Scenario: Registro idempotente de un proyecto existente
- **DADO** un proyecto ubicado en `C:\repos\axiom`
- **CUANDO** se llama a `Register(path, name, topology)`
- **ENTONCES** si el proyecto ya estaba registrado por su ruta normalizada, actualiza su nombre, topología y `last_accessed` sin duplicar la entrada
- **Y** persiste el cambio de forma atómica

#### Scenario: Desregistro de un proyecto
- **DADO** un proyecto registrado con ID `ludeka`
- **CUANDO** se ejecuta `Unregister("ludeka")`
- **ENTONCES** elimina la entrada de `workspaces.json`
- **Y** no elimina ni modifica ningún archivo físico del disco del proyecto

#### Scenario: Mutaciones concurrentes de dos procesos no se pierden
- **DADO** dos gestores del hub sobre el mismo `workspaces.json`, como la CLI y el panel
- **CUANDO** registran proyectos y cambian sus preferencias a la vez
- **ENTONCES** el registro final contiene todas las altas y todos los cambios

#### Scenario: Un registro de una versión mayor más nueva no se sobrescribe
- **DADO** un `workspaces.json` con `"version": "2.0"`
- **CUANDO** se carga o se intenta cualquier mutación
- **ENTONCES** falla con un mensaje que pide actualizar Axiom
- **Y** el fichero queda byte a byte igual

#### Scenario: El registro es privado
- **DADO** un sistema POSIX
- **CUANDO** se escribe `workspaces.json`
- **ENTONCES** el fichero queda con permisos `0600`

### Requirement: Conmutación y Resolución de Proyecto Activo (RF-HUB-02)

El gestor DEBE permitir consultar y establecer cuál es el proyecto activo del desarrollador. Si el proyecto marcado como activo ya no existe físicamente en el disco, el gestor DEBE realizar un fallback inteligente hacia el directorio actual si contiene `axiom.yaml`, o hacia el primer proyecto válido del catálogo.

#### Scenario: Conmutación de proyecto activo
- **DADO** un Hub con dos proyectos registrados: `axiom` y `ludeka`
- **CUANDO** se invoca `SetActive("ludeka")`
- **ENTONCES** el campo `active_workspace` pasa a ser el ID de `ludeka`
- **Y** su timestamp `last_accessed` se actualiza al momento actual

#### Scenario: Fallback cuando la ruta configurada fue eliminada
- **DADO** un proyecto activo cuya ruta fue borrada del disco
- **CUANDO** se invoca `GetActive()`
- **ENTONCES** advierte la inexistencia del directorio y retorna el primer proyecto disponible o el directorio de trabajo actual

---

## 2. Capacidad: `project-initializer`

El gestor provee inicialización asistida y automática de proyectos (`axiom init`), permitiendo adoptar proyectos existentes o inicializar nuevos sin fricción.

### Requirement: Detección Heurística de Tecnologías (RF-HUB-03)

El inicializador DEBE inspeccionar los archivos del repositorio para deducir la tecnología principal y configurar adecuadamente las herramientas y, solo en `multirepo`, los roles en `axiom.yaml` (en `monorepo-embedded` el único rol que se escribe es `fullstack`, RF-HUB-04):
- Si detecta `go.mod` ➔ Tecnología: `go` / `go-test`.
- Si detecta `package.json` ➔ Tecnología: `nodejs` / `typescript` (o `react`/`vue`/`svelte` si están en dependencias).
- Si detecta `*.csproj` o `*.sln` ➔ Tecnología: `dotnet` / `csharp`.
- Si detecta `Cargo.toml` ➔ Tecnología: `rust`.
- Si detecta `pyproject.toml` o `requirements.txt` ➔ Tecnología: `python`.

#### Scenario: Detección automática en proyecto Go
- **DADO** un directorio con un archivo `go.mod`
- **CUANDO** se ejecuta el detector tecnológico
- **ENTONCES** el detector retorna `go` como tecnología base del rol `core` y `go-test` para el rol `qa`
- **Y** esos roles detectados solo se escriben en `axiom.yaml` si la topología es `multirepo`

#### Scenario: Detección automática en proyecto .NET / C#
- **DADO** un directorio con un archivo `Ludeka.sln` o `*.csproj`
- **CUANDO** se ejecuta el detector tecnológico
- **ENTONCES** retorna `csharp` y `dotnet` en la configuración inicial


### Requirement: Generación de Andamiaje `axiom.yaml` y Registro Automático (RF-HUB-04)

Al ejecutar `axiom init` sobre un directorio:
1. Si NO existe `axiom.yaml`, genera un archivo canónico con el nombre del proyecto, topología seleccionada (`monorepo-embedded` por defecto), repositorio de especificaciones (`openspec`), roles y gobernanza en español. Los roles dependen de la topología: en `monorepo-embedded` el alta escribe SOLO el rol `fullstack`, aunque el detector haya deducido otros roles o el formulario los haya enviado; en `multirepo` se aplican los roles detectados (`core`, `web`, `qa`) o los del formulario. El perfil `knowledge` (o `spec-only`) fuerza `multirepo` con un único rol `knowledge`.
2. Crea las carpetas base necesarias: `.axiom/inbox/skills/`, `openspec/specs/` y `openspec/changes/`.
3. Registra automáticamente el proyecto en `~/.axiom/workspaces.json` y lo marca como proyecto activo.
4. Si YA existe `axiom.yaml`, no lo sobreescribe; valida su estructura (incluido el bloque opcional `technical_context`; un bloque `baseline:` residual se rechaza con el error tipado de RF-TOP-12) y lo registra en el Hub global si no estaba registrado.

Antes de escribir nada, `axiom init` DEBE rechazarse cuando el propio directorio contiene un puntero `.axiom-workspace` cuyo planning home, resuelto con el primitivo de la capacidad `planning-home-resolution` (RF-PLH-01), es distinto de `<directorio>/openspec`: crear ese directorio produciría un segundo planning home y la ambigüedad de RF-PLH-06 en todos los verbos. La comparación es entre rutas y NO exige que `<directorio>/openspec` exista, porque `init` es quien lo crea; la existencia del repositorio de especificaciones que exige RF-PLH-07 (caso 4) es una condición del primitivo y no de esta comparación. El rechazo DEBE aplicarse con cualquier perfil, finalizar con código de salida distinto de cero, no escribir ni registrar nada y nombrar el puntero, el planning home resuelto y la continuación: inicializar el `workspaceRoot` resuelto con `axiom init --path <workspaceRoot>` o montar la topología a mano según la receta documentada (RF-PLH-12).

Cuando el puntero del propio directorio no puede resolverse (por ejemplo, un puntero roto o un `axiom.yaml` apuntado ilegible, RF-PLH-07), el primitivo rechaza la resolución y `axiom init` DEBE rechazarse con ese mismo error, que nombra la causa y la continuación, con código de salida distinto de cero y sin escribir ni registrar nada.

`axiom init` NO DEBE rechazarse cuando el puntero resuelve a `<directorio>/openspec` (exista ya ese directorio o no), cuando el propio directorio no contiene puntero (aunque lo contenga un directorio ancestro: el marcador más cercano gana, RF-PLH-02) ni cuando no hay ningún marcador: en esos casos se comporta como describen los puntos 1 a 4.

(Previously: el punto 2 omitía `openspec/specs/` e `openspec/INDEX.md` cuando `axiom.yaml` declaraba una baseline del proyecto y el punto 4 validaba también el bloque `baseline`; la baseline ajena se retira y `openspec/specs/` se crea siempre; el andamiaje escribía los roles detectados `core` y `qa` en cualquier topología, y ahora en `monorepo-embedded` escribe solo `fullstack`)

#### Scenario: Inicialización exitosa de proyecto virgen
- **DADO** un directorio limpio sin archivos de Axiom
- **CUANDO** se ejecuta `axiom init --name "MiProyecto"`
- **ENTONCES** se crea `axiom.yaml` con la estructura canónica
- **Y** se crean las carpetas `openspec/specs/`, `openspec/changes/` y `.axiom/inbox/skills/`
- **Y** el proyecto queda registrado en `~/.axiom/workspaces.json`

#### Scenario: Inicialización sobre un `axiom.yaml` con `baseline:` residual
- **DADO** un directorio con un `axiom.yaml` que declara `baseline:` con al menos un documento
- **CUANDO** se ejecuta `axiom init`
- **ENTONCES** el comando se rechaza con el error tipado de RF-TOP-12 y la continuación `axiom archive adopt`
- **Y** el `axiom.yaml` existente no se sobreescribe ni se registra el proyecto

#### Scenario: Inicialización rechazada en una carpeta maestra con puntero hacia otro planning home
- **DADO** el workspace canónico de la capacidad `planning-home-resolution`, cuya carpeta maestra `<maestra>` contiene `.axiom-workspace` (`config: repo-specs/axiom.yaml`) y no contiene `openspec/`
- **CUANDO** se ejecuta `axiom init --path <maestra>`, con o sin `--profile=knowledge`
- **ENTONCES** el comando se rechaza con código de salida distinto de cero
- **Y** el mensaje nombra el puntero, el planning home resuelto `<maestra>/repo-specs/openspec` y la continuación `axiom init --path <maestra>/repo-specs` o la receta manual documentada
- **Y** no se crea `<maestra>/openspec/`, ni `axiom.yaml`, ni `.axiom/inbox/skills/`, y `~/.axiom/workspaces.json` no se modifica

#### Scenario: Un puntero propio que no puede resolverse rechaza la inicialización
- **DADO** un directorio con un `.axiom-workspace` cuyo `config` apunta a un fichero inexistente, o a un `axiom.yaml` que no es YAML válido
- **CUANDO** se ejecuta `axiom init --path <directorio>`
- **ENTONCES** el comando se rechaza con código de salida distinto de cero y con el error del primitivo de resolución, que nombra la causa y la continuación
- **Y** no se crea ningún fichero ni directorio y `~/.axiom/workspaces.json` no se modifica

#### Scenario: Un puntero que resuelve a `<directorio>/openspec` no se rechaza aunque ese directorio no exista todavía
- **DADO** una carpeta `M` con `.axiom-workspace` (`config: axiom.yaml`), un `axiom.yaml` `monorepo-embedded` y sin el directorio `M/openspec`
- **CUANDO** se ejecuta `axiom init --path M`
- **ENTONCES** no se rechaza, porque el planning home que resuelve el puntero es `M/openspec` y la comparación no exige que exista
- **Y** la inicialización se comporta como describen los puntos 1 a 4 y crea `M/openspec/`

#### Scenario: Un puntero en un directorio ancestro no impide inicializar
- **DADO** el mismo workspace canónico y el directorio `<maestra>/repo-backend`, que no contiene `.axiom-workspace` propio
- **CUANDO** se ejecuta `axiom init --path <maestra>/repo-backend`
- **ENTONCES** no se rechaza por el puntero de `<maestra>` y la inicialización se comporta como antes de este incremento


#### Scenario: El alta en monorepo escribe solo `fullstack` aunque se detecten otros roles
- **DADO** un directorio con `go.mod` y `package.json` cuyo detector deduce los roles `core`, `web` y `qa`
- **CUANDO** se ejecuta `axiom init` con la topología `monorepo-embedded` (por defecto)
- **ENTONCES** el `axiom.yaml` generado declara exactamente un rol, `fullstack`
- **Y** `axiom workspace validate` sobre ese `axiom.yaml` no reporta errores de roles

#### Scenario: El alta en monorepo ignora los roles enviados por el formulario
- **DADO** un alta con la topología `monorepo-embedded` y una lista de roles `core` y `qa` en los parámetros
- **CUANDO** se genera el `axiom.yaml`
- **ENTONCES** el `axiom.yaml` declara exactamente un rol, `fullstack`

#### Scenario: El alta en multirepo aplica los roles detectados o del formulario
- **DADO** un alta con la topología `multirepo` y los roles `core` y `qa` (detectados o enviados)
- **CUANDO** se genera el `axiom.yaml`
- **ENTONCES** el `axiom.yaml` declara los roles `core` y `qa`

#### Scenario: El perfil `knowledge` sigue forzando `multirepo` con el rol `knowledge`
- **DADO** un alta con el perfil `knowledge` (o `spec-only`) y cualquier topología solicitada
- **CUANDO** se genera el `axiom.yaml`
- **ENTONCES** la topología es `multirepo`
- **Y** el único rol declarado es `knowledge`

## 3. Capacidad: `dashboard-project-switcher`

El Dashboard Web (`axiom ui`) opera como un Centro de Control Multi-Proyecto con conmutación en tiempo real.

### Requirement: Endpoints REST de Gestión Multi-Proyecto (RF-HUB-05)

El servidor HTTP del dashboard DEBE exponer endpoints bajo `/api/projects`:
- `GET /api/projects`: Retorna el listado de todos los proyectos registrados, indicando cuál es el activo, sus rutas, si tienen `axiom.yaml` válido y sus preferencias personales de worktree (RF-HUB-07).
- `POST /api/projects/switch`: Recibe `{"id": "..."}` o `{"path": "..."}` y conmuta el workspace activo del servicio en caliente sin requerir reinicio del servidor.
- `POST /api/projects/add`: Recibe `{"path": "...", "name": "..."}` y, opcionalmente, las preferencias personales de worktree, para incorporar una carpeta existente al registro.
- `POST /api/projects/init`: Recibe parámetros de inicialización y, opcionalmente, las preferencias personales de worktree, y ejecuta `axiom init` sobre la ruta actual o indicada.
(Previously: `add` e `init` no admitían preferencias y el listado no las devolvía)

#### Scenario: Conmutación en caliente de workspace en la UI
- **DADO** el dashboard ejecutándose en el puerto 8080 mostrando el proyecto `Axiom`
- **CUANDO** el cliente envía `POST /api/projects/switch` con el ID de `Ludeka`
- **ENTONCES** las subsiguientes llamadas a `/api/workspace`, `/api/increments` y `/api/archive/specs` devuelven inmediatamente los datos del proyecto `Ludeka`

#### Scenario: Registro con preferencias personales
- **DADO** el dashboard en ejecución
- **CUANDO** el cliente envía `POST /api/projects/add` con una ruta, un nombre y el modo `in_place`
- **ENTONCES** el proyecto queda registrado con el modo `in_place`
- **Y** `GET /api/projects` devuelve ese modo para el proyecto

#### Scenario: Registro sin preferencias aplica los valores por defecto
- **DADO** el dashboard en ejecución
- **CUANDO** el cliente envía `POST /api/projects/add` sin preferencias
- **ENTONCES** el proyecto queda registrado sin preferencias guardadas y su modo efectivo es `worktree`

---

### Requirement: Componente UI Selector de Proyectos y Pantalla de Bienvenida (RF-HUB-06)

La interfaz web (SPA) DEBE incorporar:
1. **Selector Desplegable en el Navbar:** Muestra el nombre del proyecto activo actual con un icono de switch. Al desplegarlo, lista los proyectos disponibles con acceso rápido para alternar entre ellos y un botón "+ Añadir Proyecto". El proyecto marcado en la lista DEBE ser el que el dashboard sirve (la carpeta con la que se lanzó o la última elegida en el selector), aunque el hub tenga otro como activo: `active_workspace` de `GET /api/projects` lleva el ID de ese proyecto. Si la carpeta servida no está registrada, `active_workspace` va vacío y no se marca ninguno. Consultar la lista NO DEBE cambiar el proyecto activo del hub. Cuando el nombre mostrado se repite entre los proyectos registrados, el botón del selector DEBE mostrar además la ruta abreviada del proyecto servido, con la misma abreviatura que la lista; con un nombre único NO DEBE mostrarla.
2. **Modal de Registro de Proyecto:** Formulario simple para ingresar la ruta de un repositorio y agregarlo al catálogo, con los campos de preferencias personales de worktree: el modo (`worktree` por defecto, `in_place` o `ask`) y la raíz de worktrees, mostrando el valor por defecto que se aplicará si se deja vacía.
3. **Estado "Zero-Config / Welcome":** Si el proyecto seleccionado o la carpeta donde se lanzó la UI no cuenta con `axiom.yaml`, la UI NO muestra un error 500 ni pantalla en blanco; muestra una tarjeta visual informativa:
   - *"Este repositorio no está gobernado con Axiom aún."*
   - *"Tecnología detectada: [X]."*
   - Botón de acción: *"[ Inicializar Proyecto con Axiom ]"*.

El alta de 1 clic de la tarjeta no pregunta la topología y registra un `monorepo-embedded`, así que la tarjeta SOLO DEBE ofrecerla cuando la carpeta está dentro de un repositorio git y no tiene repositorios git en sus subdirectorios directos. Si no se cumple, la tarjeta DEBE ocultar ese botón, decir el motivo y ofrecer «Añadir proyecto…» con la carpeta ya indicada. Como defensa, `POST /api/projects/init` sin topología sobre esa carpeta DEBE rechazarse con 400 y la violación, sin escribir nada; con topología explícita (el formulario de registro) la regla no se aplica. Tras un alta por la UI, la interfaz DEBE olvidar los datos del proyecto anterior (como al cambiar de proyecto) antes de recargar.
(Previously: la lista marcaba el proyecto activo del hub, que podía no ser el que se veía, y el botón no distinguía proyectos con el mismo nombre)

#### Scenario: Navegación a proyecto no inicializado
- **DADO** que la UI se abre en una carpeta de un repositorio git sin `axiom.yaml` y sin repositorios git dentro
- **CUANDO** carga la página en el navegador
- **ENTONCES** se presenta la pantalla de bienvenida con el botón para inicializar
- **Y** al pulsar el botón, invoca `/api/projects/init` y recarga la UI con el proyecto ya operativo

#### Scenario: Una carpeta con repositorios git dentro no ofrece el alta de 1 clic
- **DADO** que la UI se abre en una carpeta sin `axiom.yaml` con repositorios git en sus subdirectorios, o fuera de cualquier repositorio git
- **CUANDO** carga la página en el navegador
- **ENTONCES** la pantalla de bienvenida no muestra el botón de 1 clic, explica el motivo y ofrece «Añadir proyecto…» con la carpeta indicada
- **Y** `POST /api/projects/init` sin topología sobre esa carpeta responde 400 con la violación y no escribe nada

#### Scenario: El modal de registro pide las preferencias personales
- **DADO** la SPA cargada
- **CUANDO** el usuario abre el modal "+ Añadir Proyecto"
- **ENTONCES** el formulario incluye el selector de modo con `worktree` preseleccionado y el campo de raíz de worktrees con su valor por defecto visible
- **Y** al confirmar, la petición a `/api/projects/add` incluye las preferencias elegidas

#### Scenario: El selector marca el proyecto servido y no el activo del hub
- **DADO** un hub con los proyectos `uno` y `dos`, y `dos` como proyecto activo
- **CUANDO** se abre el dashboard con `axiom ui --path <uno>`
- **ENTONCES** `GET /api/projects` devuelve en `active_workspace` el ID de `uno` y el selector marca `uno`
- **Y** el proyecto activo del hub sigue siendo `dos`

#### Scenario: Una carpeta sin registrar no marca ningún proyecto
- **DADO** un dashboard que sirve una carpeta que no está en el hub, y otro proyecto activo en él
- **CUANDO** el cliente envía `GET /api/projects`
- **ENTONCES** `active_workspace` está vacío y el selector no marca ninguna fila

#### Scenario: El botón distingue dos proyectos con el mismo nombre
- **DADO** dos proyectos registrados con el nombre «Demo App» en carpetas distintas
- **CUANDO** el dashboard sirve uno de ellos
- **ENTONCES** el botón del selector muestra «Demo App» y la ruta abreviada de ese proyecto
- **Y** con un nombre que no se repite, el botón no muestra la ruta

### Requirement: Preferencias Personales de Worktree por Proyecto en el Hub (RF-HUB-07)

Además de los campos de RF-HUB-01, cada proyecto registrado en `~/.axiom/workspaces.json` PUEDE almacenar tres preferencias personales opcionales: el **modo de trabajo** (`worktree`, `in_place` o `ask`), la **raíz de worktrees** (ruta absoluta) y el **autofetch** (booleano de dos estados, apagado por defecto). Las preferencias son personales y NO DEBEN escribirse nunca en `axiom.yaml` ni en ningún fichero versionado, ni leerse de ellos. Sin preferencias guardadas para un proyecto, estén o no registrado, el modo efectivo DEBE ser `worktree`, la raíz efectiva DEBE ser `<padre de la carpeta maestra>/<nombre de la carpeta maestra>-wt` y el autofetch efectivo DEBE ser apagado. Un modo distinto de los tres valores, o una raíz que no sea una ruta absoluta, DEBEN rechazarse con un mensaje en español, sin modificar el registro. El autofetch apagado DEBE representarse con la ausencia de la clave `autofetch` en la entrada; encendido, con `autofetch: true`. Un proyecto no registrado o un hub ilegible DEBEN dar autofetch apagado, sin hacer red por esa causa. Avisan `axiom autofetch status` y `axiom autofetch run` invocado a mano (sin `--agent`); `enable` rechaza y `disable` sobre un proyecto no registrado no hace nada y lo informa sin error (RF-HUB-13); el hook de sesión (`run --agent`) y `axiom branch ensure` se comportan exactamente como con el interruptor apagado, sin aviso, para no añadir ruido a cada arranque ni alterar la salida de `ensure`. Registrar de nuevo un proyecto ya registrado (RF-HUB-01, registro idempotente) NO DEBE borrar ni restablecer sus preferencias; desregistrarlo SÍ DEBE eliminarlas junto con su entrada. Las preferencias NO DEBEN cambiar la versión del esquema (`"1.0"`): un binario anterior las ignora. La edición del autofetch es el comando `axiom autofetch` de RF-HUB-13.
(Previously: solo existían las preferencias de modo de trabajo y raíz de worktrees; el autofetch no existía)

#### Scenario: Sin preferencias el modo efectivo es `worktree`
- **DADO** un proyecto registrado sin preferencias guardadas
- **CUANDO** se consulta su modo y su raíz de worktrees efectivos
- **ENTONCES** el modo es `worktree`
- **Y** la raíz es `<padre de la carpeta maestra>/<nombre de la carpeta maestra>-wt`

#### Scenario: Proyecto no registrado también recibe los valores por defecto
- **DADO** un proyecto que no está en `workspaces.json`
- **CUANDO** `axiom branch ensure` consulta su modo de trabajo
- **ENTONCES** el modo efectivo es `worktree`

#### Scenario: Persistencia de las preferencias
- **DADO** un proyecto registrado
- **CUANDO** se guarda el modo `ask` y la raíz `D:\worktrees\axiom`
- **ENTONCES** `workspaces.json` contiene ambas preferencias en la entrada de ese proyecto
- **Y** `axiom.yaml` no se modifica

#### Scenario: Modo inválido rechazado
- **DADO** un proyecto registrado
- **CUANDO** se intenta guardar el modo `siempre`
- **ENTONCES** se rechaza con un mensaje en español que lista los tres modos válidos
- **Y** el registro no se modifica

#### Scenario: Raíz relativa rechazada
- **DADO** un proyecto registrado
- **CUANDO** se intenta guardar la raíz `../wt`
- **ENTONCES** se rechaza indicando que la raíz debe ser una ruta absoluta

#### Scenario: Re-registrar conserva las preferencias
- **DADO** un proyecto registrado con el modo `in_place` y el autofetch encendido
- **CUANDO** se ejecuta de nuevo `Register(path, name, topology)` para ese proyecto
- **ENTONCES** el modo sigue siendo `in_place`
- **Y** el autofetch sigue encendido

#### Scenario: Desregistrar elimina las preferencias
- **DADO** un proyecto registrado con preferencias, incluido el autofetch encendido
- **CUANDO** se ejecuta `Unregister`
- **ENTONCES** la entrada y sus preferencias desaparecen de `workspaces.json`
- **Y** el autofetch efectivo del proyecto vuelve a ser apagado

#### Scenario: Un binario anterior ignora las preferencias
- **DADO** un `workspaces.json` con entradas que incluyen las preferencias, también `autofetch: true`
- **CUANDO** lo carga un binario anterior a esta capacidad
- **ENTONCES** carga el registro sin error y conserva el resto de campos

#### Scenario: El autofetch está apagado por defecto y la clave está ausente
- **DADO** un proyecto recién registrado
- **CUANDO** se consulta el autofetch efectivo y se lee su entrada de `workspaces.json`
- **ENTONCES** el autofetch es apagado
- **Y** la entrada no contiene la clave `autofetch`

#### Scenario: El autofetch nunca se lee de `axiom.yaml`
- **DADO** un proyecto no registrado cuyo `axiom.yaml` contiene una clave `autofetch: true`
- **CUANDO** se consulta el autofetch efectivo
- **ENTONCES** el autofetch es apagado y la consulta incluye un aviso de proyecto no registrado

#### Scenario: Proyecto no registrado o hub ilegible dan apagado con aviso
- **DADO** un proyecto que no figura en el hub, o un `workspaces.json` ilegible
- **CUANDO** se ejecutan `axiom autofetch status` y `axiom autofetch run` a mano
- **ENTONCES** el autofetch es apagado y ambas órdenes emiten un aviso
- **Y** ninguna realiza operación de red por esa consulta

#### Scenario: Hook de sesión y `ensure` no avisan con el hub no resoluble
- **DADO** un proyecto que no figura en el hub, o un `workspaces.json` ilegible
- **CUANDO** se ejecutan `axiom autofetch run --agent claude-code` y `axiom branch ensure --change x --json`
- **ENTONCES** se comportan como con el interruptor apagado: sin red por esta causa, sin aviso y con la salida de `ensure` sin cambios
### Requirement: Las Preferencias se Piden al Registrar y se Pueden Editar (RF-HUB-08)

Al registrar un proyecto (`axiom init`, `axiom project add` y el registro del dashboard), el sistema DEBE pedir las preferencias personales de RF-HUB-07 ofreciendo los valores por defecto. En la CLI, cuando hay una terminal interactiva, DEBE preguntar con el valor por defecto preseleccionado; sin terminal interactiva, o con las opciones de línea de comandos que fije `sdd-design` (una por preferencia), NO DEBE preguntar y DEBE usar el valor indicado o el valor por defecto, para no romper la automatización. Las preferencias DEBEN poder editarse después desde el dashboard (capacidad `local-web-dashboard`, RF-WEB-10). El registro NO DEBE fallar por no indicar preferencias.

#### Scenario: Registro interactivo pregunta con valores por defecto
- **DADO** una terminal interactiva y un proyecto sin registrar
- **CUANDO** se ejecuta `axiom project add <ruta>`
- **ENTONCES** la CLI pregunta el modo (con `worktree` preseleccionado) y la raíz (mostrando el valor por defecto)
- **Y** al aceptar los valores por defecto el proyecto queda registrado sin preferencias guardadas

#### Scenario: Registro sin terminal no pregunta
- **DADO** una ejecución sin terminal interactiva
- **CUANDO** se ejecuta `axiom init`
- **ENTONCES** la CLI no espera entrada alguna
- **Y** el proyecto queda registrado con el modo efectivo `worktree`

#### Scenario: Registro con las opciones de preferencia
- **DADO** una ejecución sin terminal interactiva
- **CUANDO** se registra el proyecto con la opción de modo establecida a `in_place`
- **ENTONCES** el proyecto queda registrado con el modo `in_place`

---

### Requirement: Los Worktrees de los Cambios no Vuelven Irregistrable el Proyecto (RF-HUB-09)

Un proyecto cuyo checkout principal no es un worktree enlazado DEBE poder registrarse y seguir registrado con independencia de que existan worktrees de sus cambios en la raíz de worktrees por defecto o en cualquier otra. Un worktree enlazado DEBE identificarse por evidencia de git (su `.git` es un fichero que apunta a un git dir de worktree), y NO por un segmento del nombre de la ruta. Los worktrees que crea `axiom branch ensure` NO DEBEN registrarse como proyectos propios: pertenecen al proyecto del que proceden y no aparecen como entradas separadas en `GET /api/projects` ni en `axiom project list`. Registrar la ruta de un worktree enlazado como proyecto SIGUE rechazándose, con un mensaje que nombre el checkout principal.

#### Scenario: Un checkout principal con un segmento `-wt` en su ruta se registra
- **DADO** un checkout principal (su `.git` es un directorio) ubicado en una ruta que contiene un segmento llamado `axiom-wt`
- **CUANDO** se registra el proyecto
- **ENTONCES** el registro se acepta

#### Scenario: Un worktree enlazado no se registra
- **DADO** un worktree enlazado creado por `ensure`
- **CUANDO** se intenta registrar su ruta como proyecto
- **ENTONCES** se rechaza con un mensaje que nombra el checkout principal

#### Scenario: Crear worktrees no altera el registro del proyecto
- **DADO** un proyecto registrado y activo
- **CUANDO** `ensure` crea worktrees de un cambio en la raíz de worktrees por defecto
- **ENTONCES** `GET /api/projects` sigue listando una única entrada para el proyecto
- **Y** el proyecto sigue siendo activo y registrable

#### Scenario: Los worktrees no aparecen como proyectos
- **DADO** un proyecto con dos worktrees de cambios
- **CUANDO** se ejecuta `axiom project list`
- **ENTONCES** la salida no lista los worktrees como proyectos
### Requirement: El Detector del Hub Propone Orígenes de Migración y Candidatos a Contexto Técnico (RF-HUB-10)

El detector del hub DEBE reconocer, además de `openspec/` y `.openspec/`, los orígenes candidatos de requisitos previos de un directorio y los candidatos a `technical_context`, sin escribir ningún fichero ni modificar `axiom.yaml`. Los orígenes DEBEN salir del plan de adopción del legado: las entradas de `sdd.legacy_sources` cuando se declaran y, si no, los documentos de primer nivel del directorio, es decir, los orígenes que están directamente en una carpeta, sin bajar a las subcarpetas de una carpeta que ya tiene alguno (la raíz siempre baja). El plan NO DEBE recorrer las carpetas de incrementos, bugs, prompts ni artefactos (`increments`, `incrementos`, `bugs`, `prompts`, `artifacts`, `artefactos` y sus singulares) ni proponer ficheros cuyo nombre contenga `changelog`, `checklist` o `prompt`, además de las exclusiones por defecto de `axiom archive adopt scan`. Un documento de primer nivel de hasta 32 MiB DEBE inventariarse entero. El resultado DEBE exponerse al alta de proyecto como un informe con los orígenes, el recuento de unidades y los candidatos a `maintained` y a `reference`. Un directorio sin orígenes candidatos DEBE producir un informe vacío sin error.

#### Scenario: El detector propone orígenes
- **DADO** un directorio con `docs/requisitos.md` y sin `openspec/specs/`
- **CUANDO** se ejecuta el detector del hub
- **ENTONCES** el informe lista `docs/requisitos.md` como origen candidato con su recuento de unidades
- **Y** no se escribe ningún fichero

#### Scenario: El plan no entra en incrementos ni bugs
- **DADO** un directorio con `specs/01_requisitos.md`, `specs/CHANGELOG.md`, `specs/increments/US-1/requisitos.md` y `specs/bugs/BUG-1.md`, todos con identificadores ajenos
- **CUANDO** se ejecuta el detector
- **ENTONCES** el único origen es `specs/01_requisitos.md`
- **Y** el informe no avisa del límite de ficheros

#### Scenario: El plan parte de `sdd.legacy_sources`
- **DADO** un alta sobre un `axiom.yaml` que declara `sdd.legacy_sources` con la carpeta `legado` y el directorio tiene también `docs/requisitos.md`
- **CUANDO** el alta termina con éxito
- **ENTONCES** los orígenes del informe son solo los documentos de primer nivel de `legado`

#### Scenario: El detector propone candidatos a contexto técnico
- **DADO** un directorio con documentación técnica y sin `technical_context:` en `axiom.yaml`
- **CUANDO** se ejecuta el detector
- **ENTONCES** el informe propone candidatos a `maintained` y a `reference`
- **Y** `axiom.yaml` no se modifica

#### Scenario: Sin orígenes candidatos
- **DADO** un directorio sin documentación de requisitos
- **CUANDO** se ejecuta el detector
- **ENTONCES** el informe de migración está vacío y no hay error

---

### Requirement: El Alta de Proyecto Muestra el Informe de Adopción y la Instrucción (RF-HUB-11)

Tras el alta de un proyecto (`/api/projects/init` o `axiom init`), el dashboard y la salida de `axiom init` DEBEN mostrar el informe de orígenes de migración y de candidatos a `technical_context` (RF-HUB-10) junto con la instrucción para lanzar la adopción desde el agente. El alta DEBE proponer un área por sección H2 de cada origen Markdown, identificada por `<documento>#<ancla>`, y un área por documento entero cuando el origen no tiene secciones H2 o no es Markdown; cada área lleva su título, su recuento de unidades y el cambio propuesto `adopcion-<sección>` (o `adopcion-<documento>` para un documento entero), con el nombre del documento antepuesto cuando dos áreas darían el mismo cambio. Detrás de las áreas H2 de cada documento que tiene preámbulo (RF-ADP-10 de `openspec-adoption`), el alta DEBE proponer el área `<documento>#:preambulo`, con el título «Preámbulo», su recuento de unidades y su cambio propuesto, de modo que adoptar todas las áreas de un documento cubra todas sus unidades. La instrucción DEBE proponer adoptar **por áreas**, un cambio SDD por área y nunca un único cambio para todo el repositorio: DEBE enumerar las áreas, hasta ocho, con el cambio de cada una, y DEBE dar la orden `axiom archive adopt scan --path <maestra> --source <área> --change <cambio>` con un ejemplo concreto, la comprobación por área con `axiom archive adopt check` y que un documento de los avisos se adopta como área propia con `--source`. El dashboard y `axiom init` DEBEN mostrar las áreas agrupadas por documento, cada una con su cambio. Ni el dashboard ni `axiom init` DEBEN ejecutar modelos ni crear ningún cambio de adopción: solo muestran el informe y la instrucción. Con un informe sin orígenes NO DEBEN mostrar la instrucción de adopción.
(Previously: el plan de áreas solo citaba las áreas H2 y los documentos enteros, sin el área de preámbulo `<documento>#:preambulo`; antes aún, solo el dashboard mostraba el informe, las áreas y la instrucción, y `axiom init` no los imprimía)

#### Scenario: Informe e instrucción por áreas tras el alta
- **DADO** un alta de proyecto cuyo directorio contiene el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard muestra el informe con el origen y una instrucción por áreas con `--source 'docs/requisitos.md#rf-001-alta-de-usuario' --change adopcion-rf-001-alta-de-usuario` (el `#` va entrecomillado para la shell)
- **Y** no se crea ningún cambio de adopción ni se ejecuta ningún modelo

#### Scenario: Varias áreas, un cambio por área
- **DADO** un alta con orígenes en `specs/dominio-a/`, `specs/dominio-b/` y `prd.md` en la raíz
- **CUANDO** el alta termina con éxito
- **ENTONCES** la instrucción enumera las áreas de los tres documentos con su cambio propuesto, sin repetir ningún nombre de cambio
- **Y** no propone un único cambio para todo el repositorio

#### Scenario: El plan propone el área de preámbulo
- **DADO** un alta cuyo origen `docs/requisitos.md` tiene una H1 con introducción antes de sus dos secciones H2
- **CUANDO** el alta termina con éxito
- **ENTONCES** el plan propone las dos áreas H2 y, detrás, `docs/requisitos.md#:preambulo` con el título «Preámbulo» y su cambio propuesto

#### Scenario: El modal agrupa por documento
- **DADO** un informe con áreas de dos documentos
- **CUANDO** el dashboard muestra el modal de adopción
- **ENTONCES** cada documento aparece una vez con sus áreas debajo

#### Scenario: Informe vacío
- **DADO** un alta de proyecto sin orígenes candidatos
- **CUANDO** el alta termina con éxito
- **ENTONCES** el dashboard no muestra la instrucción de adopción

#### Scenario: `axiom init` imprime el plan de áreas
- **DADO** una carpeta con el origen `docs/requisitos.md` con las secciones H2 «RF-001 Alta de usuario» y «RF-002 Baja de usuario»
- **CUANDO** se ejecuta `axiom init` en ella
- **ENTONCES** la salida lista `docs/requisitos.md` con sus áreas, entre ellas las de los cambios `adopcion-rf-001-alta-de-usuario` y `adopcion-rf-002-baja-de-usuario`
- **Y** imprime la instrucción para el agente con `axiom archive adopt scan`

### Requirement: El Formulario de Alta del Dashboard Solo Ofrece Roles en `multirepo` (RF-HUB-12)

El formulario de alta de proyecto del dashboard DEBE ofrecer el constructor de roles únicamente cuando la topología seleccionada es `multirepo`. Con `monorepo-embedded` NO DEBE mostrar el constructor de roles y el rol enviado DEBE ser siempre `fullstack`. Al cambiar la topología del formulario, el constructor DEBE mostrarse u ocultarse en consecuencia y la validación del formulario NO DEBE exigir roles especializados en monorepo.

#### Scenario: Con monorepo no hay constructor de roles y el rol es `fullstack`
- **DADO** el formulario de alta con la topología `monorepo-embedded`
- **CUANDO** el usuario lo envía
- **ENTONCES** el constructor de roles no se muestra
- **Y** los roles enviados son exactamente `fullstack`

#### Scenario: Con multirepo el constructor de roles está disponible
- **DADO** el formulario de alta con la topología `multirepo`
- **CUANDO** el usuario lo abre
- **ENTONCES** el constructor de roles se muestra y los roles que defina son los que se envían

#### Scenario: Cambiar de multirepo a monorepo descarta los roles especializados
- **DADO** el formulario con la topología `multirepo` y los roles `core` y `qa` definidos
- **CUANDO** el usuario cambia la topología a `monorepo-embedded` y lo envía
- **ENTONCES** los roles enviados son exactamente `fullstack`
### Requirement: Comando `axiom autofetch` para Activar, Desactivar y Consultar la Preferencia (RF-HUB-13)

El sistema MUST exponer la preferencia `autofetch` de RF-HUB-07 mediante el verbo propio `axiom autofetch` con los subcomandos `enable`, `disable` y `status`, todos con `--cwd`, `--agent` y `--json` (`run` lo define `change-branch-lifecycle`, RF-BRA-39). `enable` MUST guardar `autofetch: true` en la entrada del proyecto del hub y MUST ser la única vía de encenderlo desde la CLI; `disable` MUST apagarlo y dejar la entrada sin la clave. `enable` y `disable` MUST ser idempotentes. `status` MUST informar del estado efectivo (`enabled` o `disabled`), sin red y sin escribir. Ninguno de los tres MUST modificar `axiom.yaml` ni ningún fichero versionado.

Encender el interruptor MUST ser la autorización explícita y persistente del `fetch` para ese proyecto. El registro de un proyecto (`axiom init`, `axiom project add` y el registro del dashboard, RF-HUB-08) MUST NOT preguntar por el autofetch ni encenderlo: un proyecto recién registrado queda con el interruptor apagado. `enable` sobre un proyecto no registrado MUST rechazarse con un mensaje en español que indique cómo registrarlo, sin escribir el hub; `disable` sobre un proyecto no registrado MUST no hacer nada, informarlo y terminar sin error. Con el hub ilegible, `enable` y `disable` MUST rechazarse sin modificarlo y `status` MUST informar de `disabled` con un aviso. Con un proyecto no registrado, `status` MUST informar de `disabled` con aviso.

#### Scenario: `enable` persiste la preferencia en el hub y no toca `axiom.yaml`

- **DADO** un proyecto registrado con el interruptor apagado
- **CUANDO** se ejecuta `axiom autofetch enable`
- **ENTONCES** `workspaces.json` contiene `autofetch: true` en la entrada de ese proyecto
- **Y** `axiom.yaml` y los demás ficheros versionados no se modifican
- **Y** `axiom autofetch status` informa de `enabled`

#### Scenario: `disable` apaga y retira la clave

- **DADO** un proyecto registrado con el interruptor encendido
- **CUANDO** se ejecuta `axiom autofetch disable`
- **ENTONCES** la entrada del proyecto en `workspaces.json` ya no contiene la clave `autofetch`
- **Y** `axiom autofetch status` informa de `disabled`

#### Scenario: `enable` y `disable` son idempotentes

- **DADO** un proyecto con el interruptor ya encendido
- **CUANDO** se ejecuta `axiom autofetch enable` por segunda vez
- **ENTONCES** `workspaces.json` queda byte a byte igual y la orden termina con código 0

#### Scenario: `status` no hace red ni escribe

- **DADO** un proyecto registrado y un observador instalado en el único punto del motor que ejecuta git
- **CUANDO** se ejecuta `axiom autofetch status --json`
- **ENTONCES** el observador no registra ninguna invocación de git remota
- **Y** el hub no se modifica

#### Scenario: Registrar un proyecto no pregunta ni enciende el autofetch

- **DADO** una terminal interactiva y un proyecto sin registrar
- **CUANDO** se ejecuta `axiom project add <ruta>`
- **ENTONCES** la CLI no formula ninguna pregunta sobre el autofetch
- **Y** el proyecto queda registrado con el interruptor apagado

#### Scenario: `enable` en un proyecto no registrado se rechaza

- **DADO** un proyecto que no figura en `workspaces.json`
- **CUANDO** se ejecuta `axiom autofetch enable`
- **ENTONCES** se rechaza con un mensaje en español que indica cómo registrar el proyecto
- **Y** `workspaces.json` no se crea ni se modifica

#### Scenario: `disable` en un proyecto no registrado no hace nada

- **DADO** un proyecto que no figura en `workspaces.json`
- **CUANDO** se ejecuta `axiom autofetch disable`
- **ENTONCES** la orden informa de que no hay nada que apagar y termina con código 0
- **Y** `workspaces.json` no se crea ni se modifica

#### Scenario: Hub ilegible equivale a apagado con aviso

- **DADO** un `workspaces.json` ilegible
- **CUANDO** se ejecuta `axiom autofetch status --json`
- **ENTONCES** el estado es `disabled` y la salida lleva un aviso sobre el hub ilegible
- **Y** `axiom autofetch enable` se rechaza sin modificar el fichero

### Requirement: Alta Multirepo Completa con Opciones de `axiom init` (RF-HUB-14)

`axiom init` DEBE aceptar, sin preguntar nada, las opciones del alta multirepo: `--specs-repo <ruta>` (repositorio de especificaciones propio, relativo a la carpeta maestra, con la misma disposición que el formulario del dashboard: `axiom.yaml` y `openspec/` en ese repositorio y el puntero `.axiom-workspace` en la maestra), `--role <clave>=<repo>[,<repo>...]` repetible (un rol y sus repositorios, relativos a la carpeta maestra), `--role-tech <clave>=<tech>[,<tech>...]` repetible (la tecnología de un rol declarado con `--role`) y `--integration-branch <rama>` (escribe `git.integration_branch` en el `axiom.yaml` generado). `--specs-repo`, `--role` y `--role-tech` DEBEN rechazarse fuera de `--topology multirepo`. Una opción sin clave o sin valores, un rol repetido, una tecnología de un rol no declarado, una ruta inadmisible o una rama que no es un nombre de referencia válido DEBEN rechazarse con código distinto de cero antes de escribir ni registrar nada, y las rutas y claves DEBEN validarse con las mismas reglas que el alta del dashboard.

Cuando la carpeta maestra no tiene puntero `.axiom-workspace` propio ni `axiom.yaml` y el repositorio indicado con `--specs-repo` ya contiene un `axiom.yaml` (por ejemplo, porque una segunda persona clonó el repositorio de specs del equipo), `axiom init` DEBE tratarlo como el `axiom.yaml` existente del alta (RF-HUB-04, punto 4): sin `--force` NO DEBE sobrescribirlo ni confirmar nada en git, DEBE escribir solo el puntero `config: <specs-repo>/axiom.yaml` en la maestra e informar en el resultado que el `axiom.yaml` ya existía. Con `--force` DEBE seguir las mismas reglas que un `axiom.yaml` existente en la maestra, incluida la conservación de un fichero que declara bloques que la regeneración perdería.

Cuando el alta conserva un `axiom.yaml` existente (no lo escribe), `axiom init` NO DEBE descartar en silencio las opciones que solo viajan en el fichero generado: DEBE terminar como hasta ahora y añadir una nota que nombre las no aplicadas (`--role` en `multirepo`, `--integration-branch` en cualquier topología) y proponga declararlas editando los bloques `roles:` y `git:` de ese fichero, sin proponer `--force`.

(Previously: sin el puntero, el alta no veía el `axiom.yaml` del repositorio de specs y lo sobrescribía con uno generado; y con un `axiom.yaml` conservado descartaba `--role` e `--integration-branch` sin avisar.)

#### Scenario: Alta multirepo completa por opciones
- **DADO** una carpeta maestra vacía
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs --integration-branch develop --role backend=repo-api --role frontend=repo-web,repo-ds --role-tech backend=dotnet`
- **ENTONCES** el comando termina con código 0 sin preguntar nada
- **Y** `repo-specs/axiom.yaml` declara `specs_repository: repo-specs`, los roles `backend` (`repo-api`, tecnología `dotnet`) y `frontend` (`repo-web` y `repo-ds`) y `git.integration_branch: develop`
- **Y** la carpeta maestra contiene el puntero `.axiom-workspace`

#### Scenario: Una opción de rol mal escrita no escribe nada
- **DADO** una carpeta maestra vacía
- **CUANDO** se ejecuta `axiom init --topology multirepo --role backend` (sin repositorio), o con un rol repetido, o con `--role-tech` de un rol no declarado
- **ENTONCES** el comando termina con código distinto de cero
- **Y** no se escribe ningún fichero y el proyecto no se registra en el hub

#### Scenario: Las opciones multirepo se rechazan en monorepo
- **DADO** `--topology monorepo-embedded`
- **CUANDO** se pasa `--specs-repo` o `--role`
- **ENTONCES** el comando termina con código distinto de cero sin escribir ni registrar nada

#### Scenario: Una segunda persona da de alta un repositorio de specs que ya trae `axiom.yaml`
- **DADO** una carpeta maestra sin `.axiom-workspace` y un `repo-specs/axiom.yaml` con la configuración del equipo
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` sin `--force`
- **ENTONCES** `repo-specs/axiom.yaml` no cambia y el resultado informa que ya existía
- **Y** la maestra contiene el puntero `.axiom-workspace` con `config: repo-specs/axiom.yaml`
- **Y** no se crea ningún commit en el repositorio de specs

#### Scenario: La re-alta que conserva el `axiom.yaml` avisa de los roles que no aplica
- **DADO** una carpeta maestra multirepo con puntero y un `repo-specs/axiom.yaml` existente
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs --role backend=repo-api --integration-branch develop` sin `--force`
- **ENTONCES** el alta termina con éxito y `repo-specs/axiom.yaml` no cambia
- **Y** una nota dice que no se aplican `--role` ni `--integration-branch` y propone editar los bloques `roles:` y `git:` de ese fichero

### Requirement: El Alta Multirepo Avisa de la Spec sin Versionar y Lista los Repositorios Git (RF-HUB-15)

Un alta `multirepo` que deja el planning home en una carpeta que no pertenece a ningún repositorio git DEBE avisarlo en las notas del resultado, nombrando el planning home y la continuación (`axiom init --specs-repo <repo>` o versionar la carpeta). Un alta `multirepo` sin `--specs-repo` o sin roles DEBE listar en las notas los repositorios git que cuelgan directamente de la carpeta maestra y proponer la orden `axiom init` que los declara. Ninguno de los dos avisos cambia el resultado del alta.

Cuando el alta tiene repositorio de specs y conserva un `axiom.yaml` existente (no lo escribe), la nota NO DEBE proponer repetir el alta con `--force`, porque la regeneración perdería lo que ese fichero declara: si el fichero ya declara algún rol con un repositorio distinto de `.`, no hay nota; si no, la nota lista los repositorios git y propone declarar sus roles editando el bloque `roles:` de ese `axiom.yaml`.

(Previously: la nota proponía repetir el alta con `--force --role` también cuando el alta conservaba un `axiom.yaml` existente.)

#### Scenario: Spec en una carpeta maestra sin versionar
- **DADO** una carpeta maestra que no está en ningún repositorio git
- **CUANDO** se ejecuta `axiom init --topology multirepo` sin `--specs-repo`
- **ENTONCES** el alta termina con éxito
- **Y** una nota dice que la spec no está en ningún repositorio git y nombra `--specs-repo`

#### Scenario: Repositorio de specs versionado
- **DADO** una carpeta maestra con `repo-specs/.git`
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` con roles
- **ENTONCES** no hay aviso de spec sin versionar

#### Scenario: Alta multirepo sin specs ni roles con repositorios git bajo la maestra
- **DADO** una carpeta maestra con los repositorios git `repo-api`, `repo-web` y `repo-specs`, una carpeta `documentos` sin git y una carpeta oculta con git
- **CUANDO** se ejecuta `axiom init --topology multirepo` sin `--specs-repo` ni `--role`
- **ENTONCES** una nota lista `repo-api`, `repo-specs` y `repo-web`, y no `documentos` ni la carpeta oculta
- **Y** propone la orden `axiom init` con `--specs-repo` y `--role`

#### Scenario: Con repositorio de specs y sin roles la nota propone repetir el alta con `--force`
- **DADO** una carpeta maestra con repositorios git y un alta con `--specs-repo repo-specs` y sin roles
- **CUANDO** termina el alta
- **ENTONCES** la nota propone `axiom init … --specs-repo repo-specs --force --role <clave>=<repo>`
- **Y** esa orden, ejecutada con los roles, regenera el `axiom.yaml` del repositorio de specs con ellos

#### Scenario: La re-alta que conserva el `axiom.yaml` no propone `--force`
- **DADO** una carpeta maestra con puntero, repositorios git y un `repo-specs/axiom.yaml` existente
- **CUANDO** se ejecuta `axiom init --topology multirepo --specs-repo repo-specs` sin roles ni `--force`
- **ENTONCES** ninguna nota propone `--force`
- **Y** si ese `axiom.yaml` no declara roles con repositorios de código, la nota propone editar su bloque `roles:`
- **Y** si ya los declara, no hay nota de repositorios git

### Requirement: `axiom init` Dice qué Proyecto Queda Activo en el Hub (RF-HUB-16)

Cuando `axiom init` registra el proyecto y lo marca como activo (RF-HUB-04, punto 3), su salida DEBE decir con texto explícito qué proyecto queda activo y que `axiom ui` sin `--path` lo abrirá. Si había otro proyecto activo, DEBE nombrarlo y dar la orden para volver a él (`axiom project switch <id>`). La salida NO DEBE limitarse a una marca junto a la ruta del registro.

#### Scenario: Había otro proyecto activo
- **DADO** el hub con el proyecto `anterior` activo
- **CUANDO** se ejecuta `axiom init --name nuevo`
- **ENTONCES** la salida dice `Proyecto activo del hub: nuevo (antes: anterior)`, que `axiom ui` sin `--path` abrirá este proyecto y `axiom project switch <id de anterior>`

#### Scenario: No había proyecto activo
- **DADO** un hub sin proyecto activo
- **CUANDO** se ejecuta `axiom init --name nuevo`
- **ENTONCES** la salida dice `Proyecto activo del hub: nuevo` sin ofrecer volver a ninguno

### Requirement: El Alta Confirma `axiom.yaml` en Local y se Avisa Mientras no Esté Versionado (RF-HUB-17)

Cuando el alta (por `axiom init` o por el dashboard) escribe un `axiom.yaml` dentro de un repositorio git (el de especificaciones en `multirepo`, el del proyecto en `monorepo-embedded`), DEBE confirmarlo en local con un commit que solo lleve ese fichero (lo que la persona tuviera preparado sigue preparado) y NUNCA DEBE hacer push: una nota del resultado DEBE nombrar el repositorio, la rama, el commit y la orden `git -C <repositorio> push`. Si el commit falla, el alta NO DEBE fallar: una nota DEBE dar las órdenes para confirmarlo y subirlo a mano. Fuera de git, o con el fichero ya versionado y sin cambios, no hay commit ni nota. Mientras `axiom.yaml` siga sin seguimiento en su repositorio git, `axiom sdd status` DEBE avisarlo en `notes` y `axiom doctor` DEBE avisarlo (estado de aviso, no de fallo), nombrando el fichero y la continuación; ninguno de los dos avisos bloquea.

#### Scenario: Alta multirepo con repositorio de specs git
- **DADO** una carpeta maestra con el repositorio git `repo-specs`
- **CUANDO** se ejecuta el alta multirepo con `--specs-repo repo-specs` y roles
- **ENTONCES** `repo-specs` tiene un commit que añade `axiom.yaml`, que queda limpio
- **Y** una nota da la orden `git -C <repo-specs> push` y no se ha hecho push

#### Scenario: El commit solo lleva `axiom.yaml`
- **DADO** un repositorio git con `otro.txt` preparado
- **CUANDO** se ejecuta el alta en él
- **ENTONCES** el commit del alta solo contiene `axiom.yaml`
- **Y** `otro.txt` sigue preparado

#### Scenario: Fuera de git no hay commit
- **DADO** una carpeta que no está en ningún repositorio git
- **CUANDO** se ejecuta el alta
- **ENTONCES** no hay commit ni nota de commit

#### Scenario: `status` y `doctor` avisan de un `axiom.yaml` sin versionar
- **DADO** un repositorio git con historia cuyo `axiom.yaml` está sin seguimiento
- **CUANDO** se ejecutan `axiom sdd status` y `axiom doctor`
- **ENTONCES** `notes` del status incluye un aviso que nombra `axiom.yaml`, el repositorio y las órdenes para confirmarlo y subirlo
- **Y** `doctor` da un aviso con remedio en la comprobación `project:config_versioned`
- **Y** ninguno de los dos bloquea ni cambia la ruta recomendada

#### Scenario: El status no lanza git para saberlo
- **DADO** el mismo repositorio
- **CUANDO** se ejecuta `axiom sdd status`
- **ENTONCES** el seguimiento se lee del índice de git sin lanzar procesos; un índice que no se puede interpretar (dividido, SHA-256) o inexistente no produce aviso

### Requirement: Unirse a un Proyecto ya Configurado sin Reconfigurar lo Compartido (RF-HUB-18)

Registrar una carpeta en el hub (`axiom project add`, `POST /api/projects/add`, `axiom init` o el alta automática del dashboard) DEBE tomar la topología del `axiom.yaml` efectivo de esa carpeta (directo o a través del puntero `.axiom-workspace`) cuando lo hay, y no la que proponga quien registra. Un nombre explícito DEBE guardarse siempre. Sin nombre explícito, una carpeta que no estaba registrada DEBE tomar el nombre de `workspace.name` de ese fichero, y una ya registrada DEBE conservar el nombre que tiene, salvo que esté vacío o sea el nombre de la carpeta (el valor por defecto), en cuyo caso pasa a `workspace.name`: el alta automática del dashboard al arrancar NO DEBE pisar el nombre que la persona dio en el hub. `axiom init` sin `--name` registra sin nombre explícito aunque el `axiom.yaml` que escribe lleve el de la carpeta. El alta automática del dashboard DEBE registrar también una carpeta maestra con puntero. `GET /api/projects/inspect?path=<carpeta>` DEBE describir, sin escribir nada, si la carpeta tiene una configuración efectiva y, si la tiene, su nombre, topología, repositorio de specs, roles, ruta del `axiom.yaml`, si declara integraciones y si ya está registrada. `POST /api/projects/add` DEBE admitir, además de las preferencias de worktree, los adaptadores que se instalan en modo workspace y el interruptor personal de autofetch. El modal de alta del panel DEBE detectar una carpeta configurada y pasar a modo «unirse»: muestra lo compartido en solo lectura, no pide topología, repositorio de specs ni roles, pide solo lo personal (nombre local, modo y raíz de worktrees, autofetch y adaptadores), registra con `POST /api/projects/add` y NO DEBE escribir `axiom.yaml`.
(Previously: sin nombre explícito el nombre era siempre `workspace.name`, también para una carpeta ya registrada, de modo que cada arranque del panel pisaba el nombre dado en el hub; y `axiom init` sin `--name` registraba el nombre de la carpeta)

#### Scenario: Un multirepo clonado se registra con su topología
- **DADO** una carpeta maestra con `.axiom-workspace` que apunta a un `axiom.yaml` multirepo
- **CUANDO** se registra con `axiom project add` sin `--topology`
- **ENTONCES** el hub guarda la topología `multirepo`

#### Scenario: El modal pasa a modo unirse
- **DADO** una carpeta clonada con `axiom.yaml`
- **CUANDO** el usuario la elige en el modal de alta
- **ENTONCES** el modal muestra la topología y los roles declarados en solo lectura
- **Y** al confirmar llama a `POST /api/projects/add` con las preferencias personales, sin tocar `axiom.yaml`

#### Scenario: Inspeccionar una carpeta sin configurar
- **DADO** una carpeta sin `axiom.yaml` ni puntero
- **CUANDO** el cliente envía `GET /api/projects/inspect` con esa ruta
- **ENTONCES** la respuesta dice que no está configurada y el modal sigue ofreciendo inicializarla

#### Scenario: El arranque del panel conserva el nombre del hub
- **DADO** un proyecto registrado con el nombre «Mi proyecto» y `workspace.name: ejemplo`
- **CUANDO** el panel arranca en su carpeta y lo da de alta sin nombre
- **ENTONCES** el hub sigue mostrando «Mi proyecto»

#### Scenario: El nombre de la carpeta cede ante `workspace.name`
- **DADO** un proyecto registrado con el nombre de su carpeta y `workspace.name: ejemplo`
- **CUANDO** se vuelve a registrar sin nombre
- **ENTONCES** el hub guarda el nombre `ejemplo`

#### Scenario: `init` sin `--name` sobre un `axiom.yaml` adoptado
- **DADO** una carpeta `clon` con un `axiom.yaml` cuyo `workspace.name` es `ejemplo`
- **CUANDO** se ejecuta `axiom init` en ella sin `--name`
- **ENTONCES** el hub registra el proyecto con el nombre `ejemplo`, no `clon`

### Requirement: El Alta Multirepo del Dashboard Declara los Repositorios y los Asigna a los Roles (RF-HUB-19)

Con la topología `multirepo`, el formulario de alta del dashboard DEBE ofrecer una lista de repositorios de código, cada uno con su ruta relativa a la carpeta del proyecto y un explorador de carpetas; la etiqueta de cada repositorio DEBE ser el nombre de su carpeta y NO DEBE escribirse en `axiom.yaml`. Una ruta absoluta, que salga de la carpeta del proyecto o repetida DEBE rechazarse antes de enviar. Cada rol DEBE elegir sus repositorios de esa lista (uno o varios, y un repositorio puede estar en varios roles), y un rol sin ninguno DEBE rechazarse. Sin roles, el formulario DEBE enviar el rol `fullstack` con todos los repositorios de la lista. Con roles, el formulario DEBE avisar, sin bloquear el alta, de los repositorios que no están en ningún rol. Con la lista vacía, el formulario DEBE comportarse como sin ella. El campo del repositorio de especificaciones DEBE ofrecer también el explorador de carpetas y guardar la ruta relativa a la carpeta del proyecto.

#### Scenario: Sin roles, todos los repositorios van a `fullstack`

- **DADO** el alta multirepo con los repositorios `api` y `web` y ningún rol
- **CUANDO** se envía
- **ENTONCES** el único rol enviado es `fullstack` con los repositorios `api` y `web`

#### Scenario: Un rol con varios repositorios y otro sin ninguno

- **DADO** los repositorios `api`, `worker` y `web`, el rol `back` con `api` y `worker` y el rol `front` sin repositorios
- **CUANDO** se envía
- **ENTONCES** el formulario rechaza el alta porque `front` no tiene repositorios

#### Scenario: Repositorio sin rol

- **DADO** los repositorios `api` y `web` y un único rol `back` con `api`
- **CUANDO** se revisa el formulario
- **ENTONCES** avisa de que `web` no está en ningún rol
- **Y** el alta se puede enviar

### Requirement: Los Subcomandos de `axiom project` Rechazan lo que no Conocen (RF-HUB-20)

`axiom project list`, `switch`, `remove` y `prune` no tienen opciones propias. Ante una opción desconocida o un argumento sobrante DEBEN salir con código 2 y un mensaje en español por la salida de error que lo nombre. Con `--help` o `-h` DEBEN mostrar su uso y salir con código 0. En ninguno de los dos casos DEBEN leer ni escribir el hub. `list` y `prune` no admiten argumentos; `switch` y `remove` admiten uno. Lo que sigue a `--` DEBE tratarse como argumento y no como opción.

#### Scenario: `prune --dry-run` no purga
- **DADO** un hub con un proyecto cuya carpeta ya no existe
- **CUANDO** se ejecuta `axiom project prune --dry-run`
- **ENTONCES** sale con código 2 y nombra `--dry-run`
- **Y** el fichero del hub queda idéntico

#### Scenario: La ayuda no tiene efectos
- **DADO** un hub con un proyecto cuya carpeta ya no existe
- **CUANDO** se ejecuta `axiom project prune --help`
- **ENTONCES** muestra el uso y sale con código 0
- **Y** el fichero del hub queda idéntico

#### Scenario: Un argumento sobrante no cambia el proyecto activo
- **DADO** un hub con los proyectos `uno`, activo, y `dos`
- **CUANDO** se ejecuta `axiom project switch dos tres`
- **ENTONCES** sale con código 2 y nombra `tres`
- **Y** `uno` sigue siendo el proyecto activo

