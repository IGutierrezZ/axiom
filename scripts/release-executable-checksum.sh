#!/usr/bin/env bash
# Anota en dist/executable-checksums.txt el SHA-256 de un ejecutable recién
# compilado. Es el hook `post` de cada destino en .goreleaser.yaml:
#
#   release-executable-checksum.sh <binario> <nombre publicado>
#
# <nombre publicado> es la ruta del ejecutable al descomprimir su archivo en una
# carpeta con el nombre del archivo, por ejemplo axiom_1.2.3_windows_amd64/axiom.exe.
#
# GoReleaser compila los destinos en paralelo: cada hook añade su línea con una
# sola escritura en modo append, así que ninguna pisa a otra. El orden no es fijo.
set -euo pipefail

if (( $# != 2 )) || [[ -z "$1" || -z "$2" ]]; then
  printf 'huella de ejecutable: uso: %s <binario> <nombre publicado>\n' "${0##*/}" >&2
  exit 1
fi

digest=$(sha256sum <"$1")
printf '%s  %s\n' "${digest%% *}" "$2" >>dist/executable-checksums.txt
