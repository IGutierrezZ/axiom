# Migrar a Axiom un proyecto que ya tiene su propio SDD

Esta guía es para equipos que ya trabajan con un SDD propio: agentes y skills de la casa, incrementos y bugs en carpetas con un `metadata.yml` y un estado, un registro maestro y una especificación en documentos. Explica en qué orden pasar a Axiom sin perder lo que está en marcha y sin que el sistema antiguo y Axiom se contradigan. El ejemplo sale de una prueba real de migración, con nombres inventados.

El detalle de cada orden está en el [Manual de Arranque y Operación](manual-de-inicio.md) y en [Uso y comandos](usage.md): aquí solo se cuenta qué hacer, en qué orden y por qué.

## Camino rápido

| Paso | Qué haces | Lo hace |
|---|---|---|
| 1 | [Alta del proyecto](#1-alta-del-proyecto) por CLI y push de `axiom.yaml` | quien mantiene el proyecto, una vez |
| 2 | [Instalación en cada puesto](#2-qué-se-versiona-y-qué-instala-cada-persona): puntero, `setup` y `doctor` | cada persona |
| 3 | [Aprobar los MCP del proyecto](#3-aprobar-los-mcp-del-proyecto) | cada persona |
| 4 | [Skills de dominio y convivencia con el SDD previo](#4-skills-de-dominio-y-convivencia-con-el-sdd-previo) | el equipo, una vez |
| 5 | [Modelo de ramas](#5-modelo-de-ramas-del-equipo) en `axiom.yaml` | el equipo, una vez |
| 6 | [Adoptar la spec por áreas](#6-adoptar-la-spec-por-áreas) | un cambio por área |
| 7 | [Convertir el trabajo en vuelo al retomarlo](#7-convertir-el-trabajo-en-vuelo-al-retomarlo) | quien retoma cada elemento |
| 8 | [Reescribir los alias del contexto técnico](#8-reescribir-los-alias-del-contexto-técnico) | el equipo, una vez |
| 9 | [Tareas que esperan un despliegue](#9-tareas-que-esperan-un-despliegue) | durante cada cambio |

Las reglas que más cuestan si se descubren tarde:

- **Nada de lo que escribe `setup` viaja por git en un multirepo.** Solo se comparten `axiom.yaml`, `openspec/` y la documentación del repositorio de specs.
- **Un área se adopta antes de convertir sus bugs.** Si no, cada bug crea requisitos nuevos que duplican los del documento antiguo.
- **No hay importador por lotes.** Cada incremento o bug se convierte cuando alguien lo retoma, y el original se marca como migrado.

## Ejemplo de referencia

```text
proyecto/                      carpeta maestra, no versionada
├── .axiom-workspace           puntero: config: repo-specs/axiom.yaml
├── repo-specs/                especificaciones (git): axiom.yaml, openspec/ y la spec antigua
│   ├── axiom.yaml
│   ├── openspec/
│   ├── requisitos/            spec antigua: 01-funcionales.md, reglas-de-negocio/…
│   └── context/               documentación técnica que se mantendrá
├── repo-api/                  código backend (git)
├── repo-web/                  código frontend (git)
├── repo-qa/                   pruebas E2E (git)
└── repo-sdd-previo/           el SDD propio: agentes, skills e instrucciones (git)
```

El SDD previo guarda sus incrementos (`US-1001`) y sus bugs (`BUG-2002`) en carpetas con un `metadata.yml` y un estado (Especificado, Planificado, En Desarrollo, En Validación…). Integra en `develop`, publica en `master` y sus ramas de código son `feature/<id>` y `fix/<id>`.

---

## 1. Alta del proyecto

Desde la carpeta maestra, una sola vez, quien mantiene el proyecto:

```bash
axiom init --name "Proyecto" --topology multirepo \
  --specs-repo repo-specs --integration-branch develop \
  --role backend=repo-api --role frontend=repo-web --role qa=repo-qa \
  --role-tech backend=dotnet --role-tech frontend=angular --role-tech qa=cypress
```

- **El CLI es la vía oficial y no pregunta nada.** Escribe `repo-specs/axiom.yaml` y `repo-specs/openspec/`, y deja en la maestra el puntero `.axiom-workspace`. El repositorio del SDD previo no es un rol: no lo declares con `--role`.
- **El alta confirma `axiom.yaml` con un commit local** que solo lleva ese fichero. El push es tuyo, y conviene hacerlo antes de publicar ningún cambio: lo que suba `axiom sdd publish` depende de esa configuración. Mientras siga sin versionar, `axiom sdd status` y `axiom doctor` lo avisan.
- **Comprueba la estructura** con `axiom workspace validate --path proyecto`. Avisa si la spec o un repositorio de rol no están en ningún repositorio git.
- **`.gates.lock`** (el cerrojo de `gates.yaml`) va solo a `.git/info/exclude`: no hace falta ignorarlo a mano.
- **Si el equipo trabaja con Azure DevOps, declara el plugin completo desde el alta**, aunque lo dejes desactivado mientras pruebas la migración. Sus tres claves obligatorias son `organization`, `project` y `team`:

  ```yaml
  integrations:
    azure-devops:
      enabled: false          # quítala (o pon true) al activar el plugin
      organization: <organization>
      project: <project>
      team: <team>
  ```

  Con `enabled: false`, `axiom workspace validate` no exige las claves obligatorias, así que un bloque sin `team` pasa la validación y solo falla al activar el plugin («`integrations.azure-devops.team` es obligatoria y falta»). El PAT nunca va en `axiom.yaml`. Detalle: [Integraciones con Trackers](manual-de-inicio.md#integraciones-con-trackers-integrations).

Las rutas de `roles` y `repositories` son relativas a la carpeta maestra; las de `technical_context`, relativas a la carpeta del `axiom.yaml` (`context/arquitectura.md`, no `repo-specs/context/arquitectura.md`). Detalle: [Para un Multirepo](manual-de-inicio.md#2-para-un-multirepo) y [Contexto Técnico](manual-de-inicio.md#contexto-técnico-technical_context).

## 2. Qué se versiona y qué instala cada persona

En un multirepo, `axiom setup` y `axiom sync` escriben en la carpeta maestra, que no es un repositorio. Ningún repositorio de código recibe nada.

| Fichero | Dónde | ¿Se versiona? | Por qué |
|---|---|---|---|
| `axiom.yaml` | repositorio de specs | **sí** | política compartida: roles, ramas, patrón de IDs, contexto técnico |
| `openspec/` | repositorio de specs | **sí** | spec viva y cambios; los publica `axiom sdd publish` |
| `.axiom-workspace` | maestra | no | puntero local; cada persona lo escribe |
| `.claude/`, `.github/`, `.agents/`, `.mcp.json` | maestra | no | agentes, skills, hooks y MCP del proyecto; los regenera `axiom sync`, que en un repositorio git los excluye en `.git/info/exclude` (salvo lo que el repositorio ya versione) |
| `.engram/config.json` | maestra | no | nombre del proyecto de Engram; `setup` lo crea si falta |
| `.axiom/state.json` | maestra | no | estado de la instalación; Axiom lo excluye en `.git/info/exclude` |
| `.claude/settings.local.json` | maestra | no | personal: directorios adicionales y MCP aprobados |

**`.mcp.json` lleva rutas de cada persona.** Con el plugin `azure-devops` activo, su entrada MCP lanza `node` con el punto de entrada instalado en `~/.axiom/mcp/azure-devops/<versión>/`, una ruta absoluta del HOME de quien ejecutó `sync`. En un monorepo, donde `.mcp.json` sí está dentro del repositorio, no lo versiones con esa entrada: cada persona lo regenera con `axiom sync`.

### Pasos de cada persona

1. Clona los repositorios dentro de su carpeta maestra con los mismos nombres.
2. Desde la maestra, ejecuta `axiom init --topology multirepo --specs-repo repo-specs`, sin `--force` ni `--role`. El alta adopta el `axiom.yaml` que ya trae `repo-specs`: no lo sobrescribe ni lo confirma, escribe solo el puntero `proyecto/.axiom-workspace` (`config: repo-specs/axiom.yaml`) y registra el proyecto en el hub. También puedes escribir ese puntero a mano. Con una versión de Axiom anterior a esta corrección, escríbelo a mano y no ejecutes `init`: sin el puntero, aquel alta no veía el `axiom.yaml` del repositorio de specs y escribía uno nuevo encima.
3. Si escribiste el puntero a mano, registra el proyecto en el hub: `axiom project add <ruta de proyecto/>` (o desde `axiom ui`). Tus preferencias personales de worktree (`--worktree-mode`, `--worktree-root`) se fijan con cualquiera de las dos órdenes.
4. Desde la maestra: `axiom setup --agent claude-code,vscode-copilot`.
5. Ejecuta `axiom doctor` y resuelve sus avisos de proyecto:
   - `project:mcp_approval`: MCP del proyecto sin aprobar (paso 3 del camino rápido);
   - `project:git_identity`: falta `user.name` o `user.email` en algún repositorio, y las compuertas quedarían firmadas por `cli`;
   - `project:code_workspace`: un `.code-workspace` junto a la maestra no la incluye entre sus raíces, y Copilot no vería las instrucciones, los agentes ni los MCP de Axiom. Abre la maestra o añádela como primera carpeta del `.code-workspace`;
   - `project:legacy_sources`: una entrada de `sdd.legacy_sources` que no existe o sale del workspace. Corrígela o retírala. La carpeta del legado con más de 2000 ficheros y sus binarios no son avisos: la comprobación los muestra como información y pasa.

En multirepo, `setup` también añade a `.claude/settings.local.json` la raíz de los worktrees y los repositorios que quedan fuera de la maestra, para que una sesión abierta en la maestra trabaje en ellos sin pedir permiso en cada acceso.

## 3. Aprobar los MCP del proyecto

Claude Code no carga los servidores MCP del `.mcp.json` de un proyecto hasta que la persona los aprueba. Sin aprobarlos, la sesión arranca sin ellos: por ejemplo, sin `context7`, aunque Engram aparezca porque está en la configuración global.

- `axiom doctor` lo detecta (`project:mcp_approval`) y nombra los servidores pendientes.
- Apruébalos en una sesión del proyecto con `/mcp`, o añádelos a `enabledMcpjsonServers` en `.claude/settings.local.json`.
- En VS Code, el `.mcp.json` depende de la confianza del espacio de trabajo (Workspace Trust), que `setup` ya avisa al instalar.
- En Copilot CLI depende de que confíes en la carpeta al abrirlo, y `axiom doctor` no lo comprueba: [GitHub Copilot CLI](agents.md#github-copilot-cli).
- Si Claude Code avisa de que `engram` está definido en el ámbito de usuario y en el de proyecto, es lo esperado en un multirepo: la de proyecto fija el proyecto de Engram con `--project`. Qué comprobar y cuándo importa: [Dos definiciones de Engram en Claude Code](engram.md#dos-definiciones-de-engram-en-claude-code-es-lo-esperado).

## 4. Skills de dominio y convivencia con el SDD previo

El SDD previo trae dos cosas distintas: un **proceso** (agentes, estados, órdenes sobre el tracker) que Axiom sustituye, y un **conocimiento de dominio** (convenciones .NET, Angular, Cypress, reglas de negocio) que conviene conservar.

### Conservar las skills de dominio con `skill_roots`

1. Clasifica las skills del SDD previo: las de proceso (ciclo de estados, cierre de incrementos, escritura en el tracker) se retiran; las de dominio se conservan.
2. Declara en `axiom.yaml` las carpetas que las contienen, relativas a la carpeta maestra:

   ```yaml
   workspace:
     skill_roots:
       - "repo-sdd-previo/.github/skills/back"
       - "repo-sdd-previo/.github/skills/front"
       - "repo-sdd-previo/.github/skills/shared"
   ```

3. Ejecuta `axiom sync` y comprueba que el índice de skills de `AGENTS.md` las lista.

Tres detalles que evitan sorpresas:

- **Un solo nivel.** El registro lee `<raíz>/<skill>/SKILL.md`. Si las skills están agrupadas por categorías (`skills/back/<skill>/`), declara cada categoría, no la carpeta `skills/`.
- **Sin duplicados.** Si el SDD previo repite las mismas skills en `.github/skills` y en `.agents/skills`, declara solo una de las dos: con ambas, cada skill se indexa dos veces.
- **La propuesta automática incluye el SDD previo.** `setup` y `sync` proponen las rutas sin declarar de todos los repositorios del proyecto, también de los repositorios git de la carpeta maestra que no son de rol, como `repo-sdd-previo/`, y lo hacen categoría a categoría. Es solo una nota: revisa la lista, quita las carpetas de proceso y los duplicados, y copia el resto a `axiom.yaml`.

`setup` y `sync` filtran además las skills genéricas por `roles.*.tech`: `go-testing` solo se instala si algún rol declara `go`. Detalle en [El Archivo de Configuración Maestro](manual-de-inicio.md#6-el-archivo-de-configuración-maestro-axiomyaml).

### Que el SDD previo no dé órdenes contrarias

Las instrucciones del SDD previo (`CLAUDE.md`, `.github/copilot-instructions.md`, sus agentes) siguen vivas si alguien abre su repositorio. Suelen ordenar justo lo contrario que Axiom: un ciclo propio de estados, escribir en el tracker, «git solo lectura».

- **Abre las sesiones de agente en la carpeta maestra**, nunca en `repo-sdd-previo/`.
- **En VS Code, abre la maestra** o ponla como primera carpeta del `.code-workspace`; `doctor` avisa si no está entre sus raíces.
- **Retira o neutraliza las instrucciones de proceso** del SDD previo cuando el equipo empiece a trabajar con Axiom, por ejemplo con una primera línea que remita a Axiom. Las skills de dominio declaradas en `skill_roots` no se ven afectadas.
- **Que sus lanzadores y agentes dejen de tocar lo migrado** (véase el [paso 7](#7-convertir-el-trabajo-en-vuelo-al-retomarlo)).

## 5. Modelo de ramas del equipo

Declara en `axiom.yaml` el modelo que el equipo ya usa, para que `axiom branch ensure` cree las ramas con los nombres de siempre:

```yaml
git:
  integration_branch: develop   # donde se integra
  main_branch: master           # donde se publica
  promotion: release            # la rama sale de develop; el paso a master es de la release
  branch_prefix: feature
repositories:
  - path: repo-specs
    integration_branch: main    # el repositorio de specs trabaja en su propia rama
  - path: repo-qa
    integration_branch: master
```

Para reproducir nombres como `feature/TASK-3003` o `fix/2002`, usa `branch_template` (en `git:`, en una entrada de `repositories:` o en un rol). Sus variables y su precedencia están en [Plantillas de nombre de rama](usage.md#plantillas-de-nombre-de-rama-branch_template).

**`{task_ref}`, `{ref}` y `{kind}` dependen del plugin de work items** (por ejemplo, `azure-devops`).

| Variable | Sale de | Sin el plugin de work items |
|---|---|---|
| `{task_ref}` | la Task del rol (`axiom integrations tasks create` o `bind`) | no se resuelve: la rama del rol queda pendiente |
| `{ref}` | el work item de origen (`axiom change start --from`) | no se resuelve: `ensure` se niega sin crear nada |
| `{kind}` | el perfil del work item de origen (`fix` si es un bug) | `feature`, salvo que el primer `ensure` lleve `--kind fix` |
| `{change}`, `{slug}`, `{prefix}` | el nombre del cambio y la política | funcionan siempre |

`integrations tasks create` y `bind` exigen el plugin activo; con `enabled: false` responden `not_applicable`. Mientras el plugin esté desactivado (por ejemplo, mientras se prueba la migración), usa una plantilla con `{change}` o `{slug}`, o fija el nombre en el primer `ensure` con `axiom branch ensure --change <cambio> --branch feature/TASK-3003`, antes de sellar. Un `--branch <rama>` sin cualificar vale para todos los repositorios de código del plan: con dos repositorios de rol, los dos reciben ese nombre. Para nombrarla en uno solo, usa `--branch <repo>=<rama>` (repetible), donde `<repo>` es el nombre base de la ruta declarada en `axiom.yaml` (`repo-api` para `apps/repo-api`), no la ruta.

Sin work item, un bug se declara en el primer `ensure`, antes de sellar: `axiom branch ensure --change <cambio> --kind fix` da `{kind}` = `fix` y el kickoff lo congela. Con work item manda su tipo, y un `--kind` que lo contradice se rechaza con `plan_conflict` sin crear nada.

## 6. Adoptar la spec por áreas

La spec antigua pasa a `openspec/specs/` con cambios de adopción, **uno por área**: un documento o una carpeta. Un solo cambio para todo el repositorio no es revisable ni pasa `adopt check`. El procedimiento completo está en [Adopción de Requisitos Previos](manual-de-inicio.md#adopción-de-requisitos-previos-axiom-archive-adopt); aquí va el orden.

### Antes del primer cambio

1. **Declara todas las series de identificadores** del legado en `sdd.id_pattern`, con la canónica primero. `axiom archive adopt scan` propone la lista con una plantilla por esquema que encuentra (la más frecuente primero) y `adopt check` pide la que falte sin repetir las ya declaradas. Los identificadores nuevos siguen la canónica:

   ```yaml
   sdd:
     id_pattern:
       - "RF-<DOM>-<NNN>"   # canónica
       - "RF-<n>-<NN>"      # requisitos por historia: RF-1001-01
       - "NFR-<NNN>"
     legacy_sources:
       - "requisitos/"
   ```

2. **Declara en `sdd.legacy_sources` todo el legado aún no adoptado.** Así la numeración de cualquier cambio nuevo salta los identificadores que ya usa el documento antiguo y no los repite. Cuando un área se adopta, retira su ruta de la lista. El legado se lee entero: todo fichero de texto de hasta 32 MiB aporta sus identificadores, sin el tope de 2000 ficheros ni el filtro de nombre de `adopt scan`, y sin las rutas de `technical_context`; la ruta no admite ancla `#`. Un binario (`.docx`, `.pdf`, imágenes) y un fichero de más de 32 MiB no se leen: `archive integrate` y `sdd archive-integrate` lo avisan con una línea `Aviso: ...` (por stdout en texto, por stderr con `--json`, de modo que el JSON de stdout sigue siendo válido) y nunca bloquean el archivo; convierte ese documento a texto o divídelo si sus requisitos deben ocupar números.
3. **Decide las áreas.** El alta desde el panel (`axiom ui`) propone una por carpeta o documento, con su nombre de cambio (`adopcion-<área>`). Un documento de más de 2 MiB es un área por sí mismo.

### Cada área

1. Abre un cambio SDD de adopción. En multirepo, séllalo con el rol reservado `spec-only`, que no toca ningún repositorio de código: `axiom sdd kickoff seal --change adopcion-planificacion --role spec-only …`.
2. Inventaría solo esa área:

   ```bash
   axiom archive adopt scan --source requisitos/reglas-de-negocio/planificacion.md --change adopcion-planificacion
   ```

   Si varias áreas comparten un documento, acota por sección con `--source "documento.md#ancla"` (la sección llega hasta el siguiente encabezado de nivel igual o superior, con sus subsecciones). El escaneo excluye por defecto `context/`, informes, planes y ADR. Si supera 2000 ficheros candidatos, se niega y explica cómo acotar con `--source` o `--exclude`.
3. `sdd-spec` escribe la delta; `axiom archive adopt check --change <cambio>` comprueba forma y cobertura **solo dentro del área**. Si el proyecto activa documentos tipados en `sdd.spec_documents`, el glosario y el modelo de datos del legado se migran como entradas `## ADDED Entries` de `specs/<capacidad>/glosario.md` y `modelo-datos.md`, con su `Origen:`, en lugar de descartarse; `adopt scan` propone el tipo de cada unidad (`kind`) y `adopt check` rechaza un tipo no activado. Activar los tipos es decisión de la persona.
4. En la compuerta `spec`, una persona aprueba que la migración es fiel al documento. Ninguna orden juzga la fidelidad.
5. Archiva el cambio y retira el área de `sdd.legacy_sources`.
6. Consulta el avance con `axiom archive adopt status`: por documento, cuántas unidades están adoptadas (con su cambio y requisito), descartadas o pendientes. Solo lee, sale con `0` aunque quede lo pendiente (es progreso, no un fallo) y solo cuenta cambios archivados y la spec viva, de modo que el área de un cambio sin archivar aparece pendiente hasta el archivado. Un ancla adoptada que ya no existe en el documento sale como aviso: no reordenes ni renombres los encabezados del legado mientras lo adoptas.

### El área antes que sus bugs

Un bug que «restaura» un requisito usa la ruta «requisito existente» del perfil de bug: no lleva delta y sus tareas citan el requisito con `Cubre: RF-PLA-004`. Esa ruta solo existe si el requisito ya está en `openspec/specs/`.

Si conviertes un bug de un área sin adoptar, solo queda la ruta con delta: el bug crea una capacidad y requisitos nuevos que duplican los del documento antiguo, y dos bugs de la misma área pueden crear la misma capacidad por separado. **Adopta el área primero.** Detalle de las tres rutas: [Modo ISO y Perfil de Bug](manual-de-inicio.md#modo-iso-y-perfil-de-bug-sdd).

## 7. Convertir el trabajo en vuelo al retomarlo

No hay importador por lotes. Cada incremento o bug se convierte en un cambio de Axiom **cuando alguien lo retoma**, no antes. Lo que nadie toca sigue en el sistema antiguo hasta que se retome o se cierre.

### Qué hacer según el estado del original

| Estado en el SDD previo | Qué hacer al retomarlo |
|---|---|
| Implementado, Integrado | Nada que convertir: basta con que su área esté adoptada. |
| Borrador, Especificado | Volver a especificar como cambio nuevo; el documento antiguo es solo una entrada. |
| Planificado, En Desarrollo, En Validación | Convertir reaprovechando lo hecho: requisitos, criterios de aceptación, diseño y la rama de código si existe. |

### Procedimiento para un elemento

Ejemplo: `BUG-2002`, «En Desarrollo», con el arreglo en la rama `fix/2002` de `repo-api`, sin fusionar.

1. **Comprueba que su área está adoptada** ([paso 6](#el-área-antes-que-sus-bugs)). Si no, adóptala antes.
2. **Abre el cambio.** Con el plugin de work items activo, desde el work item: `axiom change start --from <id>`. Sin él, con un nombre propio (`bug-2002-calculo-de-turnos`). Sin work item y con una plantilla que use `{kind}`, pasa `--kind fix` en el primer `ensure` para que la rama sea `fix/…`.
3. **Si ya hay rama de código, adóptala en el primer `ensure`, antes de sellar:**

   ```bash
   axiom branch ensure --change bug-2002-calculo-de-turnos --branch fix/2002
   ```

   Si la rama no está en local pero sí `origin/fix/2002` (tras `fetch`), `ensure` la adopta con seguimiento, sin moverla, siempre que comparta historia con la base; si no la comparte, se niega con `branch_not_from_base` sin crear nada. Pasarla después de sellar solo cambia ese checkout, y quien retome el cambio tendría que repetir `--branch`. Si la rama solo existe en un repositorio, nómbrala solo en él con `--branch repo-api=fix/2002`: antes de sellar se admite cualquier repositorio de código que declaren los roles, por el nombre base de su ruta, y la excepción pasa a la instantánea del kickoff. No hay `--adopt-branch` por rol: un repositorio con un único rol no lleva sufijo, así que `--branch` también vale con `--role <rol>`; en uno con dos o más roles, la rama indicada es la de seguimiento y las de rol derivan como `<rama>-<rol>`.
4. **Si la rama arrastra commits ajenos al cambio,** no la adoptes: deja que `ensure` cree la rama del cambio desde la base y trae solo el arreglo con `git cherry-pick -x <sha>`. Si el commit original no cumple la política de mensajes del equipo (por ejemplo, un *trailer* de coautoría que el proyecto prohíbe), añade `-e` y corrígelo.
5. **Sella con el origen legado:** `--legacy-ref legacy:BUG-2002` en `axiom sdd kickoff seal`, junto con los roles que toque el cambio. Queda como `legacy_ref` en `kickoff.yaml` y `axiom sdd status` lo muestra como `legacyRef`.
6. **Dale al agente la carpeta del original** como entrada de las fases `spec`, `design` y `tasks`. Lo que no tiene sitio en Axiom (severidad, prioridad, sprint, historial de estados) se queda en el tracker. No copies capturas ni ficheros con datos personales al cambio.
7. **Marca el original como migrado.** El sellado lo recuerda, pero no lo hace por ti. Por ejemplo:
   - `metadata.yml`: estado «Migrado a Axiom» y la ruta `openspec/changes/bug-2002-calculo-de-turnos`;
   - el registro maestro: la misma marca en su fila;
   - el tracker: un comentario con el nombre del cambio.

   Si el original vive bajo `sdd.legacy_sources`, su marcado es documentación del cambio: `axiom sdd publish --change <cambio>` lo confirma con los documentos del cambio y lo sube con ellos, también si ya lo confirmaste tú, sin `code_commits_unpublished` y sin subir la rama a mano. Fuera de las rutas declaradas en `sdd.legacy_sources` cuenta como código y lo subes tú.
8. **Que el sistema antiguo deje de tocarlo.** Si sus lanzadores o agentes recorren los estados, haz que ignoren «Migrado a Axiom». Así no hay dos fuentes de estado.

## 8. Reescribir los alias del contexto técnico

Un SDD previo suele usar en su documentación técnica rutas lógicas que sus agentes traducían, por ejemplo `src/…` en lugar de `repo-api/src/…`. Axiom no admite alias: cada modo del contexto técnico solo declara `entry` y `paths`, y cada agente tendría que adivinar la equivalencia.

1. Declara el contexto en `technical_context` con rutas relativas a la carpeta de `axiom.yaml` (`context/arquitectura.md`).
2. Busca los alias en esos documentos (`src/`, `app/`…) y sustitúyelos por la ruta real desde la carpeta maestra (`repo-api/src/…`), que es desde donde trabajan los agentes.
3. Hazlo como un cambio propio, antes del primer cambio SDD que actualice ese contexto: el archivado de cada cambio lo edita con su delta (`context-impact.md`) y no conviene mezclar las dos cosas.
4. Si un documento está declarado como `reference`, ninguna fase lo modificará. Reescríbelo igualmente a mano o, si no puedes tocarlo, escribe la tabla de equivalencias en el `entry`, que es lo primero que lee el agente.

## 9. Tareas que esperan un despliegue

Una tarea que solo se puede hacer con un entorno desplegado (una prueba E2E contra preproducción) se **difiere**, no se borra:

```markdown
- [ ] QA-08 Ejecutar el escenario E2E contra preproducción [diferida: despliegue]
```

- **Deja la casilla sin marcar** y añade `[diferida: <motivo>]` (o `[deferred: <motivo>]`). El motivo es obligatorio.
- La tarea sigue en el total del plan, pero no cuenta como pendiente: `role-apply`, verify y el archivo no se quedan esperando.
- `axiom sdd status` la lista en `taskProgress.deferredTasks` como `pending`. Pasa a `closed` cuando la compuerta `integration` se aprueba con `--evidence-kind deployment --evidence "<entorno o URL>"`. Con `pr_merged` o `attestation` sigue pendiente, y el informe de archivo la lista como tal.
- **Nunca quites la casilla para diferirla.** La línea se convierte en texto suelto que ningún recuento, informe ni archivo recuerda.

---

## Lista de comprobación

- [ ] `axiom.yaml` está commiteado y subido en el repositorio de specs.
- [ ] Cada persona tiene el puntero `.axiom-workspace`, ha ejecutado `axiom setup` y `axiom doctor` no da avisos de proyecto.
- [ ] Los MCP del proyecto están aprobados en Claude Code.
- [ ] Las skills de dominio están en `skill_roots`, sin duplicados, y las instrucciones de proceso del SDD previo están retiradas o neutralizadas.
- [ ] `git:`, `repositories:` y `branch_template` reproducen el modelo de ramas, y ninguna plantilla depende de `{task_ref}` o `{ref}` mientras el plugin esté desactivado.
- [ ] `sdd.id_pattern` lista todas las series (las plantillas que propone `adopt scan`) y `sdd.legacy_sources` todo el legado sin adoptar.
- [ ] `axiom archive adopt status` no lista avisos de anclas desaparecidas y sus pendientes coinciden con las áreas que aún declara `sdd.legacy_sources`.
- [ ] El área de cada bug está adoptada antes de convertirlo.
- [ ] Cada elemento convertido lleva `legacy_ref` y el original está marcado como migrado.
- [ ] El contexto técnico no usa alias.

## Límites conocidos

- **Sin importador por lotes.** La conversión es manual, elemento a elemento, al retomarlo.
- **El área mínima es una sección de un documento.** `--source documento#ancla` acota el inventario a un encabezado H1–H3 y sus subsecciones; no se puede acotar por debajo de un encabezado H3.
- **Sin `--adopt-branch` por rol.** `--branch <repo>=<rama>` nombra la rama de un repositorio, no de un rol: en un repositorio con dos o más roles es la de seguimiento y las de rol derivan como `<rama>-<rol>`. `ensure` comprueba que una rama adoptada de `origin` comparta historia con la base (`branch_not_from_base`), pero no que contenga su último commit.
- **Sin alias en el contexto técnico.** Las rutas lógicas se reescriben.
- **Lo que escribe `setup` no se comparte en un multirepo.** Cada persona repite los [pasos de cada persona](#pasos-de-cada-persona).
