// Package sizeratchet frena el crecimiento de los ficheros de producción más
// grandes y de las funciones más largas del repositorio.
//
// Solo tiene pruebas: TestProductionSizesDoNotGrow mide el código y lo compara
// con .size-baseline.txt, en la raíz. Las reglas y la forma de regenerar la
// línea base están en sizeratchet_test.go y en AGENTS.md.
package sizeratchet
