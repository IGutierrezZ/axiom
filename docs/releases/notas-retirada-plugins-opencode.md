# Notas de migración: retirada de los plugins comunitarios de OpenCode

Versión de la retirada: **pendiente**. Axiom deja de instalar, comprobar y actualizar dos plugins de terceros para OpenCode: `opencode-subagent-statusline` y `opencode-sdd-engram-manage`. Política de versionado y retirada: [versionado.md](../versionado.md#retirada).

Los plugins propios de Axiom para OpenCode no cambian.

## Qué pasa si ya los tenías

- Siguen instalados y funcionando: Axiom no los borra ni toca tu configuración.
- `axiom update` y `axiom upgrade` ya no los muestran ni los actualizan.
- Están registrados en `~/.config/opencode/tui.json` sin versión, así que OpenCode puede descargar la última por su cuenta. Las versiones 2.x de `opencode-subagent-statusline` exigen OpenCode 2. Si usas OpenCode 1 y quieres conservarlo, fija la versión en ese fichero: `"opencode-subagent-statusline@1.3.1"`.

## Cómo quitarlos

```bash
axiom uninstall opencode-plugin sub-agent-statusline
axiom uninstall opencode-plugin sdd-engram-plugin
```

Cada orden pide confirmación y quita el plugin de `tui.json`, de `package.json`, de `node_modules` y de la caché de su última versión (`~/.cache/opencode/packages/<paquete>@latest`). Conserva los demás plugins. Si habías fijado una versión, su carpeta en esa caché se borra a mano.

## Acciones de quien publica

- Pegar este texto en las notas de la primera versión que incluya el cambio.
