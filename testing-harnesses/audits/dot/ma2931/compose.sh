#!/bin/bash
set -euo pipefail
base="$1";dest="$2"
wk="$(mktemp -d ma2931/tmp/assemble.XXXXXX)"
trap 'rm -rf -- "$wk"' EXIT
python3 ma2925/apply.py "$base" "$wk/close-proto.go"
python3 ma2927/clean.py "$wk/close-proto.go" "$wk/closed.go"
python3 ma2924/apply.py "$wk/closed.go" "$wk/regroup-proto.go"
python3 ma2928/clean.py "$wk/regroup-proto.go" "$wk/regroup.go"
python3 ma2929/clean.py "$wk/regroup.go" "$dest"
