#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp" PYTHONPATH="$base/zs-array2093-vendor"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3876/out/qualification.exit;then exit 0;fi
test "$(cat studies/3863/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/alp3674.XXXXXX");trap 'rm -rf "$w"' EXIT
test "$(git hash-object studies/3163/out/candidate.patch)" = 643c2011beb50b51cd1da2726083323ecc53221f
test "$(git hash-object studies/3183/out/candidate.patch)" = 8d54b60bdb7d0be1dca40dc688e35ca93e8f0a6f
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";(cd "$w";patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3163/out/candidate.patch;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/3183/out/candidate.patch)
blob=$(git hash-object "$w/zeros3.go");test "$blob" = 98b7231113f124d24ffe81ddefdeeb350e36eb57
test "$(git hash-object "$base/zs-alp3157/alp_extended.zstd.parquet")" = 56e7a923287e31692e1bc794341e5a92b7a0afeb
python studies/3188/producer.py "$base/zs-alp-actual3175" "$base/zs-alp-holdout3188" >"$w/manifest.json";cmp studies/3188/out/result.json "$w/manifest.json"
python studies/3876/producer.py "$base" >"$w/3876.json";cmp studies/3876/out/producer.json "$w/3876.json"
python studies/3876/materialize.py;"$base/zs-dot.xdz0Ui/toolchain/go/bin/gofmt" -w studies/3876/regression_test.go
bash recovery-support/qualify-reference.single-20261226T1617.sh "$w/zeros3.go" "$blob" studies/3876 '^TestBacklogALPActualColumnRanges3876$' owner_helpers1467_test.go studies/3876/out
