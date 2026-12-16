#!/usr/bin/env bash
set -euo pipefail

: "${VERSION:?Set VERSION to the release version (for example, v1.1.5)}"
output_dir=${OUTPUT_DIR:-dist}
mkdir -p "$output_dir"

build() {
  local os=$1 arch=$2 suffix=${3:-}
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOWORK=off \
    go build -mod=readonly -o "$output_dir/cfs-plugin-$VERSION-$os-$arch$suffix" .
}

build linux amd64
build darwin amd64
build darwin arm64
build windows amd64 .exe
