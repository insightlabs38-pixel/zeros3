#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume;base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" GOTOOLCHAIN=local GOPROXY=off PYTHONPATH="$base/zs-duckdb4716/lib"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4790/out/qualification.exit || exit 0
test "$(cat studies/4788/out/qualification.exit)" = 0
test "$(cat studies/4790/out/preflight.exit)" = 0
w=$(mktemp -d "$TMPDIR/duckdb4790.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4717_ROOT="$w/ordinary" ZS4773_ROOT="$w/sparse" ZS4786_ROOT="$w/duplicate"
python studies/4717/restore.py "$ZS4717_ROOT";python studies/4752/restore.py "$ZS4773_ROOT" 4773;python studies/4752/restore.py "$ZS4786_ROOT" 4786
python studies/4789/reference.py "$ZS4717_ROOT" "$ZS4773_ROOT" "$ZS4786_ROOT" > "$w/reference.json";cmp studies/4789/out/reference.json "$w/reference.json"
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";for n in 4719 4741 4743 4775 4776 4788;do patch --fuzz=0 -p1 <"/tmp/zs-resume/studies/$n/out/candidate.patch";done)
blob=$(cat studies/4788/out/final-engine.txt);test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/4790/materialize.py "$w/zeros3.go"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/4790 '^TestDuckDBARTIntegerRange4790$' producer_guard235_test.go owner_helpers1467_test.go studies/4790/out
