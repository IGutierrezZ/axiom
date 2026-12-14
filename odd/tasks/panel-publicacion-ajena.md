# panel-publicacion-ajena — La puerta del panel recibe y muestra lo ajeno sin publicar, y «Roles y barrera» usa los datos de la CLI (H-207, H-206)

Tipo: bug

Ronda 6 de correcciones (S58). Carril ODD, rama `fix/panel-publicacion-ajena`. Coordinadora: sesión `local_991025a2-c968-4541-a7ec-2d69b1276157`. Decisiones: `TRIAJE.md` › «Decisiones del usuario (ronda 6)» (H-207 `corregir` P2, cierra H-186; H-206 `corregir` P3; la parte «estado» de H-186 queda fuera: `sdd status` solo proyecta datos).

## Objetivo

- **H-207.** `GET /api/increments/gate/stop` proyecta, con `publication.state: foreign_unpublished`, los cambios ajenos, los commits ajenos y la configuración, y la puerta del panel pinta la lista de cambios ajenos, «publica antes el cambio …», la nota de los commits de configuración y la orden `axiom sdd publish --change <este> --include-change <otro> --cwd <raíz>` para copiarla. El botón del panel no publica con la bandera.
- **H-206.** Con la barrera superada, «Roles y barrera» no dice que el rol debe completarla, muestra los repositorios del rol y lista las tareas diferidas, con los mismos datos que la CLI.

## Exploración

- **H-207, causa en `main` (confirmada).** `GatePublicationDTO` (`internal/dashboard/service_gates.go:181-191`) no declara `ForeignCommits`, `ForeignChanges`, `ForeignConfig` ni `ConfigCommits` de `sddstatus.PublicationProjection` (`internal/sddstatus/publication.go:49-69`), y `gatePublicationDTO` (`:409-415`) no los copia. `publicationHtml` (`assets/js/screens/detalle-puerta.js:86-100`) lee `pub.foreignChanges` y `pub.foreignConfig`, así que recibe `others = []`. Solo la negativa del `POST` de publicar (`service_gates.go:603-609`, `foreignContinuation` `:656`) lleva la orden, y el panel nunca llega a ella porque no ofrece publicar en ese estado.
- **La orden del JS no lleva `--cwd`.** `publicationHtml` compone `axiom sdd publish --change <este> --include-change <otro>` sin raíz: el navegador no la conoce. La raíz está en el servidor (`sddgate.GateStop.WorkspaceRoot`, `internal/sddgate/…:106`), que ya la usa en `foreignContinuation`. Las órdenes se componen en el servidor con los mismos ayudantes que `foreignContinuation` (una sola fuente) y viajan en el DTO.
- **¿Dónde más pasa?** El mismo DTO descarta `ConfigCommits` (H-152): el aviso previo de `pending` (`detalle-puerta.js:101-105`, `pub.configCommits`) nunca se pinta. Se corrige en la misma tarea (mismo DTO, mismo defecto). `Archive` también se descarta, pero ninguna pantalla lo usa: se deja. No hay otro DTO del panel que proyecte `PublicationProjection` (`gatePublicationDTO` es el único llamante de producción).
- **H-206.** Pendiente del mapa (explorador de solo lectura).
- **La decisión del triaje sigue siendo válida** con lo encontrado.

## Spec viva

RF-WEB-38 proyecta también lo ajeno sin publicar y las órdenes para la terminal (H-207).

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Consulta de la Parada Actual del Cambio desde el Detalle del Incremento (RF-WEB-38)

El dashboard DEBE ofrecer una ruta de solo lectura que devuelva la parada que proyecta el status nativo (`nextRecommended == await-gate` y su `gateQuestion`) para un cambio `checkpointed`: puerta, criterios, evidencia, las opciones con sus etiquetas, efectos y tokens tal como las proyecta la `GateQuestion` (fuente única, sin recalcular `nextRecommended` ni reordenar), el digest visto y `publication{remote, branch, prTarget, invocation, state}`. Con `publication.state: foreign_unpublished`, `publication` DEBE llevar también los commits ajenos, los cambios ajenos y la configuración que proyecta el status, y las órdenes para la terminal: publicar este cambio junto con los ajenos (`axiom sdd publish --change <este> --include-change <otro> --cwd <raíz>`) y publicar antes cada cambio ajeno (`axiom sdd publish --change <otro> --cwd <raíz>`); la pantalla DEBE mostrarlas para copiarlas y NO DEBE ejecutarlas. Con `pending` o `code_unpublished`, DEBE llevar los commits de la configuración que la publicación subirá con aviso. DEBE presentar una sola parada a la vez, incluidas las `role-apply:<rol>` de cada rol, sin imponer un orden propio. Cuando no hay parada proyectada, DEBE responder «sin parada».
(Previously: `publication` solo llevaba `remote`, `branch`, `prTarget`, `invocation` y `state`, y la pantalla no podía nombrar los cambios ajenos ni dar la orden con `--include-change`)

#### Scenario: Parada `spec` pendiente

- **DADO** un cambio `checkpointed` cuyo status proyecta `await-gate` con la puerta `spec`
- **CUANDO** el detalle del incremento consulta la parada
- **ENTONCES** la respuesta contiene la puerta `spec`, su digest, sus tres opciones en el orden de la `GateQuestion` y `publication.remote` y `publication.branch`

#### Scenario: Una parada a la vez en multirepo

- **DADO** un cambio multirepo con las puertas `role-apply:backend` y `role-apply:frontend` y el status proyectando solo `role-apply:backend`
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta describe únicamente `role-apply:backend`

#### Scenario: Sin parada proyectada

- **DADO** un cambio sin `gateQuestion` en el status
- **CUANDO** se consulta la parada
- **ENTONCES** la respuesta indica «sin parada» y no contiene opciones

#### Scenario: Documentos de otro cambio sin subir

- **DADO** un cambio `c` cuya rama tiene commits sin subir con documentos del cambio `otro` y con `axiom.yaml` (`publication.state: foreign_unpublished`)
- **CUANDO** se consulta la parada
- **ENTONCES** `publication` lleva los commits ajenos, el cambio `otro` y `axiom.yaml`
- **Y** las órdenes `axiom sdd publish --change c --include-change otro --cwd <raíz>` y `axiom sdd publish --change otro --cwd <raíz>`, que la pantalla muestra para copiarlas sin ejecutarlas
```

## Alcance

- `internal/dashboard`: `service_gates.go`, `assets/js/screens/detalle-puerta.js` y sus pruebas (H-207); los ficheros de roles que diga el mapa de H-206.
- `odd/tasks/panel-publicacion-ajena.md` y, al cerrar, `openspec/specs/local-web-dashboard` (integración de la delta).
- No toca: `internal/sddstatus`, `internal/cli`, `openspec/specs/` salvo `local-web-dashboard`.

## TDD

Modo: desactivado (sin configuración ni petición). RED y GREEN en la CI de la PR (§8.1: sin `go test`, `go build`, `go run` ni `go install` en local). En local: `gofmt -l`, `go vet` de los paquetes tocados, `node --check` de los JS y `bash scripts/deadcode-ratchet.sh`. Revisión a mano de `TestProductionSizesDoNotGrow` y `TestRepositoryLegacyIDResidues` antes de la PR.

Ruta: H-207 inline (causa localizada, unidad acotada); H-206 con un explorador de solo lectura para el mapa (supera el presupuesto de evidencia en línea) y escritura inline.

## Tareas

- [x] **T1 · H-207.** `GatePublicationDTO` lleva `foreignCommits`, `foreignChanges`, `foreignConfig`, `configCommits` y las órdenes compuestas en el servidor; `publicationHtml` las pinta.
  - Arreglo: `gatePublicationDTO(p, change, workspaceRoot)` (`internal/dashboard/service_gates.go`) copia la proyección entera y, ante cambios ajenos, añade `includeInvocation` (`axiom sdd publish --change <este> --include-change <otro> … --cwd "<raíz>"`) y `foreignInvocations` (una orden por cambio ajeno). `includeChangeInvocation` y `changePublishInvocation` son la única fuente de esas órdenes: también las usa `foreignContinuation` (negativa del `POST`). La raíz va con `pathquote.Quote`, como en `service_branch.go`, porque puede llevar espacios. `publicationHtml(pub)` (`detalle-puerta.js`) pinta esas órdenes y ya no compone ninguna sin raíz.
  - Pruebas: `TestGateStopProjectsForeignPublication` (nueva, `server_gates_test.go`: `foreign_unpublished` con dos cambios ajenos y raíz con espacio → lleva commits, cambios, `axiom.yaml` y las dos clases de orden con `--cwd "<raíz>"`, sin push; `pending` lleva `configCommits`); `TestGateUnpublishedRebuiltFromPublicationState` (`gates_assets_test.go`) exige `pub.includeInvocation` y `pub.foreignInvocations` y prohíbe componer `axiom sdd publish --change ${…}` en el navegador; `TestGatePublishPreconditions` sigue valiendo (prefijo `--include-change otro --cwd `).
  - RED: no observado en local (§8.1); con el DTO anterior `publication` no tenía `foreignChanges` ni las órdenes, así que la prueba nueva falla. GREEN: en la CI de la PR. En local: `gofmt -l`, `go vet ./internal/dashboard` y `node --check detalle-puerta.js` limpios.
- [ ] **T2 · H-206.** «Roles y barrera» con los datos de la CLI (repositorios, texto de barrera superada, tareas diferidas).
- [ ] **Cierre.** `axiom archive integrate --odd panel-publicacion-ajena` integra la delta en `openspec/specs/local-web-dashboard/spec.md`.

## Verificación en F7.6

- Con dos cambios mezclados, la puerta del panel lista el ajeno, la nota de `axiom.yaml` y propone `--include-change` con `--cwd`.
- «Roles y barrera» de US-5693 muestra los repositorios, el texto de barrera superada y la tarea diferida de qa.

## Candidatos a hallazgo

- Ninguno por ahora.
