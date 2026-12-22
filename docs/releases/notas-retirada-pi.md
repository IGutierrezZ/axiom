# Notas de migración: retirada de Pi y solo agentes detectados

Versión de la retirada: **pendiente**. Dos cambios relacionados: Axiom deja de dar soporte a Pi (`pi`) y deja de configurar agentes que no están en el equipo. Axiom no instala ni proporciona ningún agente. Política de versionado y retirada: [versionado.md](../versionado.md#retirada).

> **Esta versión no limpia lo que instalaron versiones anteriores para Pi.** `axiom install`, `axiom sync`, `axiom uninstall` y `axiom doctor` ya no conocen sus rutas. Si lo usabas, ejecuta `axiom uninstall --agent pi` con la versión anterior antes de actualizar, o haz la limpieza de abajo.

## Solo agentes detectados

Un agente se da por detectado cuando su programa está instalado o existe su carpeta de configuración de usuario.

- `axiom install --agent <id>` y `axiom sync --agent <id>` fallan antes de escribir si alguno de los agentes pedidos no se detecta. Los scripts que preparan un equipo tienen que instalar antes el agente.
- `axiom install` sin `--agent` ya no elige todo el catálogo cuando no detecta ninguno: falla y lo dice.
- `axiom sync` omite con un aviso los agentes registrados que no se detectan y los conserva en el estado del proyecto.
- El dashboard no deja instalar en un proyecto un agente que no se detecta.

## Qué pasa con una instalación anterior de Pi

- Un estado (`~/.axiom/state.json` o el de un proyecto) que incluya `pi` sigue cargando: `axiom sync` avisa de que lo ignora y sincroniza el resto. La siguiente escritura del estado ya no lo guarda.
- `--agent pi` falla como cualquier agente desconocido.
- Desaparecen la opción `--pi-background-subagents` y la variable `AXIOM_PI_BACKGROUND_SUBAGENTS`: quita la opción de tus scripts.
- El registro de skills ya no busca en `.pi/skills`.
- La migración desde `~/.gentle-ai` ya no mueve `pi-codegraph.json`. Si ese fichero existe, la carpeta `~/.gentle-ai` se queda con él.

## Qué limpiar a mano

Borra solo lo que escribió Axiom; si editaste a mano alguno de estos ficheros, conserva lo tuyo. Pi sigue funcionando sin Axiom.

1. **Paquetes de Pi.** Los que instalaba Axiom: `gentle-pi`, `gentle-engram`, `pi-mcp-adapter`, `@juicesharp/rpiv-ask-user-question`, `pi-web-access` y `pi-btw`. Si no los quieres, retíralos uno a uno con `pi remove <paquete>`, por ejemplo `pi remove npm:gentle-pi`.
2. **Configuración de usuario.** `~/.pi/axiom/`, `~/.axiom/pi-codegraph.json` y, en `~/.pi/agent/mcp.json`, las entradas `engram`, `context7` y `codegraph` que no uses.

## Acciones de quien publica

- Pegar este texto en las notas de la primera versión que incluya el cambio.
