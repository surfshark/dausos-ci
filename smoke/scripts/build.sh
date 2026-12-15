#!/usr/bin/env bash
# The build contract every project's scripts/build.sh follows: build into
# dist/ for TARGET_GOOS/TARGET_GOARCH (defaults: this machine), version in $1.
set -euo pipefail

version="${1:-dev}"
goos="$(go env GOHOSTOS)"
goarch="${TARGET_GOARCH:-$(go env GOHOSTARCH)}"

if [ -n "${TARGET_GOOS:-}" ] && [ "$TARGET_GOOS" != "$goos" ]; then
  echo "target OS is $TARGET_GOOS, but this runner is $goos" >&2
  exit 1
fi

ext=""
if [ "$goos" = windows ]; then
  ext=".exe"
fi

mkdir -p dist
out="dist/smoke-${version}-${goos}-${goarch}${ext}"
GOOS="$goos" GOARCH="$goarch" go build -trimpath -o "$out" ./cmd/smoke
echo "built $out"
