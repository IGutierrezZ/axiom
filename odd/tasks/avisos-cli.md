# ODD: `project` rechaza lo que no conoce, `sync` dice qué pasó con el índice y se conservan las tareas diferidas (avisos-cli)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/avisos-cli.md`. Espejo Engram: `odd/avisos-cli/tasks`, proyecto `axiom`.
> Rama: `fix/avisos-cli` · worktree `C:\repos\axiom-wt\avisos-cli\axiom`.

Tipo: bug

## Objetivo

Cerrar H-258, H-266 y H-254, de la ronda 11 de la migración KVP25 (sesión S78).

## Problema y porqué (leído en `main` `88602b83a`, sin reproducir)

- **H-258.** `project list` y `project prune` no leen sus argumentos, y `switch` y `remove` ignoran lo que sobra. `prune` escribe: `axiom project prune --dry-run` o `--help` quita del hub los registros sin carpeta y los de worktrees.
- **H-266.** Con el índice de skills al día, `skillregistry.Regenerate` devuelve `cache-hit` sin contar, y `axiom sync` imprime «Skills indexed: 0 in AGENTS.md». También imprime 0 cuando el índice se omite. El número es el de `.atl/skill-registry.md`, no el de `AGENTS.md`, que puede no existir.
- **H-254.** Con `artifact_store: hybrid` declarado y un cambio que solo está en Engram, `reportArtifactStore` pone el almacén a `hybrid`. Después, `decorateDeferredTasks` solo respeta la lista si el almacén es `engram`: lee `sdd/<cambio>/tasks` como un fichero y vacía la lista que rellenó `resolveEngramStatus` (H-87).

## Alcance

- `cmd/axiom`: `project list`, `switch`, `remove` y `prune`.
- `internal/cli/sync.go`, `internal/app`: el gancho del índice tras `sync` y su línea en el informe.
- `internal/sddstatus/deferred_tasks.go`.
- Fuera: `--json` y `--dry-run` en `project`; contar las skills cuando el índice no cambia; el informe de un `sync` sin cambios, que no menciona el índice.

## Decisiones

- **Los cuatro subcomandos comparten un análisis propio, sin `flag`.** No tienen ninguna opción, y así el mensaje sale en castellano y nombra la opción tal como se escribió. Tras `--`, todo es posicional, como en `project add`.
- **Sin destino, `switch` y `remove` siguen saliendo con 1**, igual que `project add` sin ruta.
- **La ayuda va a la salida estándar**: es lo que se ha pedido.
- **El gancho devuelve el resultado del índice y el motivo de omisión**, en lugar de un número que no distingue los casos.
- **Sin cambios no se da un número**: contar exigiría leer todas las skills, que es lo que evita la caché.
- **La lista de diferidas se decide por el origen del cambio** (`ChangeRoot` empieza por `engram:`), no por el almacén informado.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): rojo y verde solo se pueden ver en la CI. En local: `gofmt`, `go vet` de los paquetes tocados y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea; cada una ronda las 100 líneas y no hay motivo para delegar. Previsión: unas 350 líneas, una PR.

- [x] **T1.** H-258: `project list|switch|remove|prune` rechazan opciones desconocidas y argumentos sobrantes, y admiten `--help`.
- [x] **T2.** H-266: `sync` distingue índice regenerado, sin cambios y omitido, y nombra el fichero.
- [x] **T3.** H-254: se conservan las tareas diferidas de un cambio que sale de Engram con `hybrid`.
- [x] **T4.** Spec viva, comprobaciones y evidencia.

## Criterios de aceptación

- `axiom project prune --dry-run` sale con 2 y el fichero del hub queda idéntico; `--help` sale con 0 y tampoco lo toca.
- Un `sync` con el índice al día no dice que hay 0 skills.
- Con `hybrid`, `deferredTasks` lista las tareas de la observación de Engram.

## Spec viva

H-254 no cambia ningún requisito: restaura RF-ARC-20 (`sdd-archive-lifecycle`), que ya exige listar cada tarea diferida.

### Capacidad: multi-project-hub

```openspec
## ADDED Requirements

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
```

### Capacidad: axiom-skills-index-governance

```openspec
## ADDED Requirements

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
```

## Progreso

- 2026-12-28: worktree creado sobre `main` `88602b83a`; documento creado.
- 2026-12-28: T1 (commit `78f222cd8`). Cuerpos en `cmd/axiom/project_hub_commands.go` y pruebas en `project_hub_commands_test.go`, con hub temporal. `gofmt` y `go vet ./cmd/axiom`, limpios; las pruebas, pendientes de la CI. El manual avisa de que `prune` no tiene ensayo.
- 2026-12-28: T2 (commit `d5d5118c3`). El informe de `sync` dice «Skills indexed: N in <ruta>», «Skill index unchanged: <ruta>» o «Skill index skipped (<motivo>)». Nadie más consume `SkillsIndexed` ni el gancho. Prueba nueva: `TestSyncReportDistinguishesTheSkillIndexOutcome`. `gofmt` y `go vet` de `internal/cli` e `internal/app`, limpios; las pruebas, pendientes de la CI.
- 2026-12-28: T3 (commit `d15ed2364`). La causa se confirma leyendo el recorrido: `ArtifactPaths.Tasks` es `sdd/<cambio>/tasks`, `readText` no encuentra ese fichero y la lista sale vacía. El caso `hybrid declarado` de `TestEngramStatusListsDeferredTasks` lo fija y fallaría en `main`, según esa lectura; no se ha ejecutado. `gofmt` y `go vet ./internal/sddstatus`, limpios.
- 2026-12-28: T4. Spec integrada: RF-HUB-20 y RF-SKI-10. La guarda de tamaños (`internal/sizeratchet`) habría fallado: el refresco del índice pasa a `internal/cli/sync_skill_index.go`, con lo que `sync.go` encoge, y `.size-baseline.txt` baja a los valores medidos con un script (`main.go` 1721, `sync.go` 2158; `runSyncWithSelectionScoped` sale de la lista con 146 líneas). `gofmt`, `go vet` de los cuatro paquetes tocados y `scripts/deadcode-ratchet.sh`, limpios. **Pendiente:** ejecutar las pruebas (CI de la PR) y comprobar con un binario nuevo `project prune --dry-run`, `project list --json` y dos `sync` seguidos.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:HUB:1
    definitive: RF-HUB-20
    capability: multi-project-hub
    requirement: Los Subcomandos de `axiom project` Rechazan lo que no Conocen (RF-HUB-20)
  - provisional: prov:SKI:1
    definitive: RF-SKI-10
    capability: axiom-skills-index-governance
    requirement: '`axiom sync` Dice qué Pasó con el Índice de Skills (RF-SKI-10)'
```
