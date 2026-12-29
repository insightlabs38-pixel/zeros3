#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-resume/cache TMPDIR="$base/zs-native-stage-tmp"
exec 9>/tmp/native-stage-0329.lock;flock 9
if test -f studies/3796/out/qualification.exit;then exit 0;fi
test "$(cat studies/3746/out/qualification.exit)" = 0
w=$(mktemp -d "$TMPDIR/period3796.XXXXXX");trap 'rm -rf "$w"' EXIT
cp /tmp/zs-base235/zeros3.go "$w/zeros3.go";for n in 3540 3583;do test "$(cat studies/$n/out/qualification.exit)" = 0;(cd "$w";patch --fuzz=0 -p1 </tmp/zs-resume/studies/$n/out/candidate.patch);test "$(git hash-object "$w/zeros3.go")" = "$(cat studies/$n/out/final-engine.txt)";done
if ! test -x "$base/zs-android-sparse3535/root/usr/bin/img2simg";then bash recovery-support/restore-android-sparse3535.sh;fi
python studies/3654/producer.py "$base" >"$w/producer.json";cmp studies/3654/out/producer.json "$w/producer.json"
python studies/3746/crc_oracle.py studies/3654/out/producer.json > "$w/crc.json";cmp studies/3746/out/oracle.json "$w/crc.json"
python studies/3796/stock.py "$w/zeros3.go"
python studies/3796/materialize.py "$w/zeros3.go"
blob=$(git hash-object "$w/zeros3.go")
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh "$w/zeros3.go" "$blob" studies/3796 '^TestBacklogNative(PeriodicSparseExport3746|SparsePeriodFallback3796)$' producer_guard235_test.go owner_helpers1467_test.go studies/3796/out
