#!/usr/bin/env bash
# Instala syft, que GoReleaser usa para generar el SBOM de cada archivo de la
# release (bloque `sboms:` de .goreleaser.yaml).
#
# La versión y el SHA-256 del tarball oficial van fijados aquí, como el resto de
# herramientas de la release: no se ejecuta ningún instalador remoto ni acción de
# terceros. Para actualizar syft, cambia las dos constantes a la vez, tomando el
# hash de `syft_<versión>_checksums.txt` de la release de anchore/syft.
#
# Solo para los runners de GitHub Actions (Linux x86_64): añade el directorio
# del binario a $GITHUB_PATH.
set -euo pipefail

readonly SYFT_VERSION=1.57.1
readonly SYFT_LINUX_AMD64_SHA256=bf52519eb57f675d47c07d43213cb6dff6449f3d6d1147ff6701ed91f44eef0c

die() {
  printf 'install-syft: %s\n' "$*" >&2
  exit 1
}

(( $# == 0 )) || die "arguments are forbidden; the version is pinned in this script"
[[ "$(uname -s)" == Linux && "$(uname -m)" == x86_64 ]] || die "only Linux x86_64 runners are supported"
: "${RUNNER_TEMP:?RUNNER_TEMP is required}"
: "${GITHUB_PATH:?GITHUB_PATH is required}"

archive="syft_${SYFT_VERSION}_linux_amd64.tar.gz"
work="$RUNNER_TEMP/syft-$SYFT_VERSION"
rm -rf -- "$work"
mkdir -p -- "$work/bin"

curl --fail --silent --show-error --location --proto '=https' --tlsv1.2 \
  --output "$work/$archive" \
  "https://github.com/anchore/syft/releases/download/v${SYFT_VERSION}/${archive}"
printf '%s  %s\n' "$SYFT_LINUX_AMD64_SHA256" "$work/$archive" | sha256sum --check --strict --quiet ||
  die "checksum mismatch for $archive"

tar -xzf "$work/$archive" -C "$work/bin" syft
[[ -x "$work/bin/syft" ]] || die "syft binary missing from $archive"
reported=$("$work/bin/syft" version --output json | jq -r '.version')
reported=${reported#v}
[[ "$reported" == "$SYFT_VERSION" ]] || die "syft reports version $reported, want $SYFT_VERSION"

printf '%s\n' "$work/bin" >>"$GITHUB_PATH"
printf 'install-syft: syft %s installed\n' "$SYFT_VERSION"
