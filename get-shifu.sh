#!/bin/bash
# Download shifu from the latest GitHub Release, verify it and install it.
# No git clone and no GitHub login needed.
#
# Usage:
#   bash get-shifu.sh                        # download into ./shifu-download, then install
#   bash get-shifu.sh <dir>                  # use files already downloaded into <dir>
#   bash get-shifu.sh [<dir>] --force        # replace an existing install (the old one is backed up)
#   bash get-shifu.sh [<dir>] --from-source  # build the binary with Go (1.25+) instead
set -euo pipefail

REPO="deffaalaika/shifu"
BASE="${SHIFU_RELEASE_BASE:-https://github.com/$REPO/releases/latest/download}"

FORCE=""
FROM_SOURCE=""
DIR=""
for a in "$@"; do
  case "$a" in
    --force) FORCE="--force" ;;
    --from-source) FROM_SOURCE=1 ;;
    *) DIR="$a" ;;
  esac
done
DIR="${DIR:-$PWD/shifu-download}"
mkdir -p "$DIR"
cd "$DIR"

info() { printf '\033[36m==> %s\033[0m\n' "$*"; }
die() { printf '\033[31m%s\033[0m\n' "$*" >&2; exit 1; }

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) die "Unsupported OS $(uname -s): shifu runs on macOS and Linux." ;;
esac
case "$(uname -m)" in
  arm64 | aarch64) arch=arm64 ;;
  x86_64 | amd64) arch=amd64 ;;
  *) die "Unsupported CPU $(uname -m)." ;;
esac

if [ -n "$FROM_SOURCE" ]; then ASSET="shifu-source.tar.gz"; else ASSET="shifu-$os-$arch.zip"; fi

# 1. Checksums + package
for f in SHA256SUMS "$ASSET"; do
  if [ ! -f "$f" ]; then
    info "Downloading $f"
    curl -fL --retry 5 --retry-delay 3 -o "$f" "$BASE/$f"
  fi
done

# 2. Verify
sha() { if command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1"; else sha256sum "$1"; fi | awk '{print $1}'; }
want="$(grep " $ASSET\$" SHA256SUMS | awk '{print $1}')"
[ -n "$want" ] || die "No checksum for $ASSET in SHA256SUMS"
got="$(sha "$ASSET")"
if [ "$got" != "$want" ]; then
  rm -f "$ASSET" SHA256SUMS
  die "Checksum mismatch for $ASSET. It was deleted; run this script again."
fi
echo "   ok   $ASSET"

# 3. Unpack (or build) + install
rm -rf shifu src
if [ -z "$FROM_SOURCE" ]; then
  info "Unzipping"
  unzip -q "$ASSET"
else
  command -v go >/dev/null 2>&1 || die "--from-source needs Go 1.25 or newer: https://go.dev/dl/"
  info "Building from source"
  mkdir src
  tar -xzf "$ASSET" -C src --strip-components=1
  # awk reads the whole listing: `head -1` would close the pipe early and GNU tar then fails
  # with "write error", which pipefail turns into an abort.
  version="v$(tar -tzf "$ASSET" | awk -F/ 'NR == 1 { print $1 }' | sed 's/^shifu-//')"
  mkdir -p shifu/shifu-setup/bin
  cp src/install.sh shifu/
  cp -R src/skill/. shifu/shifu-setup/
  echo "$version" >shifu/shifu-setup/VERSION
  (cd src && CGO_ENABLED=0 go build -trimpath -ldflags "-X github.com/deffaalaika/shifu/internal/cli.Version=$version" -o ../shifu/shifu-setup/bin/shifu ./cmd/shifu)
fi
bash shifu/install.sh $FORCE

echo
echo "Done. You can delete $DIR"
