# Ronda 7: correcciones antes de F7.7

Tipo: bug

Corregir los ocho hallazgos aprobados del triaje de F7.6. H-220 respeta el contrato y queda fuera. No lanzar F7.7 ni publicar.

- [x] T1 · H-209: continuaciones copiables desde el panel con espacios en `--cwd`. Ruta inline; comprobado con `go test ./internal/dashboard -run 'TestGate(PublishProjectsPublishRefusals|StatusContinuationQuotesWorkspace|RecordProjectsCoreRefusals)' -count=1`. La reproducción de `sdd status` en PowerShell confirmó el fallo original; no se ejecutó `publish`.
- [ ] T2 · H-210: el panel muestra el estado canónico de las tareas con marcador de diferida.
- [ ] T3 · H-215, H-216, H-217, H-218 y H-221: corregir el texto sin cambiar el comportamiento.
- [ ] T4 · H-219: cada ruta sin subir se atribuye a su rama y repositorio.

Verificación con pruebas Go acotadas por paquete y pruebas del panel si cambia su presentación. Sin orden explícita de TDD en la configuración del proyecto; se añaden regresiones focalizadas.

## Impacto en la spec

Sin impacto en la spec

Motivo: se corrigen las continuaciones y los mensajes y se completa la paridad del panel con el estado existente (RF-WEB-03 y RF-ARC-20), sin alterar las reglas de publicación, las compuertas ni el estado de las tareas.
