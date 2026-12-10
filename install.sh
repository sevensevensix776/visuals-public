#!/bin/sh
# Sets up visuals on this Mac. Safe to run again.
# Usage: ./install.sh        everything
#        ./install.sh fonts  only the fonts step
# Needs: node 22+, go, d2 (brew install node go d2). Paid images need OPENAI_API_KEY in your shell.
set -e
ROOT=$(cd "$(dirname "$(realpath "$0")")" && pwd)
BIN="$HOME/.local/bin"
SKILLS="$HOME/.claude/skills"
mkdir -p "$BIN" "$SKILLS"

# Switzer is free from Fontshare but its licence does not allow redistribution, so it is not in this repo.
# This copies it to your Mac (so Mermaid, standalone SVGs, Keynote and Figma match) when you have put it in theme/fonts/.
fonts() {
  mkdir -p "$HOME/Library/Fonts"
  cp "$ROOT"/theme/fonts/FjallaOne-Regular.ttf "$HOME/Library/Fonts/"
  if ls "$ROOT"/theme/fonts/Switzer-*.ttf >/dev/null 2>&1; then
    cp "$ROOT"/theme/fonts/Switzer-*.ttf "$HOME/Library/Fonts/"
    echo "fonts: Switzer installed"
  else
    echo "fonts: Switzer not found. Everything still works with the system font."
    echo "       For the exact 776 look, download Switzer (free) from https://www.fontshare.com/fonts/switzer,"
    echo "       put Switzer-Regular, -Italic, -Medium and -Semibold .ttf in $ROOT/theme/fonts/, then run: ./install.sh fonts"
  fi
}

[ "$1" = fonts ] && { fonts; exit 0; }


for tool in node go d2; do
  command -v "$tool" >/dev/null || { echo "missing: $tool (brew install $tool)"; exit 1; }
done

(cd "$ROOT/diagram-gen" && npm install --silent && npx playwright install chromium)
(cd "$ROOT/image-gen/go" && for d in image-gen-go image-gen-video-go image-gen-veo-go; do go build -o "bin/$d" "./cmd/$d"; done)

(cd "$ROOT/page" && go generate ./... && go build -o "$ROOT/bin/page" .)
ln -sf "$ROOT/bin/page" "$BIN/page"
ln -sf "$ROOT/diagram-gen/diagram" "$BIN/diagram"
ln -sf "$ROOT/bin/infographic" "$BIN/infographic"
ln -sf "$ROOT/bin/visuals-root" "$BIN/visuals-root"
ln -sf "$ROOT/bin/visuals-style" "$BIN/visuals-style"
ln -sf "$ROOT/bin/visuals-image" "$BIN/visuals-image"

fonts
for d in image-gen-go image-gen-video-go image-gen-veo-go; do ln -sf "$ROOT/image-gen/go/bin/$d" "$BIN/$d"; done

# Skills: a real folder already there moves aside, because Claude Code would load a copy left in skills/.
for s in diagram image-gen infographic; do
  if [ -e "$SKILLS/$s" ] && [ ! -L "$SKILLS/$s" ]; then
    mkdir -p "$HOME/.claude/skills-replaced"
    mv "$SKILLS/$s" "$HOME/.claude/skills-replaced/$s-$(date +%Y%m%d%H%M%S)"
  fi
  ln -sfn "$ROOT/skills/$s" "$SKILLS/$s"
done

case ":$PATH:" in *":$BIN:"*) ;; *) echo "add to your shell profile: export PATH=\"$BIN:\$PATH\"" ;; esac
echo "visuals installed from $ROOT"
