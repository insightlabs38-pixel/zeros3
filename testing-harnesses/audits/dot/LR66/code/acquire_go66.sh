#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 source-manifest extract_elf65.py output-dir" >&2; exit 2; }
M=$(realpath "$1"); E=$(realpath "$2"); O=$(realpath -m "$3")
mkdir -p "$O"; T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
while IFS=$'\t' read -r arch ver side sha u; do
 [[ $arch == arch ]] && continue
 test "${#sha}" -eq 64
 curl -fsSL --retry 1 --max-time 130 -o "$T/pkg.tgz" -- "$u"
 printf '%s  %s\n' "$sha" "$T/pkg.tgz" | sha256sum -c
 for tool in go gofmt compile link; do
  case $tool in go|gofmt) entry="go/bin/$tool";; *) entry="go/pkg/tool/linux_${arch}/$tool";; esac
  tar -xOzf "$T/pkg.tgz" "$entry" > "$T/elf"
  python3 "$E" "$T/elf" "$O/go-$arch-$tool.$side"
 done
 rm -f "$T/pkg.tgz" "$T/elf"
done < "$M"
(cd "$O" && sha256sum go-* > go-extracted.sha256)
