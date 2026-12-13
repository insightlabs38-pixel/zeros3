#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
if [[ -f ma2667/run.exit && $(<ma2667/run.exit) == 0 ]];then exit 0;fi
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2508/tmp/base"; owner="$r/ma2667/stage/baseline.go"; prestamp="$r/ma2667/stage/prestamp.go"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
test "$(git hash-object "$prestamp")" = 30c645814b3f09d3143df43412249714a6613d29
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2667/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
map="$r/ma2510/tmp/srcmap.py"; updater="$r/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2667/src/;done
rm -- "ma2667/src/zeros3_test.go"
cp ma2667/stage/root-zeros3_test.go "ma2667/src/zeros3_test.go"
test "$(git hash-object "ma2667/src/zeros3_test.go")" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
cp ma2667/stage/zeros3_df*_test.go ma2601/original/zeros3_df88_test.go ma2660/point_scan_test.go ma2662/{shared_test.go,drain_test.go,reopen_test.go} ma2667/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" "$owner" "$prestamp");$GOMAXPROCS"
if [ ! -s ma2667/raw/engine.blob ] || [ "$(git hash-object ma2667/src/zeros3.go)" != "$(cat ma2667/raw/engine.blob)" ];then
 cp "$prestamp" ma2667/src/zeros3.go
 rm -f ma2667/raw/stamp.log.stamp.sha256
 (cd ma2667/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
 git hash-object ma2667/src/zeros3.go >ma2667/raw/engine.blob
fi
python3 - "$owner" "$prestamp" ma2667/src/zeros3.go <<'PY' >ma2667/raw/generated.json
import re,sys,json
from pathlib import Path
owner,a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,key):
    return s.split("// BEGIN "+key+"\n",1)[1].split("\n// END "+key,1)[0]
assert block(a,"rgProducerSums")==block(b,"rgProducerSums")==block(owner,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2667/src/zeros3.go || [[ $? == 1 ]]) >ma2667/df89-df90-reviewed-audit-overlay.patch
cp "$owner" "$tmp/zeros3.go"; patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2667/df89-df90-reviewed-audit-overlay.patch; cmp "$tmp/zeros3.go" ma2667/src/zeros3.go
cd ma2667/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go zeros3_df*_test.go point_scan_test.go shared_test.go drain_test.go reopen_test.go)"
tests='^(TestDF45ProducerIdentity|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF89SnapshotMemoFollowsStoredBytes|TestDF89SnapshotMemoRereadsPages|TestDF89GraphMarkUsesMemo|TestDF89RestorePipelineMatchesSequential|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ImportFormatEffects|TestMA2660PointScanRejectsSizeDriftBeforeUpload|TestDF86ReplicationWindowsOverlap|TestDF86DirSyncWindowsMatchPerFile|TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2662ReopenWaitsForOwnLastStoreClose|TestDF88CloseDrainsFillInFlight|TestDF88CloseAdmissionInProgress|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
race='^(TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF89GraphMarkUsesMemo|TestDF89RestorePipelineMatchesSequential|TestDF90ExportCanonicalAcrossStoreHistories|TestMA2660PointScanRejectsSizeDriftBeforeUpload|TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2662ReopenWaitsForOwnLastStoreClose|TestDF88CloseAdmissionInProgress)$'
run_phase race ../raw/race.log go test -race -short -v -run "$race" -count=1 -timeout=240s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
