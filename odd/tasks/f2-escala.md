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
- **Desvío:** el resumen del listado (`IncrementSummaryDTO`) no lleva `external_ref`. Para buscar por él hay que exponerlo, y eso toca producción de `internal/dashboard` (un campo en `types.go` y su lectura), aunque la consigna pedía evitarlo: es imprescindible para el criterio aprobado. El cambio es mínimo y aislado en un fichero nuevo para no chocar con `f2-dependencias`.
- «`Registry`» del diseño es el registro local de ramas (`internal/branch/registry`, `Store.List`), que el listado lee en cada petición para agregar los cambios de los worktrees.

## Decisiones

- **Carril.** ODD, fijado por la sesión coordinadora de la fase 2 (diseño aprobado por el usuario el 2026-12-03).
- **`external_ref` en el listado.** Campo `external_ref` (omitido si está vacío) en el resumen. En SDD se lee de `context/work-item.json` del cambio (lo escribe `axiom change start --adopt`); en ODD, de la línea `external_ref: <alias>:<id>` de la cabecera del documento, que es donde la escribe el orquestador (RF-RUT-22). La caché de inspección ya invalida la carpeta cuando cambia `context/`.
- **Búsqueda.** Función pura `matchesQuery(inc, query)` en `core/increment.js`: sin distinguir mayúsculas ni tildes, cada palabra de la consulta debe aparecer en el nombre, el título o la `external_ref`. Consulta vacía: todo coincide.
- **Pantalla.** Campo `type="search"` sobre los filtros. La búsqueda se combina con el filtro de fase y el de rol, los contadores de los chips cuentan solo lo que coincide y, con una búsqueda escrita, la sección de archivados del tablero se despliega para que se vean los resultados. La búsqueda dura la sesión de la pantalla (no se guarda como preferencia). «Quitar filtros» la borra también.
- **Benchmarks.** A mano, sin job de CI (en runners compartidos el ruido supera la señal). La orden para ejecutarlos va en la cabecera de cada fichero `_bench_test.go`; los generadores viven en esos mismos ficheros de prueba.
- **Umbral de paginación (fijado antes de medir).** Se pagina en el servidor solo si, con 500 archivados, el listado en régimen estable (caché caliente) supera 100 ms por petición o la respuesta supera 1 MB. Por debajo, no se implementa.

## Alcance autorizado

- T1: `internal/dashboard/assets/js/core/increment.js`, `internal/dashboard/assets/js/screens/incrementos.js`, `internal/dashboard/assets/index.html`, `internal/dashboard/types.go` (un campo), lectura de `external_ref` en `internal/dashboard` (fichero nuevo y dos llamadas), `internal/dashboard/jstest/increment.test.mjs` y pruebas Go del campo.
- T2: `internal/branch/registry`, `internal/dashboard` y `internal/livingdoc`, solo ficheros `_bench_test.go`.
- T3: `## Spec viva` integrada con `axiom archive integrate --odd f2-escala`.
- Fuera de alcance: paginación o `q` en el servidor (salvo que la medición supere el umbral), job de CI para benchmarks.

## Modo TDD

Desactivado: `openspec/config.yaml` declara `strict_tdd: false` y no hay elección del usuario. Comprobaciones: `node --test "internal/dashboard/jstest/*.test.mjs"`, `go vet` y `go test -run` de los paquetes tocados, y los benchmarks con `-benchtime=1x`; la batería completa, en la CI de la PR.

## Entrega

`single-pr`: una PR con un commit por tarea. Previsión: unas 600 líneas.

## Tareas

- [ ] T1 · Búsqueda por texto en Incrementos: `external_ref` en el resumen, `matchesQuery` en `core/` con sus pruebas `node --test`, campo de búsqueda en la pantalla.
- [ ] T2 · Benchmarks de `Store.List`, del listado de incrementos y del catálogo de la spec viva con generador de N archivados; cifras y decisión de paginación en este documento.
- [ ] T3 · `## Spec viva` integrada con `axiom archive integrate --odd f2-escala`, en el commit que cierra la feature.

Ruta: T1, T2 y T3 en línea (unidades acotadas y ya mapeadas; sin motivo para delegar un escritor).

## Criterio de terminado

- Pruebas `node --test` de `matchesQuery` en verde; pruebas Go de assets y del listado en verde.
- Los benchmarks compilan y corren con `go test -run '^$' -bench . -benchtime=1x` en sus paquetes.
- Cifras y decisión de paginación anotadas aquí.
- `scripts/pre-pr-check.sh` en verde.

## Spec viva

### Capacidad: local-web-dashboard

```openspec
## ADDED Requirements

### Requirement: Búsqueda por Texto en la Pantalla de Incrementos (prov:WEB:1)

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
