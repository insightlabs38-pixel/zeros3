#!/usr/bin/env bash
set -euo pipefail
out="$1";mkdir -p "$out"
sha=db2d56cdfa058bffccdc5d6019dae2fc9c6a551df10a5523c06c76a3e25a27fa
p="$out/autzen-classified.copc.laz"
if ! test -f "$p" || ! echo "$sha  $p" | sha256sum -c --status;then
 curl -fsSL --retry 2 --max-time 240 'https://media.githubusercontent.com/media/PDAL/data/ce0024257c573526389c4db9ab26e82739b8aaa9/autzen/autzen-classified.copc.laz' -o "$p.tmp"
 test "$(stat -c%s "$p.tmp")" = 81123042
 echo "$sha  $p.tmp" | sha256sum -c --status
 mv "$p.tmp" "$p"
fi
printf '%s  autzen-classified.copc.laz\n' "$sha"
