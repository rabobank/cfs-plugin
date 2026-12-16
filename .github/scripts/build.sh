#!/usr/bin/env bash
set -euo pipefail

: "${VERSION:?Set VERSION to the release version (for example, v1.1.5)}"
if [[ ! "$VERSION" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
  echo "Expected VERSION in vMAJOR.MINOR.PATCH format, got: $VERSION" >&2
  exit 1
fi
major=${BASH_REMATCH[1]}
minor=${BASH_REMATCH[2]}
patch=${BASH_REMATCH[3]}

output_dir=${OUTPUT_DIR:-dist}
mkdir -p "$output_dir"

build() {
  local os=$1 arch=$2 suffix=${3:-}
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOWORK=off \
    go build -mod=readonly \
      -ldflags "-X main.versionMajor=$major -X main.versionMinor=$minor -X main.versionPatch=$patch" \
      -o "$output_dir/cfs-plugin-$VERSION-$os-$arch$suffix" .
}

build linux amd64
build darwin amd64
build darwin arm64
build windows amd64 .exe
