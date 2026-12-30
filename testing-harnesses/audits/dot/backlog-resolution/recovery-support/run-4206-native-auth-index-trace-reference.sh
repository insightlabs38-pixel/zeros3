#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOMAXPROCS=4
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4206/out/qualification.exit || exit 0
w=$(mktemp -d "$TMPDIR/index4206.XXXXXX");trap 'rm -rf "$w"' EXIT
mkdir "$w/sql";python studies/3932/experiment.py "$w/sql" > "$w/sql.json";cmp studies/3932/out/result.json "$w/sql.json"
export ZS4206_SQL="$w/sql"
python studies/4206/instrument.py /tmp/zs-base235/zeros3.go "$w/zeros3.go"
blob=$(git hash-object "$w/zeros3.go");printf '%s\n' "$blob" > studies/4206/out/instrumented-engine.txt
sha256sum /tmp/zs-base235/zeros3.go studies/4206/instrument.py > studies/4206/out/original-instrument.sha256
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/4206 '^TestBacklogNativeNonGlobalCache4206$' owner_helpers1467_test.go studies/4206/out
