# Especificación Viva: Gobernanza del Índice Unificado de Skills

> **Dominio:** `axiom-skills-index-governance`  
> **Versión Canónica:** 1.1.0  
> **Estado:** Vigente  
> **Idioma:** Español (Castellano peninsular)

---

## 1. Capacidad: `axiom-skills-index-governance`

Gobernanza del catálogo de habilidades (skills) de agentes en tres destinos sincronizados desde un único escaneo (`.atl/skill-registry.md`, sección gestionada `## Skills` en `AGENTS.md` y tópico persistente en Engram MCP), con una vista completa para el registro local y una vista versionada para los destinos compartidos, soporte de adopción atómica mediante marcadores canónicos y gancho no transaccional tras promociones en `autoskill`.

### Requirement: Superficie CLI del índice de skills (RF-SKI-01)

El sistema DEBE exponer el subcomando `axiom skill index <refresh|list>` dentro del grupo `axiom skill`, diferenciando claramente en ayuda y ejecución entre `skill list` (skills activas y buzón de autoskill) y `skill index list` (inventario unificado indexado).

#### Scenario: Consulta del índice desde CLI
- **DADO** un workspace con skills instaladas y globales
- **CUANDO** el usuario ejecuta `axiom skill index list`
- **ENTONCES** se muestra la lista formateada con nombre, ámbito (`project`/`user`) y ruta de cada skill

---

### Requirement: Regeneración unificada en tres destinos desde un único escaneo (RF-SKI-02)

La ejecución de `axiom skill index refresh` DEBE escanear las skills una sola vez, construir a partir de ese escaneo dos vistas y actualizar atómicamente:
1. El registro local en disco `.atl/skill-registry.md` (ignorado por git), con la **vista completa**: todas las skills escaneadas, incluidas las de ámbito usuario (`$HOME`, con rutas absolutas) y las copias locales que generan los agentes.
2. La sección delimitada `## Skills` en el archivo `AGENTS.md` de la raíz del workspace, con la **vista versionada** y rutas relativas al workspace.
3. El tópico de persistencia `skill-registry` en Engram MCP mediante cliente stdio acotado, con la misma **vista versionada**.

`AGENTS.md` se versiona y lo consumen todos los colaboradores, por lo que su contenido DEBE ser el mismo en cualquier clon. Una skill pertenece a la vista versionada si, y solo si, se cumplen a la vez estas dos condiciones:
- Su `SKILL.md` está dentro del workspace. Las skills de ámbito usuario y las raíces absolutas o con `../` fuera del workspace solo figuran en la vista completa.
- Git no la ignora, según `git check-ignore` sin `--no-index`: un fichero rastreado por git dentro de un directorio ignorado cuenta como versionado.

Las entradas no versionables DEBEN descartarse antes de deduplicar por nombre, de modo que, si una skill existe como copia versionada y como copia ignorada, figure la versionada. La deduplicación se aplica por separado a cada vista.

La clasificación DEBE hacerse con una única invocación de git por regeneración. Cuando git no esté disponible, el directorio no sea un repositorio o git no dé respuesta (error, binario ausente o tiempo agotado), NO DEBE aplicarse filtro de git y toda skill situada dentro del workspace DEBE contar como versionable. Un fallo de git NO DEBE ser nunca fatal ni impedir la regeneración.

La huella de caché DEBE incorporar qué entradas son versionables, de modo que un cambio de versionabilidad (por ejemplo, editar `.gitignore`) provoque la regeneración sin necesidad de `--force`.

Un fallo de conexión con Engram MCP NO DEBE impedir la actualización de los destinos locales en disco ni producir un código de salida fallido.

#### Scenario: Regeneración exitosa en los tres destinos
- **DADO** el workspace con agentes y servidor Engram activo
- **CUANDO** se invoca `axiom skill index refresh`
- **ENTONCES** los tres destinos reflejan el conjunto actual de skills que les corresponde según su vista
- **Y** el comando retorna código de salida `0`

#### Scenario: Copia local ignorada excluida de AGENTS.md y conservada en el registro local
- **DADO** un repositorio git que ignora `.claude/` y una skill `local-only` presente únicamente en `.claude/skills/local-only/`
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** `.atl/skill-registry.md` lista `local-only`
- **Y** ni la sección `## Skills` de `AGENTS.md` ni el tópico de Engram la listan

#### Scenario: La copia versionada prevalece sobre la copia ignorada
- **DADO** la skill `go-testing` en un directorio versionado (`internal/assets/skills/go-testing/`) y una copia con otra descripción en `.claude/skills/go-testing/`, ignorada por git
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** `AGENTS.md` y el tópico de Engram listan `go-testing` con la ruta relativa `internal/assets/skills/go-testing/SKILL.md` y la descripción de la copia versionada
- **Y** la sección `## Skills` queda byte a byte idéntica con o sin la copia ignorada presente

#### Scenario: Skill de ámbito usuario solo en el registro local
- **DADO** una skill instalada en el directorio de usuario (`$HOME/.claude/skills/personal/`)
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** `.atl/skill-registry.md` la lista con ámbito `user` y ruta absoluta
- **Y** `AGENTS.md` y el tópico de Engram no la listan, porque su `SKILL.md` está fuera del workspace

#### Scenario: Fichero ignorado pero rastreado cuenta como versionado
- **DADO** una skill bajo un directorio que `.gitignore` ignora, cuyo `SKILL.md` está rastreado por git
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** `AGENTS.md` y el tópico de Engram la listan con su ruta relativa al workspace

#### Scenario: Directorio sin git o sin respuesta de git
- **DADO** un workspace que no es un repositorio git, o en el que git no está disponible o agota el tiempo de espera
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** toda skill situada dentro del workspace figura en `AGENTS.md` y en el tópico de Engram con su ruta relativa, y las situadas fuera del workspace siguen sin figurar
- **Y** el comando retorna código de salida `0`

#### Scenario: Editar .gitignore invalida la caché
- **DADO** un refresco previo en el que una skill de `.claude/skills/` figuraba en `AGENTS.md` porque git no la ignoraba
- **CUANDO** se añade `.claude/` a `.gitignore` y se ejecuta `axiom skill index refresh` sin `--force`
- **ENTONCES** la huella de caché cambia y los destinos se regeneran
- **Y** `AGENTS.md` y el tópico de Engram dejan de listar la skill, mientras que `.atl/skill-registry.md` la conserva

---

### Requirement: Reemplazo atómico y marcado de ## Skills en AGENTS.md (RF-SKI-03)

La sección `## Skills` de `AGENTS.md` DEBE delimitarse por los marcadores canónicos:
```markdown
<!-- axiom:skills-index -->
## Skills

| Skill | Trigger / description | Scope | Path |
| --- | --- | --- | --- |
...
<!-- /axiom:skills-index -->
```
El motor `filemerge.InjectMarkdownSection` DEBE operar de forma atómica sobre el bloque, preservando intacto el resto de secciones del documento y elevando marcadores legados si estuvieran presentes.

#### Scenario: Idempotencia en la sustitución de marcadores
- **DADO** un `AGENTS.md` con marcadores canónicos
- **CUANDO** se regenera el índice consecutivamente sin cambios de skills
- **ENTONCES** el archivo permanece byte a byte idéntico
- **Y** ninguna sección circundante se altera

---

### Requirement: Disparo automático del índice desde autoskill (RF-SKI-04)

Cuando el gestor de autoskills apruebe una propuesta (`Manager.Approve`), el sistema DEBE disparar automáticamente la regeneración del índice unificado para que la nueva skill esté disponible de inmediato en todos los destinos. El gancho DEBE ser no transaccional: un eventual fallo de indexación DEBE emitirse como aviso y no debe revertir la promoción completada. Descartar una propuesta (`Reject`) NO DEBE disparar la regeneración.

#### Scenario: Aprobación de skill promueve e indexa
- **DADO** una skill candidata en el buzón transitorio
- **CUANDO** se aprueba con `axiom skill approve <nombre>`
- **ENTONCES** la skill se mueve a `skills/<nombre>/`
- **Y** el índice se actualiza automáticamente

---

### Requirement: Compatibilidad del verbo skill-registry (RF-SKI-05)

El verbo `axiom skill-registry <refresh|list>` DEBE conservarse plenamente operativo y con compatibilidad byte a byte en flags, salida primaria y formato JSON, delegando en el motor unificado de `skill index`.

#### Scenario: Invocación por scripts externos
- **DADO** un plugin que invoca `axiom skill-registry refresh --quiet --no-gitignore`
- **CUANDO** se ejecuta la orden
- **ENTONCES** el comando se procesa con éxito con código de salida `0`

---

### Requirement: Raíces de skills declaradas en axiom.yaml (RF-SKI-06)

El archivo `axiom.yaml` PUEDE declarar `workspace.skill_roots`: una lista de directorios versionados, relativos a la raíz del workspace, que contienen skills canónicas fuera de `skills/` (por ejemplo, `internal/assets/skills`). El escaneo de RF-SKI-02 DEBE recorrerlos inmediatamente después de `skills/` y antes de los directorios propios de cada agente (`.claude/skills`, `.gemini/skills`, etc.), de modo que, ante un nombre duplicado, prevalezca la copia declarada.

Cada entrada DEBE ser una ruta relativa que permanezca dentro del workspace. Las rutas absolutas (incluidas `/x`, `\x`, `C:\x`, `C:x` y UNC), las que salen del workspace (`..`, `../x`), la ruta `.` y la cadena vacía NO DEBEN escanearse, y `axiom workspace validate` DEBE reportar cada una como error. La ausencia de la clave NO DEBE alterar el comportamiento del escaneo.

#### Scenario: La raíz declarada prevalece sobre la copia de un agente
- **DADO** un `axiom.yaml` con `workspace.skill_roots: ["internal/assets/skills"]` y la misma skill también en `.claude/skills/`
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** la ruta indexada de la skill es la de `internal/assets/skills/`
- **Y** la copia de `.claude/skills/` no altera `AGENTS.md`

#### Scenario: Raíz declarada inválida
- **DADO** un `axiom.yaml` con `workspace.skill_roots: ["../fuera", "/abs", "."]`
- **CUANDO** se ejecuta `axiom workspace validate`
- **ENTONCES** se reporta un error por cada una de las tres entradas y el espacio de trabajo no es conforme
- **Y** `axiom skill index refresh` las ignora sin fallar
### Requirement: Saneamiento del Preset Predeterminado de Skills (RF-SKI-07)

El conjunto de skills que Axiom instala por defecto DEBE contener únicamente skills de producto para usuarios, segregando las skills de colaboración interna del repositorio (`contributorSkills`).
(Previously: hablaba del «preset básico»; C-08-f sustituye los presets por un conjunto por defecto. Trasladado desde REQ-18.5 de `rdd-decoupling-v3-stability`, retirada con RDD (C-01-e).)

#### Scenario: Inspección del conjunto de skills por defecto

- **DADO** el catálogo de skills en `internal/components/skills`
- **CUANDO** se consulta el conjunto de skills por defecto
- **ENTONCES** contiene únicamente skills fundacionales de producto y excluye las de contribución interna

### Requirement: Skills de Stack Según `roles.*.tech` y Propuesta de `skill_roots` (RF-SKI-08)

En ámbito workspace, cuando la selección no nombra skills (`--skills` ni una lista persistida), `setup` y `sync` DEBEN leer `roles.*.tech` de `axiom.yaml` y omitir del conjunto por defecto las skills de stack que ninguna tecnología declarada pide: `go-testing` solo se instala si algún rol declara `go` o `golang`, sin distinguir mayúsculas. Sin tecnologías declaradas, o sin `axiom.yaml` legible, DEBE instalarse el conjunto por defecto completo. Una lista de skills explícita NO DEBE filtrarse. Además, la salida de `setup` y `sync` DEBE proponer para `skill_roots` cada carpeta con skills (`<carpeta>/<skill>/SKILL.md`) que el registro no indexa y `workspace.skill_roots` no declara. El registro solo lee `skills/` del repositorio de specs y de los de rol: sus carpetas de agente se incorporan al índice declarándolas en `workspace.skill_roots`, que es el camino oficial, y NO DEBEN leerse sin declararlas. Se examinan el repositorio de specs, los de rol, las entradas de `repositories:` y, en `multirepo`, cada repositorio git situado directamente bajo la carpeta maestra; en cada uno, las carpetas de agente (`.github/skills`, `.claude/skills`, `.agents/skills`, `.opencode/skills`, `.cursor/skills`, `.gemini/skills`, `.codex/skills`) y, si el repositorio no es el de specs ni uno de rol, `skills/`. En la propia carpeta maestra, en cualquier topología, se examinan `skills/` y esas carpetas de agente. Como el registro lee un solo nivel, las skills agrupadas por categorías (`<carpeta>/<categoría>/<skill>/SKILL.md`) DEBEN proponerse categoría a categoría; en la maestra solo se proponen categorías, porque el registro ya indexa sus skills directas. NO DEBE proponerse una carpeta cuyas skills ya indexa el registro por nombre desde las carpetas del proyecto, raíces declaradas incluidas (las skills de usuario no cuentan), y, entre dos carpetas sin declarar con las mismas skills, DEBE proponerse solo la primera en el orden de examen. La propuesta es informativa: NO DEBE modificar `axiom.yaml`.

#### Scenario: Proyecto sin Go

- **DADO** un `axiom.yaml` cuyos roles declaran `tech: ["angular", "typescript"]` y `tech: ["dotnet"]`
- **CUANDO** se ejecuta `axiom setup` sin `--skills`
- **ENTONCES** no se instala `go-testing` y sí el resto del conjunto por defecto
- **Y** un `axiom sync` posterior tampoco lo instala

#### Scenario: Skills propias sin declarar

- **DADO** el mismo proyecto con `Front/.github/skills/front-tests/SKILL.md` y sin `skill_roots`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone declarar `Front/.github/skills` en `workspace.skill_roots`
- **Y** con la ruta ya declarada no hay propuesta

#### Scenario: Repositorios que no son de rol

- **DADO** un multirepo con `Tools/skills/lint/SKILL.md`, donde `Tools` solo figura en `repositories:`, y con `Legacy/.agents/skills/dominio/SKILL.md`, donde `Legacy` es un repositorio git bajo la maestra que no se declara
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `Tools/skills` y `Legacy/.agents/skills`

#### Scenario: Skills agrupadas por categorías

- **DADO** un repositorio con `.github/skills/back/api/SKILL.md` y `.github/skills/front/ui/SKILL.md`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `<repositorio>/.github/skills/back` y `<repositorio>/.github/skills/front`, y no `<repositorio>/.github/skills`

#### Scenario: Categorías en la carpeta maestra

- **DADO** una carpeta maestra con `.github/skills/back/api/SKILL.md`, `skills/dominio/reglas/SKILL.md` y `.claude/skills/doc/SKILL.md`
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida propone `.github/skills/back` y `skills/dominio`
- **Y** no propone `.claude/skills`, que el registro ya indexa

#### Scenario: Copias de skills ya indexadas

- **DADO** un multirepo con `workspace.skill_roots: ["Legacy/.github/skills/back"]`, la skill `api` en esa raíz y copias de `api` en `Legacy/.agents/skills` y `Legacy/.claude/skills`
- **Y** `Old/.claude/skills/dominio` y `Old/.agents/skills/dominio` en otro repositorio git bajo la maestra, sin declarar
- **CUANDO** se ejecuta `axiom setup`
- **ENTONCES** la salida no propone `Legacy/.agents/skills` ni `Legacy/.claude/skills`
- **Y** propone `Old/.claude/skills` y no `Old/.agents/skills`
- **Y** una carpeta con alguna skill que el índice aún no tiene se sigue proponiendo

#### Scenario: Carpetas de agente de un repositorio de rol

- **DADO** un multirepo con el rol `Front`, `Front/skills/lint/SKILL.md` y `Front/.github/skills/front-tests/SKILL.md`, sin `skill_roots`
- **CUANDO** se ejecuta `axiom skill index refresh`
- **ENTONCES** el índice incluye `lint` y no `front-tests`
- **Y** con `workspace.skill_roots: ["Front/.github/skills"]` el índice incluye `front-tests`

### Requirement: Aviso de `doctor` ante una Lista de Skills Explícita que no Casa con el Stack (RF-SKI-09)

Cuando el estado de instalación del proyecto guarda una lista de skills explícita (`--skills`) y `axiom.yaml` declara algún `roles.*.tech`, `axiom doctor` DEBE incluir la comprobación `project:skill_stack`, de ámbito proyecto. DEBE avisar, nombrando cada una y las tecnologías declaradas, de las skills de stack de la lista que ninguna tecnología declarada pide (`go-testing` sin `go` ni `golang`, sin distinguir mayúsculas), con un remedio manual que indica repetir `setup` con la lista sin ellas si no hacen falta; con la lista coherente DEBE pasar. Sin lista explícita o sin tecnologías declaradas, la comprobación NO DEBE añadirse. El aviso es informativo: NO DEBE filtrar la lista explícita ni cambiar la instalación (RF-SKI-08).

#### Scenario: Lista explícita con `go-testing` en un stack sin Go

- **DADO** un proyecto cuyo estado guarda `skills: [go-testing, skill-creator]` y cuyos roles declaran `tech: ["angular", "dotnet"]`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:skill_stack` es un aviso que nombra `go-testing` y las tecnologías `angular, dotnet`, con el remedio `fix-skill-selection`
- **Y** no nombra `skill-creator`, que no es de stack
- **Y** un `axiom sync` posterior sigue instalando `go-testing`

#### Scenario: Lista coherente

- **DADO** la lista `skills: [go-testing]` y un rol con `tech: ["Go"]`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** `project:skill_stack` pasa

#### Scenario: Sin lista explícita o sin tecnologías

- **DADO** un proyecto sin lista de skills explícita, u otro con lista pero sin `roles.*.tech`
- **CUANDO** se ejecuta `axiom doctor`
- **ENTONCES** no hay comprobación `project:skill_stack`

### Requirement: `axiom sync` Dice qué Pasó con el Índice de Skills (RF-SKI-10)

Cuando `axiom sync` aplica cambios y refresca el índice de skills, su informe DEBE distinguir tres resultados. Si el índice se regeneró, DEBE dar el número de skills y la ruta del fichero al que corresponde ese número, `.atl/skill-registry.md`. Si no cambió, DEBE decirlo con esa misma ruta y NO DEBE dar un número. Si se omitió, DEBE decirlo con el motivo. NO DEBE atribuir el número a `AGENTS.md`, que lleva solo la vista versionada (RF-SKI-02) y puede no existir. Un fallo del refresco SIGUE siendo un aviso.

#### Scenario: Índice regenerado sin `AGENTS.md`
- **DADO** un proyecto de Axiom sin `AGENTS.md` y con skills
- **CUANDO** `axiom sync` regenera el índice
- **ENTONCES** el informe da el número de skills y la ruta de `.atl/skill-registry.md`
- **Y** no menciona `AGENTS.md`

#### Scenario: Índice al día
- **DADO** un proyecto cuyo índice de skills está al día
- **CUANDO** `axiom sync` cambia algún fichero gestionado
- **ENTONCES** el informe dice que el índice no ha cambiado y nombra `.atl/skill-registry.md`
- **Y** no dice que haya 0 skills

#### Scenario: Índice omitido
- **DADO** un repositorio sin `axiom.yaml`
- **CUANDO** `axiom sync` cambia algún fichero gestionado
- **ENTONCES** el informe dice que el índice se ha omitido, con el motivo `no-axiom-project`

