# ODD: Lista de modelos de Kiro y avisos cuando no se puede leer

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/kiro-model-catalog.md`.
> Espejo de recuperación en Engram: topic `odd/kiro-model-catalog/tasks`, proyecto `axiom`.
> Rama: `inc/kiro-model-catalog` · Worktree: `axiom-wt/kiro-model-catalog/axiom`.

## Objetivo

Que el bloque de Kiro en Ecosistema > Modelos ofrezca los modelos reales de la cuenta de la persona y, cuando no pueda, diga por qué y qué hacer.

## Problema

El bloque de Kiro (feature `ecosystem-models-catalogs`) es de texto libre sin sugerencias: Kiro no deja ningún fichero local con su lista de modelos. La única fuente es `kiro-cli chat --list-models --format json`, que depende de la cuenta. Hoy, sin `kiro-cli` o sin sesión iniciada, la persona no ve ningún aviso y no sabe qué falta.

Comprobado en esta máquina (kiro-cli 3.11.1, instalado en `%LOCALAPPDATA%\Kiro-Cli`, no estaba en el PATH de la sesión que lanzó el panel): sin sesión, el comando sale con código 1 y escribe `Not logged in. Set the KIRO_API_KEY environment variable or run `kiro-cli login` first.` en stderr.

## Alcance

- Dentro: paquete `internal/kirocli` (localizar el binario, listar modelos, clasificar fallos), bloque de Kiro del panel con las sugerencias y los avisos, y el texto de ayuda del panel.
- Fuera: iniciar sesión por la persona, usar `KIRO_API_KEY` y `axiom doctor` (se anotan como seguimiento).

## Restricciones

- Mensajes nuevos en español. Códigos estables en inglés (`missing_binary`, `not_logged_in`...).
- Tiempo máximo de 20 s, sin entrada estándar y con la salida acotada. Nunca se muestra la salida del comando.
- El formato JSON de `--list-models` no se ha podido ver sin sesión: el analizador es tolerante y se fija con la salida real en cuanto exista.
- Trinquete de tamaños: `types.go` está en su límite, así que los tipos de modelos por fase se mueven a `types_models.go`.
- TDD: desactivado (sin configuración). Comprobaciones funcionales con `go test` y `node --test`.
- Entrega: `single-pr`, un commit por tarea. No se abre la PR hasta verificar el formato con una sesión real.

## Tareas

- [x] **T1 · Paquete `internal/kirocli`.** Localiza `kiro-cli` en el PATH y, en Windows, en `%LOCALAPPDATA%\Kiro-Cli`. Ejecuta el listado con tiempo y salida acotados. Clasifica `missing_binary`, `not_logged_in`, `timeout`, `command_failed`, `output_too_large`, `unreadable_output` y `empty_catalog`. Ruta: inline.
- [x] **T2 · Bloque de Kiro y panel.** `kiroBlock` usa el listado como sugerencias y, si falla, `catalog_error` más `catalog_help` con la acción concreta. El panel muestra la ayuda. Los tipos de modelos por fase pasan a `types_models.go`. Ruta: inline.
- [x] **T3 · Formato real.** Con `kiro-cli login` hecho, se guarda la salida real como fixture y se ajusta el analizador. Bloqueada hasta que la persona inicie sesión.

## Criterios de aceptación

- Sin `kiro-cli`: el bloque de Kiro dice que falta y cómo instalarlo.
- Con `kiro-cli` sin sesión: dice que hay que ejecutar `kiro-cli login` y que es independiente del inicio de sesión del IDE.
- Con sesión: las sugerencias son los modelos que devuelve la CLI, y el campo sigue admitiendo texto libre.
- Una CLI instalada pero fuera del PATH del panel se encuentra igualmente en Windows.

## Progreso y evidencia

- **T1** (inline, commit `626526a9e`). `internal/kirocli.ListModels` ejecuta `kiro-cli chat --list-models --format json` con 20 s, sin entrada y con la salida acotada.
  - Pruebas del paquete en PASS: cada fallo clasificado, la CLI de Windows fuera del PATH y todas las formas JSON admitidas.
  - Contra el binario real, sin sesión: `err=not_logged_in`, y se encontró el binario aunque el proceso no tenía el PATH nuevo.
- **T2** (inline).
  - `kiroBlock` ofrece los modelos como sugerencias o, si fallan, `catalog_error` con `catalog_help`; el panel muestra la ayuda.
  - `types_models.go` recibe los tipos de modelos por fase y `types.go` baja de 972 a 901 líneas (línea base actualizada).
  - `go test ./internal/dashboard -run "EcosystemModels|PhaseModels|Wiring"` PASS, con `TestEcosystemModelsKiroBlockExplainsWhyThereAreNoModels` para los seis motivos.
  - `node --test "internal/dashboard/jstest/*.test.mjs"`: 134 PASS. `go test ./internal/sizeratchet` PASS.

- **T3** (inline). Con la sesión iniciada, `kiro-cli 3.11.1 chat --list-models --format json` sale con código 0 y devuelve `{"models":[{"model_id","model_name","description","context_window_tokens","rate_multiplier","rate_unit"}],"default_model":"auto"}`. La cuenta tiene 5 modelos: `auto`, `claude-opus-5.5`, `claude-sonnet-5.5`, `claude-haiku-5.5` y `minimax-m2.5`.
  - El analizador ya aceptaba esa forma sin cambios. Se añade la salida real como prueba (`TestParseModelsReadsTheRealKiroCLIOutput`).
  - `ListModels` contra el binario real devuelve los 5 modelos con `auto` primero.

## Siguiente paso

PR, fusión, `done` e instalación de la versión nueva.
