#!/usr/bin/env bash
# Review a deck as contact sheets: every slide fully built (?built), 9 slides per sheet.
#   course/design-system/review-shots.sh Day2            # -> $TMPDIR/deck-review/Day2/sheet-*.png
#   OUT=/some/dir course/design-system/review-shots.sh Day2
# Needs Google Chrome and ImageMagick (montage). Writes nothing into the repo. Read each sheet:
# overflow past the bottom, text under the footer, a card or table cut off, an empty lower half,
# a diagram that does not fill its screen, a title that wraps to three lines.
set -euo pipefail
day="${1:?usage: review-shots.sh DayN}"
course="$(cd "$(dirname "$0")/.." && pwd)"
out="${OUT:-${TMPDIR:-/tmp}/deck-review}/$day"; rm -rf "$out"; mkdir -p "$out"
C="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
n=$(grep -c '<section class="slide' "$course/$day/slides.html")
for i in $(seq 1 "$n"); do
  "$C" --headless=new --disable-gpu --hide-scrollbars --window-size=1280,720 --virtual-time-budget=5000 \
    --screenshot="$out/$(printf %02d "$i").png" "file://$course/$day/slides.html?built#$i" >/dev/null 2>&1 &
  (( i % 6 == 0 )) && wait
done; wait
cd "$out"; k=0
ls [0-9]*.png | xargs -n 9 | while read -r group; do
  k=$((k+1)); montage $group -tile 3x3 -geometry 640x360+4+4 -background black -depth 8 "sheet-$k.png"
done
echo "$n slides -> $out ($(ls sheet-*.png | wc -l | tr -d ' ') sheets)"
