#!/bin/bash
# Install the shifu base skill into ~/.claude/skills/shifu-setup.
# An existing install is left alone unless --force is given; with --force it is backed up first.
# The personal skill (~/.claude/skills/shifu) and your data (~/.shifu) are never touched.
set -euo pipefail
SRC="$(cd "$(dirname "$0")" && pwd)"
DEST="$HOME/.claude/skills"
BACKUPS="$HOME/.claude/skill-backups" # outside skills/, so Claude Code never loads a stale copy
FORCE="${1:-}"
STAMP="$(date +%Y%m%d-%H%M%S)"
dst="$DEST/shifu-setup"
mkdir -p "$DEST"

runs() { "$1/bin/shifu" version >/dev/null 2>&1; }

# Older versions could start the website at login. It now runs only while you use it, so a
# login item left by one of them is removed.
plist="$HOME/Library/LaunchAgents/dev.shifu.server.plist"
if [ -e "$plist" ]; then
  launchctl bootout "gui/$(id -u)/dev.shifu.server" 2>/dev/null || true
  rm -f "$plist"
  echo "   removed the website's login item (the website now runs only while you use it)"
fi
unit="$HOME/.config/systemd/user/shifu.service"
if [ -e "$unit" ]; then
  systemctl --user disable --now shifu.service 2>/dev/null || true
  rm -f "$unit"
  systemctl --user daemon-reload 2>/dev/null || true
  echo "   removed the website's login item (the website now runs only while you use it)"
fi

if [ -e "$dst" ]; then
  if diff -rq -x .DS_Store "$SRC/shifu-setup" "$dst" >/dev/null 2>&1 && runs "$dst"; then
    echo "   ok   $dst (already up to date)"
    exit 0
  fi
  if [ "$FORCE" != "--force" ]; then
    echo "   skip $dst exists and differs. Re-run with --force to replace it (the old one is backed up)."
    exit 0
  fi
  mkdir -p "$BACKUPS"
  mv "$dst" "$BACKUPS/shifu-setup.bak-$STAMP"
  echo "   backup -> $BACKUPS/shifu-setup.bak-$STAMP"
fi

cp -R "$SRC/shifu-setup" "$dst"
chmod +x "$dst/bin/shifu"
if command -v xattr >/dev/null 2>&1; then
  xattr -d com.apple.quarantine "$dst/bin/shifu" 2>/dev/null || true
fi

if ! version="$("$dst/bin/shifu" version 2>/dev/null)"; then
  echo
  echo "   WARNING: the shifu binary does not run on this machine (blocked or wrong platform)."
  echo "   With Go 1.26+ installed, build it yourself instead: bash get-shifu.sh --from-source --force"
  exit 1
fi
echo "   ok   $dst $(printf '%s' "$version" | tr -d '\n ' | sed 's/[{}"]//g')"
echo
echo "Next: open Claude Code and type /shifu-setup"
echo "(If /shifu-setup is not listed, start a new Claude Code session.)"
