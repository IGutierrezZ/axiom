# Notas de migración: retirada del canal beta

Versión de la retirada: **pendiente**. Axiom y Engram solo se instalan y se actualizan con versiones publicadas y verificadas. Desaparece el canal que compilaba `main` en tu equipo. Política de versionado y retirada: [versionado.md](../versionado.md#retirada).

## Qué desaparece

- La opción `--channel` de `axiom install` y de `install.sh`, y `-Channel` de `install.ps1`, con sus valores `beta` y `nightly`. Fallan como cualquier opción desconocida, sin instalar nada: quítalas de tus scripts.
- El efecto de la variable `AXIOM_CHANNEL`.
- La compilación de Axiom y de Engram desde `main` con `go install`, y la compilación de Axiom desde un clon del repositorio en `axiom upgrade`.
- En el panel, el selector «Canal» y «Buscar en main» de Ecosistema, `GET /api/system/version/main` y el campo `channel` de `POST /api/ecosystem/upgrade`, que ahora se ignora.

## Qué pasa si tienes `AXIOM_CHANNEL` definida

Nada se compila ni falla. `axiom install`, `axiom setup`, `axiom update`, `axiom upgrade` y los instaladores usan la última versión publicada y muestran este aviso mientras la variable tenga un valor distinto de `stable`:

> AXIOM_CHANNEL=beta ya no tiene efecto: el canal beta se ha retirado y Axiom solo usa versiones publicadas. Elimina la variable para no ver este aviso.

## Cómo volver a una versión publicada

Un Axiom compilado desde `main` muestra una versión como `v4.1.1-0.<fecha>-<commit>` en `axiom version`.

- **Volver ya:** `axiom upgrade --to vX.Y.Z`, con la última versión de las [releases](https://github.com/IGutierrezZ/axiom/releases). Descarga el binario, verifica su firma y su SHA-256 y lo pone en la misma ruta, sin compilar nada. Funciona aunque esa versión sea anterior a tu compilación, y también antes de instalar la versión que retira el canal.
- **Esperar a la siguiente:** `axiom upgrade` pasa a la siguiente versión publicada en cuanto sus cifras alcanzan las de tu compilación (`v4.1.1` o posterior en el ejemplo). Mientras tanto, `axiom update` y `axiom upgrade` avisan de que tu binario se compiló desde `main` y muestran la orden exacta para volver. Axiom nunca baja de versión sin `--to`.
- **Si tu Axiom no arranca o no admite `--to`,** reinstala con el instalador. Puede dejar el binario en otra carpeta: borra después el `axiom` compilado que quede en el directorio de `go env GOBIN` (o `bin` dentro de `go env GOPATH`).

## Qué limpiar a mano

1. **La variable.** Quita `AXIOM_CHANNEL` de tu perfil de shell, de las variables de entorno de Windows y de tus scripts.
2. **Engram compilado desde `main`.** Axiom no sustituye un Engram que ya está en el `PATH` y cuya versión no reconoce. Si lo instalaste con el canal beta, borra `engram` (`engram.exe`) del directorio de `go env GOBIN` (o `bin` dentro de `go env GOPATH`) y ejecuta `axiom install`: descarga la versión fijada y comprueba su SHA-256. Tu memoria está en `~/.engram` y no se toca.
3. **Go.** Si solo lo tenías para el canal beta, Axiom ya no lo necesita.

## Acciones de quien publica

- Pegar este texto en las notas de la primera versión que incluya el cambio.
- Poner esa versión en esta nota y en la tabla de [versionado.md](../versionado.md#retirada).
