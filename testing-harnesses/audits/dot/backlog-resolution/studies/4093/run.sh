#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$base/zs-array2093-vendor:$base/zs-datafusion3943-vendor"
d="$base/zs-genomic4088";bash studies/4088/acquire.sh "$d" >&2
if ! test -f "$d/chromFaMasked.tar.gz";then curl -fsSL --max-time 90 https://hgdownload.soe.ucsc.edu/goldenPath/sacCer3/bigZips/chromFaMasked.tar.gz -o "$d/chromFaMasked.tar.gz";fi
echo "a1d56df113d6b5e2f592f9a8fe9ddfe4a6a7397636b46064b6ff35eb3eed2bc1  $d/chromFaMasked.tar.gz"|sha256sum -c - >&2
test "$(md5sum "$d/chromFaMasked.tar.gz"|cut -d' ' -f1)" = 6c2f9c92e8eedb53e6a1b1ccf1ad3edb
w=$(mktemp -d "$base/zs-native-stage-tmp/fasta4093.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4093/experiment.py "$w/input" "$d"
