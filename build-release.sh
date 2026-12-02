#!/bin/bash
# Build the release assets into <out> (default ./dist):
#   shifu-<os>-<arch>.zip  for darwin/linux x arm64/amd64: install.sh + shifu-setup/ (skill + binary)
#   shifu-source.tar.gz    for get-shifu.sh --from-source
#   SHA256SUMS
# Upload them all to a GitHub Release of deffaalaika/shifu.
#
# Usage: bash build-release.sh <version> [<out-dir>]      e.g. bash build-release.sh v0.1.0
set -euo pipefail
VERSION="${1:?usage: bash build-release.sh <version, e.g. v0.1.0> [<out-dir>]}"
ROOT="$(cd "$(dirname "$0")" && pwd)"
OUT="${2:-$ROOT/dist}"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cd "$ROOT"

# The source archive comes from HEAD, the binaries from the working tree: they must match.
if [ -z "${SHIFU_ALLOW_DIRTY:-}" ] && [ -n "$(git status --porcelain)" ]; then
  echo "The working tree has uncommitted changes; commit them first (or set SHIFU_ALLOW_DIRTY=1 for a test build)." >&2
  exit 1
fi

if [ -z "${SHIFU_SKIP_TESTS:-}" ]; then
  go test ./...
fi

rm -f "$OUT"/shifu-*.zip "$OUT/shifu-source.tar.gz" "$OUT/SHA256SUMS"
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
  os="${target%/*}"
  arch="${target#*/}"
  pkg="$STAGE/$os-$arch/shifu"
  mkdir -p "$pkg/shifu-setup/bin"
  cp install.sh "$pkg/"
  cp -R skill/. "$pkg/shifu-setup/"
  echo "$VERSION" >"$pkg/shifu-setup/VERSION"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath \
    -ldflags "-s -w -X github.com/deffaalaika/shifu/internal/cli.Version=$VERSION" \
    -o "$pkg/shifu-setup/bin/shifu" ./cmd/shifu
  find "$pkg" -name .DS_Store -delete
  (cd "$STAGE/$os-$arch" && zip -qr "$OUT/shifu-$os-$arch.zip" shifu)
done
git archive --format=tar.gz --prefix="shifu-${VERSION#v}/" -o "$OUT/shifu-source.tar.gz" HEAD
(cd "$OUT" && shasum -a 256 shifu-*.zip shifu-source.tar.gz >SHA256SUMS)
echo "Built $VERSION into $OUT"
cat "$OUT/SHA256SUMS"
