#!/bin/bash
set -euo pipefail
base="$1";dest="$2"
grep -q 'MA2927 exact signed=88' ma2927/raw/byte-proof.txt
grep -q 'MA2928 complete exact signed=72' ma2928/raw/byte-proof.txt
grep -q 'MA2929 complete exact signed=144' ma2929/raw/byte-proof.txt
wk="$(mktemp -d ma2930/tmp/variants.XXXXXX)"
trap 'rm -rf -- "$wk"' EXIT
python3 ma2925/apply.py "$base" "$wk/close-proto.go"
python3 ma2927/clean.py "$wk/close-proto.go" "$wk/close.go"
python3 ma2924/apply.py "$wk/close.go" "$wk/regroup.go"
python3 ma2926/apply.py "$wk/regroup.go" "$dest"
