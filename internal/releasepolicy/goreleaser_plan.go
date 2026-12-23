package releasepolicy

// expectedGoReleaserYAML is the approved release configuration: Validate
// compares .goreleaser.yaml with it value by value.
const expectedGoReleaserYAML = `version: 2
project_name: axiom
before:
  hooks:
    - rm -rf .goreleaser-provenance
    - mkdir -p .goreleaser-provenance
    - go run ./internal/releaseprovenancecmd --out .goreleaser-provenance/manifest.json --config .goreleaser.yaml --goreleaser-version v2.15.2
builds:
  - id: axiom
    main: ./cmd/axiom
    binary: axiom
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    flags:
      - -trimpath
    ldflags:
      - >-
        -s -w
        -X main.version={{ .Version }}
        -X github.com/IGutierrezZ/axiom/v4/internal/update/upgrade.releaseMinisignPublicKeys={{ .Env.MINISIGN_PUBLIC_KEYS_CANONICAL }}
    hooks:
      post:
        - ./scripts/release-executable-checksum.sh "{{ .Path }}" "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}/{{ .Name }}"
archives:
  - formats:
      - tar.gz
    format_overrides:
      - goos: windows
        formats:
          - zip
    name_template: "{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
    files:
      - LICENSE
      - README.md
  - id: release-provenance
    meta: true
    formats:
      - tar.gz
    name_template: "axiom-release-provenance-v1"
    files:
      - src: .goreleaser-provenance/manifest.json
        strip_parent: true
        info:
          mode: 0644
          mtime: "1970-01-01T00:00:00Z"
sboms:
  - id: archives
    artifacts: archive
    ids:
      - default
    cmd: syft
    args:
      - "$artifact"
      - "--output"
      - "spdx-json=$document"
    env:
      - SYFT_FILE_METADATA_CATALOGER_ENABLED=true
      - SYFT_CHECK_FOR_APP_UPDATE=false
checksum:
  name_template: "checksums.txt"
  algorithm: sha256
  extra_files:
    - glob: ./dist/executable-checksums.txt
release:
  extra_files:
    - glob: ./dist/executable-checksums.txt
signs:
  - cmd: minisign
    artifacts: checksum
    signature: ${artifact}.minisig
    args:
      - "-S"
      - "-s"
      - "{{ .Env.MINISIGN_SECRET_KEY_FILE }}"
      - "-m"
      - "${artifact}"
      - "-x"
      - "${signature}"
      - "-c"
      - "signature from axiom release"
      - "-t"
      - "repo=IGutierrezZ/axiom;tag={{ .Tag }}"
    output: true
changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^ci:"
  groups:
    - title: "Cambios incompatibles"
      regexp: '^[[:word:]]+(\([^)]+\))?!:.+$'
      order: 0
    - title: "Novedades"
      regexp: '^feat(\([^)]+\))?:.+$'
      order: 1
    - title: "Correcciones"
      regexp: '^fix(\([^)]+\))?:.+$'
      order: 2
    - title: "Otros cambios"
      order: 999
`
