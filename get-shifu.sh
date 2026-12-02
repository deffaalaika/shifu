#!/bin/bash
# Download shifu from the latest GitHub Release, verify it and install it.
# No git clone and no GitHub login needed.
#
# Usage:
#   bash get-shifu.sh                        # download the latest release and install it
#   bash get-shifu.sh <dir>                  # install from files already downloaded into <dir>
#   bash get-shifu.sh [<dir>] --force        # replace an existing install (the old one is backed up)
#   bash get-shifu.sh [<dir>] --from-source  # build the binary with Go instead
#
# Nothing is ever deleted or written in <dir> or in the current folder: downloads, unpacking
# and building happen in a temporary folder that is removed at the end.
set -euo pipefail

REPO="deffaalaika/shifu"
BASE="${SHIFU_RELEASE_BASE:-https://github.com/$REPO/releases/latest/download}"

info() { printf '\033[36m==> %s\033[0m\n' "$*"; }
die() { printf '\033[31m%s\033[0m\n' "$*" >&2; exit 1; }

FORCE=""
FROM_SOURCE=""
DIR=""
for a in "$@"; do
  case "$a" in
    --force) FORCE="--force" ;;
    --from-source) FROM_SOURCE=1 ;;
    -*) die "Unknown option $a (use --force or --from-source)" ;;
    *)
      [ -z "$DIR" ] || die "Only one folder can be given (got $DIR and $a)"
      DIR="$a"
      ;;
  esac
done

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

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# 1. Checksums + package: from <dir> as given, or freshly downloaded (never a cached copy)
if [ -n "$DIR" ]; then
  for f in SHA256SUMS "$ASSET"; do
    [ -f "$DIR/$f" ] || die "Missing $DIR/$f. Download it from https://github.com/$REPO/releases/latest"
    cp "$DIR/$f" "$WORK/$f"
  done
else
  for f in SHA256SUMS "$ASSET"; do
    info "Downloading $f"
    curl -fL --retry 5 --retry-delay 3 -o "$WORK/$f" "$BASE/$f"
  done
fi

# 2. Verify
sha() { if command -v shasum >/dev/null 2>&1; then shasum -a 256 "$1"; else sha256sum "$1"; fi | awk '{print $1}'; }
want="$(grep " $ASSET\$" "$WORK/SHA256SUMS" | awk '{print $1}')"
[ -n "$want" ] || die "No checksum for $ASSET in SHA256SUMS"
got="$(sha "$WORK/$ASSET")"
[ "$got" = "$want" ] || die "Checksum mismatch for $ASSET: the file is damaged or not from this release. Download it again."
echo "   ok   $ASSET"

# 3. Unpack (or build) in the temporary folder, then install
if [ -z "$FROM_SOURCE" ]; then
  info "Unzipping"
  unzip -q "$WORK/$ASSET" -d "$WORK"
else
  command -v go >/dev/null 2>&1 || die "--from-source needs Go (the version in go.mod or newer): https://go.dev/dl/"
  info "Building from source"
  mkdir "$WORK/src"
  tar -xzf "$WORK/$ASSET" -C "$WORK/src" --strip-components=1
  # awk reads the whole listing: `head -1` would close the pipe early and GNU tar then fails
  # with "write error", which pipefail turns into an abort.
  version="v$(tar -tzf "$WORK/$ASSET" | awk -F/ 'NR == 1 { print $1 }' | sed 's/^shifu-//')"
  mkdir -p "$WORK/shifu/shifu-setup/bin"
  cp "$WORK/src/install.sh" "$WORK/shifu/"
  cp -R "$WORK/src/skill/." "$WORK/shifu/shifu-setup/"
  echo "$version" >"$WORK/shifu/shifu-setup/VERSION"
  (cd "$WORK/src" && CGO_ENABLED=0 go build -trimpath -ldflags "-X github.com/deffaalaika/shifu/internal/cli.Version=$version" -o "$WORK/shifu/shifu-setup/bin/shifu" ./cmd/shifu)
fi
bash "$WORK/shifu/install.sh" $FORCE
