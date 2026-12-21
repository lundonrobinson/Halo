#!/usr/bin/env bash
# Rebuilds docs/images. Needs Go, Google Chrome, FFmpeg and the DM Sans font.
set -euo pipefail
cd "$(dirname "$0")/.."
out=docs/images tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go run tools/images.go "$tmp"
cp tools/scene.html "$tmp/"
shot() { google-chrome --headless=new --no-sandbox --disable-gpu --hide-scrollbars --allow-file-access-from-files \
  --force-device-scale-factor="$4" --window-size="$3" --screenshot="$PWD/$out/$1" "file://$tmp/scene.html$2" 2>/dev/null; }
shot hero.png "" 1280,640 1.5
shot social-preview.png "" 1280,640 1
shot states.png "#states" 1280,330 1.5
cp "$tmp/widget-calm.png" "$out/widget.png"
cp "$tmp/flyout.png" "$out/details.png"
cp "$tmp/icon.png" "$out/icon.png"
ffmpeg -v error -y -f lavfi -i color=0x0d1018:s=640x260:r=30 -framerate 30 -i "$tmp/frame-%03d.png" \
  -filter_complex "[0][1]overlay=(W-w)/2:(H-h)/2:shortest=1" -c:v libwebp_anim -quality 85 -loop 0 "$out/demo.webp"
