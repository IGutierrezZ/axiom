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
- [ ] T5 · `docs/privacidad.md`, enlaces desde la documentación existente, spec viva e integración.
- [ ] T6 · Investigación de la purga por antigüedad: conclusión y propuesta en este documento.

## Criterios de aceptación

- Sin declarar la clave, nada cambia: el protocolo inyectado es el de hoy.
- Con `engram.capture_prompts: false`, el protocolo que inyecta `axiom sync` en el proyecto pide `capture_prompt: false` en todos los guardados y no menciona `mem_save_prompt`.
- El contexto de work items y sus adjuntos se escriben con `0600`/`0700` (salvo Windows, donde no falla).
- Tras adoptar, no quedan restos del staging del cambio en `<v1>/.tmp/<cambio>/`.
- `docs/privacidad.md` inventaría cada dato local, quién lo lee, cómo apagar la captura y cómo borrarlo.

## Progreso

- 2026-12-02: worktree creado desde `origin/main` (`07d952bea`). Premisas comprobadas (sección «Problema»).

## Siguiente paso

T1.
