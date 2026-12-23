#!/usr/bin/env bash
# Pasos de .gitlab-ci.yml para la distribución corporativa de Axiom.
#
#   source gitlab-release.sh herramientas   instala goreleaser, syft, minisign y jq (deja el PATH listo)
#   gitlab-release.sh configuracion <ruta>  escribe la configuración de GoReleaser para este GitLab
#   gitlab-release.sh comprobar-etiqueta    exige una etiqueta anotada y protegida, en la punta de la rama por defecto
#   gitlab-release.sh comprobar-binario     exige que el binario use este GitLab y no lleve autoskills
#   gitlab-release.sh comprobar-firma <dir> comprueba la firma y las huellas de una carpeta
#   gitlab-release.sh publicar              sube dist/ y crea la release
#   gitlab-release.sh verificar             descarga la release publicada y la comprueba
#
# La release pública de GitHub no usa este fichero.
set -euo pipefail

readonly GORELEASER_VERSION=v2.15.2
readonly GORELEASER_SHA256=0ebdbf0353aba566b969dde746cc4e4806f96c27aa2f3971b229a9df7611fedc

die() {
  printf 'release en GitLab: %s\n' "$*" >&2
  exit 1
}

# identity es lo que se fija en el binario como origen y lo que nombra la firma.
identity() {
  : "${CI_SERVER_HOST:?}" "${CI_PROJECT_PATH:?}"
  printf '%s/%s' "$CI_SERVER_HOST" "$CI_PROJECT_PATH"
}

install_tools() {
  local work=/tmp/axiom-herramientas
  mkdir -p "$work/bin"
  apt-get update -qq
  apt-get install -qq -y --no-install-recommends jq minisign unzip >/dev/null
  curl --fail --silent --show-error --location --proto '=https' --output "$work/goreleaser.tar.gz" \
    "https://github.com/goreleaser/goreleaser/releases/download/$GORELEASER_VERSION/goreleaser_Linux_x86_64.tar.gz"
  printf '%s  %s\n' "$GORELEASER_SHA256" "$work/goreleaser.tar.gz" | sha256sum --check --strict --quiet ||
    die "la huella de goreleaser no coincide"
  tar -xzf "$work/goreleaser.tar.gz" -C "$work/bin" goreleaser
  # install-syft.sh espera las dos variables que da un runner de GitHub.
  : >"$work/path"
  RUNNER_TEMP=$work GITHUB_PATH=$work/path ./scripts/install-syft.sh
  export PATH="$work/bin:$(tail -n 1 "$work/path"):$PATH"
}

# write_config deriva la configuración de .goreleaser.yaml en lugar de mantener una
# copia. Cada texto debe aparecer exactamente una vez: si el fichero cambia, falla.
write_config() {
  local out=${1:?falta la ruta de salida} id module config
  id=$(identity)
  module=$(go list -m)
  config=$(<.goreleaser.yaml)
  replace_once() {
    local rest=${config#*"$1"}
    [[ "$rest" != "$config" && "$rest" != *"$1"* ]] || die "«$1» debe aparecer una sola vez en .goreleaser.yaml"
    config="${config%%"$1"*}$2$rest"
  }
  replace_once '-X main.version={{ .Version }}' \
    "-X main.version={{ .Version }} -X $module/internal/releaseorigin.GitLabProject=$id -X $module/internal/autoskill.RegistryMode=disabled"
  replace_once 'repo=IGutierrezZ/axiom;tag=' "repo=$id;tag="
  replace_once '--config .goreleaser.yaml' "--config $out"
  printf '%s\n' "$config" >"$out"
}

check_tag() {
  : "${CI_COMMIT_TAG:?}" "${CI_COMMIT_SHA:?}" "${CI_DEFAULT_BRANCH:?}"
  [[ "$CI_COMMIT_TAG" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || die "la etiqueta debe ser vX.Y.Z"
  [[ "${CI_COMMIT_REF_PROTECTED:-}" == true ]] || die "la etiqueta $CI_COMMIT_TAG no está protegida"
  git fetch --quiet --force origin "refs/tags/$CI_COMMIT_TAG:refs/tags/$CI_COMMIT_TAG" \
    "+refs/heads/$CI_DEFAULT_BRANCH:refs/remotes/origin/$CI_DEFAULT_BRANCH"
  [[ "$(git cat-file -t "refs/tags/$CI_COMMIT_TAG")" == tag ]] || die "la etiqueta debe ser anotada"
  local ref
  for ref in HEAD "refs/tags/$CI_COMMIT_TAG" "refs/remotes/origin/$CI_DEFAULT_BRANCH"; do
    [[ "$(git rev-parse "$ref^{commit}")" == "$CI_COMMIT_SHA" ]] || die "$ref no apunta al commit de la etiqueta"
  done
  go mod tidy -diff
  [[ -z "$(git status --porcelain)" ]] || die "el checkout tiene cambios"
}

# Una ruta `-X` equivocada no da error al enlazar: solo se ve en el binario.
check_binary() {
  local binaries=(dist/axiom_linux_amd64*/axiom) output code=0
  [[ ${#binaries[@]} == 1 && -x "${binaries[0]}" ]] || die "no hay un único binario de linux/amd64 en dist/"
  [[ "$("${binaries[0]}" help | tail -n 1)" == "Documentation: https://$(identity)" ]] ||
    die "el binario no toma sus actualizaciones de $(identity)"
  output=$("${binaries[0]}" skill scan --offline 2>&1) || code=$?
  [[ $code == 1 && "$output" == *"autoskills está desactivado"* ]] || die "el binario lleva autoskills encendido"
}

# check_signature comprueba en una carpeta la firma, su identidad y todas las huellas.
check_signature() {
  local dir=${1:?falta la carpeta} key trusted=""
  : "${CI_COMMIT_TAG:?}"
  for key in $(./scripts/canonicalize-release-public-keys.sh | tr ',' ' '); do
    trusted=$(minisign -VQ -m "$dir/checksums.txt" -x "$dir/checksums.txt.minisig" -P "$key" 2>/dev/null) && break
  done
  [[ "$trusted" == "repo=$(identity);tag=$CI_COMMIT_TAG" ]] || die "la firma de checksums.txt no es válida para esta release"
  (cd "$dir" && sha256sum --check --strict --quiet checksums.txt) || die "hay ficheros que no coinciden con checksums.txt"
}

# api llama a GitLab con el token del job sin ponerlo en la línea de órdenes.
api() {
  : "${CI_JOB_TOKEN:?}"
  curl --silent --show-error --location --config <(printf 'header = "JOB-TOKEN: %s"\n' "$CI_JOB_TOKEN") "$@"
}

release_files() {
  awk '{ print $2 }' "$1/checksums.txt"
  printf '%s\n' checksums.txt checksums.txt.minisig
}

publish() {
  : "${CI_API_V4_URL:?}" "${CI_PROJECT_ID:?}" "${CI_COMMIT_TAG:?}"
  local project="$CI_API_V4_URL/projects/$CI_PROJECT_ID" package status file
  package="$project/packages/generic/axiom/${CI_COMMIT_TAG#v}"
  check_signature dist
  status=$(api --output /dev/null --write-out '%{http_code}' "$project/releases/$CI_COMMIT_TAG")
  [[ "$status" == 404 ]] || die "la release $CI_COMMIT_TAG ya existe o no se puede consultar (HTTP $status); una versión publicada no se sustituye"
  while read -r file; do
    api --fail --output /dev/null --upload-file "dist/$file" "$package/$file" || die "no se pudo subir $file"
  done < <(release_files dist)
  # direct_asset_path es la ruta que pide `axiom upgrade`.
  release_files dist | jq --raw-input --slurp --arg tag "$CI_COMMIT_TAG" --arg package "$package" --rawfile notes dist/CHANGELOG.md '
    {tag_name: $tag, name: $tag, description: $notes, assets: {links:
      [split("\n")[] | select(length > 0) | {name: ., url: "\($package)/\(.)", direct_asset_path: "/\(.)", link_type: "package"}]}}' |
    api --fail --output /dev/null --header 'Content-Type: application/json' --data-binary @- "$project/releases" ||
    die "los ficheros están subidos, pero no se pudo crear la release"
}

verify_published() {
  : "${CI_API_V4_URL:?}" "${CI_PROJECT_ID:?}" "${CI_COMMIT_TAG:?}"
  local releases="$CI_API_V4_URL/projects/$CI_PROJECT_ID/releases" work file
  work=$(mktemp -d)
  [[ "$(api --fail "$releases/permalink/latest" | jq -r .tag_name)" == "$CI_COMMIT_TAG" ]] ||
    die "$CI_COMMIT_TAG no es la última release"
  for file in checksums.txt checksums.txt.minisig; do
    api --fail --output "$work/$file" "$releases/$CI_COMMIT_TAG/downloads/$file" || die "no se pudo descargar $file"
  done
  while read -r file; do
    [[ -e "$work/$file" ]] || api --fail --output "$work/$file" "$releases/$CI_COMMIT_TAG/downloads/$file" ||
      die "no se pudo descargar $file"
  done < <(release_files "$work")
  check_signature "$work"
}

case "${1:-}" in
  herramientas) install_tools ;;
  configuracion) write_config "${2:-}" ;;
  comprobar-etiqueta) check_tag ;;
  comprobar-binario) check_binary ;;
  comprobar-firma) check_signature "${2:-}" ;;
  publicar) publish ;;
  verificar) verify_published ;;
  *) die "paso desconocido: «${1:-}»" ;;
esac
