#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(node -p "require('./package.json').version")
test "$(cat graphics/version.txt)" = "$version"
cmp graphics/arc-reactor.js "graphics/versions/$version/arc-reactor.js"
for doc in README.md graphics/demo.html; do grep -qF "/v/$version/arc-reactor.js" "$doc"; done
npm test
go test ./...
npm run examples
out="$PWD/artifacts/$version"
mkdir -p "$out"
go build -trimpath -buildvcs=false -o "$out/arc-demo" ./cmd/arc-demo
pkg=$(npm pack --ignore-scripts --silent --pack-destination "$out")
tmp=$(mktemp -d)
tsc="$PWD/node_modules/.bin/tsc"
(
 cd "$tmp"
 echo '{"type":"module","private":true}' >package.json
 npm install --offline --ignore-scripts "$out/$pkg"
 echo "import {tokenUsage,createReactor} from '@021flow/arcreactor-core';
 if(tokenUsage(10,20).ratio!==0.5) throw Error();
 if(typeof document!=='undefined') createReactor(document.body,{fps:30,quality:'high'}).destroy();" >check.ts
 "$tsc" --strict --noEmit --target es2022 --module nodenext check.ts
 node check.ts
)
cp graphics/arc-reactor.{js,d.ts} "$out/"
(cd "$out"; sha256sum arc-demo "$pkg" arc-reactor.js arc-reactor.d.ts >SHA256SUMS; sha256sum -c SHA256SUMS)
