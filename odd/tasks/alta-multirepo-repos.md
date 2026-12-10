# ODD: Repositorios de código y roles en el alta multirepo del dashboard

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/alta-multirepo-repos.md`.
> Espejo de recuperación en Engram: topic `odd/alta-multirepo-repos/tasks`, proyecto `axiom`.
> Rama: `feat/alta-multirepo-repos` (worktree `C:\repos\axiom-wt\alta-multirepo-repos\axiom`).

## Objetivo

En el alta multirepo del dashboard, declarar primero los repositorios de código (ruta y etiqueta) y
asignarlos después a los roles. Sin roles, todos los repositorios van al rol `fullstack`; con roles,
cada rol elige uno o varios repositorios de la lista y el formulario avisa de los que no tiene ningún
rol.

## Problema

- El formulario no tiene dónde declarar los repositorios: solo aparecen dentro de cada rol, como
  texto separado por comas, y parece que un rol solo admite uno.
- Sin roles, el alta escribe `fullstack` con `repositories: ["."]`: en multirepo «.» es la carpeta
  maestra, que no suele ser un repositorio git.
- Un repositorio que no está en ningún rol queda fuera de Axiom (`workspace.ProjectRepositories` solo
  enumera el de specs y los de los roles) sin que el formulario lo diga.
- El campo del repositorio de specs no tenía explorador de carpetas.

## Decisiones

- La etiqueta de cada repositorio es el nombre de su carpeta: no se guarda en `axiom.yaml` y el
  esquema no cambia (decisión de la persona, 2026-12-10).
- Todo se resuelve en cliente (`core/projectform.js` y `projects.js`): el `fullstack` por defecto se
  envía explícito con todos los repositorios. El servidor y `axiom init` no cambian.
- Con la lista vacía, el comportamiento es el de antes (roles con `.` por defecto y la nota del alta
  que lista los repositorios git), para no romper las altas sin repositorios declarados.
- El aviso de repositorio sin rol no bloquea el alta.

## Alcance autorizado

`internal/dashboard/assets/index.html`, `internal/dashboard/assets/js/projects.js`,
`internal/dashboard/assets/js/core/projectform.js`, `internal/dashboard/assets/style.css`, sus pruebas
(`internal/dashboard/jstest/projectform.test.mjs`, `internal/dashboard/assets_projectform_test.go`),
la spec viva de `multi-project-hub` y este documento.

## Verificación

- TDD: desactivado (sin configuración de TDD en el proyecto ni en la sesión).
- `node --test internal/dashboard/jstest/projectform.test.mjs` en local.
- Las pruebas Go de `internal/dashboard` corren en la CI (sin `go test` local).
- Previsión: unas 300 líneas; sin `delivery.split_hint_lines`, entrega `single-pr`.

## Tareas

- [x] **T0 · Explorador del repositorio de specs** — inline. Commit `915a711f4`.
- [x] **T1 · Lógica pura** — inline. `buildRepositories`, `repoLabel`, roles con repositorios de la
  lista, `fullstack` por defecto y `warnings` con los repositorios sin rol, con sus pruebas Node.
  Commit `580696808`.
- [x] **T2 · Formulario** — inline. Sección «Repositorios de código» con explorador, casillas de
  repositorios en cada rol, aviso en vivo y textos de ayuda; pruebas de assets. Commit `965ec0722`. Marcar una casilla
  solo refresca el aviso (repintarlas quitaba el foco de teclado); el aviso no repite la ruta cuando
  coincide con la etiqueta.
- [x] **T3 · Cierre** — spec viva y `axiom archive integrate --odd alta-multirepo-repos`.

## Progreso

- T0 hecho (cherry-pick de `aad807224` de la rama `fix/hub-examinar-repo-specs`).
- T1: `node --test internal/dashboard/jstest/projectform.test.mjs` → 17 pasan, 0 fallan.
- T2: mismas pruebas Node en verde tras el ajuste del aviso; `node --check` y `gofmt -l` limpios.
  Revisión en el navegador con los assets servidos en estático (sin API): tres repositorios con su
  etiqueta, rol `back` con `api` y `worker` (el segundo marcado con teclado, el foco se conserva),
  aviso de `web` sin rol; sin roles, el envío lleva `fullstack` con los tres repositorios.
  Pruebas Go de `internal/dashboard` pendientes de la CI.
- T3: `axiom archive integrate --odd alta-multirepo-repos --check` compone `multi-project-hub` y
  asigna `prov:HUB:1 → RF-HUB-19`; la integración real va en el commit de cierre.

## Siguiente paso

PR de la rama `feat/alta-multirepo-repos` (decisión de la persona) y, si se aprueba, abandonar la
rama `fix/hub-examinar-repo-specs`, cuyo commit ya está aquí como T0.

## Spec viva

### Capacidad: multi-project-hub

```openspec
## ADDED Requirements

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
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:HUB:1
    definitive: RF-HUB-19
    capability: multi-project-hub
    requirement: El Alta Multirepo del Dashboard Declara los Repositorios y los Asigna a los Roles (RF-HUB-19)
```
