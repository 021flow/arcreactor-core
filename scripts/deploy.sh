#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(cat graphics/version.txt)
out="$PWD/artifacts/$version"
bin="$HOME/.local/bin/arc-core-demo"
base=http://127.0.0.1:18761
install_and_restart(){
  install -m755 "$1" "$bin.next"
  mv "$bin.next" "$bin"
  systemctl --user restart arc-core-demo
}
if [[ ${1:-} == rollback ]]; then
  install_and_restart "$bin.previous"
  curl --retry 5 --retry-connrefused -fsS "$base/" >/dev/null
  exit
fi
(cd "$out" && sha256sum -c SHA256SUMS)
cmp graphics/arc-reactor.js "$out/arc-reactor.js"
if ! cmp -s "$out/arc-demo" "$bin"; then
  cp "$bin" "$bin.previous"
  install_and_restart "$out/arc-demo"
fi
if ! bash scripts/health.sh "$base"; then
  install_and_restart "$bin.previous"
  exit 1
fi
bash scripts/health.sh
