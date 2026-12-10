# ODD: Unirse a un proyecto ya configurado y explorador en todos los campos de ruta

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/alta-unirse-y-selector-rutas.md`.
> Espejo de recuperación en Engram: topic `odd/alta-unirse-y-selector-rutas/tasks`, proyecto `axiom`.

## Objetivo

Que una persona del equipo que clona un proyecto ya configurado con Axiom lo incorpore a su hub sin volver a configurar lo compartido (`axiom.yaml`) y centrándose solo en lo personal; y que todo campo del panel que pide una ruta ofrezca el explorador de carpetas.

## Problema

- El registro de proyectos es personal (`~/.axiom/workspaces.json`): clonar no registra nada.
- El modal «Añadir proyecto» siempre llama a `/api/projects/init` y pide topología, repositorio de specs, roles y adaptadores aunque `axiom.yaml` ya los declare; `init` los ignora. `/api/projects/add` existe pero ninguna pantalla lo usa.
- El alta automática del dashboard (`NewService`) registra siempre `monorepo-embedded` y solo detecta un `axiom.yaml` directo, no el puntero `.axiom-workspace` de un multirepo. `axiom project add` también registra la topología de su opción (por defecto `monorepo-embedded`).
- Sin explorador: raíz de worktrees (alta y Ajustes › Preferencias personales) y `sdd.legacy_sources` en Ajustes. `workspace.specs_repository` y `workspace.root` son de solo lectura en Ajustes: se editan en `axiom.yaml`.

## Alcance autorizado

- `internal/hub`: el registro toma la topología (y, sin nombre, el nombre) del `axiom.yaml` efectivo de la carpeta.
- `internal/dashboard`: alta automática con puntero; `GET /api/projects/inspect`; `POST /api/projects/add` con adaptadores y autofetch; tipo de selector en el catálogo de ajustes.
- `internal/settings`: marca de selector de carpeta en las claves de ruta.
- `internal/dashboard/assets`: modo «unirse» del modal y botones de explorar.
- Spec viva de `multi-project-hub` y `local-web-dashboard`.

Fuera de alcance: secretos de integraciones (siguen en la pantalla Integraciones; el modo unirse solo enlaza).

## Restricciones

- Lo compartido nunca se escribe desde el modo unirse: solo el hub personal y la instalación de agentes.
- Una función de producción nueva entra con su llamante de producción.
- TDD: desactivado (sin configuración de proyecto ni de sesión); comprobaciones funcionales con `go test` focalizado y `node --test` de los módulos tocados.
- Entrega `single-pr`; sin `delivery.split_hint_lines` en `axiom.yaml`.

## Tareas

- [x] **T1 · El registro usa la topología declarada** (inline): `hub.register` resuelve con `workspace.LocateAt` y, con configuración, usa su topología y, sin nombre, `workspace.name`. `NewService` autorregistra también con puntero y sin topología fija. Pruebas en `internal/hub` e `internal/dashboard`.
- [x] **T2 · API para unirse** (inline): `GET /api/projects/inspect?path=` describe lo compartido de una carpeta; `POST /api/projects/add` admite `adapters` y `autofetch` y devuelve el resultado de la instalación. Pruebas en `internal/dashboard`.
- [x] **T3 · Modo «unirse» en el modal** (inline): al elegir una carpeta configurada, el modal muestra lo compartido en solo lectura, oculta topología, specs y roles, ofrece autofetch y llama a `/api/projects/add`. Lógica pura en `core/projectform.js` con pruebas `node --test`.
- [x] **T4 · Explorador en las claves de ruta de Ajustes** (inline): el catálogo marca `sdd.legacy_sources` (la única clave de ruta editable) con selector de carpeta y su base; el control pinta el botón y relativiza la ruta elegida. Pruebas Go y `node --test`.
- [x] **T5 · Explorador en la raíz de worktrees** (inline): botón en el alta y en Ajustes › Preferencias personales. Se corrige T4: `workspace.specs_repository` y `workspace.root` son de solo lectura en Ajustes (no llevan control ni botón), así que la marca de carpeta queda solo en `sdd.legacy_sources` y desaparece la base «carpeta maestra».
- [x] **T6 · Cierre**: spec viva integrada con `axiom archive integrate --odd` (RF-HUB-18 y RF-WEB-64), comprobaciones focalizadas. La guarda de tamaño exigió no crecer `server.go`, `service.go` y `types.go`: lo del alta «unirse» (`handleProjectsAdd`, `handleProjectsInspect`, `AddProject`, `autoRegister`, `ProjectAddRequest`) pasa a `internal/dashboard/projects_join.go` y se baja `.size-baseline.txt`. Se retira la guarda local de origen añadida en T2 a `add`: el middleware `withHeaders` ya rechaza mutaciones de origen ajeno (`security_headers_test.go`).

## Criterios de aceptación

- Un proyecto clonado con `axiom.yaml` (o puntero) se registra con su topología real desde el panel, la CLI y el autorregistro.
- El modal no pide topología, specs ni roles para una carpeta configurada y no escribe `axiom.yaml`.
- Todo campo de ruta editable del panel tiene botón de explorar.

## Comprobaciones aplicables

- `go test ./internal/hub/ -run <pruebas nuevas y de registro>`
- `go test ./internal/dashboard/ -run <pruebas nuevas, ProjectsAdd, Settings>`
- `go test ./internal/settings/ -run <catálogo>`
- `node --test internal/dashboard/jstest/projectform.test.mjs internal/dashboard/jstest/settings.test.mjs`
- `gofmt`, guardas y deadcode los pasa `scripts/pre-pr-check.sh` en `pr`.

## Progreso

- Worktree: `C:\repos\axiom-wt\alta-unirse-y-selector-rutas\axiom`, rama `feat/alta-unirse-y-selector-rutas`.
- Commits: T1 `e6df2554c`, T2 `05cd534dd`, T3 `0a7370307`, T4 `ad6ecf7b3`, T5 `6d52ca152`, T6 el commit de cierre.

## Evidencia

- `go test ./internal/hub/ ./internal/settings/` → ok.
- `go test ./internal/dashboard/ -run 'TestProjects|TestAutoRegister|TestDashboard|TestAdapters|AddProject|Canary|Secrets|Security|TestEvery|TestSettings|Asset|Worktree|ProjectForm'` → ok.
- `go test ./cmd/axiom/ -run 'ProjectAdd|Init'` → ok.
- `node --test internal/dashboard/jstest/projectform.test.mjs internal/dashboard/jstest/settings.test.mjs` → 24 pass, 0 fail.
- `bash scripts/pre-pr-check.sh` → todo en verde (gofmt, guardas, deadcode).
- Pendiente: no se ha probado en el navegador (no se compila un binario suelto en local); la CI pasa la batería completa.

## Siguiente paso

Revisar en el panel y, si se aprueba, abrir la PR con `scripts/axiom-worktree.ps1 pr alta-unirse-y-selector-rutas -Lane odd`.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## ADDED Requirements

### Requirement: Unirse a un Proyecto ya Configurado sin Reconfigurar lo Compartido (RF-HUB-18)

Registrar una carpeta en el hub (`axiom project add`, `POST /api/projects/add`, `axiom init` o el alta automática del dashboard) DEBE tomar la topología del `axiom.yaml` efectivo de esa carpeta (directo o a través del puntero `.axiom-workspace`) cuando lo hay, y no la que proponga quien registra; sin nombre explícito, el nombre DEBE ser `workspace.name` de ese fichero. El alta automática del dashboard DEBE registrar también una carpeta maestra con puntero. `GET /api/projects/inspect?path=<carpeta>` DEBE describir, sin escribir nada, si la carpeta tiene una configuración efectiva y, si la tiene, su nombre, topología, repositorio de specs, roles, ruta del `axiom.yaml`, si declara integraciones y si ya está registrada. `POST /api/projects/add` DEBE admitir, además de las preferencias de worktree, los adaptadores que se instalan en modo workspace y el interruptor personal de autofetch. El modal de alta del panel DEBE detectar una carpeta configurada y pasar a modo «unirse»: muestra lo compartido en solo lectura, no pide topología, repositorio de specs ni roles, pide solo lo personal (nombre local, modo y raíz de worktrees, autofetch y adaptadores), registra con `POST /api/projects/add` y NO DEBE escribir `axiom.yaml`.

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
```

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Todo Campo de Ruta del Panel Ofrece el Explorador de Carpetas (RF-WEB-64)

Cada campo editable del panel que pide una ruta de carpeta DEBE ofrecer un botón que abre el explorador de carpetas: la carpeta del proyecto, los repositorios de los roles y la raíz de worktrees del alta, la raíz de worktrees de las preferencias personales y las claves de ruta editables del catálogo de ajustes (hoy, `sdd.legacy_sources`). El catálogo DEBE declarar qué claves son rutas de carpeta y respecto a qué carpeta son relativas (la raíz del workspace), y `GET /api/settings` DEBE publicar esa carpeta base; al elegir una carpeta dentro de la base, el campo DEBE recibir la ruta relativa y, fuera de ella, la absoluta. Una clave de solo lectura no lleva el botón. En una lista de rutas, la carpeta elegida DEBE añadirse como una línea nueva si no estaba.

#### Scenario: Añadir una ruta de legado
- **DADO** un proyecto en `C:\repos\p` con `sdd.legacy_sources` de una línea, abierto en Ajustes
- **CUANDO** el usuario pulsa explorar en esa clave y elige `C:\repos\p\docs\legado`
- **ENTONCES** la lista gana la línea `docs/legado`

#### Scenario: Elegir la raíz de worktrees
- **DADO** el modal de alta o las preferencias personales de Ajustes
- **CUANDO** el usuario pulsa explorar junto a la raíz de worktrees y elige una carpeta
- **ENTONCES** el campo queda con su ruta absoluta
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:HUB:1
    definitive: RF-HUB-18
    capability: multi-project-hub
    requirement: Unirse a un Proyecto ya Configurado sin Reconfigurar lo Compartido (RF-HUB-18)
  - provisional: prov:WEB:1
    definitive: RF-WEB-64
    capability: local-web-dashboard
    requirement: Todo Campo de Ruta del Panel Ofrece el Explorador de Carpetas (RF-WEB-64)
```
