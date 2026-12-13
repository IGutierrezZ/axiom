package cli

// Ayudas de `axiom integrations time propose|record` (separadas de integrations_time.go por tamaño).

const integrationsTimeHelp = `Uso: axiom integrations time <propose|record> --change <cambio> --role <rol> [banderas]

  propose   Propone las horas imputables del rol (solo lectura)
  record    Registra las horas del rol y recuerda imputarlas en la Task; en continuous, la cierra

Ejecuta ` + "`axiom integrations time <propose|record> --help`" + ` para ver las banderas de cada verbo.
Todos aceptan --cwd y --json (` + integrationsTimeSchema + `).
`

const integrationsTimeProposeHelp = `Uso: axiom integrations time propose --change <cambio> --role <rol> [--cwd <ruta>] [--json]

Propone las horas que el rol puede imputar. Es de solo lectura: no escribe en el tracker, en
integrations.yaml ni en .time-pending.yaml. Exige el vínculo de Task del rol (task_not_bound) con su
started_at registrado (role_not_started). Muestra el reloj desde el inicio (o desde la última
imputación de cierre del rol) hasta ahora, recortado a la jornada, la zona horaria usada, la
estimación del vínculo y OriginalEstimate, RemainingWork y CompletedWork leídos del tracker.

El recorte suma, por cada jornada (workday_hours, anclada a la hora local del inicio del rol), solo los
días de workdays; los minutos se truncan y las horas se redondean al cuarto de hora más próximo. La
propuesta no es vinculante: time record toma las horas de su propio --hours. Con una intención
pendiente del rol avisa time_pending sin tocarla.

Exige el plugin activo con el puerto de Tasks (sin él responde not_applicable con código 0 y sin red),
el vínculo del work item y, en checkpointed, la compuerta role-apply:<rol> aprobada con su digest
vigente. El carril ODD no está admitido.

Banderas:
  --change <cambio>  Cambio SDD (obligatorio)
  --role <rol>       Rol del roster sellado (obligatorio)
  --cwd <ruta>       Directorio de partida (por defecto, el directorio de trabajo)
  --json             Imprime el resultado como ` + integrationsTimeSchema + `

Sale con 0 si quedó hecho o no aplica; con 1 si se rechazó; con 2 por un error de uso.
`

const integrationsTimeRecordHelp = `Uso: axiom integrations time record --change <cambio> --role <rol> (--hours <horas> | --resolve-pending applied|discarded | --close-only) [--cwd <ruta>] [--dry-run] [--json]

Registra las horas del rol sin escribirlas en el tracker: valida la Task, anota en integrations.yaml
una imputación con actor (la identidad git), minutos, fecha, rol, item_id y un source único por cierre
(role.close/<rol>/<n>) y da el recordatorio «Imputa <h> h en la Task <id>: <URL>» (reminder en --json)
para que la persona las impute en el tracker como acostumbre su equipo. Las horas son las de la
propuesta de time propose que la persona confirme. En continuous, además, pasa la Task al estado
task_state_close sin reabrir una cerrada (un fallo de esa transición es un aviso); en checkpointed no
toca el estado, que aplica role.apply.approved.

No escribe intenciones en .time-pending.yaml. Una que dejara una versión anterior (que sí escribía
horas) la reconcilia releyendo la Task de la intención: sin aplicar, la borra y sigue; aplicada,
registra la imputación y avisa time_record_recovered (esa ejecución no registra sus --hours); en otro
caso rechaza con time_pending_ambiguous.

Banderas:
  --change <cambio>             Cambio SDD (obligatorio)
  --role <rol>                  Rol del roster sellado (obligatorio)
  --hours <horas>               Horas a registrar: decimal con punto, de dos decimales como mucho, 0 < h <= 1000
  --resolve-pending <decisión>  applied registra la imputación de la intención sin tocar el tracker;
                                discarded la borra. Incompatible con --hours y --close-only
  --close-only                  Solo en continuous: pasa la Task a task_state_close sin imputar horas.
                                Incompatible con --hours y --resolve-pending
  --cwd <ruta>                  Directorio de partida (por defecto, el directorio de trabajo)
  --dry-run                     Solo con --hours: da el recordatorio sin registrar nada y muestra la transición
                                prevista de continuous (plannedWrites, status dry_run); no_writes si no hay ninguna
  --json                        Imprime el resultado como ` + integrationsTimeSchema + `

Sale con 0 si quedó hecho o no aplica; con 1 si se rechazó; con 2 por un error de uso.
`
