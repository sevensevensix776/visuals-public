#!/bin/sh
# go generate step: copy the theme and mark from the visuals repo into assets/ (this script lives in page/doc),
# so the binary embeds them and the page file is fully self-contained.
# The visuals files stay the source; assets/ is a build copy. Never edit assets/ by hand.
set -e
cd "$(dirname "$0")"
V=../..
cp "$V/theme/776.json" assets/776.json
cp "$V/infographic/assets/776-mark.svg" assets/776-mark.svg
mkdir -p assets/weather
cp "$V"/icons/weather/*.svg assets/weather/
