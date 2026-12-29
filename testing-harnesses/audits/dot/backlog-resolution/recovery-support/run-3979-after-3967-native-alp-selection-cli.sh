#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-datafusion3943-vendor:$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f studies/3979/out/qualification.exit || exit 0
test "$(cat studies/3967/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/alp3979.XXXXXX");trap 'rm -rf "$w"' EXIT
test "$(git hash-object studies/3169/out/candidate.patch)" = 067d9d91320cecd16f21b5eaf8a3cd06ec94360e
test "$(git hash-object studies/3199/out/candidate.patch)" = a70759a849905cd42c42caa90e4bf3a96be123fd
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3163/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3169/out/candidate.patch;patch --fuzz=0 -p1 </tmp/zs-resume/studies/3199/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = 14da652e51f86c9b36020aedc115dc35ac8a1b45
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3955/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = 467f1151d02660ef44a8e514b1a264f0b92f6280
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3964/out/candidate.patch)
test "$(git hash-object "$w/zeros3.go")" = 79f1d67ece2f48fa0b68ac9b934eb0a569c72542
(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/3967/out/candidate.patch)
blob=035f1dde728dcbc47b3ee06e05b20c0e5b1d9d18;test "$(git hash-object "$w/zeros3.go")" = "$blob"
python studies/3979/materialize.py "$w/zeros3.go";test "$(git hash-object studies/3979/native.patch)" = c25d4787f9855285e2b40be8d28430d65338ee0b
mkdir "$w/inputs";python studies/3947/replay_canonical.py "$w/inputs" >"$w/producer.json";cmp studies/3947/out/result.json "$w/producer.json"
python studies/3952/experiment.py "$w/inputs" >"$w/scopes.json";cmp studies/3952/out/result.json "$w/scopes.json"
export ZS3955_INPUT="$w/inputs"
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3979 '^TestBacklogNative(ALPSelectionCLI3979|ALPSelectionCLIHelper3979)$' producer_guard235_test.go owner_helpers1467_test.go studies/3979/out
