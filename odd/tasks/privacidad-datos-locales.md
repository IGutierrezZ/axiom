# ODD: privacidad de los datos locales de Axiom (privacidad-datos-locales)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/privacidad-datos-locales.md`. Espejo Engram: `odd/privacidad-datos-locales/tasks`.
> Rama: `inc/privacidad-datos-locales` · worktree `C:\repos\axiom-wt\privacidad-datos-locales\axiom`.

## Objetivo

Que quien adopta Axiom sepa qué datos guarda en local, dónde, quién los lee y cómo borrarlos; que cada proyecto pueda apagar la captura de prompts de Engram; y que el contexto de terceros (work items y adjuntos) se guarde con permisos restringidos y no deje restos. Es la acción F1-8 de la fase 1 de la auditoría de producción (hallazgo M-14).

## Problema y porqué (verificado en `origin/main` `07d952bea`)

- `internal/assets/engram/protocol.md:58` dice que `capture_prompt` vale `true` por defecto y `:68-74` pide `mem_save_prompt`; el protocolo se inyecta tal cual (`internal/components/engram/protocol.go`, `protocolFor`) en `axiom sync` e `install`. No hay ajuste para apagarlo.
- Engram 3.7.2 (`engram help`) no tiene interruptor propio de captura de prompts ni purga por antigüedad: solo `delete prompt <id>`, `delete project <name> [--hard]` y `ENGRAM_DATA_DIR`. El único canal de Axiom es el protocolo inyectado.
- `internal/changestart/staging.go:22-23` fija `contextDirMode = 0o755` y `contextFileMode = 0o644`; `attachments.go:22` y `:358` escriben los adjuntos con `0o644` y su carpeta con `0o755`; `copy.go` copia al destino con esos modos. Además la costura `WriteFile` usa `filemerge.WriteFileAtomic`, que conserva el modo de un fichero existente: reescribir un `work-item.json` antiguo no lo restringiría.
- El staging sí se retira al adoptar (`adopt.go`, paso 6) y al descartar (`discard.go`), contra lo que suponía el borrador («no confirmado del todo»). El hueco real: la retirada renombra a `<v1>/.tmp/<cambio>/<aleatorio>/` y, si el borrado falla, confía en que «lo barre la siguiente operación del cambio» (`staging.go:188-191`). Tras una adopción completa, `Adopt` no barre después del paso 6 y la vía `already_adopted` devuelve antes del barrido (`adopt.go:145-156`), así que esos restos con datos del work item no se barren nunca.
- No existe documento de flujos de datos: `docs/telemetry.md` solo dice que no hay telemetría.

## Decisiones

- **F1-8, aprobada (2026-12-01).** `engram.capture_prompts` en `axiom.yaml`, activada por defecto; permisos `0600`/`0700`; limpieza del staging; purga por antigüedad solo como investigación.
- **La clave.** Bloque nuevo `engram:` en la base de `axiom.yaml` (como `axiom:` de F1-6): `engram.capture_prompts: true|false`. Sin declarar vale `true`. Un valor no booleano es un error de decodificación de la base.
- **Propagación.** El protocolo canónico (`protocol.md`) marca con bloques `<!-- capture:on -->…<!-- /capture:on -->` y `<!-- capture:off -->…<!-- /capture:off -->` las líneas que dependen de la captura. El render conserva una variante y quita la otra con sus marcadores; con captura activada, la salida es byte a byte la de hoy (las pruebas de igualdad con el activo anterior lo vigilan). `engram.InjectOptions.DisablePromptCapture` (cero = captura activada, como hoy) elige la variante en todas las superficies que salen del protocolo: sección completa y reducida de `CLAUDE.md`/`AGENTS.md`, instrucciones y compactación de Codex.
- **De dónde sale la opción.** `axiom sync` e `install` en ámbito de proyecto leen `axiom.yaml` con `workspace.Locate(workspaceDir)`. En ámbito global no hay proyecto y la captura queda como hoy. Un `axiom.yaml` que no carga deja la captura como hoy: la propia orden ya informa de ese error.
- **Por qué no basta.** Las instrucciones MCP del propio servidor de Engram y sus *hooks* no los genera Axiom. El protocolo inyectado en el proyecto manda sobre ellos para el agente, pero no es un control técnico: `docs/privacidad.md` lo dice.
- **Ajustes del panel.** `engram.capture_prompts` entra de solo lectura (sección `engram`), como `axiom.min_version`: el catálogo exige que toda clave editable «solo afecte a cambios nuevos» y esta rige en el siguiente `axiom sync`.
- **Permisos.** `contextDirMode = 0o700`, `contextFileMode = 0o600`, adjuntos con los mismos modos, y la costura `WriteFile` pasa a `filemerge.WriteFileAtomicMode` para aplicar el modo también al reescribir. En Windows los bits de Go solo controlan la marca de solo lectura: `0o600` deja el fichero escribible y no falla; las pruebas de modo se saltan allí.
- **Limpieza.** `Adopt` barre los temporales del cambio tras retirar el staging, y también en la vía `already_adopted`, bajo el cerrojo del cambio. No se borra automáticamente ningún staging sin adoptar: retirarlo es `--discard`, decisión de la persona.

## Alcance autorizado

- `internal/workspace` (tipos, clave y pruebas), `internal/settings` y `internal/dashboard/assets/js/core/settings.js`.
- `internal/assets/engram/protocol.md`, `internal/components/engram` (render y opciones), `internal/cli/sync.go` y `internal/cli/run.go` (paso de la opción).
- `internal/changestart` (modos, costura de escritura, barrido y pruebas).
- Documentación: `docs/privacidad.md` (nuevo), `axiom.example.yaml`, `docs/telemetry.md`, `README.md` y `docs/usage.md` donde corresponda.
- Spec viva: `engram-protocol-injection` y `change-start-from-work-item`.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`, sin configuración de sesión: comprobaciones funcionales. Ejecutor: `go test ./<paquete> -run '<pruebas>'` en los paquetes tocados y `scripts/pre-pr-check.sh` antes de la PR. La suite completa la pasa la CI. No se compilan binarios (Cortex).

## Entrega

`single-pr`, con un commit por tarea. Previsión: unas 700 líneas. `axiom.yaml` no declara `delivery.split_hint_lines`.

## Tareas

- [x] T1 · Clave `engram.capture_prompts`: `EngramSection` y `PromptCaptureEnabled()` en `internal/workspace`; entrada de solo lectura en Ajustes con su etiqueta de sección; `axiom.example.yaml`; pruebas de carga sin clave, con `false` y con un valor no booleano.

  **Ruta:** inline (unas 120 líneas).
  **Evidencia:**
  - `go vet ./internal/workspace ./internal/settings` limpio;
  - `go test ./internal/workspace -run 'PromptCapture|TestExampleConfig|MinVersion'` correcto: `TestPromptCaptureIsLoaded` (sin bloque, bloque vacío, `true`, `false`), `TestPromptCaptureWithoutConfig`, `TestPromptCaptureRejectsNonBool` y `TestExampleConfigDocumentsCapturePrompts`;
  - `go test ./internal/settings` correcto, con `TestCatalogShowsCapturePromptsReadOnly` y el caso «solo lectura engram.capture_prompts» del parche; `go test ./internal/dashboard -run Settings` correcto.
  - yaml.v3 no nombra la clave en un error de tipo: `EngramSection.UnmarshalYAML` lo envuelve con «el campo 'engram.capture_prompts' debe ser true o false».
- [x] T2 · Propagación al protocolo: bloques `capture:on|off` en `protocol.md`; render por variante; `InjectOptions.DisablePromptCapture`; `sync` e `install` la toman de `axiom.yaml`; pruebas de que con `false` no queda `mem_save_prompt` ni `capture_prompt` por defecto `true`, de que con `true` la salida no cambia y de que `sync` en un proyecto con `false` la propaga.

  **Ruta:** inline (unas 250 líneas).
  **Evidencia:**
  - `go vet ./internal/components/engram ./internal/cli` limpio;
  - `go test ./internal/components/engram` correcto: las pruebas de igualdad byte a byte con el activo anterior (`protocol_test.go`, `delivery_guarantee_test.go`) siguen en verde con `capture=true`; nuevas `TestProtocolWithPromptCaptureOff` (completa, reducida e instrucciones de Codex), `TestProtocolWithPromptCaptureOnHasNoMarkers`, `TestProtocolForHonoursDisablePromptCapture` y `TestInjectWorkspaceWritesPromptCaptureOffProtocol` (apagar y volver a encender en el siguiente sync);
  - `go test ./internal/cli -run 'EngramPromptCapture|TestRunSyncEngram|TestRunInstallEngram'` correcto: `TestEngramPromptCaptureDisabled` (false, true, sin clave, sin axiom.yaml, ámbito global) y `TestRunSyncEngramPropagatesPromptCaptureOff`;
  - `go test ./internal/components -run 'Golden|Engram'` y `go test ./internal/components/uninstall -run Engram` correctos.
  - `protocolFull`, `protocolSlim` y `codexInstructions` reciben `capture` en lugar de crear variantes `XForY` (regla de código muerto). Las instrucciones globales de Codex (`~/.codex`) reciben la opción, aunque en ámbito global siempre vale `true`.
  - Fuera del protocolo queda una mención: el mensaje de *hooks* de Antigravity (`antigravityEngramToolsMessage`) lista `mem_save_prompt` entre las herramientas a cargar. Solo pide cargarla, no usarla, y el protocolo apagado manda; se documenta como límite en `docs/privacidad.md`.
- [x] T3 · Permisos del contexto de terceros: `0700`/`0600` en staging, adjuntos y copia al destino; `WriteFileAtomicMode`; pruebas de modo con salto en Windows.

  **Ruta:** inline (unas 130 líneas).
  **Evidencia:**
  - `go vet ./internal/changestart` limpio; `go test ./internal/changestart` correcto (paquete entero, es pequeño): `TestStartStagingIsPrivate` (staging con adjunto), `TestAdoptedContextIsPrivate` (SDD y ODD, desde un staging sembrado con `0644`), `TestContextWriteTightensExistingFile` y `TestAttachmentFilesWrittenReadable` ajustada.
  - En Windows las aserciones de modo se saltan y solo se comprueba que los ficheros siguen siendo escribibles; los modos los comprueba la CI en Linux.
  - `attachmentFileMode` desaparece: los adjuntos usan `contextFileMode` y su carpeta `contextDirMode`.
  - `MkdirAll` no cambia el modo de un directorio que ya existía (`<common>/axiom/change-start/v1` de una versión anterior); el directorio de cada cambio sí es nuevo en cada fase 1 y nace con `0700`. Se documenta en `docs/privacidad.md`.
- [x] T4 · Limpieza del staging: barrido de temporales tras retirar el staging en `Adopt` y en `already_adopted`; pruebas con restos de una retirada anterior.

  **Ruta:** inline (unas 90 líneas).
  **Evidencia:**
  - `go vet ./internal/changestart` limpio; `go test ./internal/changestart` y `go test ./internal/cli -run 'ChangeStart|Gateway'` correctos.
  - `TestAdoptSweepsRetiredStagingLeftovers` simula que falla el borrado del staging recién aparcado en `<v1>/.tmp/<cambio>/<aleatorio>` y comprueba que la adopción lo barre al terminar sin tocar los temporales de otro cambio. Sin el barrido nuevo falla (comprobado retirando las líneas y repitiendo la prueba).
  - `TestAlreadyAdoptedSweepsRetiredStagingLeftovers`: con la adopción completa, repetir `--adopt` barre el resto, sin peticiones de red y sin cambiar el contexto adoptado.
  - No se borra ningún staging sin adoptar: su retirada sigue siendo `--discard`, decisión de la persona. Solo se barre `<v1>/.tmp/<cambio>/`, bajo el cerrojo del cambio.
- [x] T5 · `docs/privacidad.md`, enlaces desde la documentación existente y spec viva (la integración va en el commit que cierra la feature, con T6).

  **Ruta:** inline para escribir; el inventario lo hizo un explorador de solo lectura (disparador de mapeo: `~/.axiom`, panel, cachés, red y Engram superaban el presupuesto de evidencia). Contrastado a mano: `ui.log` (`internal/dashboard/uilog.go`, `0644`, sin rotación), `--purge-state` (`docs/usage.md`), copias (`internal/backup/retention.go`, 5 sin fijar), `axiom restore` y la caché del doctor del panel (`internal/dashboard/doctor_cache.go`, 5 minutos; el explorador decía que no existía y era falso). El llavero no se pudo leer (`internal/integrations/secrets/` está en la lista de denegación): el documento no da su nombre de servicio.
  **Evidencia:**
  - `docs/privacidad.md`: inventario, captura de prompts y sus límites, qué sale del equipo, cómo borrar cada dato y retención.
  - Enlaces: `README.md` (tabla de documentación), `docs/telemetry.md`, `docs/engram.md` («Memory Stays Local»), `docs/usage.md` (`--purge-state` y claves de solo lectura de Ajustes) y `docs/manual-de-inicio.md` (sección nueva de la clave, con su entrada en el índice).
  - `axiom archive integrate --odd privacidad-datos-locales --check` compone `engram-protocol-injection` y `change-start-from-work-item` y asigna `prov:ENG:1 → RF-ENG-07` y `prov:ARR:1 → RF-ARR-20`.
  - Pendiente fuera de alcance: `ui.log` se crea con `0644` (hallazgo L-05 de la auditoría).
- [x] T6 · Investigación de la purga por antigüedad: conclusión y propuesta en este documento (sección «Purga por antigüedad»). Sin código.

## Purga por antigüedad (investigación, sin implementar)

**Qué expone Engram 3.7.2** (`engram help`, la versión fijada en `toolpins.Engram`):

- Borrado por identificador: `delete <obs_id> [--hard]` (lógico por defecto), `delete prompt <id>` (permanente), `delete session <id>` (solo vacías).
- Borrado por proyecto: `delete project <nombre> [--hard]`, que borra en cascada observaciones y prompts.
- `projects prune` solo retira proyectos sin observaciones: no mira la antigüedad.
- Filtros por fecha solo de lectura o exportación: `conflicts list|scan --since`, `obsidian-export --since`, `context --older-history`. Ninguno borra.
- El ciclo de vida de las memorias (`mem_review`, `review_after` a seis meses) marca `needs_review`, no borra.
- La API HTTP de `engram serve` admite `DELETE /observations/{id}` y `DELETE /prompts/{id}`, uno a uno.

**Conclusión.** Engram no tiene purga por antigüedad, ni de memorias ni de prompts. Axiom no guarda nada de Engram por su cuenta, así que cualquier purga tendría que listar fechas e identificadores con Engram y borrarlos uno a uno. El formato de `engram export` (JSON con fechas) no se ha comprobado: exige volcar la base real y no se hizo.

**Propuesta, por orden de preferencia.**

1. **Pedirla a Engram (recomendada).** Una orden propia, por ejemplo `engram prune --older-than 180d [--prompts-only] [--project P] [--dry-run]`, que borre en la misma transacción que conoce el esquema. Es el único sitio que garantiza que no queda nada huérfano (relaciones, sesiones, sincronización en la nube). Axiom solo la documentaría en `docs/privacidad.md` y, si se quiere, la llamaría desde el panel.
2. **Envoltorio en Axiom, solo si la organización lo exige antes.** `axiom engram purge --older-than <duración> [--prompts-only] [--dry-run]`, con `--dry-run` por defecto y confirmación: exporta con `engram export --project`, filtra por fecha y llama a `engram delete prompt <id>` o `engram delete <id> --hard`. Riesgos: depende de un formato de exportación que Engram no promete estable (habría que fijarlo a la versión de `toolpins`), lanza un proceso por borrado y compite con el servidor MCP abierto por el agente. Tamaño M, más pruebas con una base sintética.
3. **Sin código.** Mantener lo de hoy: `docs/privacidad.md` explica cómo borrar por identificador, por proyecto o la carpeta entera. Suficiente si el plazo de conservación se aplica a mano o por proyecto.

Nada de esto es compromiso de F1-8: queda para que el usuario decida si se pide a Engram o se abre una feature propia.

## Spec viva

### Capacidad: engram-protocol-injection

```openspec
## ADDED Requirements

### Requirement: Captura de prompts configurable por proyecto (RF-ENG-07)

`axiom.yaml` PUEDE declarar `engram.capture_prompts` con `true` o `false`; sin declarar DEBE valer `true` y cualquier otro valor DEBE ser un error de configuración. Con `false`, `axiom sync` e `install` en el ámbito de proyecto DEBEN inyectar en todas las superficies del protocolo de Engram (sección completa, sección reducida e instrucciones de Codex) la variante que pide `capture_prompt: false` en todos los guardados y NO DEBE mencionar `mem_save_prompt` ni un valor por defecto `true`. Con `true` o sin la clave, el protocolo inyectado DEBE ser byte a byte el anterior a la clave. En el ámbito global, o con un `axiom.yaml` que no carga, la captura DEBE quedar activada. Ajustes del panel DEBE mostrar la clave de solo lectura.

#### Scenario: Proyecto que apaga la captura
- **DADO** un `axiom.yaml` con `engram.capture_prompts: false`
- **CUANDO** se ejecuta `axiom sync` en el proyecto con Claude Code
- **ENTONCES** el `CLAUDE.md` del proyecto pide `capture_prompt: false` en todos los guardados
- **Y** no contiene `mem_save_prompt`

#### Scenario: Proyecto sin la clave
- **DADO** un `axiom.yaml` sin bloque `engram:`
- **CUANDO** se ejecuta `axiom sync`
- **ENTONCES** el protocolo inyectado es el de siempre

#### Scenario: Valor no booleano
- **DADO** un `axiom.yaml` con `engram.capture_prompts: quizá`
- **CUANDO** se carga la configuración
- **ENTONCES** la carga falla con un error que nombra `engram.capture_prompts`
```

### Capacidad: change-start-from-work-item

```openspec
## ADDED Requirements

### Requirement: Contexto de terceros privado y sin restos (RF-ARR-20)

El staging, los adjuntos y el contexto adoptado de un work item DEBEN escribirse con ficheros `0600` y directorios `0700`, también al reescribir un fichero que ya existía con otro modo; en Windows la escritura NO DEBE fallar por estos modos. Cuando el borrado de un staging retirado falla, `--adopt` DEBE barrer al terminar los temporales del cambio en `<common>/axiom/change-start/v1/.tmp/<cambio>/`, también cuando la adopción ya estaba completa (`already_adopted`), siempre bajo el cerrojo del cambio, sin red y sin cambiar el contexto adoptado. Ninguna operación DEBE borrar un staging sin adoptar salvo `--discard`, ni los temporales de otro cambio.

#### Scenario: Permisos del staging y del contexto adoptado
- **DADO** un work item con un adjunto
- **CUANDO** se ejecutan `axiom change start --from` y `--adopt` en Linux o macOS
- **ENTONCES** todos los ficheros del staging y del destino tienen `0600` y sus directorios `0700`

#### Scenario: Resto de un staging retirado
- **DADO** una adopción en la que falla el borrado del staging ya retirado
- **CUANDO** termina `axiom change start --adopt`
- **ENTONCES** no queda nada en `<common>/axiom/change-start/v1/.tmp/<cambio>/`
- **Y** los temporales de otros cambios siguen intactos
```

## Criterios de aceptación

- Sin declarar la clave, nada cambia: el protocolo inyectado es el de hoy.
- Con `engram.capture_prompts: false`, el protocolo que inyecta `axiom sync` en el proyecto pide `capture_prompt: false` en todos los guardados y no menciona `mem_save_prompt`.
- El contexto de work items y sus adjuntos se escriben con `0600`/`0700` (salvo Windows, donde no falla).
- Tras adoptar, no quedan restos del staging del cambio en `<v1>/.tmp/<cambio>/`.
- `docs/privacidad.md` inventaría cada dato local, quién lo lee, cómo apagar la captura y cómo borrarlo.

## Progreso

- 2026-12-02: worktree creado desde `origin/main` (`07d952bea`). Premisas comprobadas (sección «Problema»).
- 2026-12-02: T1 en `f497edd2d`, T2 en `bdad5f640`, T3 en `2db0fbc80`, T4 en `c2f09c23a`, T5 en `7e5eded11`.
- 2026-12-02: T6 (investigación) con la integración de la spec viva (`RF-ENG-07`, `RF-ARR-20`) en el commit que cierra la feature.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr privacidad-datos-locales -Lane odd`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:ENG:1
    definitive: RF-ENG-07
    capability: engram-protocol-injection
    requirement: Captura de prompts configurable por proyecto (RF-ENG-07)
  - provisional: prov:ARR:1
    definitive: RF-ARR-20
    capability: change-start-from-work-item
    requirement: Contexto de terceros privado y sin restos (RF-ARR-20)
```
