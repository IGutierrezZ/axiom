# textos-y-specs

Tipo: bug

## Objetivo

Cerrar los hallazgos de texto y de spec de la ronda 6 (sesión S59): tildes del motivo RF-ARC-01 (H-205), coma
decimal en el recordatorio de `time record` (H-208), rutas relativas en los motivos de `gate record` y en los avisos
del delta de contexto (H-203), castellano en el sobre de `edit_authority_missing` y en `sdd status` sin cambio
elegido (H-204), el Propósito de `azure-devops-adapter` (H-202) y el título de `spec-baseline-integration` (H-200).

## Problema y porqué

- **H-205.** El motivo RF-ARC-01 de `sdd status` sale sin tildes («todavia», «esta aprobada», «integracion»).
- **H-208.** El recordatorio de `time record` dice «Imputa 0.5 h»: en castellano el decimal va con coma.
- **H-203.** Los motivos de compuerta cerrada de `gate record` y los avisos del delta de contexto citan rutas
  absolutas de la máquina; H-192 ya relativizó los de `edit_authority_missing`.
- **H-204.** El sobre de consentimiento de `edit_authority_missing` y la salida de `sdd status` sin cambio elegido
  siguen en inglés; H-193 tradujo los motivos vecinos.
- **H-202.** El Propósito de `azure-devops-adapter` dice que el adaptador imputa horas; tras H-198 no lo hace.
- **H-200.** `spec-baseline-integration` se sigue titulando «… (INC-24)».

## Decisiones

Del triaje (`TRIAJE.md` › «Decisiones del usuario (ronda 6)», aceptado el 2026-12-14), vinculantes: H-205, H-208,
H-203, H-204 y H-202 `corregir` P3; H-200 `corregir` P3 quitando «(INC-24)» del título (RF-BAS-01 se queda).

De implementación:

- **H-208.** `formatHours` da la coma decimal en todo el texto para la persona de `integrations time` (recordatorio,
  `reminder.text`, salida de texto y avisos); la orden `--hours` que se registra para reintentar conserva el punto
  (`fmt.Sprint`), y la bandera sigue aceptando punto. `reminder.hours` sigue siendo un número JSON.
- **H-203.** Como H-192: las rutas del texto se relativizan a la carpeta maestra con `displayPaths`; una ruta fuera
  de ella sigue absoluta. `GateOpeningFor` recibe la raíz de presentación; `MissingContextDelta` devuelve la ruta ya
  para mostrar (sus dos consumidores solo la escriben en un aviso). No cambian el `--cwd` de las órdenes propuestas
  (`axiom sdd status … --cwd`, `axiom workspace validate --path`), que siguen absolutas.
- **H-204.** Se traducen el titular, el motivo, el valor, la evidencia, las etiquetas, los efectos y la nota del
  sobre; los tokens `granted`/`declined`, el token `blocked(edit_authority_missing)`, las invocaciones y las raíces
  (`missing_roots`, `--root`, evidencia) no cambian. El fixture del contrato es la salida exacta del constructor: se
  regenera y se actualiza su huella. En `sdd status` sin cambio elegido se traducen los motivos («No hay cambios
  OpenSpec activos…», selección ambigua, directorios solo de exploración) y las líneas de continuación de
  `select-change` y `archived`; los encabezados de sección del markdown (`### Next Selection Operation`, `### Blocked
  Reasons`…) son estructura común a toda la salida y se quedan.
- **H-202 y H-200.** Edición directa del preámbulo de la spec viva (una delta ODD no cambia Propósito ni título),
  como en H-185.

## Alcance autorizado

`internal/sddstatus/governance.go`, `gate_opening.go`, `design_context_note.go`, `workspace_declarations.go`,
`edit_authority_consent.go`, `status.go`; `internal/cli/integrations_time.go`, `sdd_gate_open.go`,
`sdd_gate_core.go`; sus pruebas; `contracts/sdd-integration/v1/fixtures/consent.fixture.json`;
`openspec/specs/azure-devops-adapter/spec.md` y `openspec/specs/spec-baseline-integration/spec.md` (preámbulo). No
toca `internal/dashboard`.

## Modo TDD

Desactivado por decisión del usuario del 2026-12-10 (Cortex XDR): sin `go test`, `go build`, `go run` ni
`go install` en local. RED y GREEN se comprueban en la CI de la PR. En local: `gofmt -l`, `go vet` de los paquetes
tocados y `bash scripts/deadcode-ratchet.sh`.

## Exploración

- **H-205.** `archiveDependencyFromGovernance` (`internal/sddstatus/governance.go:584-587`). Barrido de
  `internal/sddstatus` (palabras en -cion/-sion, «esta», «todavia», «mas», «tambien»…): es el único texto sin
  tildes. Prueba: `TestArchiveDependencyBlockedWithoutApprovedIntegrationGate` (`status_test.go:1187`).
- **H-208.** `timeReminderOf` (`internal/cli/integrations_time.go:91-97`) usa `formatHours` (`:220`, `%g`), que
  comparten la salida de texto (`:817-835`), `timeDoneText` (`:207`, `:211`) y los avisos (`:435`, `:608`, `:615`);
  la orden registrada para reintentar (`:765`, `--hours`) también la usa y debe conservar el punto. Prueba:
  `TestIntegrationsTimeRecordOnAClosedTaskRemindsWithoutWriting` (`integrations_time_test.go:358`).
- **H-203.** `gateClosedReason` e `integrationClosedReason` (`internal/sddstatus/gate_opening.go:55-60`, `:69-82`)
  citan `tasks.*.md` y `verify-report.md` absolutos; los usa `requireGateOpen` (`internal/cli/sdd_gate_open.go:42`).
  Delta de contexto: `designGateContextNote` (`design_context_note.go:53-54`), `designContextNotice`
  (`sdd_gate_open.go:70-74`) y la causa de archivo (`workspace_declarations.go:195-198`). Todos son texto; ninguno es
  campo de máquina. Pruebas: `sdd_gate_open_test.go:30`, `:184`; `design_context_note_test.go:30`;
  `declarations_archive_block_test.go:216`.
- **H-204.** `newEditAuthorityConsent` (`internal/sddstatus/edit_authority_consent.go:233-279`); el fixture
  `contracts/sdd-integration/v1/fixtures/consent.fixture.json` debe ser su salida byte a byte
  (`TestEditAuthorityConsentBuilderMatchesFixture`) y su huella está fijada (`consent_contract_test.go:35`); el
  esquema no restringe los textos. `sdd status` sin cambio: `status.go:595-605` (sin cambios activos),
  `:1346-1356` (selección ambigua) y `:1794-1810` (`select-change` y `archived`). Ningún consumidor de producción
  compara esos textos (panel, CLI y skills).
- **H-202.** `openspec/specs/azure-devops-adapter/spec.md:7`; RF-ADO de la estimación (`:708`) ya dice que el
  adaptador no imputa.
- **H-200.** `openspec/specs/spec-baseline-integration/spec.md:1`.
- **Trinquete de tamaños.** `status.go` (1969), `integrations_time.go` (847) y `RecordGate` (171) están en la línea
  base: las ediciones son en el sitio y no cambian su número de líneas.
- **Las decisiones del triaje siguen siendo válidas** con lo encontrado.

## Tareas

- [x] **T1 · H-205** — tildes del motivo RF-ARC-01; la prueba lo fija. Ruta: inline.
- [x] **T2 · H-208** — coma decimal en el texto de `integrations time`; la orden `--hours` conserva el punto;
  pruebas. Ruta: inline.
- [ ] **T3 · H-203** — rutas relativas a la maestra en los motivos de compuerta cerrada y en los avisos del delta de
  contexto; pruebas. Ruta: inline.
- [ ] **T4 · H-204** — sobre de consentimiento y `sdd status` sin cambio elegido en castellano; fixture y huella;
  pruebas. Ruta: inline.
- [ ] **T5 · H-202 y H-200** — Propósito de `azure-devops-adapter` y título de `spec-baseline-integration`. Ruta:
  inline.
- [ ] **T6 · Cierre** — `axiom archive integrate --odd textos-y-specs`, PR, `wait`, merge y `done`.

## Criterios de aceptación

- El motivo RF-ARC-01 dice «todavía», «no está aprobada» e «integración».
- `time record --hours 0.5` da «Imputa 0,5 h en la Task …» en `reminder.text` y en el texto, con `reminder.hours`
  0.5.
- La negativa de `gate record` por tareas pendientes nombra `openspec/changes/<cambio>/tasks.md` sin la raíz
  absoluta; los avisos del delta de contexto nombran `openspec/changes/<cambio>/context-impact.md`.
- El sobre de `edit_authority_missing` está en castellano con `granted`/`declined` intactos; `sdd status` sin cambio
  elegido da sus motivos y continuaciones en castellano.

## Verificación en F7

- F7.6: en F5 no hay motivos en inglés ni sin tildes (también el sobre de consentimiento si aparece); los motivos de
  compuerta cerrada y los avisos del delta citan rutas relativas; el recordatorio de F6 dice «0,5 h».

## Candidatos a hallazgo

## Progreso

- 2026-12-14: exploración hecha; documento creado.
