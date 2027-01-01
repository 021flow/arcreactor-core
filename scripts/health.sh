#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
base=${1:-https://arcreactor-core.021flow.com}
fetch(){ curl --retry 4 --retry-connrefused --max-time 15 -fsS "$base/$1"; }
version=$(cat graphics/version.txt)
test "$(fetch healthz)" = "$version"
fetch '' | cmp - graphics/demo.html
fetch controls.js | cmp - graphics/controls.js
fetch social/preview.png | cmp - graphics/social/preview.png
for file in graphics/versions/*/arc-reactor.js; do
  fetch "v/${file#graphics/versions/}" | cmp - "$file"
done
fetch latest/arc-reactor.js | cmp - graphics/arc-reactor.js
echo "$base $version OK"
