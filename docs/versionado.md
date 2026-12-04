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

## Soporte

- **Solo la última versión recibe correcciones.** No hay ramas de mantenimiento: una corrección sale en la siguiente versión, parche o menor, nunca en una versión anterior.
- **Antes de actualizar, lee las notas** de cada versión entre la tuya y la nueva, empezando por «Cambios incompatibles». `axiom upgrade` verifica la firma de la versión que instala.
- **Un proyecto puede exigir una versión mínima** con `axiom.min_version` en su `axiom.yaml`, para que nadie del equipo escriba con un Axiom más antiguo: véase [Versión mínima de Axiom](manual-de-inicio.md#versión-mínima-de-axiom-axiommin_version).
