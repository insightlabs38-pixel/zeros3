#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
d=$1;mkdir -p "$d"
export d
cat studies/4178/producer-sources.tsv | xargs -P 4 -n 4 bash -c 'f=$0;u=$1;gitsha=$2;n=$3;if ! test -f "$d/$f";then curl -fsSL --retry 1 --max-time 45 "$u" -o "$d/$f";fi;test "$(git hash-object "$d/$f")" = "$gitsha";test "$(stat -c %s "$d/$f")" = "$n"'
cat studies/4178/nasa-sources.txt | xargs -P 3 -n 1 bash -c 'f=$0;if ! test -f "$d/nasa-$f";then curl -fsSL --retry 1 --max-time 45 "https://fits.gsfc.nasa.gov/samples/$f" -o "$d/nasa-$f";fi;test "$(head -c 6 "$d/nasa-$f")" = SIMPLE'
