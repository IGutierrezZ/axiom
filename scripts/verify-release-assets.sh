#!/usr/bin/env bash
set -euo pipefail

die() {
  printf 'remote release verification: %s\n' "$*" >&2
  exit 1
}

: "${GITHUB_REPOSITORY:?GITHUB_REPOSITORY is required}"
: "${MINISIGN_PUBLIC_KEYS:?MINISIGN_PUBLIC_KEYS is required}"
[[ "$GITHUB_REPOSITORY" == "IGutierrezZ/axiom" ]] || die "unexpected repository"

if ! canonical_public_keys=$(./scripts/canonicalize-release-public-keys.sh); then
  die "MINISIGN_PUBLIC_KEYS is not canonical"
fi
[[ "$canonical_public_keys" == "$MINISIGN_PUBLIC_KEYS" ]] || die "public-key canonicalization changed the configured value"

if [[ -v RELEASE_VERIFICATION_TAG ]]; then
  tag=$RELEASE_VERIFICATION_TAG
  [[ -n "$tag" ]] || die "RELEASE_VERIFICATION_TAG is empty"
else
  : "${GITHUB_REF_NAME:?GITHUB_REF_NAME is required when RELEASE_VERIFICATION_TAG is unset}"
  tag=$GITHUB_REF_NAME
fi
[[ "$tag" =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || die "tag is not exact stable semver"
version=${tag#v}

archives=(
  # El nombre lo da la plantilla {{ .ProjectName }}_... y este fork se llama
  # axiom. El archivo de procedencia (más abajo) usa el mismo prefijo, aunque
  # su name_template es explícito y no deriva del nombre del proyecto.
  "axiom_${version}_darwin_amd64.tar.gz"
  "axiom_${version}_darwin_arm64.tar.gz"
  "axiom_${version}_linux_amd64.tar.gz"
  "axiom_${version}_linux_arm64.tar.gz"
  # Windows se publica en zip y sin firma Authenticode (F1-10); su integridad
  # la da el mismo manifiesto firmado con minisign.
  "axiom_${version}_windows_amd64.zip"
  "axiom_${version}_windows_arm64.zip"
  # The deterministic provenance manifest (#3854) is a signed, checksummed
  # archive like the others: the publication policy requires it, so the
  # verifier must expect it too, or every stable after v2.4.0 fails here
  # before a single byte is checked (#4016).
  "axiom-release-provenance-v1.tar.gz"
)
# Un SBOM SPDX por archivo de plataforma; el de procedencia no lleva. Van en el
# manifiesto firmado y en la atestación, como los archivos.
sboms=()
for archive in "${archives[@]}"; do
  [[ "$archive" == axiom-release-provenance-v1.tar.gz ]] && continue
  sboms+=("${archive}.sbom.json")
done
# Las huellas de los ejecutables sin comprimir, también bajo el manifiesto firmado.
executable_manifest=executable-checksums.txt
subjects=("${archives[@]}" "${sboms[@]}" "$executable_manifest")
expected_assets=("${subjects[@]}" checksums.txt checksums.txt.minisig)

# Las atestaciones de procedencia las firma el job de publicación del mismo flujo
# y la misma ejecución que lanza esta verificación (release.yml desde la etiqueta),
# así que se exige exactamente esa identidad.
: "${GITHUB_WORKFLOW_REF:?GITHUB_WORKFLOW_REF is required}"
signer_workflow=${GITHUB_WORKFLOW_REF%%@*}
signer_ref=${GITHUB_WORKFLOW_REF#*@}
[[ -n "$signer_ref" && "$signer_ref" != "$GITHUB_WORKFLOW_REF" ]] || die "GITHUB_WORKFLOW_REF has no ref"
case "$signer_workflow" in
  "$GITHUB_REPOSITORY/.github/workflows/release.yml")
    [[ "$signer_ref" == "refs/tags/$tag" ]] || die "release workflow ref does not match the verified tag" ;;
  *) die "unexpected signer workflow $signer_workflow" ;;
esac

work=$(mktemp -d)
cleanup() {
  rm -rf "$work"
}
trap cleanup EXIT

release_json=$work/release.json
gh api "repos/$GITHUB_REPOSITORY/releases/tags/$tag" >"$release_json"
[[ "$(jq -r '.tag_name' "$release_json")" == "$tag" ]] || die "remote release tag mismatch"
[[ "$(jq -r '.draft' "$release_json")" == "false" ]] || die "remote release is still a draft"
[[ "$(jq -r '.prerelease' "$release_json")" == "false" ]] || die "stable release is marked prerelease"

mapfile -t actual_assets < <(jq -r '.assets[].name' "$release_json" | LC_ALL=C sort)
mapfile -t sorted_expected_assets < <(printf '%s\n' "${expected_assets[@]}" | LC_ALL=C sort)
if ! diff -u <(printf '%s\n' "${sorted_expected_assets[@]}") <(printf '%s\n' "${actual_assets[@]}"); then
  die "remote asset set is incomplete or unexpected"
fi

download_dir=$work/assets
mkdir -p "$download_dir"
gh release download "$tag" --repo "$GITHUB_REPOSITORY" --dir "$download_dir"
mapfile -t downloaded_assets < <(find "$download_dir" -maxdepth 1 -type f -printf '%f\n' | LC_ALL=C sort)
if ! diff -u <(printf '%s\n' "${sorted_expected_assets[@]}") <(printf '%s\n' "${downloaded_assets[@]}"); then
  die "downloaded asset set differs from the API"
fi

verified=false
trusted=""
IFS=',' read -r -a configured_keys <<<"$canonical_public_keys"
for signing_public_key in "${configured_keys[@]}"; do
  if trusted=$(cd "$download_dir" && minisign -VQ -m checksums.txt -x checksums.txt.minisig -P "$signing_public_key" 2>/dev/null); then
    verified=true
    break
  fi
done
[[ "$verified" == true ]] || die "remote checksum signature verification failed"
[[ "$trusted" == "repo=$GITHUB_REPOSITORY;tag=$tag" ]] || die "remote trusted comment identity mismatch"

mapfile -t manifest_assets < <(awk 'NF == 2 { print $2 }' "$download_dir/checksums.txt" | LC_ALL=C sort)
mapfile -t sorted_subjects < <(printf '%s\n' "${subjects[@]}" | LC_ALL=C sort)
if ! diff -u <(printf '%s\n' "${sorted_subjects[@]}") <(printf '%s\n' "${manifest_assets[@]}"); then
  die "el manifiesto firmado tiene entradas repetidas, ausentes o inesperadas"
fi
(cd "$download_dir" && sha256sum --check --strict checksums.txt)

# Cada huella de executable-checksums.txt debe ser la del ejecutable que va dentro
# del archivo publicado. Se extrae en una carpeta con el nombre del archivo, que es
# la ruta que cita el fichero.
extract_dir=$work/executables
executables=()
for archive in "${archives[@]}"; do
  case "$archive" in
    axiom-release-provenance-v1.tar.gz) continue ;;
    *.zip)
      executable=${archive%.zip}/axiom.exe
      mkdir -p "$extract_dir/${executable%/*}"
      unzip -q "$download_dir/$archive" axiom.exe -d "$extract_dir/${executable%/*}" ||
        die "$archive no contiene axiom.exe" ;;
    *)
      executable=${archive%.tar.gz}/axiom
      mkdir -p "$extract_dir/${executable%/*}"
      tar -xzf "$download_dir/$archive" -C "$extract_dir/${executable%/*}" axiom ||
        die "$archive no contiene axiom" ;;
  esac
  executables+=("$executable")
done
mapfile -t published_executables < <(awk '{ print $2 }' "$download_dir/$executable_manifest" | LC_ALL=C sort)
mapfile -t sorted_executables < <(printf '%s\n' "${executables[@]}" | LC_ALL=C sort)
if ! diff -u <(printf '%s\n' "${sorted_executables[@]}") <(printf '%s\n' "${published_executables[@]}"); then
  die "$executable_manifest tiene ejecutables repetidos, ausentes o inesperados"
fi
(cd "$extract_dir" && sha256sum --check --strict "$download_dir/$executable_manifest") ||
  die "una huella de $executable_manifest no coincide con el ejecutable del archivo publicado"

# Build provenance (SLSA) for every signed subject, from the exact signer
# workflow and ref, on a GitHub-hosted runner.
for subject in "${subjects[@]}"; do
  gh attestation verify "$download_dir/$subject" \
    --repo "$GITHUB_REPOSITORY" \
    --signer-workflow "$signer_workflow" \
    --source-ref "$signer_ref" \
    --deny-self-hosted-runners >/dev/null ||
    die "build provenance attestation does not verify for $subject"
done

printf 'remote release verification: autenticados %d archivos, %d SBOM y %d ejecutables de %s\n' "${#archives[@]}" "${#sboms[@]}" "${#executables[@]}" "$tag"
