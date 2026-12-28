# ODD: la comprobación entre fases exige las dos copias de cada artefacto (comprobacion-dos-copias)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/comprobacion-dos-copias.md`. Espejo Engram: `odd/comprobacion-dos-copias/tasks`, proyecto `axiom`.
> Rama: `fix/comprobacion-dos-copias` · worktree `C:\repos\axiom-wt\comprobacion-dos-copias\axiom`.

Tipo: bug

## Objetivo

Que el orquestador SDD compruebe, tras cada fase y en los dos ritmos, que el artefacto está en las dos copias que guarda `hybrid`. Cierra H-265 y H-264.

## Problema y porqué (verificado en `main` `88602b83a`)

En Axiom los artefactos SDD se guardan siempre en OpenSpec y en Engram (RF-PRE-12). En F7.10 P7, `sdd-apply` guardó el progreso en una sola copia (H-263) y nadie avisó.

- **H-265, ritmo automático.** La comprobación entre fases lee el artefacto «in the active backend» y solo define los casos `engram` y `openspec`. Con `hybrid`, una sola copia la pasa.
- **H-265, ritmo interactivo.** No hay comprobación, y `multirepo` usa siempre ese ritmo.
- **Contradicción con Engram caído.** `sdd-phase-common.md` manda informar de una copia fallida como persistencia parcial, y la comprobación automática trata `partial` como un fallo: repetiría la fase y se detendría, aunque la doctrina dice que se sigue con la copia pendiente.
- **H-264.** El orquestador de Antigravity busca las referencias de los artefactos solo en Engram.

## Alcance

- Una regla única, en la sección nueva «Artifact Copy Check (MANDATORY)» de todos los orquestadores: un texto compartido y su copia en el flujo de Claude Code.
- El punto «Artifact existence» de la comprobación automática, en sus seis textos, remite a esa regla.
- Las referencias de artefactos en Antigravity.
- Fuera: el código que calcula el estado, y las skills de fase, que ya guardan las dos copias.

## Decisiones

- **La regla va en una sección propia, delante de «Artifact Store Mode»**, no en cada ritmo ni dentro de esa sección: el instalador sustituye «Artifact Store Mode» por un texto corto en ocho runtimes, y la regla se perdería.
- **Una copia que la fase declaró pendiente no detiene nada**; se avisa y se sigue. Es el mismo criterio de RF-PRE-20.
- **Una copia que falta sin declararlo se completa desde la otra**, relanzando la fase una vez y sin rehacer su trabajo.
- **El fichero es imprescindible y la copia de Engram no**: si tras ese intento falta el fichero, se detiene; si solo falta Engram, queda pendiente.
- La regla comprueba que cada copia existe y es de esta ejecución, sin cargar los dos cuerpos para compararlos: duplicaría el gasto de contexto en cada fase.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`. En este equipo no se ejecuta `go test` (Cortex XDR): las pruebas de contrato las valida la CI de la PR. En local se buscan en los textos de `main` y de la rama las mismas frases que exigen las pruebas, y se pasan `gofmt`, `go vet` y `scripts/deadcode-ratchet.sh`.

## Tareas

Ruta de todas: directa en línea; son textos ya localizados. Previsión: unas 150 líneas sin contar los golden, una PR.

- [x] **T1.** La regla de las dos copias en todos los orquestadores, con su prueba (H-265).
- [x] **T2.** Antigravity pasa las referencias del almacén informado (H-264).
- [x] **T3.** Spec viva, comprobaciones y evidencia.

## Criterios de aceptación

- Los once textos que reciben los runtimes contienen la misma regla, en «Artifact Copy Check (MANDATORY)», y declaran que vale en los dos ritmos.
- La comprobación automática ya no habla de «active backend» y remite a la regla.
- Engram no disponible no detiene ninguna fase.
- Ningún orquestador busca las referencias de los artefactos solo en Engram.

## Spec viva

### Capacidad: sdd-preflight-configuration

```openspec
## ADDED Requirements

### Requirement: La Comprobación entre Fases Exige Todas las Copias del Almacén (RF-PRE-21)

Cuando termina una fase que guarda un artefacto en el cambio, y antes de mostrar su resultado o lanzar la siguiente, el orquestador SDD DEBE comprobar que existe cada copia que guarda el almacén que informa `axiom sdd status` y que es la de esa ejecución: el fichero con `openspec` e `hybrid`, y la observación con `engram` e `hybrid`. Con `hybrid`, una sola copia NO DEBE bastar. La comprobación DEBE hacerse en los dos ritmos, automático e interactivo, y NO DEBE exigir cargar los dos cuerpos para compararlos.

Si Engram no está disponible o la fase declaró su copia como pendiente, el orquestador DEBE nombrar la copia pendiente y seguir; eso por sí solo NO DEBE contar como un fallo de la fase, aunque esta termine en `partial` solo por ese motivo. Si falta una copia que la fase no declaró, DEBE relanzar la fase una sola vez para completarla desde la que existe, sin rehacer el trabajo. Si después sigue faltando el fichero, DEBE detenerse e informar; si solo falta la de Engram, DEBE declararla pendiente y seguir. Si no existe ninguna copia, la fase DEBE tratarse como fallida. Las referencias de los artefactos que recibe cada fase DEBEN salir del almacén y las rutas que informa el estado, nunca solo de Engram. Esta regla DEBE estar en los orquestadores de todos los runtimes.

#### Scenario: Una fase deja una sola copia sin avisar
- **DADO** un cambio `hybrid` cuya fase terminó con éxito y guardó el artefacto solo en Engram
- **CUANDO** el orquestador la comprueba, en cualquiera de los dos ritmos
- **ENTONCES** relanza la fase una vez para escribir el fichero desde la observación, sin rehacer el trabajo
- **Y** no lanza la fase siguiente mientras falte el fichero

#### Scenario: Engram no está disponible
- **DADO** un cambio `hybrid` y una fase que guardó el fichero y declaró pendiente la copia de Engram
- **CUANDO** el orquestador la comprueba
- **ENTONCES** nombra la copia pendiente y sigue
- **Y** no repite la fase ni la da por fallida

#### Scenario: Un proyecto multirepo, siempre interactivo
- **DADO** un proyecto `multirepo`
- **CUANDO** termina una fase
- **ENTONCES** el orquestador comprueba las dos copias antes de mostrar el resultado y preguntar si se continúa
```

## Progreso

- 2026-12-28: worktree creado sobre `main` `88602b83a`; documento creado.
- 2026-12-28: T1 (commit `ba8c58331`). Prueba nueva `TestArtifactCopyCheckRunsInBothModesOnEveryRuntime`, sobre los once runtimes. Los textos de la rama la cumplen y los de `main` fallan en todos: no tienen la sección. Los golden se editaron con un script, con el mismo cambio que sus fuentes; el JSON de OpenCode sigue siendo válido.
- 2026-12-28: T2 (commit `d4c13ef70`). Prueba nueva `TestNoRuntimeTakesArtifactReferencesOnlyFromEngram`; con el texto de `main` falla en Antigravity.
- 2026-12-28: T3. Spec integrada. `gofmt`, `go vet` de `internal/assets` e `internal/components/sdd` y `scripts/deadcode-ratchet.sh`, limpios. **Pendiente:** ejecutar las pruebas (CI de la PR) y observar la comprobación en un ciclo SDD real; las pruebas solo fijan el texto.

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:PRE:1
    definitive: RF-PRE-21
    capability: sdd-preflight-configuration
    requirement: La Comprobación entre Fases Exige Todas las Copias del Almacén (RF-PRE-21)
```
