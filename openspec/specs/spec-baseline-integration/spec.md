# Especificación de Requerimientos: Integración de los Cambios en la Baseline del Proyecto (INC-24)

> **Incremento:** `inc-24-spec-baseline-profile` · **Rebanada:** C (integración) · **Tipo:** capacidad nueva
> **Idioma:** Español (castellano peninsular)

## Propósito

Definir cómo integra archive un cambio en la baseline declarada del proyecto: la composición determinista sobre documentos direccionables por requisito (patrón de encabezado, identidad por ID, plantilla de render, duplicados, frontera de bloque, fidelidad de bytes), la integración de documentos de prosa mediante edición dirigida con verificación nativa y traza por entrada, las precondiciones de la integración y la lectura de la baseline por las fases de planificación.

El mecanismo de edición dirigida con verificación nativa y traza (REQ-24.50 a REQ-24.52) se especifica aquí una sola vez; la integración del delta de contexto técnico lo reutiliza (`sdd-archive-lifecycle`, RF-ARC-04).

**Resultado esperado:** archive integra el cambio en los documentos declarados sin alterar un solo byte ajeno a los bloques editados, rechaza toda operación ambigua antes de escribir y deja una traza verificable por entrada.

## Términos

| Término | Definición |
|---|---|
| Bloque de requisito | Desde la línea de encabezado de un requisito hasta, sin incluirla, la siguiente línea de encabezado ATX de nivel menor o igual que el del requisito, sea requisito o no, fuera de bloques de código. Los encabezados de nivel mayor (por ejemplo h4 bajo un requisito h3) pertenecen al bloque. |
| Cola de secciones contiguas | Secciones no-requisito del mismo nivel que siguen directamente a un bloque, hasta el siguiente requisito de ese nivel o el siguiente encabezado de nivel menor. No pertenecen al bloque. |
| Familia de IDs | IDs que comparten el prefijo no numérico (por ejemplo `RF-`). |
| ID provisional | ID del encabezado de un requisito ADDED de las delta specs del cambio con identidad `id`. Archive lo sustituye por el ID definitivo en todo el texto que integra (REQ-24.59). |
| Referencia a un ID provisional | Aparición exacta del ID provisional como token completo en el texto a integrar: ni precedida ni seguida por letras, dígitos, `_` ni `-`, con distinción de mayúsculas y minúsculas. Todo token igual a un ID provisional del cambio es una referencia a él. |
| Texto integrado | Texto que archive escribe en los documentos del proyecto a partir del cambio: encabezados y cuerpos de los bloques de requisito, la nota de motivo que `--supersede` integra en un bloque conservado, las secciones del cambio en documentos de prosa y el texto de las entradas del delta de contexto. No incluye el texto preexistente de los documentos ni los ficheros del propio cambio. |
| Entrada | Cada requisito de la delta spec de un dominio de prosa o cada entrada del delta de contexto. |
| Traza de integración | Registro por entrada de lo que archive integró, en la carpeta del cambio y en el informe de archive. |
| Comprobación previa | Operación de solo lectura (`axiom sdd integrate check`) que aplica a las delta specs del cambio las validaciones de contenido que archive aplica antes de escribir (REQ-24.46), sin escribir nada y sin las precondiciones de git (REQ-24.49) ni la autorización de rutas externas (RF-CTX-12). |

## Ejemplo de traza (no normativo)

| Identificador | Documento | Ancla | Acción | Estado |
|---|---|---|---|---|
| RF-9001 → RF-008 | 01_Requisitos_Funcionales.md | RF-008 | added | integrated |
| inc-99-ejemplo | 03_Modelo_Datos.md | inc-99-ejemplo | modified | integrated |
| inc-99-ejemplo | 04_Flujos_Negocio.md | inc-99-ejemplo | added | pending |

## No cubre esta capacidad

- Actualizar `REGISTRO_INCREMENTOS.md` ni `REGISTRO_BUGS.md` del proyecto.
- Evaluar la corrección semántica de una edición en prosa: la verificación es determinista y solo comprueba presencia y alcance.
- Renumerar requisitos existentes.
- Normalizar los IDs duplicados de un documento: se exige previamente en el repositorio del proyecto.
- Elegir el actor que ejecuta la edición dirigida (decisión de diseño).

---

## 1. Capacidad: `spec-baseline-integration`

La composición generaliza la nativa de OpenSpec sin sustituirla: con perfil de requisito aplica identidad por ID y plantilla de render; sin perfil, conserva el comportamiento actual byte a byte. Los documentos de prosa se integran con edición dirigida y verificación nativa.

### Requirement: Consulta de un Requisito Existente en la Baseline para el Bug sin Delta (RF-BAS-01)

El motor DEBE poder resolver si un identificador de requisito existe en la baseline (`openspec/specs/`, la spec viva del proyecto) y, si existe, devolver sus escenarios. La resolución se hace por el identificador válido, según el patrón declarado del proyecto (RF-RID-01 de `requirement-identifiers`), que contiene el nombre del requisito (RF-ISO-03 de `sdd-iso-evidence`), y un requisito cuyo nombre no contiene ese identificador no puede citarse (supuesto visible). La consulta es de solo lectura y NO DEBE modificar ningún documento. La usa el bug con requisito existente (RF-ISO-05 de `sdd-iso-evidence`) para comprobar, en un cambio ISO, que el `Cubre:` apunta a un requisito existente y para conocer los escenarios que la matriz de verify debe cubrir (RF-ISO-06). Un identificador que no existe se informa como tal, sin error de ejecución, y un requisito existente sin escenarios se informa como existente con una lista de escenarios vacía.
(Previously: la resolución se hacía por la forma literal `REQ-<n>.<m>`; ahora es por el identificador válido según el patrón declarado del proyecto, que con el patrón por defecto coincide con `REQ-<n>.<m>`.)

#### Scenario: Un identificador existente se resuelve con sus escenarios

- **DADO** la baseline con el requisito `Subcomando axiom sdd status (REQ-13.1)` con dos escenarios
- **CUANDO** se consulta `REQ-13.1`
- **ENTONCES** se informa de que existe y se devuelven sus dos escenarios

#### Scenario: Un identificador inexistente se informa sin error

- **DADO** la misma baseline y el identificador `REQ-13.99`
- **CUANDO** se consulta `REQ-13.99`
- **ENTONCES** se informa de que no existe
- **Y** la consulta no falla ni modifica ningún documento

#### Scenario: Un requisito sin identificador en su nombre no puede citarse

- **DADO** la baseline con un requisito cuyo nombre no contiene un identificador válido según el patrón
- **CUANDO** se consulta cualquier identificador
- **ENTONCES** ese requisito no se devuelve para ningún identificador

#### Scenario: Un requisito existente sin escenarios se informa como tal

- **DADO** un requisito existente sin ningún `#### Scenario:`
- **CUANDO** se consulta su identificador
- **ENTONCES** se informa de que existe con una lista de escenarios vacía

#### Scenario: La consulta no escribe

- **DADO** cualquier consulta
- **CUANDO** termina
- **ENTONCES** el árbol de trabajo no presenta ningún cambio

#### Scenario: Con un patrón declarado, un identificador existente se resuelve con sus escenarios

- **DADO** un proyecto con `sdd: {id_pattern: "RF-<DOM>-<NN>"}` y la baseline con el requisito `Alta de usuario (RF-USU-01)` con dos escenarios
- **CUANDO** se consulta `RF-USU-01`
- **ENTONCES** se informa de que existe y se devuelven sus dos escenarios

#### Scenario: Con un patrón declarado, un identificador con el formato por defecto no es válido

- **DADO** el mismo proyecto y una baseline cuyo requisito se llama `Alta de usuario (REQ-30.1)`
- **CUANDO** se consulta `REQ-30.1`
- **ENTONCES** ese requisito no se devuelve, porque su nombre no contiene un identificador válido según el patrón del proyecto
- **Y** la consulta no falla ni modifica ningún documento
