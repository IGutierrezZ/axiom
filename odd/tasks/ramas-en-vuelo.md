# ODD: ramas y cambios en vuelo (ramas-en-vuelo)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/ramas-en-vuelo.md`. Espejo Engram: `odd/ramas-en-vuelo/tasks`, proyecto `axiom`.
> Rama: `inc/ramas-en-vuelo` · worktree `C:\repos\axiom-wt\ramas-en-vuelo\axiom`.

## Objetivo

Convertir al retomarlos los cambios que ya estaban en vuelo antes de migrar a Axiom, sin importador por lotes: adoptar la rama de código que ya existe (H-59), sellar un cambio que solo toca la spec sin planificar ramas de código (H-20) y dejar constancia del origen legado del cambio, con aviso de marcar el original como migrado (H-05, H-23). Unidad U8 del triaje de la prueba de migración KVP25 (sesión S08).

## Problema y porqué

- **H-59.** Al convertir un bug con rama `fix/<n>` ya abierta, el agente no encontró cómo usar esa rama como la del rol y la rehízo con `git cherry-pick`, perdiendo el vínculo con la PR existente.
- **H-20.** Un cambio de adopción de spec en `multirepo` se sella con `fullstack`, que toca todos los repositorios de código: la instantánea del kickoff planifica la rama del cambio en los tres repos de código aunque no tocan código.
- **H-05 / H-23.** No hay forma de registrar de qué incremento o bug legado sale un cambio convertido, ni nada que recuerde marcar el original como migrado: quedan dos fuentes de estado (`metadata.yml` sigue en «Planificado»).

## Exploración (código de `main` `881ed7e2e`)

- **H-59, premisa matizada.** `<rama>-<rol>` solo sale con dos o más roles en el mismo repositorio: `planRepository` añade ramas de rol solo con `len(selection.roles) >= 2` (`internal/branch/planner.go:494-517`); con un rol, la rama del repositorio es la del cambio (`planner.go:486-493`), cuyo nombre sigue la precedencia `--branch` > instantánea > registro > plantilla > `<prefijo>/<cambio>` (`internal/branch/planner_template.go:62-88`). Si la rama no existe en local pero sí `origin/<rama>`, `ensure` la adopta con seguimiento, sin moverla y sin aplicar `--base` (`internal/branch/engine/ensure.go:613-636`, RF-BRA-27). Por tanto `axiom branch ensure --change <c> --role backend --branch fix/<n>` ya adopta la rama existente. La excepción se guarda en el registro local (`engine/ensure_registry.go:32`) y un `ensure` posterior la hereda (`engine/ensure_repos.go:41,68`); una distinta con ramas ya creadas da `plan_conflict` (`ensure_repos.go:57-66`).
- **H-59, hueco real.** La instantánea del kickoff se calcula al sellar con las excepciones del registro (`engine/snapshot.go:45-47`). Si `--branch` llega después de sellar, gana a la instantánea solo en ese checkout (`planner_template.go:68-69`), sin aviso: quien retome el cambio en otro puesto, sin registro, calcula el nombre de la instantánea y crea otra rama desde la base. Tampoco está documentada la ruta (`docs/manual-de-inicio.md`, `docs/usage.md:564` solo cita `--branch` para ramas pendientes).
- **H-59, decisión con la evidencia.** No hace falta `--adopt-branch`: la adopción ya existe con `--branch`. Se documenta la ruta (pasar `--branch <rama existente>` en el primer `ensure`, antes de sellar, para que la instantánea la lleve; cherry-pick solo si la rama arrastra commits ajenos) y se avisa cuando `--branch` sustituye a un nombre de la instantánea. Una bandera por rol solo cubriría nombres distintos por repositorio o dos roles en un repositorio, sin caso en KVP25: va a candidatos.
- **H-20 confirmado.** `ParseSealArgs` sella `fullstack` sin `--role` (`internal/kickoff/args.go:297-299`) y `touchingRoles` hace que un rol reservado toque todos los repositorios de código (`internal/branch/planner.go:384-392`, `multirole.IsReservedRole`, `internal/multirole/types.go:19`); igual en `declaredPaths` (`internal/branch/engine/engine.go:412`) y en el veredicto (`engine/verdict.go:311`). No existe identidad para «sin código».
- **H-20, ¿dónde más?** `IsReservedRole` también lo consultan `internal/handoff/validator.go:142` y `internal/multirole/detector.go:121` (rol válido sin declararlo), y `defaultRoleArtifactFiles` da a `fullstack` el par `tasks.md`/`verify-report.md` (`internal/kickoff/types.go:310-316`). `ApplyTopology` rechaza en `monorepo-embedded` todo rol distinto de `fullstack` (`args.go:343-358`) y `checkContinuousRoster` solo admite `continuous` con `fullstack` (`internal/kickoff/schema.go:146-160`).
- **H-05 / H-23 confirmado.** `Kickoff` no tiene campo de origen (`internal/kickoff/types.go:198-215`), `seal` no tiene bandera para él (`args.go:145-300`) y ni `kickoff show` ni `sdd status` (`internal/sddstatus/status_v2.go:140-154`) pueden proyectarlo. `change start --from` crea desde un work item, no desde el legado.

## Decisiones

- **H-59:** sin bandera nueva. Aviso en `ensure` (texto y `warnings` del JSON) cuando `--branch` sustituye a la rama del cambio de la instantánea en un repositorio, y ruta documentada en el manual. Prueba de regresión de la adopción con `--role` + `--branch` en `multirepo`.
- **H-20:** rol reservado `spec-only`, solo en `multirepo` y siempre solo: no toca ningún repositorio de código (el plan y la instantánea solo llevan el repositorio de specs), usa `tasks.md`/`verify-report.md` como `fullstack` y es válido sin declararlo en `axiom.yaml`. En `monorepo-embedded` sigue valiendo solo `fullstack`.
- **H-05 / H-23:** `axiom sdd kickoff seal --legacy-ref <ref>` guarda `legacy_ref` en `kickoff.yaml` (texto libre, una línea), `kickoff show` y `sdd status` lo proyectan (`legacyRef`) y el sellado avisa de marcar el original como migrado a `openspec/changes/<cambio>`. Se admite también con `--infer` (es un dato, no una decisión). El procedimiento de conversión va a la guía (S13).

## Tareas

TDD: desactivado (sin configuración en `axiom.yaml`); se exige igualmente prueba RED por hallazgo (brief del coordinador). Runner: `go test` por paquete y `-run` en `internal/cli`.

- [x] **T1 · H-20 — rol reservado `spec-only`.** Ruta: inline. `multirole.RoleSpecOnly`; `touchingRoles`, `untouchedRoleWarnings`, `declaredPaths` y el veredicto lo tratan como rol sin repositorios de código; `ApplyTopology` lo rechaza combinado o fuera de `multirepo`; ficheros `tasks.md`/`verify-report.md`. Comprobación: `go test ./internal/kickoff ./internal/multirole ./internal/branch/...` focalizado.
- [x] **T2 · H-05/H-23 — `legacy_ref`.** Ruta: inline. Campo en `Kickoff`, bandera `--legacy-ref`, proyección en `kickoff show`/`status`, aviso al sellar. Comprobación: `go test ./internal/kickoff` y `./internal/cli -run Kickoff`, `./internal/sddstatus -run` focalizado.
- [x] **T3 · H-59 — adopción de rama existente.** Ruta: inline. Aviso de `--branch` sobre la instantánea, prueba de adopción con `--role`, manual. Comprobación: `go test ./internal/branch/engine -run 'Ensure.*(Role|Exception)'`.
- [x] **T4 · Cierre.** `axiom archive integrate --odd ramas-en-vuelo` con la spec viva.

Previsión: unas 500 líneas de autor (sin `delivery.split_hint_lines` en `axiom.yaml`): una PR.

## Spec viva

### Capacidad: sdd-preflight-configuration

```openspec
## ADDED Requirements

### Requirement: Rol Reservado `spec-only` para Cambios sin Código en `multirepo` (RF-PRE-17)

`axiom sdd kickoff seal --role spec-only` DEBE sellar un cambio que solo modifica la spec (por ejemplo, una adopción de spec por áreas) sin rol de código. `spec-only` es una identidad reservada, válida sin declararla en `axiom.yaml`, y DEBE ser el único rol del roster: combinarla con cualquier otro rol, `fullstack` incluido, DEBE rechazarse sin escribir nada. Solo se admite en la topología `multirepo`; en `monorepo-embedded` el sellado DEBE seguir admitiendo solo `fullstack` (RF-PRE-11). El rol no toca ningún repositorio de código: el plan de ramas y la instantánea de política git del kickoff DEBEN contener solo el repositorio de specs, sin ramas de código y sin aviso de rol sin repositorios. Como `fullstack`, su plan es `tasks.md` y su informe `verify-report.md`, y su compuerta es `role-apply:spec-only`.

#### Scenario: Un cambio de adopción en multirepo no planifica ramas de código

- **DADO** un workspace `multirepo` con tres repositorios de código declarados por roles
- **CUANDO** se sella el cambio con `axiom sdd kickoff seal --role spec-only`
- **ENTONCES** el kickoff lleva el rol único `spec-only` con `tasks.md` y `verify-report.md`
- **Y** ni el plan de `axiom branch ensure` ni la instantánea del kickoff incluyen repositorios de código

#### Scenario: `spec-only` combinado o fuera de multirepo se rechaza

- **DADO** un workspace `multirepo`, o uno `monorepo-embedded`
- **CUANDO** se sella con `--role spec-only --role backend`, o con `--role spec-only` en `monorepo-embedded`
- **ENTONCES** el sellado falla con un mensaje que nombra la regla y no escribe `kickoff.yaml`
```

### Capacidad: sdd-lane-kickoff

```openspec
## ADDED Requirements

### Requirement: Origen Legado de un Cambio Convertido (RF-KOF-27)

`axiom sdd kickoff seal` DEBE admitir `--legacy-ref <ref>`, una referencia libre de una línea al incremento, bug o documento legado del que sale el cambio convertido al retomarlo (sin importador por lotes). El valor DEBE guardarse como `legacy_ref` en `kickoff.yaml`, en la misma escritura del sellado, también con `--infer`; un valor vacío o con saltos de línea DEBE rechazarse sin escribir. Al sellar con `legacy_ref`, la salida DEBE avisar de que el original se marque como migrado a `openspec/changes/<cambio>` para no mantener dos fuentes de estado. `axiom sdd kickoff show` y `axiom sdd status` DEBEN proyectar el valor como `legacyRef` (JSON) y la salida de texto de `kickoff show` lo DEBE nombrar. El campo es opcional y aditivo: un kickoff sin él no cambia y un binario anterior lo ignora.

#### Scenario: Sellar un cambio convertido registra su origen y avisa

- **DADO** un cambio sin sellar convertido desde el incremento legado `US-1234`
- **CUANDO** se ejecuta `axiom sdd kickoff seal --change c --execution-style checkpointed --legacy-ref "legacy:US-1234"`
- **ENTONCES** `kickoff.yaml` contiene `legacy_ref: legacy:US-1234`
- **Y** la salida avisa de marcar `legacy:US-1234` como migrado a `openspec/changes/c`
- **Y** `axiom sdd status c --json` proyecta `governance.kickoff.legacyRef`
```

### Capacidad: change-branch-lifecycle

```openspec
## ADDED Requirements

### Requirement: Adopción de una Rama de Código Existente con `--branch` (RF-BRA-48)

Una rama de código que ya existe (en local o como `origin/<rama>` traída) DEBE poder adoptarse como rama del cambio de su repositorio con `axiom branch ensure --change <c> --branch <rama>`, también junto a `--role <rol>`, cuando el repositorio tiene un único rol del cambio: la rama se reutiliza o se adopta desde el remoto (RF-BRA-27) sin moverla, sin sufijo de rol y sin aplicar `--base`. Cuando `--branch` sustituye en un repositorio a la rama del cambio que fija la instantánea del kickoff, `ensure` DEBE avisarlo (texto y `warnings` del JSON), nombrando ambas ramas y diciendo que la instantánea no cambia, de modo que quien retome el cambio en otro checkout debe repetir `--branch`; la ruta recomendada es pasar `--branch` en el primer `ensure`, antes de sellar, para que la instantánea la lleve.

#### Scenario: Adoptar `fix/<n>` como rama del rol

- **DADO** un cambio `multirepo` sellado con el rol único `backend` y `origin/fix/9` traída en su repositorio de código
- **CUANDO** se ejecuta `axiom branch ensure --change c --role backend --branch fix/9`
- **ENTONCES** la rama del repositorio de código es `fix/9`, adoptada desde `origin/fix/9`, sin sufijo `-backend`

#### Scenario: `--branch` tras sellar avisa de la instantánea

- **DADO** un cambio sellado cuya instantánea fija `feat/c` en un repositorio
- **CUANDO** se ejecuta `axiom branch ensure --change c --branch fix/9`
- **ENTONCES** el resultado incluye un aviso que nombra `fix/9` y `feat/c`
```

## Candidatos a hallazgo

- **C1 (H-59):** `--branch` es global a todos los repositorios de código del plan; no hay forma de adoptar ramas existentes con nombres distintos por repositorio, ni una rama de rol en un repositorio con dos o más roles (`planner_template.go:69`, `:92-106`). Sin caso en KVP25.
- **C2 (H-59):** `ensure` no comprueba que una rama adoptada contenga la base (`ensure.go:613-636`); una rama que arrastra commits ajenos se adopta sin aviso.
- **C3:** la batería completa de `internal/branch/engine` supera los 10 min por defecto de `go test` en local (también lo anotó S01); se probó focalizada con `-run` y `-timeout`.

## Verificación en F7

- Convertir BUG-5978 con `ensure --change <c> --branch fix/5978` en el primer `ensure` (antes de sellar) y comprobar que la instantánea la lleva y que `ensure --role backend` la adopta desde `origin/fix/5978`.
- Sellar la adopción por áreas con `--role spec-only` y comprobar que `kickoff.yaml` no planifica ramas en los repositorios de código.
- Sellar un cambio convertido con `--legacy-ref` y comprobar el aviso y `legacyRef` en `sdd status`.

## Progreso y evidencia

- **T1 · `b61b633af`** (`git show b61b633af`). RED: `go test ./internal/kickoff -run TestSealArgsSpecOnly` falló (roster combinado y sin topología aceptados; `tasks.spec-only.md`) y `go test ./internal/branch -run TestPlanSpecOnly` avisó de rol sin repositorios. GREEN: `./internal/kickoff`, `./internal/multirole`, `./internal/handoff`, `./internal/branch`, `./internal/components`, `./internal/assets`, `./internal/dashboard -run 'Role|Task'` y `./internal/branch/engine -run 'Multirepo|Fullstack|Verdict|Snapshot|Declared|Touch|Role'` en verde.
- **T2 · `2f4b07219`** (`git show 2f4b07219`). RED: `go test ./internal/cli -run TestRunSDDKickoffSealLegacyRef` falló con «bandera desconocida "--legacy-ref"». GREEN: `./internal/kickoff`, `./internal/cli -run 'TestRunSDDKickoff|Kickoff'`, `./internal/sddstatus -run 'Explainer|LegacyRef|V2'`, goldens regenerados.
- **T3 · `cc24ff4e3`** (`git show cc24ff4e3`). RED: `go test ./internal/branch/engine -run TestEnsureRoleAdoptsAnExistingCodeBranch` adoptó `fix/9` desde `origin/fix/9` sin sufijo (la adopción ya funcionaba) pero sin aviso de la instantánea. GREEN: `./internal/branch` y `./internal/branch/engine -run 'TestEnsureRoleAdoptsAnExistingCodeBranch|Exception|Snapshot|EnsureRole'`, `./internal/cli -run Help`.
- **T4.** `axiom archive integrate --odd ramas-en-vuelo --check` asignó `prov:PRE:1 → RF-PRE-17`, `prov:KOF:1 → RF-KOF-27` y `prov:BRA:1 → RF-BRA-48` antes de la integración real.

## Siguiente paso

PR con `scripts/axiom-worktree.ps1 pr ramas-en-vuelo -Lane odd`, CI, merge y `done`.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:PRE:1
    definitive: RF-PRE-17
    capability: sdd-preflight-configuration
    requirement: Rol Reservado `spec-only` para Cambios sin Código en `multirepo` (RF-PRE-17)
  - provisional: prov:KOF:1
    definitive: RF-KOF-27
    capability: sdd-lane-kickoff
    requirement: Origen Legado de un Cambio Convertido (RF-KOF-27)
  - provisional: prov:BRA:1
    definitive: RF-BRA-48
    capability: change-branch-lifecycle
    requirement: Adopción de una Rama de Código Existente con `--branch` (RF-BRA-48)
```
