#!/usr/bin/env bash
set -euo pipefail
bin=$1
fixture=$2
root=$3
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
store="$dir/store"
ZEROS3_VOL198_FIXTURE="$store" ZEROS3_LZRC131_ROOT="$root" "$fixture" -test.run '^TestBacklogVolume198Fixture$' -test.v
"$bin" volume import-object -store "$store" -bucket b -key source >"$dir/volume.json"
vol=$(python -c 'import json,sys;d=json.load(open(sys.argv[1]));assert d["size"]==1048576 and d["generation"]==1;print(d["volume"])' "$dir/volume.json")
"$bin" volume read -store "$store" -offset 0 -length 1048576 "$vol" >"$dir/output"
head -c 1048576 "$root/ingest84/corpus/real-cldr-crd-concat" >"$dir/expected"
cmp "$dir/output" "$dir/expected"
if "$bin" volume import-object -store "$store" -bucket b -key missing;then echo "missing source accepted";exit 1;fi
echo "Native CLI import-object exact verified source bytes"
