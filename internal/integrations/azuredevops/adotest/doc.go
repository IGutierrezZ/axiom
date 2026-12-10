// Package adotest es el doble de Azure DevOps de las pruebas del adaptador: un servidor httptest
// programable por ruta, con registro de peticiones y tiempo virtual, que simula la revisión (rev)
// de los work items; un reloj manual; y la instalación en las costuras del marco de integraciones.
//
// Garantía de RF-ADO-16: ninguna prueba que use este paquete puede llamar a Azure DevOps real. El
// cliente HTTP que entrega Server.HTTPClient rechaza (y hace fallar la prueba) cualquier petición a
// un host que no sea local.
//
// Estado de paquete: las pruebas que llaman a Install NO deben llamar a t.Parallel().
//
// # Alcance de la simulación (H-109)
//
// El doble reproduce el comportamiento del servicio real del que dependen las decisiones del
// adaptador, y solo ese. Simula:
//
//   - work items: lectura (también por lotes, con su máximo), PATCH con la comprobación «test /rev»,
//     campos que el proceso no define (TF51535), System.Tags con «add» que añade y «replace» que
//     fija (H-56), System.AssignedTo resuelto contra los miembros, alta de Tasks con relaciones,
//     WIQL por tipo y etiqueta, estados y campos por tipo, miembros del equipo paginados y adjuntos;
//   - api-version: un recurso en preview sin «-preview» responde 400 (H-48);
//   - System.Description (sanitizeHTML): quita comentarios y atributos id, class y data-* (H-53),
//     quita los saltos de línea entre etiquetas y reescribe las referencias de carácter del texto
//     como un serializador de DOM (H-66). Lo guardado no coincide byte a byte con lo enviado.
//
// No simula, entre otras cosas: el resto del saneado de HTML del servicio (etiquetas y atributos
// que retira o reescribe, como style, o la conversión de etiquetas), los envoltorios div que añade el
// editor web, las reglas del proceso más allá de los estados y campos sembrados, los permisos, ni
// los límites de uso salvo que la prueba los programe con Reply o Sequence. Esta normalización es
// una aproximación: no está observada byte a byte contra el servicio real, así que el adaptador no
// debe depender de que lo guardado sea exactamente lo que el doble guarda. Por eso summary push
// compara el bloque por contenido (azuredevops.sameHTMLContent) y la prueba de su envoltorio div
// siembra la descripción directamente.
//
// Cuando una verificación contra el servicio real (F7) muestre una diferencia que importe al
// adaptador, primero se amplía el doble con una prueba que la reproduzca y solo después se corrige el
// adaptador: así el arreglo tiene su RED.
package adotest
