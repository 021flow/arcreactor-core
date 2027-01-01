#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
npm run build
node check-bundles.mjs
version=$(node -p "require('./package.json').version")
cd out
dest="$PWD/preview-$version"
if [[ -e "$dest" ]]; then dest="$dest-$(date +%Y%m%d%H%M%S)"; fi
mkdir "$dest"
for arch in arm64 x64; do
  (cd "Arc Reactor-darwin-$arch"
   if [[ -n ${RCODESIGN:-} ]]; then
     "$RCODESIGN" sign -e ../../entitlements.plist 'Arc Reactor.app'
   fi
   zip -FSqry -1 "$dest/macOS-$arch.zip" 'Arc Reactor.app')
done
zip -FSqr -1 "$dest/Windows-x64.zip" 'Arc Reactor-win32-x64'
cd "$dest"
for file in *.zip; do unzip -tq "$file"; done
sha256sum *.zip > SHA256SUMS
sha256sum -c SHA256SUMS
