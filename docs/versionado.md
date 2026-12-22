# Versionado, retirada y soporte

Axiom publica versiones con [Semantic Versioning](https://semver.org/lang/es/): `vMAYOR.MENOR.PARCHE`. Cada versión sale de una etiqueta `vX.Y.Z` sobre `main`, y sus notas, sus binarios y su firma están en las [releases de GitHub](https://github.com/IGutierrezZ/axiom/releases). No hay `CHANGELOG.md` en el repositorio: las notas de cada release son el registro de cambios.

## Qué sube cada número

**Mayor: rompe el contrato.** Un equipo tiene que cambiar algo suyo (un script, un `axiom.yaml`, un hábito) para seguir trabajando. Forman el contrato:

- **Los comandos y subcomandos** de la CLI: quitar uno, renombrarlo o cambiar lo que hace por defecto.
- **Los flags**: quitar uno, renombrarlo, cambiar su valor por defecto o su significado.
- **La salida `--json`** y los códigos estables (`task_not_bound`, `wrong_branch`…): quitar o renombrar una clave o un código, o cambiar su tipo.
- **El esquema de `axiom.yaml`, `kickoff.yaml` y `gates.yaml`**: una clave que pasa a ser obligatoria, cambia de significado o deja de aceptarse, o un fichero escrito por una versión que la siguiente ya no lee.

**Menor: añade sin romper.** Comandos, flags y claves opcionales nuevos, campos nuevos en la salida `--json` y cambios de comportamiento que no obligan a nadie a tocar lo suyo.

**Parche: corrige.** Errores corregidos sin cambiar el contrato.

No forman parte del contrato el texto de los mensajes (que se escriben en español, véase [`AGENTS.md`](../AGENTS.md)), la salida legible sin `--json`, el panel `axiom ui` y los paquetes internos.

Hasta la v3.12.0, algunas retiradas de comandos salieron en versiones menores (las notas de retirada de abajo). Desde esta política, retirar un comando, un flag o una clave es un cambio incompatible y sube la versión mayor.

## Cómo se ve en las notas

Los commits siguen [Conventional Commits](https://www.conventionalcommits.org/es/v1.0.0/). goreleaser agrupa las notas de cada release por el asunto del commit:

| Grupo | Asunto del commit |
|---|---|
| Cambios incompatibles | cualquier tipo con `!`: `feat!:`, `refactor(cli)!:` |
| Novedades | `feat:` o `feat(<ámbito>):` |
| Correcciones | `fix:` o `fix(<ámbito>):` |
| Otros cambios | el resto (refactorizaciones, fusiones de PR…) |

Los commits `docs:`, `test:` y `ci:` no aparecen. Un cambio incompatible **lleva `!` en el asunto**: las notas no leen el pie `BREAKING CHANGE:`, que sirve para explicar en el commit qué cambia y cómo migrar. La configuración está en `.goreleaser.yaml` (`changelog.groups`).

## Retirada

Lo que se retira sale entero en la versión que lo retira, **sin lápidas**: no queda un comando tumba, un no-op ni una limpieza automática en `install`, `sync`, `uninstall` o `upgrade` de lo retirado. Un estado guardado que lo nombre (por ejemplo, un agente o un componente retirado en `state.json`) sigue cargando: Axiom lo ignora y avisa en lugar de fallar.

Cada retirada publica una nota en `docs/releases/notas-retirada-<tema>.md` con:

1. la versión que lo retira;
2. qué desaparece;
3. qué limpiar a mano, y si hay que hacerlo **antes** de instalar esa versión;
4. un enlace a esta política.

| Retirada | Versión | Nota |
|---|---|---|
| RDD (`axiom review`) y `bench/` | v3.8.0 | [notas-retirada-rdd.md](releases/notas-retirada-rdd.md) |
| Seis agentes (Kiro IDE, Windsurf, Kimi Code, Hermes, OpenClaw y Kilo Code) | v3.9.0 | [notas-retirada-agentes.md](releases/notas-retirada-agentes.md) |
| GGA y lápidas de telemetría | v3.9.0 | [notas-retirada-gga-telemetria.md](releases/notas-retirada-gga-telemetria.md) |
| Arranque mínimo (TUI, persona heredada, presets, temas, logo y agent builder) | v3.10.0 | [notas-retirada-arranque.md](releases/notas-retirada-arranque.md) |
| `axiom knowledge` y `axiom semantic` | v3.10.0 | [notas-retirada-knowledge-semantic.md](releases/notas-retirada-knowledge-semantic.md) |
| Pi, y configurar agentes que no están en el equipo | pendiente | [notas-retirada-pi.md](releases/notas-retirada-pi.md) |

## Notas de cambio de comportamiento

Las notas generadas solo llevan el asunto de cada commit. Cuando un cambio que no retira nada sí obliga a alguien a actuar al actualizar (por ejemplo, porque cambia cómo se trata lo que dejó en marcha una versión anterior), la PR que lo introduce añade una nota en `docs/releases/notas-cambio-<tema>.md`, a partir de la [plantilla](releases/plantilla-notas-cambio.md), con:

1. la versión que lo incluye («pendiente» mientras no salga);
2. qué cambia;
3. a quién afecta;
4. qué hacer, y si es antes o después de actualizar;
5. el texto listo para pegar en las notas de la release.

Quien publica la versión pega ese texto en sus notas y pone la versión en la nota y en esta tabla.

| Cambio | Versión | Nota |
|---|---|---|
| El archivo ya no cambia estados en el tracker; un `archive` encolado por una versión anterior se entrega sin escribir | pendiente (posterior a v4.1.0) | [notas-cambio-archivo-integraciones.md](releases/notas-cambio-archivo-integraciones.md) |

## Soporte

- **Solo la última versión recibe correcciones.** No hay ramas de mantenimiento: una corrección sale en la siguiente versión, parche o menor, nunca en una versión anterior.
- **Antes de actualizar, lee las notas** de cada versión entre la tuya y la nueva, empezando por «Cambios incompatibles». `axiom upgrade` verifica la firma de la versión que instala.
- **Un proyecto puede exigir una versión mínima** con `axiom.min_version` en su `axiom.yaml`, para que nadie del equipo escriba con un Axiom más antiguo: véase [Versión mínima de Axiom](manual-de-inicio.md#versión-mínima-de-axiom-axiommin_version).
- **Si una versión falla en tu equipo, puedes volver a la anterior** mientras sale la corrección, como se explica a continuación. Informa del fallo: la corrección saldrá en una versión nueva.

### Volver a la versión anterior

Volver atrás instala una release publicada con la misma verificación que una actualización: la firma minisign de `checksums.txt` con las claves fijadas, el comentario de confianza de esa etiqueta y el SHA-256 del archivo. Si algo no cuadra, no se instala nada.

- **Si Axiom arranca:** `axiom upgrade --to v3.10.0`. Solo `--to` baja de versión: `axiom upgrade` sin él nunca lo hace. `--to` solo cambia Axiom, no admite nombres de herramientas, y con `--dry-run` muestra lo que haría sin cambiar nada.
- **Desde el panel** (`axiom ui`): en **Ecosistema**, la tarjeta «Actualizar herramientas» tiene un campo «Versión». Escribe `v3.10.0` y pulsa «Actualizar»: hace lo mismo que `axiom upgrade --to v3.10.0`, con la misma verificación, y antes de empezar pide confirmación con el aviso de los proyectos que quedarían bloqueados. Con el campo vacío actualiza a la última, como siempre.
- **Si Axiom no arranca,** `upgrade` no sirve para salir: reinstala la versión con el instalador.
  - Linux y macOS: `curl -fsSL https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.sh | AXIOM_VERSION=v3.10.0 bash` (la variable se aplica a `bash`, no a `curl`).
  - Windows: `.\install.ps1 -Version v3.10.0`, o `$env:AXIOM_VERSION = "v3.10.0"` antes de `irm https://raw.githubusercontent.com/IGutierrezZ/axiom/main/scripts/install.ps1 | iex`.
- **La versión es siempre una etiqueta estable exacta,** `vX.Y.Z`: se rechaza cualquier otra forma (`3.10.0`, `v3.10`, `v3.10.0-rc.1`) antes de descargar nada. Los instaladores solo la aceptan para el binario publicado, no con el canal beta ni con `go install`, y con ella no consultan cuál es la última release.
- **Los proyectos con una versión mínima mayor quedan bloqueados.** Antes de sustituir el binario, `axiom upgrade --to` avisa, sin impedirlo, de cada proyecto registrado cuyo `axiom.min_version` es mayor que la versión pedida, con su nombre y su ruta: sus órdenes que escriben fallarán hasta que vuelvas a actualizar. Los instaladores no comprueban los proyectos.
- **Después de volver atrás,** las demás órdenes te propondrán actualizar a la última al arrancar. Mientras no la quieras, define `AXIOM_NO_SELF_UPDATE=1`; para volver a la última, quítala y ejecuta `axiom upgrade`.
- **No hace falta haber guardado el binario anterior.** La copia previa que hace `axiom upgrade` guarda la configuración, no el binario: para volver atrás se descarga de nuevo la release publicada, con `--to`, el campo «Versión» del panel o el instalador.

## Migración a v4

Desde v4.0.0 el módulo Go se llama `github.com/IGutierrezZ/axiom/v4`: Go exige que la ruta de un módulo con etiquetas `v4.x.y` lleve el sufijo `/v4`. Solo cambia la instalación desde el código fuente:

- **Binario publicado** (instaladores y `axiom upgrade` en el canal estable): no hay nada que hacer. `axiom upgrade` descarga y verifica la release v4 como cualquier otra.
- **`go install` en el canal estable:** la ruta `/v3` se queda en v3.12.0. Instala la v4 con `go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@latest`.
- **Canal beta** (`AXIOM_CHANNEL=beta`, compilado desde `main`): un binario compilado con la ruta `/v3` se actualiza pidiendo a `go install` la ruta `/v3` en `main`, y Go la rechaza porque el `go.mod` de `main` ya declara `/v4`. Ejecuta una vez a mano:

  ```bash
  go install github.com/IGutierrezZ/axiom/v4/cmd/axiom@main
  ```

  Si Go devuelve un commit antiguo de `main`, antepón `GOPROXY=direct` (en PowerShell, `$env:GOPROXY="direct"` antes de la orden). A partir de ahí `axiom upgrade` vuelve a funcionar en el canal beta.
- **Binario publicado con el canal beta** (por ejemplo, la `4.0.0` de un instalador y después `AXIOM_CHANNEL=beta`): la versión no lleva el commit, así que la comprobación resuelve la etiqueta `v4.0.0` a su commit y lo compara con la cabeza de `main`. Solo ofrece `main@<sha>` cuando GitHub confirma que `main` avanza la release; si `main` va por detrás, ha divergido o no se puede comprobar, la versión queda como desconocida y el aviso pide conservar el binario instalado. Si la etiqueta no se puede resolver, el aviso da la orden de arriba para pasar a `main` a mano.
