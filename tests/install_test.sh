#!/bin/bash
# End-to-end test of the release build and installers, in a throwaway HOME.
# Usage: bash tests/install_test.sh
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'chmod -R u+w "$WORK" 2>/dev/null; rm -rf "$WORK"' EXIT
# Keep Go's caches where they are: the test swaps HOME, and a module cache under it is read-only.
GOMODCACHE="$(go env GOMODCACHE)"
GOCACHE="$(go env GOCACHE)"
export GOMODCACHE GOCACHE
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

case "$(uname -s)" in Darwin) os=darwin ;; Linux) os=linux ;; *) fail "unsupported OS" ;; esac
case "$(uname -m)" in arm64|aarch64) arch=arm64 ;; *) arch=amd64 ;; esac

SHIFU_SKIP_TESTS=1 SHIFU_ALLOW_DIRTY=1 bash "$ROOT/build-release.sh" v0.0.0-test "$WORK/dist" >/dev/null
for f in "shifu-$os-$arch.zip" shifu-source.tar.gz SHA256SUMS; do
  [ -f "$WORK/dist/$f" ] || fail "release lacks $f"
done
LIST="$(unzip -l "$WORK/dist/shifu-$os-$arch.zip")" # no pipe into grep -q: pipefail + SIGPIPE
grep -q "shifu/shifu-setup/bin/shifu" <<<"$LIST" || fail "zip lacks the binary"
grep -q "shifu/shifu-setup/SKILL.md" <<<"$LIST" || fail "zip lacks SKILL.md"

export HOME="$WORK/home"
mkdir -p "$HOME"
DL="$WORK/dl"
mkdir -p "$DL"
cp "$WORK/dist/shifu-$os-$arch.zip" "$WORK/dist/SHA256SUMS" "$DL/"
SKILL="$HOME/.claude/skills/shifu-setup"

# 1. fresh install
bash "$ROOT/get-shifu.sh" "$DL" >"$WORK/out1" 2>&1 || { cat "$WORK/out1"; fail "fresh install failed"; }
VER="$("$SKILL/bin/shifu" version)"
grep -q '"v0.0.0-test"' <<<"$VER" || fail "installed binary has the wrong version: $VER"
[ -f "$SKILL/SKILL.md" ] || fail "SKILL.md not installed"
grep -q "/shifu-setup" "$WORK/out1" || fail "install did not print the next step"

# 2. same version again: nothing to do
bash "$ROOT/get-shifu.sh" "$DL" >"$WORK/out2" 2>&1
grep -q "already up to date" "$WORK/out2" || { cat "$WORK/out2"; fail "re-install did not detect up-to-date"; }

# 3. local change: skipped without --force, replaced with a backup when forced
echo "local edit" >>"$SKILL/SKILL.md"
bash "$ROOT/get-shifu.sh" "$DL" >"$WORK/out3" 2>&1
grep -q "skip" "$WORK/out3" || { cat "$WORK/out3"; fail "differing install was not skipped"; }
grep -q "local edit" "$SKILL/SKILL.md" || fail "skipped install was overwritten"
bash "$ROOT/get-shifu.sh" "$DL" --force >"$WORK/out4" 2>&1
grep -q "local edit" "$SKILL/SKILL.md" && fail "--force did not replace the install"
compgen -G "$HOME/.claude/skill-backups/shifu-setup.bak-*" >/dev/null || fail "--force kept no backup"

# 4. the personal skill is never touched by the installer
mkdir -p "$HOME/.claude/skills/shifu"
echo "mine" >"$HOME/.claude/skills/shifu/custom.md"
bash "$ROOT/get-shifu.sh" "$DL" --force >/dev/null 2>&1
[ "$(cat "$HOME/.claude/skills/shifu/custom.md")" = "mine" ] || fail "installer touched the personal skill"

# 5. tampered package
BAD="$WORK/bad"
mkdir -p "$BAD"
cp "$WORK/dist/SHA256SUMS" "$BAD/"
cp "$WORK/dist/shifu-$os-$arch.zip" "$BAD/"
printf 'x' >>"$BAD/shifu-$os-$arch.zip"
if bash "$ROOT/get-shifu.sh" "$BAD" >"$WORK/out5" 2>&1; then
  fail "tampered package was installed"
fi
grep -q "Checksum mismatch" "$WORK/out5" || { cat "$WORK/out5"; fail "no checksum message"; }

# 6. a folder the user chose is never cleaned: their own src/ and shifu/ survive
OWN="$WORK/own"
mkdir -p "$OWN/src/my-app" "$OWN/shifu"
echo keep >"$OWN/src/my-app/README"
echo keep >"$OWN/shifu/notes.txt"
cp "$WORK/dist/shifu-$os-$arch.zip" "$WORK/dist/SHA256SUMS" "$OWN/"
(cd "$OWN" && bash "$ROOT/get-shifu.sh" . --force >"$WORK/out7" 2>&1) || { cat "$WORK/out7"; fail "install from . failed"; }
[ -f "$OWN/src/my-app/README" ] || fail "get-shifu.sh deleted the user's src/"
[ -f "$OWN/shifu/notes.txt" ] || fail "get-shifu.sh deleted the user's shifu/"

# 7. updating from the same folder installs the new release, not a cached one
SHIFU_SKIP_TESTS=1 SHIFU_ALLOW_DIRTY=1 bash "$ROOT/build-release.sh" v0.0.1-test "$WORK/dist2" >/dev/null
UPD="$WORK/upd"
mkdir -p "$UPD"
(cd "$UPD" && SHIFU_RELEASE_BASE="file://$WORK/dist" bash "$ROOT/get-shifu.sh" --force >/dev/null 2>&1) || fail "first default-mode install failed"
(cd "$UPD" && SHIFU_RELEASE_BASE="file://$WORK/dist2" bash "$ROOT/get-shifu.sh" --force >"$WORK/out8" 2>&1) || { cat "$WORK/out8"; fail "update failed"; }
VER="$("$SKILL/bin/shifu" version)"
grep -q '"v0.0.1-test"' <<<"$VER" || fail "update kept the old version: $VER"
[ -z "$(ls -A "$UPD")" ] || fail "default mode left files in the working folder: $(ls -A "$UPD")"

# 8. unknown options are refused, not taken as the folder
if bash "$ROOT/get-shifu.sh" --frce >"$WORK/out9" 2>&1; then fail "unknown option accepted"; fi
grep -q "Unknown option" "$WORK/out9" || { cat "$WORK/out9"; fail "no unknown-option message"; }

# 9. a login item from an older version is removed: the website runs only when needed
LI="$WORK/li"
mkdir -p "$LI/home/Library/LaunchAgents" "$LI/home/.config/systemd/user" "$LI/bin"
touch "$LI/home/Library/LaunchAgents/dev.shifu.server.plist" "$LI/home/.config/systemd/user/shifu.service"
mkdir -p "$WORK/x" && unzip -qo "$WORK/dist/shifu-$os-$arch.zip" -d "$WORK/x"
for tool in launchctl systemctl; do
  printf '#!/bin/sh\necho "%s $*" >>"%s/calls"\n' "$tool" "$LI" >"$LI/bin/$tool"
  chmod +x "$LI/bin/$tool"
done
(cd "$WORK" && HOME="$LI/home" PATH="$LI/bin:$PATH" bash "$WORK/x/shifu/install.sh" --force >"$WORK/out10" 2>&1) || { cat "$WORK/out10"; fail "install with an old login item failed"; }
[ ! -e "$LI/home/Library/LaunchAgents/dev.shifu.server.plist" ] || fail "old launchd login item kept"
[ ! -e "$LI/home/.config/systemd/user/shifu.service" ] || fail "old systemd login item kept"
grep -q "launchctl bootout gui/$(id -u)/dev.shifu.server" "$LI/calls" || fail "launchd job not stopped: $(cat "$LI/calls" 2>/dev/null)"
grep -q "systemctl --user disable --now shifu.service" "$LI/calls" || fail "systemd unit not stopped: $(cat "$LI/calls" 2>/dev/null)"

# 10. build from source (needs Go, like the release build itself)
export HOME="$WORK/home2"
mkdir -p "$HOME"
SRCDL="$WORK/srcdl"
mkdir -p "$SRCDL"
cp "$WORK/dist/shifu-source.tar.gz" "$WORK/dist/SHA256SUMS" "$SRCDL/"
bash "$ROOT/get-shifu.sh" "$SRCDL" --from-source >"$WORK/out6" 2>&1 || { cat "$WORK/out6"; fail "--from-source failed"; }
VER="$("$HOME/.claude/skills/shifu-setup/bin/shifu" version)"
grep -q '"v0.0.0-test"' <<<"$VER" || fail "source build has the wrong version: $VER"

echo "PASS: install tests"
