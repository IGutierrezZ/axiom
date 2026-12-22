# Política de seguridad

## Versiones con soporte

Solo recibe correcciones de seguridad la **última versión estable** publicada en [Releases](https://github.com/IGutierrezZ/axiom/releases) (etiquetas `vX.Y.Z`). Las correcciones se publican en una versión estable nueva; no se mantienen ramas de versiones anteriores.

| Versión | Soporte |
| --- | --- |
| Última estable (`vX.Y.Z` más reciente) | ✅ |
| Estables anteriores | ❌ Actualiza con `axiom upgrade` |
| Canal beta (`main`, `go install …@main`) | ❌ La corrección llega con la siguiente estable |

## Cómo informar de una vulnerabilidad

**No abras un issue público ni una PR** con los detalles de una vulnerabilidad.

Infórmala en privado con GitHub Security Advisories:

1. Abre <https://github.com/IGutierrezZ/axiom/security/advisories/new>.
2. Describe el problema e incluye, si puedes:
   - la versión de Axiom (`axiom version`) y el sistema operativo;
   - los pasos mínimos para reproducirlo o una prueba de concepto;
   - el impacto que esperas (qué puede hacer quien lo aproveche);
   - si ya es público o conoces a alguien que lo esté aprovechando.

Solo el mantenedor ve el aviso. La conversación, la corrección y la publicación del aviso se coordinan en ese mismo espacio privado.

## Plazos orientativos

Son objetivos de un proyecto con un solo mantenedor, no compromisos contractuales:

| Paso | Plazo orientativo |
| --- | --- |
| Acuse de recibo | 5 días hábiles |
| Evaluación inicial y gravedad | 10 días hábiles |
| Corrección publicada (gravedad crítica o alta) | 30 días |
| Corrección publicada (gravedad media o baja) | En la siguiente versión estable |
| Divulgación coordinada | Al publicar la corrección, y como máximo a los 90 días del aviso |

Si un plazo no se puede cumplir, se explica el motivo en el aviso.

## Alcance

Entran en esta política:

- el binario `axiom` y su actualizador;
- los instaladores `scripts/install.sh` y `scripts/install.ps1`;
- los flujos de release y la cadena de verificación (firma minisign, SBOM y atestación de procedencia);
- la configuración que Axiom escribe en los agentes (permisos, MCP, hooks).

Quedan fuera las vulnerabilidades propias de dependencias o herramientas de terceros (agentes, servidores MCP, Engram™): infórmalas en su proyecto. Si Axiom las expone de una forma insegura, sí entran.

## Verificar una release

Cada release estable publica `checksums.txt` firmado con minisign, `executable-checksums.txt` con el SHA-256 de cada ejecutable sin comprimir, un SBOM SPDX por archivo y una atestación de procedencia de GitHub. Cómo comprobarlos: [`docs/release-signing.md`](docs/release-signing.md).
