# Propuesta: documentos de spec tipados en la spec viva (H-95, modelo y composición; H-76)

## Intención

La spec viva de OpenSpec solo modela requisitos y escenarios. Un legado como el de la prueba de migración F7 trae, además de requisitos, glosario, modelo de datos, flujos de negocio, interfaces de usuario, integraciones y seguridad: información funcional valiosa que hoy solo se puede descartar. El diseño aprobado el 2026-12-10 (diseño H-95, §2) amplía OpenSpec, de forma opcional por proyecto, con **documentos de spec tipados**: un fichero por tipo y capacidad, con entradas `### <Título>` de cuerpo libre, y deltas `## ADDED|MODIFIED|REMOVED|RENAMED Entries` que el archivo integra con la misma composición que los requisitos.

Este cambio es la ola 1 del diseño: el modelo, la composición y la integración en el archivo (SDD y ODD). La adopción a documentos tipados, el panel y las skills son olas posteriores.

## Alcance

1. **Clave `sdd.spec_documents`** en `axiom.yaml`: lista no vacía, sin repetidos, de tipos de la lista cerrada `glosario`, `modelo-datos`, `flujos`, `interfaz`, `integraciones` y `seguridad`. Sin la clave, el comportamiento es el de hoy, byte a byte.
2. **Documento tipado** `openspec/specs/<dominio>/<tipo>.md`: entradas `### <Título>` con cuerpo libre y líneas `Origen:` opcionales; la clave de una entrada es su título. Una capacidad puede tener documentos tipados sin `spec.md`.
3. **Deltas** `openspec/changes/<c>/specs/<dominio>/<tipo>.md` con `## ADDED Entries`, `## MODIFIED Entries`, `## REMOVED Entries` y `## RENAMED Entries`, compuestas con el mismo compositor que los requisitos (`internal/openspecdoc/compose.go`), con clave por título.
4. **Integración en el archivo**: `axiom sdd archive-integrate` (SDD) y `axiom archive integrate --odd` (ODD, con vallas `openspec <tipo>` bajo `### Capacidad:`), todo o nada junto con los `spec.md`, idempotente.
5. **Registro y `check-ids`** ignoran las entradas tipadas: no son requisitos ni llevan identificador.
6. **H-76**: un ADDED con identificador definitivo escrito a mano que coincide con uno del legado (`sdd.legacy_sources`) deja de pasar sin aviso salvo que lo adopte con una línea `Origen:` (decisión del usuario del 2026-12-10; ver «Riesgos»).

## Fuera de alcance

- Adopción a documentos tipados, `kind` por unidad y alcance por sección (`internal/adoption`, otra sesión).
- Panel (`internal/livingdoc`, `internal/dashboard`) y skills (`internal/assets/skills`): olas 2 y 3.
- La orden `archive-compose`, el estado SDD de un cambio que solo trae documentos tipados y el resumen de la compuerta `spec`: se anotan como candidatos a hallazgo.

## Enfoque

- `openspecdoc` parametriza el compositor con una gramática de bloque (requisito o entrada) y expone `ComposeEntries`; `Compose` conserva firma y comportamiento.
- `workspace` valida la clave y expone la lista cerrada.
- `livespec` planifica cada documento tipado (crear, componer, reanudar o ya integrado) y lo escribe en el mismo conjunto atómico que las capacidades; los informes JSON añaden `documents` solo cuando hay documentos tipados.

## Riesgos

- **Compatibilidad**: sin la clave no cambia nada; las pruebas existentes de `openspecdoc` y `livespec` deben seguir en verde sin tocarlas.
- **H-76 frente a RF-RID-18**: RF-RID-18 dice hoy que un ID del legado no rechaza un ADDED que lo reutiliza, porque adoptar un requisito con su ID es legítimo. Contar siempre el legado como duplicado rompería la adopción de un documento compartido. El usuario eligió el 2026-12-10 rechazar solo el ADDED sin línea `Origen:` y modificar RF-RID-18.
