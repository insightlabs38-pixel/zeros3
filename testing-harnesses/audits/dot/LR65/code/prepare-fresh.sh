#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 old/zeros3.go current/zeros3.go output-dir" >&2; exit 2; }
C=$(cd "$(dirname "$0")" && pwd)
O=$(realpath -m "$3")
OLD=$(realpath "$1")
NEW=$(realpath "$2")
mkdir -p "$O"
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
printf '%s  %s\n%s  %s\n' 543541a4f4b8bafa16c957352ffc78db0c80fbb74b003f6c0e0bb6f839daa380 "$OLD" 2d73ea4efbaaf4a0784bc7f3b82fd0e64e05506e8b23bb09acb738d8b5845799 "$NEW" | sha256sum -c
tail -n +2 "$C/../raw/sources.tsv" | while IFS=$'\t' read -r name size sha url; do

  curl -fLsS --retry 2 --max-time 60 -o "$T/$name" -- "$url"
  printf '%s  %s\n' "$sha" "$T/$name" | sha256sum -c
  test "$(wc -c < "$T/$name")" -eq "$size"
done
cp "$T/jq-1.7.1" "$O/jq-release.old"
cp "$T/jq-1.8.2" "$O/jq-release.new"
tar -xOzf "$T/terser-5.43.1-archive" package/dist/bundle.min.js > "$O/terser-js.old"
tar -xOzf "$T/terser-5.44.0-archive" package/dist/bundle.min.js > "$O/terser-js.new"
for v in old new; do
  [[ $v == old ]] && input=$OLD || input=$NEW
  cp "$input" "$T/zeros3.go"
  (cd "$T" && GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags=-buildid= -o zeros3 zeros3.go)
  python3 "$C/extract_elf65.py" "$T/zeros3" "$O/zeros3-native-text.$v"
done
(cd "$O" && sha256sum -c "$C/../raw/repro-fresh.sha256")
