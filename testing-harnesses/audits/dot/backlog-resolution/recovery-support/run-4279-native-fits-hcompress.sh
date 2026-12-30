#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4279/out/qualification.exit || exit 0
test "$(cat studies/4279/out/preflight.exit)" = 0
bash studies/4178/acquire.sh "$base/zs-fits4178"
w=$(mktemp -d "$TMPDIR/fitshcomp4279.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4188_INPUT="$w/real-derived" ZS4275_INPUT="$w/controls" ZS4277_INPUT="$w/scale-one" ZS4278_INPUT="$w/axis-controls"
python studies/4188/model.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/derived.json";cmp studies/4188/out/result.json "$w/derived.json"
python studies/4271/reference.py "$base/zs-fits4178" "$ZS4188_INPUT" > "$w/headers.json";cmp studies/4271/out/result.json "$w/headers.json"
python studies/4275/producer.py "$ZS4275_INPUT" > "$w/control.json";cmp studies/4275/out/result.json "$w/control.json"
# 4273/4274 independent entropy and inverse also have separate exact replays.
# The native test compares original source pixel digests, not its own outputs.
python studies/4277/producer.py "$ZS4277_INPUT" "$ZS4275_INPUT" > "$w/scale-one.json";cmp studies/4277/out/result.json "$w/scale-one.json"
python studies/4278/producer.py "$ZS4278_INPUT" > "$w/axis.json";cmp studies/4278/out/result.json "$w/axis.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4279/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4279 '^TestBacklogNativeFITSHCompress4279$' producer_guard235_test.go owner_helpers1467_test.go studies/4279/out
