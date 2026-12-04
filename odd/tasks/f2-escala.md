# ODD: Búsqueda de incrementos por texto y benchmarks del listado (f2-escala)

## Objetivo

1. Poder encontrar un cambio antiguo en la pantalla de Incrementos del panel con un campo de búsqueda por texto (nombre, título y `external_ref`), resuelto en el cliente con la lógica pura en `core/`.
2. Medir con benchmarks a mano los puntos calientes del listado (registro de ramas, listado de incrementos y catálogo de la spec viva) con un generador de N archivados, y decidir con cifras si hace falta paginar en el servidor.

## Problema y porqué

- `GET /api/increments` devuelve todos los cambios, activos y archivados, sin `limit` ni `q`. El panel pagina solo la vista (`ARCHIVED_PAGE`) y filtra por fase y rol, pero no hay forma de buscar un archivado concreto por su nombre, su título o su work item.
- No hay ninguna función `Benchmark` en `internal/`: no se sabe cuánto cuesta el listado cuando crecen los archivados.

## Revalidación contra `main` (`b4271e6ab`, 2026-12-04)

- `GET /api/increments`: `internal/dashboard/server.go:139` (antes `:135`); el listado es `listIncrements` en `internal/dashboard/service.go:291-379` (antes `:306-326`), con la caché de inspección por carpeta (`poll_cache.go`, #406) y la ejecución compartida.
- `incrementos.js`: `ARCHIVED_PAGE` en `:20`; filtros por fase en `:22-32` y por rol en `:94-101`. Los buscadores de otras pantallas están en `index.html:266` (`specs-filter`) y `:314` (`skills-filter`).
- 0 funciones `Benchmark` en `internal/`.
- Cifras del repositorio: 75 cambios SDD archivados, pero el listado devuelve además las 141 features ODD del checkout principal como archivadas (unos 216 elementos), 50 dominios y 663 requisitos en la spec viva.
- **Desvío:** el resumen del listado (`IncrementSummaryDTO`) no lleva `external_ref`. Para buscar por él hay que exponerlo, y eso toca producción de `internal/dashboard` (un campo en el resumen y su lectura), aunque la consigna pedía evitarlo: es imprescindible para el criterio aprobado. El cambio es mínimo y aislado en ficheros nuevos para no chocar con `f2-dependencias`. Tras el rebase sobre el trinquete de tamaño (#431), `IncrementSummaryDTO` pasa de `types.go` a `increment_summary.go` y la lectura se aplica en el cierre del listado, para no hacer crecer `types.go`, `service.go` ni `inspectIncrement`; `.size-baseline.txt` baja con `types.go`.
- «`Registry`» del diseño es el registro local de ramas (`internal/branch/registry`, `Store.List`), que el listado lee en cada petición para agregar los cambios de los worktrees.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño aprobado por el usuario el 2026-12-03).
- **`external_ref` en el listado.** Campo `external_ref` (omitido si está vacío) en el resumen. En SDD se lee de `context/work-item.json` del cambio (lo escribe `axiom change start --adopt`); en ODD, de la línea `external_ref: <alias>:<id>` de la cabecera del documento, que es donde la escribe el orquestador (RF-RUT-22). La caché de inspección ya invalida la carpeta cuando cambia `context/`.
- **Búsqueda.** Función pura `matchesQuery(inc, query)` en `core/increment.js`: sin distinguir mayúsculas ni tildes, cada palabra de la consulta debe aparecer en el nombre, el título o la `external_ref`. Consulta vacía: todo coincide.
- **Pantalla.** Campo `type="search"` sobre los filtros. La búsqueda se combina con el filtro de fase y el de rol, los contadores de los chips cuentan solo lo que coincide y, con una búsqueda escrita, la sección de archivados del tablero se despliega para que se vean los resultados. La búsqueda dura la sesión de la pantalla (no se guarda como preferencia). «Quitar filtros» la borra también.
- **Benchmarks.** A mano, sin job de CI (en runners compartidos el ruido supera la señal). La orden para ejecutarlos va en la cabecera de cada fichero `_bench_test.go`; los generadores viven en esos mismos ficheros de prueba.
- **Umbral de paginación (fijado antes de medir).** Se pagina en el servidor solo si, con 500 archivados, el listado en régimen estable (caché caliente) supera 100 ms por petición o la respuesta supera 1 MB. Por debajo, no se implementa.

## Alcance autorizado

- T1: `internal/dashboard/assets/js/core/increment.js`, `internal/dashboard/assets/js/screens/incrementos.js`, `internal/dashboard/assets/index.html`, `internal/dashboard/types.go` e `increment_summary.go` (el resumen, movido, con un campo nuevo), lectura de `external_ref` en `internal/dashboard` (fichero nuevo y dos llamadas), `.size-baseline.txt`, `internal/dashboard/jstest/increment.test.mjs` y pruebas Go del campo.
- T2: `internal/branch/registry`, `internal/dashboard` y `internal/livingdoc`, solo ficheros `_bench_test.go`.
- T3: `## Spec viva` integrada con `axiom archive integrate --odd f2-escala`.
- Fuera de alcance: paginación o `q` en el servidor (salvo que la medición supere el umbral), job de CI para benchmarks.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `node --test "internal/dashboard/jstest/*.test.mjs"`, `go vet` y `go test -run` de los paquetes tocados, y los benchmarks con `-benchtime=1x`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 600 líneas.

## Tareas

- [x] T1 · Búsqueda por texto en Incrementos: `external_ref` en el resumen, `matchesQuery` en `core/` con sus pruebas `node --test`, campo de búsqueda en la pantalla. Commit `b814e0429`. Pruebas: `node --test` (100 en verde), `go test ./internal/dashboard/ -run 'Asset|…|ParseODD|ExternalRef'` en verde. Sin revisión visual en un navegador (el panel necesita su servidor).
- [x] T2 · Benchmarks de `Store.List`, del listado de incrementos y del catálogo de la spec viva con generador de N archivados; cifras y decisión de paginación en este documento. Commit `fef06a3ac`.
- [x] T3 · `## Spec viva` integrada con `axiom archive integrate --odd f2-escala`, en el commit que cierra la feature (RF-WEB-58). Commit `b75dde03f`.

Ruta: T1, T2 y T3 en línea (unidades acotadas y ya mapeadas; sin motivo para delegar un escritor).

## Mediciones (2026-12-04)

Equipo: Windows 11, Intel Core Ultra 7 255H, con EDR activo (cada apertura de fichero cuesta del orden de 0,1-0,2 ms). Órdenes en la cabecera de cada `*_bench_test.go`. «Archivados = N» genera N cambios SDD archivados completos (con `context/work-item.json`) y N documentos ODD integrados, más 3 activos: hoy este repositorio tiene 75 + 141.

| Benchmark | N = 75 | N = 500 |
|---|---|---|
| `GetIncrements`, caché caliente | 42 ms | 214 ms |
| `GetIncrements`, servicio nuevo (frío) | 863 ms | 2,43 s |
| Respuesta JSON | 51 KB | 338 KB |
| `GetCatalog` (spec viva: 9 requisitos por archivado en 50 dominios) | 24 ms | 25 ms |
| `Store.List` del registro de ramas (N registros; con 20: 4 ms) | 16 ms | 102 ms |

Desglose del listado caliente con N = 500 (prueba temporal, no incluida): sello de las carpetas archivadas (`stat` + `ReadDir` de cada una) 99 ms; relectura de los documentos ODD integrados, que no tienen caché, 74 ms; `PendingArchive`, registro y `Locate`, unos 3 ms en total.

### Decisión sobre la paginación en el servidor

No se implementa. El listado caliente con 500 archivados (214 ms) supera el umbral de 100 ms fijado antes de medir, pero la respuesta (338 KB) queda muy por debajo de 1 MB, y el desglose muestra que el coste está en recorrer el disco, no en lo que se envía: el servidor tendría que seguir inspeccionando todas las carpetas para ordenar y contar, así que paginar la respuesta no lo reduciría. Además, dejaría sin cubrir la búsqueda en el cliente, que necesita todos los cambios. El umbral estaba mal planteado: medía el recorrido del disco, que la paginación no evita.

La mejora que sí atacaría el coste está fuera de este alcance y queda como seguimiento: dar caché por sello a los documentos ODD integrados, igual que la que ya tienen las carpetas SDD, y abaratar el sello de los archivados, que no cambian. Con el tamaño actual (unos 216 elementos) el listado caliente ronda los 60 ms. `Store.List` crece con los registros abiertos, no con los archivados (`done` los borra), así que no influye en la escala. El catálogo apenas cambia con el número de requisitos.

## Criterio de terminado

- Pruebas `node --test` de `matchesQuery` en verde; pruebas Go de assets y del listado en verde.
- Los benchmarks compilan y corren con `go test -run '^$' -bench . -benchtime=1x` en sus paquetes.
- Cifras y decisión de paginación anotadas aquí.
- `scripts/pre-pr-check.sh` en verde.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Búsqueda por Texto en la Pantalla de Incrementos (RF-WEB-58)

Cada elemento de `GET /api/increments` DEBE incluir el campo `external_ref` cuando el cambio procede de un work item: en un cambio SDD, el valor `external_ref` de su `context/work-item.json`; en una feature ODD, el de la línea `external_ref:` de la cabecera de su documento. Sin work item, el campo NO DEBE aparecer. La pantalla de Incrementos DEBE ofrecer un campo de búsqueda que filtre en el cliente, sin nuevas peticiones, por el nombre, el título y la `external_ref` de cada cambio, sin distinguir mayúsculas ni tildes y exigiendo que aparezcan todas las palabras escritas. La búsqueda DEBE combinarse con los filtros de fase y de rol, los contadores de los filtros DEBEN contar solo los cambios que coinciden y, con una búsqueda escrita, la sección de archivados del tablero DEBE mostrarse desplegada. «Quitar filtros» DEBE borrar también la búsqueda.

#### Scenario: Encontrar un archivado por su work item

- **DADO** un cambio archivado cuyo `context/work-item.json` declara `"external_ref": "ado:1234"`
- **CUANDO** se escribe `ado:1234` en el campo de búsqueda de Incrementos
- **ENTONCES** el cambio aparece en la sección de archivados desplegada y los demás que no coinciden no se muestran

#### Scenario: La búsqueda ignora mayúsculas y tildes

- **DADO** una feature ODD titulada «Búsqueda de incrementos»
- **CUANDO** se escribe `busqueda INCREMENTOS`
- **ENTONCES** la feature coincide

#### Scenario: Sin work item no hay `external_ref`

- **DADO** un cambio sin `context/work-item.json`
- **CUANDO** se realiza `GET /api/increments`
- **ENTONCES** su elemento no incluye el campo `external_ref`
```

## Identificadores asignados

```yaml
schema: axiom.requirement-ids/v1
pattern: RF-<DOM>-<NN>
assignments:
  - provisional: prov:WEB:1
    definitive: RF-WEB-58
    capability: local-web-dashboard
    requirement: Búsqueda por Texto en la Pantalla de Incrementos (RF-WEB-58)
```
