# ODD: borrador de la pipeline de GitLab (pipeline-gitlab)

> **Documento vivo ODD.** Fichero autoritativo: `odd/tasks/pipeline-gitlab.md`. Espejo Engram: `odd/pipeline-gitlab/tasks`.
> Rama: `inc/pipeline-gitlab` · worktree `C:\repos\axiom-wt\pipeline-gitlab\axiom`.

## Objetivo

Dejar escrita la pipeline que compilará, analizará, firmará y publicará Axiom en el GitLab corporativo, para que la fase B empiece probándola y no escribiéndola.

## Problema y porqué

Sistemas exige que el binario salga del repositorio corporativo con análisis de seguridad, huella y firma. El usuario autorizó el borrador el 2026-12-23, sin esperar a la respuesta de Sistemas.

## Decisiones

- **Borrador inerte en GitHub.** No toca `release.yml`, `.goreleaser.yaml` ni `internal/releasepolicy`, que fija su contenido.
- **Configuración derivada, no duplicada.** GoReleaser no admite incluir otra configuración en su edición libre; una copia se separaría de la original. El script sustituye tres textos y falla si alguno no aparece exactamente una vez.
- **GoReleaser compila y firma, pero no publica.** Así el análisis de malware se hace sobre los ficheros definitivos y se suben esos mismos bytes. Publica un script con `curl` y el token del trabajo, que no ve la clave de firma.
- **Ficheros en el registro de paquetes**, enlazados con `direct_asset_path`. En el código de GitLab, una lectura de la API admite `read_api` (`lib/api/api.rb`), también en ese registro, aunque su documentación solo cite `api`.
- **El binario se comprueba ejecutándolo:** una ruta `-X` equivocada no da error al enlazar.
- **Imágenes y herramientas fijadas por huella**, y sin caché.

## Alcance autorizado

`.gitlab-ci.yml`, `scripts/gitlab-release.sh`, sus pruebas, `CODEOWNERS` y documentación. Fuera: subir nada a GitLab, instaladores, firma Authenticode y cambio de nombre del módulo.

## Modo TDD

`openspec/config.yaml` declara `strict_tdd: false`: comprobaciones funcionales. En este equipo no se ejecutan binarios de Go; las pruebas las pasa la CI.

## Entrega

`single-pr`, un commit por tarea.

## Tareas

- [x] T1 · Pipeline y script de publicación, con pruebas. Ruta: inline.
  - Commit: `59589dbd9`.
  - Pruebas: configuración derivada comparada con la pública; contrato de la pipeline (imágenes fijadas, versión de Go, un solo trabajo con la clave); publicación y verificación contra un GitLab simulado, con firma ajena, fichero cambiado y versión ya publicada.
  - En local: `bash -n`, YAML válido, configuración derivada con tres diferencias, `gofmt -l` y `go vet` limpios. Pruebas de Go, pendientes de la CI.
- [x] T2 · Guía de preparación y decisiones pendientes: `docs/pipeline-gitlab.md`. Ruta: inline.

## Sin verificar

La pipeline no se ha ejecutado en ningún GitLab: ni las plantillas, ni GoReleaser con la configuración derivada, ni ClamAV, ni las pruebas dentro de esos contenedores.

## Impacto en la spec

Sin impacto en la spec
Motivo: borrador sin ejecutar; el comportamiento del binario ya lo fijan RF-UPD-20 y la spec de autoskills.
