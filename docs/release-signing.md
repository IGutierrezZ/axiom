# Release signing and key rotation

Axiom releases only when the protected `release` environment provides a real Minisign credential whose public key matches the trust anchors embedded in the binary. An unset, malformed, placeholder, or isolated test key stops both the updater and release workflow.

## User verification

1. Obtain the production Minisign public-key payload and its SHA256 fingerprint from a maintainer-controlled channel independent of the GitHub release assets.
2. Download `checksums.txt`, `checksums.txt.minisig`, and the archive from one exact `vMAJOR.MINOR.PATCH` release.
3. Verify the signed identity before trusting any checksum:

   ```bash
   minisign -VQm checksums.txt \
     -x checksums.txt.minisig \
     -P "$AXIOM_MINISIGN_PUBLIC_KEY"
   # Must print exactly:
   # repo=IGutierrezZ/axiom;tag=vMAJOR.MINOR.PATCH

   sha256sum --check --strict --ignore-missing checksums.txt
   ```

To get the SHA-256 of the uncompressed executable (the one an EDR sees) and check it with `Get-FileHash`, administrators can follow [Autorizar el ejecutable por su SHA-256](autorizar-ejecutable.md) (in Spanish).

The public key is not secret, but its provenance is security-critical. A key fetched only from the release page cannot authenticate that same page.

The installers do this for you. `scripts/install.sh` requires `minisign` (it stops and prints how to install it when it is missing), verifies `checksums.txt.minisig` with the keys pinned in the script (`RELEASE_MINISIGN_PUBLIC_KEYS`), requires the trusted comment `repo=IGutierrezZ/axiom;tag=<release tag>` and then checks the archive against the one line of `checksums.txt` whose second field is exactly its name. Any failure installs nothing, and no option skips it (`--insecure` was removed). `scripts/install.ps1` pins the same keys (`$RELEASE_MINISIGN_PUBLIC_KEYS`) and verifies the signature when `minisign.exe` is available; see [Windows distribution](#windows-distribution-unsigned-binary).

### SBOM and build provenance attestation

Each stable release also publishes, for every platform archive, an SPDX JSON SBOM named `<archive>.sbom.json` (for example `axiom_X.Y.Z_linux_amd64.tar.gz.sbom.json`). GoReleaser generates it with syft, pinned by version and SHA-256 in `scripts/install-syft.sh`. The SBOMs are listed in `checksums.txt`, so the minisign signature above covers them too. The release provenance archive has no SBOM: it only carries a manifest.

Every file in `checksums.txt` (the six archives, the provenance archive, the six SBOMs and `executable-checksums.txt`) also gets a [GitHub build provenance attestation](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations) (SLSA v1), signed through Sigstore with the OIDC identity of the publishing workflow. Verify it with the GitHub CLI, which needs no key of its own:

```bash
gh attestation verify axiom_X.Y.Z_linux_amd64.tar.gz \
  --repo IGutierrezZ/axiom \
  --signer-workflow IGutierrezZ/axiom/.github/workflows/release.yml \
  --source-ref refs/tags/vX.Y.Z \
  --deny-self-hosted-runners

gh attestation verify axiom_X.Y.Z_linux_amd64.tar.gz.sbom.json \
  --repo IGutierrezZ/axiom \
  --signer-workflow IGutierrezZ/axiom/.github/workflows/release.yml \
  --source-ref refs/tags/vX.Y.Z
```

Stable releases are published only by `release.yml` from a `vX.Y.Z` tag on `main`; the asset verification rejects any other signer workflow. The attestation proves which workflow, commit and runner built the file; the minisign signature remains the trust anchor the updater and the installers check. The post-publication `verify` job runs the same `gh attestation verify` on every file listed in `checksums.txt`, bound to its own workflow and ref, and fails the release when any of them does not verify.

### SHA-256 of the uncompressed executables

`executable-checksums.txt` lists the SHA-256 of the six executables as they are inside their archives, one line per target in `sha256sum` format:

```text
<sha256>  axiom_X.Y.Z_windows_amd64/axiom.exe
```

- **Origin.** The `post` build hook of each target (`scripts/release-executable-checksum.sh`) hashes the binary in `dist/` that GoReleaser archives afterwards. Targets build in parallel, so the line order is not fixed.
- **Authentication.** The file is listed in `checksums.txt`, so the minisign signature and the attestation cover it. It has no signature of its own.
- **Compatibility.** The updater and the installers look for the line of `checksums.txt` whose name is exactly their archive, so the extra entry does not affect installed versions.
- **Checks.** The distribution policy recomputes the six digests on the snapshot before publishing. The `verify` job extracts each executable from its published archive and fails when a digest differs.

The first release that carries this file is its real end-to-end check. On that release, confirm that:

1. the `preflight` job passes "Verify release distribution policy";
2. the `release` job summary lists the attestation of the 14 subjects in `checksums.txt`;
3. the `verify` job ends with `remote release verification: autenticados 7 archivos, 6 SBOM y 6 ejecutables de vX.Y.Z`.

## Provision the first signed release

> Maintainer-only boundary: this repository intentionally contains no production private key. The production public key appears only in the two installers, pinned as described above.

1. Generate the production pair on a controlled maintainer system. The CI key must be unencrypted because the runner is non-interactive; GitHub's protected environment secret provides encryption at rest and access control.

   ```bash
   minisign -G -W -p axiom-release.pub -s axiom-release.key
   ```

2. Extract the base64 payload from line 2 of `axiom-release.pub`. Publish that payload and a separately computed fingerprint through the project website or another maintainer-authenticated channel **before** publishing the first signed release.
3. Create or protect the GitHub Actions environment named `release`. Require appropriate reviewers and restrict it to protected stable-version tags.
4. Configure the public trust anchor as a repository Actions variable so the read-only preflight job can validate it. Configure the private key only inside the protected `release` environment:

   | Name | Kind | Exact value |
   |---|---|---|
   | `MINISIGN_PUBLIC_KEYS` | Repository Actions variable | One canonical Minisign base64 public-key payload; during rotation, exactly two distinct payloads separated by one comma, with no whitespace or trailing separator |
   | `MINISIGN_SECRET_KEY_BASE64` | Protected `release` environment secret | Base64 of the complete `axiom-release.key` file |

5. Do not create a `HOMEBREW_TAP_TOKEN` secret: no Homebrew tap is published, and the release workflows no longer read it. If an old environment still holds one, delete it. Do not add the Minisign private key to repository variables, files, logs, artifacts, caches, or command-line arguments.
6. Run no release until `scripts/release-signing-preflight.sh` proves that the private key derives one configured public key, rejects the isolated test key, and signs/verifies an exact repository/tag canary.

The workflow validates the complete repository-variable value, exports a separate canonical value, and permits GoReleaser to inject only that validated output through this exact linker variable:

```text
github.com/IGutierrezZ/axiom/v4/internal/update/upgrade.releaseMinisignPublicKeys
```

Source/test builds retain `UNSET`; their binary self-updater refuses network replacement. There is no grace version and no unsigned fallback.

The updater caps a release archive at **128 MiB**. It rejects both oversized `Content-Length` declarations and chunked or otherwise unknown-length responses that cross the same ceiling, deleting partial downloads without changing the installed binary.

### Bootstrap existing installations

Binaries released before authenticated manifests cannot retroactively authenticate their first upgrade. For the first signed version, instruct existing users to download manually, verify the out-of-band public key fingerprint, verify the signed manifest and checksum, and then install. All later built-in upgrades are authenticated by the embedded trust anchor.

## Rotate without a trust gap

The runtime accepts at most two distinct keys to provide a bounded overlap:

1. Generate and publish the new public key and fingerprint out of band.
2. Publish a bridge release signed by the **old** private key with `MINISIGN_PUBLIC_KEYS=old,new`. Clients authenticate the bridge with the old key and receive both trust anchors. In the same change, pin `old,new` in `scripts/install.sh` and `scripts/install.ps1`; a test requires both scripts to pin the same value.
3. Change the protected signing secret to the new private key. Publish subsequent releases with the same `old,new` overlap; signing preflight requires the new derived public key to be in that set.
4. After the supported upgrade window has passed, publish a release embedding only `new`, pin only `new` in both installers, and remove access to the old private key.
5. Revoke and securely destroy the old private key according to the maintainer incident process. Never reuse the isolated key under `internal/update/upgrade/testdata/`.

If a key may be compromised, stop releases. Do not silently replace a trust anchor or bypass the matching preflight; use an independently authenticated incident channel and require manual bootstrap when the old key can no longer sign a safe bridge.

## Release gates

### Release-note upgrade instruction

Every release note that tells users to replace or upgrade the binary must include this step:

```bash
axiom sync
```

Never publish binary-only upgrade guidance. Managed reviewer and runtime assets are version-bound to the binary, and review lifecycle operations fail closed until sync repairs missing or mismatched writer provenance.

### Windows distribution (unsigned binary)

Since F1-10 (decision of 2026-12-01, which reverses D1) every stable release
publishes `axiom_X.Y.Z_windows_amd64.zip` and `axiom_X.Y.Z_windows_arm64.zip`,
each holding `axiom.exe`. The executables are **not Authenticode-signed**. Their
integrity comes from the same place as every other target: the SHA-256 of each
zip is listed in `checksums.txt`, and that manifest is signed with minisign and
bound to `repo=IGutierrezZ/axiom;tag=vX.Y.Z`. Every release has one Windows
fingerprint per architecture, the same for every user, which security teams can
analyze and allow (for example in an EDR such as Cortex) before it is rolled out:
the SHA-256 of each `axiom.exe` is in `executable-checksums.txt`
([guide for administrators](autorizar-ejecutable.md)).

- **Before publishing.** The manual workflow `.github/workflows/windows-artifact.yml`
  builds the Windows zips of any ref as a snapshot, with the release trust
  anchors, checks the release distribution policy and uploads them as a run
  artifact, with their SHA-256 in the run summary. It has read-only permissions,
  never signs and never creates a release. The embedded version of that build is
  `X.Y.Z-SNAPSHOT-<sha>`, so the published binary has a different fingerprint.
- **Upgrades.** On the stable channel `axiom upgrade` downloads the zip,
  authenticates `checksums.txt` with the embedded minisign keys, checks the
  digest and swaps the running `axiom.exe` (it is moved aside to a `.old` name
  and removed on a later upgrade). An installation made with `go install`
  migrates to the published binary, in its own directory, on its next stable
  upgrade. The beta channel still builds `main` with `go install`.
- **First install.** `scripts/install.ps1` downloads the zip and checks its
  SHA-256 against `checksums.txt`, and verifies the signature of that manifest
  with `minisign.exe` and the keys pinned in the script
  (`$RELEASE_MINISIGN_PUBLIC_KEYS`, which must follow every key rotation of
  `MINISIGN_PUBLIC_KEYS`). PowerShell cannot verify minisign natively, so, like
  `install.sh`, it stops before downloading anything when minisign is missing.
- **Scoop** is not published.

`scripts/verify-release-distribution-policy.sh` requires exactly the six targets
(linux, darwin and windows on amd64 and arm64), the Windows zip format and no
Scoop entry, and the remote asset check accepts exactly the six archives, their
six SBOMs, the release provenance archive, `executable-checksums.txt` and the
signed checksum manifest.

Publicly trusted Authenticode signing (for example Azure Artifact Signing with
GitHub OIDC, signing both executables before the hook that hashes them and before
archive and checksum generation)
remains a later improvement, not a precondition. Adding it would not change the
minisign chain above.

The tag workflow fails unless all of these hold:

- the event is an annotated exact `vMAJOR.MINOR.PATCH` tag;
- the event SHA, tag target, checkout, remote tag, and current `origin/main` are identical;
- the newest `ci.yml` run on that exact SHA concluded `success` (`scripts/require-ci-success.sh`);
- the worktree and module graph remain immutable (`go mod tidy -diff`);
- tests, vet, and format checks pass under read-only token permissions;
- the protected signing key matches a non-test injected trust anchor;
- the release distribution policy (six targets, Windows as zip, one SBOM per platform archive, no Scoop) passes before any publication;
- GoReleaser signs the full `${artifact}` path with the exact trusted comment;
- `actions/attest-build-provenance` attests every file listed in `checksums.txt`, from the publishing job only (`id-token: write` and `attestations: write` exist nowhere else);
- every executable extracted from its published archive matches its digest in `executable-checksums.txt`;
- every file listed in `checksums.txt` has a build provenance attestation from the same workflow and ref (`gh attestation verify`, in the read-only `verify` job);
- the published GitHub asset set is exact, the remote signature is valid, and every remote checksum verifies.

### Before tagging: a green CI run on the exact SHA

`ci.yml` does not run on push to `main`. It runs on pull requests, once a night on `main` when there are new commits, and on demand. A freshly merged commit therefore has no `ci.yml` run of its own, and the release CI gate rejects its tag.

Before tagging, while `main` is at the commit you will tag:

1. Start CI on `main`:

   ```powershell
   gh workflow run ci.yml --ref main
   ```

   Without inputs it runs the same jobs as a pull request, which is what the release gate needs. The heavy jobs (Darwin Runtime and Organic Runtime E2E) only run with `gh workflow run ci.yml --ref main -f full=true` and are not part of the release gate.

2. Wait until that run concludes `success` on the same SHA.
3. Create and push the annotated tag on that SHA.

If `main` has not moved since the last nightly run, that run already covers the SHA and step 1 is not needed. The nightly run also includes Organic Runtime E2E: if that job failed, the nightly run is red for the SHA, so run step 1, whose newer run is the one the gate reads.
