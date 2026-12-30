#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONDONTWRITEBYTECODE=1
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/4204/out/qualification.exit || exit 0
test "$(cat studies/4204/out/preflight.exit)" = 0
bash studies/4141/acquire.sh "$base/zs-fastq4141";bash studies/4144/acquire.sh "$base/zs-fastq4144"
(cd "$base/zs-fastq4141";sha256sum -c /tmp/zs-resume/studies/4141/out/source.sha256)
(cd "$base/zs-fastq4144";sha256sum -c /tmp/zs-resume/studies/4144/out/source.sha256)
w=$(mktemp -d "$TMPDIR/keypage4204.XXXXXX");trap 'rm -rf "$w"' EXIT
export ZS4204_FIXTURES="$w"
python studies/4204/fixtures.py "$base/zs-fastq4141" "$base/zs-fastq4144" "$w" > "$w/manifest.json";cmp studies/4204/out/fixture-manifest.json "$w/manifest.json"
blob=1baf52aba7b0f17a40d9b176629462465becff13;test "$(git hash-object /tmp/zs-base235/zeros3.go)" = "$blob"
python studies/4204/materialize.py /tmp/zs-base235/zeros3.go
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh /tmp/zs-base235/zeros3.go "$blob" studies/4204 '^TestBacklogNativeExactKeyPage4204$' producer_guard235_test.go owner_helpers1467_test.go studies/4204/out
