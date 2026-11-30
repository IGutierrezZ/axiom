# ODD: Integraciones plegadas, una fila por plugin con su estado y «Probar» (integraciones-plegadas)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/integraciones-plegadas.md`. Espejo Engram: `odd/integraciones-plegadas/tasks`.
> Rama: `feat/integraciones-plegadas` · worktree `C:\repos\axiom-wt\integraciones-plegadas\axiom`.

## Objetivo

Que la pantalla Integraciones (`#/integraciones`) muestre cada plugin como una fila plegada con su nombre, si está activo y cómo está la conexión, y que el formulario completo solo aparezca al desplegarla. Es la cuarta y última PR del rediseño de Ecosistema (#389, #390, #391).

## Problema y porqué

Hoy cada plugin se pinta como una tarjeta abierta con la nota de la outbox, la configuración del proyecto, las credenciales, la identidad y las acciones. Con `azure-devops` sin configurar, esa tarjeta ocupa casi toda la pantalla para no decir nada útil. La persona pidió:

> «debería ser un desplegable sin desplegar: solo saldrá el nombre, si lo tienes activado y si la conexión está ok».

## Decisiones

- **Fila por plugin.** Cada plugin es una fila con:
  - el nombre, que es el botón que pliega y despliega (patrón de acordeón: `<h2>` con un `<button aria-expanded aria-controls>`);
  - el id del manifiesto;
  - el estado: Activo, Desactivado o Sin configurar;
  - el estado de la conexión;
  - «Probar», solo con el plugin activo, porque el servidor responde `plugin_not_configured` en otro caso.
- **Plegado por defecto.** Todos los plugins empiezan plegados. Lo que despliegas se recuerda mientras dure la pantalla, aunque se repinte al guardar o recargar.
- **Estado de la conexión, sin red al cargar.** `connectionView(plugin, probe)` en `core/integrations.js` lo deduce de lo que ya trae `GET /api/integrations`. Probar todos los plugins al abrir la pantalla llamaría al tracker en cada visita.

  | Situación | Etiqueta | Tono |
  |---|---|---|
  | Plugin sin activar | (sin insignia) | — |
  | Falta un secreto obligatorio | «Falta la credencial» | warn |
  | Hay `identityError` | «Revisa la identidad» | warn |
  | Hay identidad guardada | «Identidad: \<nombre\>» (el título dice cuándo se resolvió y que «Probar» comprueba ahora) | ok |
  | Ninguna de las anteriores | «Sin probar» | neutral |
  | Probada en esta sesión | «Conexión correcta» o «Conexión fallida» | ok / bad |

  Lo probado en la sesión manda sobre lo deducido y se olvida al guardar la configuración, porque la configuración ya no es la misma.
- **Resultado junto a su acción.** El resultado de «Probar», incluida la elección de identidad cuando hay varios candidatos, sale debajo de la fila y se ve con el plugin plegado. «Descubrir» sigue dentro, junto a los campos que rellena.
- **Sin cambios de servidor.** Solo cambian el HTML generado, el CSS, la lógica pura y las pruebas de assets.

## Alcance autorizado

- `internal/dashboard/assets/js/core/integrations.js`: `connectionView`.
- `internal/dashboard/assets/js/screens/integraciones.js`: fila, plegado, «Probar» en la fila y estado de la sesión.
- `internal/dashboard/assets/style.css`: estilos de la fila.
- `internal/dashboard/integrations_assets_test.go`: prueba Node de `connectionView` y prueba de cableado.
- `docs/usage.md`: sección «Integraciones desde el dashboard».
- Spec viva: RF-WEB-33 en `local-web-dashboard`.

Queda fuera:
- probar la conexión automáticamente al cargar;
- cambiar el servidor o los endpoints;
- la pestaña «Integraciones» del detalle del cambio;
- el modo workspace de Copilot CLI.

## Modo TDD

No hay configuración de TDD en el proyecto ni en la sesión, así que se hacen comprobaciones funcionales:

- `go test ./internal/dashboard/ -run 'TestIntegrations'`;
- `node --check` de los JS tocados.

La suite entera la pasa la CI.

## Entrega

`single-pr`: una PR con un commit por tarea y la etiqueta `type:feature`. Se prevén unas 250 líneas; `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Integraciones plegadas. Incluye:
  - `connectionView` y su prueba Node;
  - la fila con nombre, id, estado, conexión y «Probar»;
  - el plegado accesible;
  - el resultado de «Probar» debajo de la fila;
  - los estilos, la prueba de cableado, la documentación y la integración de la spec viva.

  Cubre RF-WEB-33. Ruta: inline (unas 250 líneas, sin investigación pendiente ni motivo de paralelismo o de contexto para delegar).

  Evidencia:
  - `go test ./internal/dashboard/ -run 'TestIntegrations|TestEveryDashboardRoute|TestDashboardAssets' -count=1`: ok. Incluye `TestIntegrationsConnectionViewRuntime`, que se ejecutó con Node sin omitirse, y `TestIntegrationsPluginsAreCollapsedRows`.
  - `node --check` de `screens/integraciones.js` y `core/integrations.js` como módulos: ok.
  - `axiom archive integrate --odd integraciones-plegadas`: compone `local-web-dashboard` (RF-WEB-33 con dos escenarios nuevos).

## Progreso

- 2026-11-30: worktree creado desde `origin/main` (`ecf67bfc5`) y documento escrito.
- 2026-11-30: T1 hecha; su commit es el de cierre de la feature.
- Sin verificar: el aspecto real de la fila en el dashboard (plegar y desplegar con teclado y ratón, «Probar» con éxito y con fallo). Desde el worktree no se puede arrancar `axiom ui`, porque habría que compilar un binario suelto.

## Próximo paso

Comprobación previa (`scripts/pre-pr-check.sh`) y PR con `type:feature` cuando la persona lo decida.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## MODIFIED Requirements

### Requirement: Pantalla «Integraciones» Generada desde el Manifiesto del Plugin, Genérica por Plugin (RF-WEB-33)

El dashboard DEBE ofrecer una pantalla «Integraciones» con entrada en la navegación y ruta por *hash*, generada desde el manifiesto que devuelve `GET /api/integrations` sin conocer ningún plugin concreto. Por cada plugin DEBE ofrecer: activación (`integrations[<plugin>].enabled`), conexión (guardar y eliminar el PAT, mostrar `source`, «Probar conexión» e identidad), y los campos del manifiesto (tipos, eventos, estados, tags y jornada) con un control acorde a su tipo, obligatoriedad, valores permitidos, formato y límites. Los valores se guardan por `PUT /api/settings` en un lote validado por el decodificador estricto (RF-WEB-19). Todo texto del manifiesto, de la configuración y del servicio externo DEBE insertarse como texto, nunca como HTML.

Cada plugin DEBE presentarse plegado por defecto como una fila con su nombre, su estado (activo, desactivado o sin configurar) y, si está activo, el estado de su conexión y la acción «Probar». El nombre DEBE ser un control accesible que despliega y pliega el resto del bloque e indica si está desplegado. El estado de la conexión DEBE deducirse de lo que devuelve `GET /api/integrations`, sin llamar al servicio externo al cargar la pantalla: credencial obligatoria ausente, error de identidad, identidad guardada o sin probar. El resultado de «Probar» DEBE mostrarse junto a la fila aunque el plugin siga plegado, y DEBE sustituir al estado deducido hasta que se guarde la configuración.

La pantalla NO DEBE duplicar los controles de `branch_template`: DEBE enlazar a «Ajustes del proyecto». Cuando el almacén no es escribible, DEBE mostrar la guía de la variable de entorno y no ofrecer un guardado simulado. Cuando `source` es `env`, DEBE indicar que la variable tapa el almacén.

#### Scenario: La pantalla se genera desde el manifiesto
- **DADO** un manifiesto con un campo de enumeración, uno obligatorio y uno numérico con mínimo y máximo
- **CUANDO** se abre «Integraciones»
- **ENTONCES** el campo de enumeración se pinta como selector con exactamente sus valores, el obligatorio se marca como tal y el numérico respeta su mínimo y máximo
- **Y** la pantalla no contiene literales del plugin que no vengan del manifiesto

#### Scenario: Activar y configurar solo desde la UI
- **DADO** un proyecto sin bloque `integrations`
- **CUANDO** la persona activa el plugin, completa los campos obligatorios y guarda
- **ENTONCES** `axiom.yaml` contiene `integrations.<plugin>` con esos valores y vuelve a cargarse como `COMPLIANT` con el decodificador estricto

#### Scenario: Un valor inválido no pierde lo tecleado
- **DADO** un valor rechazado por el validador
- **CUANDO** la persona guarda
- **ENTONCES** la pantalla muestra el error en castellano y conserva lo tecleado

#### Scenario: Entrada de navegación y ruta propia
- **DADO** la interfaz cargada
- **CUANDO** el usuario selecciona «Integraciones» o abre su ruta por *hash*
- **ENTONCES** se muestra la pantalla sin recargar y la entrada aparece marcada como activa

#### Scenario: Las plantillas de rama no se duplican
- **DADO** la pantalla abierta
- **CUANDO** se recorren sus controles
- **ENTONCES** no existe ningún control de `branch_template`
- **Y** hay un enlace a «Ajustes del proyecto»

#### Scenario: Linux sin almacén muestra la guía y no simula guardado
- **DADO** una respuesta del servidor que indica almacén no escribible
- **CUANDO** la persona intenta guardar el PAT
- **ENTONCES** la pantalla muestra la variable de entorno derivada del manifiesto
- **Y** no muestra el PAT como guardado

#### Scenario: Variable de entorno que tapa el almacén
- **DADO** `source: env`
- **CUANDO** se abre la conexión
- **ENTONCES** la pantalla indica que la variable de entorno tiene prioridad sobre el almacén

#### Scenario: Texto hostil del manifiesto o del servicio externo se muestra como texto
- **DADO** una etiqueta o un nombre descubierto con `<script>` en su valor
- **CUANDO** se abre la pantalla
- **ENTONCES** el valor aparece literal y no se interpreta como HTML

#### Scenario: Un plugin sin configurar ocupa una sola fila
- **DADO** un plugin del catálogo sin bloque en `axiom.yaml`
- **CUANDO** se abre «Integraciones»
- **ENTONCES** el plugin aparece plegado con su nombre y el estado «Sin configurar», sin estado de conexión ni «Probar»
- **Y** al desplegarlo se muestran su configuración, sus credenciales y su identidad

#### Scenario: El estado de la conexión se ve plegado
- **DADO** un plugin activo con una identidad guardada
- **CUANDO** se abre «Integraciones»
- **ENTONCES** la fila plegada muestra la identidad y «Probar» sin llamar al servicio externo
- **CUANDO** la persona pulsa «Probar» y la conexión falla
- **ENTONCES** la fila muestra la conexión fallida y el motivo junto a ella, con el plugin todavía plegado
```
