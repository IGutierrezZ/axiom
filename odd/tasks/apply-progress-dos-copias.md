# ODD: el progreso de `sdd-apply` se guarda y se busca en las dos copias (apply-progress-dos-copias)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/apply-progress-dos-copias.md`. Espejo Engram: `odd/apply-progress-dos-copias/tasks`, proyecto `axiom`.
> Rama: `fix/apply-progress-dos-copias` · worktree `C:\repos\axiom-wt\apply-progress-dos-copias\axiom`.

Tipo: bug

## Objetivo

Que `sdd-apply` guarde el progreso acumulado en OpenSpec y en Engram, y que el progreso anterior se busque en las dos copias. Cierra H-263.

## Problema y porqué (verificado en `main` `ebc7764d9`)

Visto en la prueba F7.10 P7 con Claude Code: tras un ciclo `/sdd-new` completo, el progreso está en Engram, no existe `openspec/changes/<cambio>/apply-progress.md`, `axiom sdd status` da `applyProgress: missing` y el subagente termina en `done` sin avisar.

- **Escritura.** La skill `sdd-apply` y sus cuatro agentes solo nombran el destino de Engram. La convención de OpenSpec no nombra el fichero. Solo lo hace el comando `/sdd-apply` de Claude Code, que no interviene en `/sdd-new`.
- **Lectura.** El paso 2b de la skill y todos los orquestadores buscan el progreso anterior solo con `mem_search`. Sin Engram, una segunda tanda no vería el fichero y perdería lo anterior.

## Alcance

- La skill `sdd-apply` (los dos niveles de modelo y `strict-tdd.md`), sus agentes de Claude Code, Copilot, Cursor y Kiro, y los comandos `sdd-apply` de Claude Code y OpenCode.
- Los textos compartidos: `persistence-contract.md`, `openspec-convention.md`, `engram-convention.md`, `sdd-phase-common.md` y el registro de correcciones de `judgment-day`.
- La continuidad del progreso en todos los orquestadores.
- Fuera: el código Go de producción. El binario ya busca el fichero (`internal/sddstatus/status.go`), y tanto `axiom sdd publish` como el archivado tratan toda la carpeta del cambio como documentación (`internal/docpaths/docpaths.go`, `Set.Root`).

## Decisiones

- **Un solo `apply-progress.md` por cambio**, también con varios roles: es lo que busca el binario y lo que dice `judgment-day`.
- **En `hybrid` se leen las dos copias.** Si falta una, vale la otra. Si difieren, se conservan las tareas y evidencias de ambas: antes de esta corrección, una tanda lanzada con el comando y otra con el orquestador dejaban copias distintas.
- **Es la única excepción** a la regla de no sustituir la copia de un almacén por la de otro, y queda escrita en las mismas secciones que fijan esa regla.
- **Una copia que falla queda pendiente**: se nombra en `risks` y no cambia el `status` de la fase, porque el ritmo automático trata un `partial` como un fallo.
- Los lectores de `sdd-verify` no se tocan: ya leen el localizador del estado, y la excepción común les alcanza.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas de contrato las valida la CI de la PR. En local, el rojo y el verde se comprueban buscando en los textos de `main` y de la rama las mismas frases que exigen las pruebas, junto con `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea; son textos ya localizados y no hay motivo para delegar. Previsión: unas 300 líneas sin contar los golden, una PR.

- [x] **T1.** `sdd-apply` guarda el progreso en las dos copias y lo retoma de cualquiera de ellas.
- [x] **T2.** Los orquestadores buscan el progreso anterior en el almacén informado.
- [x] **T3.** Spec viva, documentación, comprobaciones y evidencia.

## Criterios de aceptación

- Con `hybrid`, la skill, los cuatro agentes y los dos comandos piden escribir el fichero y la observación, y releer las dos.
- Con `openspec` solo se escribe el fichero; con `engram`, solo la observación; con `none`, nada.
- Ningún orquestador decide que no hay progreso anterior mirando solo Engram.
- Se conserva la fusión con las tandas anteriores.

## Spec viva

### Capacidad: sdd-preflight-configuration

```openspec
## ADDED Requirements

### Requirement: El Progreso de `sdd-apply` se Guarda y se Busca en las Dos Copias (RF-PRE-20)

Con el almacén `hybrid`, `sdd-apply` DEBE guardar el progreso acumulado en la observación `sdd/<cambio>/apply-progress` de Engram y en `openspec/changes/<cambio>/apply-progress.md`, lo lance el comando de la fase o el orquestador; con `openspec`, solo en el fichero; con `engram`, solo en la observación; con `none`, en ninguno. DEBE haber un único `apply-progress` por cambio, también con varios roles. Tras guardar, DEBE releer cada copia. Si una falla, DEBE conservar la otra, declarar la que falta como copia pendiente y terminar la fase con normalidad.

El progreso anterior DEBE buscarse en el almacén informado: el fichero de `artifactPaths.applyProgress` con `openspec` e `hybrid`, y la observación con `engram` e `hybrid`. En `hybrid`, si falta una copia vale la que exista, y la otra DEBE completarse al guardar; si difieren, DEBEN conservarse las tareas completadas y las evidencias de ambas. Una búsqueda vacía o fallida en Engram NO DEBE tratarse como ausencia de progreso cuando el fichero existe. Lo guardado DEBE incluir siempre el progreso de las tandas anteriores. Esta regla DEBE estar en la skill, los agentes y los comandos `sdd-apply`, y en los orquestadores de todos los runtimes.

#### Scenario: Un ciclo lanzado por el orquestador deja las dos copias
- **DADO** un cambio con el almacén `hybrid` iniciado con `/sdd-new`
- **CUANDO** el orquestador lanza `sdd-apply` y la fase termina
- **ENTONCES** existen `openspec/changes/<cambio>/apply-progress.md` y la observación `sdd/<cambio>/apply-progress`
- **Y** `axiom sdd status` informa de `applyProgress: done`

#### Scenario: Una segunda tanda sin Engram retoma el fichero
- **DADO** un cambio `hybrid` con `apply-progress.md` y Engram no disponible
- **CUANDO** se lanza otra tanda de `sdd-apply`
- **ENTONCES** la fase lee el fichero, omite las tareas completadas y guarda en él el progreso de las dos tandas
- **Y** declara la copia de Engram como pendiente sin detenerse

#### Scenario: Solo existe la copia de Engram
- **DADO** un cambio `hybrid` con la observación de progreso y sin `apply-progress.md`
- **CUANDO** se lanza otra tanda de `sdd-apply`
- **ENTONCES** la fase parte de la observación
- **Y** al guardar crea el fichero con el progreso acumulado

#### Scenario: Un almacén de una sola copia no escribe en el otro
- **DADO** un cambio cuyo almacén informado es `openspec`
- **CUANDO** `sdd-apply` guarda el progreso
- **ENTONCES** escribe `apply-progress.md` y no llama a Engram
```

## Progreso

- 2026-12-28: worktree creado sobre `main` `ebc7764d9`; documento creado.
- 2026-12-28: T1 (commit `b8e483586`). Pruebas nuevas en `internal/assets/sdd_apply_progress_copies_test.go`: las 55 frases que exigen están en la rama, y cada bloque fallaría con los textos de `main`. Ningún literal de las pruebas existentes se pierde.
- 2026-12-28: T2 (commit `6a102b33d`). Prueba nueva: `TestApplyProgressIsResolvedFromEveryCopyOnEveryRuntime`, sobre los once runtimes. Los textos de la rama la cumplen y los de `main` fallan en todos. Los golden se editaron con un script y su cambio coincide línea a línea con el de sus fuentes, incluido el JSON de OpenCode.
- 2026-12-28: T3. Spec integrada: RF-PRE-20. `docs/openspec-config.md` describe las dos copias del progreso. `gofmt`, `go vet` de `internal/assets` e `internal/components/sdd` y `scripts/deadcode-ratchet.sh`, limpios. **Pendiente:** ejecutar las pruebas (CI de la PR) y repetir P7 de F7.10 con un binario nuevo.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:PRE:1
    definitive: RF-PRE-20
    capability: sdd-preflight-configuration
    requirement: El Progreso de `sdd-apply` se Guarda y se Busca en las Dos Copias (RF-PRE-20)
```
