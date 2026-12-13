#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
test ! -f ma2662/run.exit || exit 0
base="$root/ma2508/tmp/base"; original="$root/ma2658/src/zeros3.go"
test "$(git hash-object "$original")" = 344741835c6bc6940fc14c92275758a88a195155
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$root/ma2662/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" MA2575_ARM=fixed
map="$root/ma2510/tmp/srcmap.py"; updater="$root/ma2567/tmp/official-updater"
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2662/src/;done
cp ma2575/{shared_test.go,drain_test.go} ma2662/
gofmt -w ma2662/{shared_test.go,drain_test.go,reopen_test.go}
cp ma2662/{shared_test.go,drain_test.go,reopen_test.go} ma2601/original/zeros3_df88_test.go ma2662/src/
cp "$original" ma2662/restore/prestamp.go
patch --batch --fuzz=0 ma2662/restore/prestamp.go <ma2662/remote-lease-rebased.patch
test "$(git hash-object ma2662/restore/prestamp.go)" = 694d24368a8ca8b6cc88a9d2768a0c3aff537219
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$map" "$updater" ma2662/restore/prestamp.go);$GOMAXPROCS"
if [ ! -s ma2662/raw/engine.blob ] || [ "$(git hash-object ma2662/src/zeros3.go)" != "$(cat ma2662/raw/engine.blob)" ];then
 cp ma2662/restore/prestamp.go ma2662/src/zeros3.go
 rm -f ma2662/raw/stamp.log.stamp.sha256
 (cd ma2662/src; python3 "$map" zeros3.go; run_phase stamp ../raw/stamp.log env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=200s)
 git hash-object ma2662/src/zeros3.go >ma2662/raw/engine.blob
fi
python3 - ma2662/restore/prestamp.go ma2662/src/zeros3.go <<'PY' >ma2662/raw/generated.json
import re,sys,json
from pathlib import Path
a,b=[Path(i).read_text() for i in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b)
def block(s,key):
    return s.split("// BEGIN "+key+"\n",1)[1].split("\n// END "+key,1)[0]
assert block(a,"rgProducerSums")==block(b,"rgProducerSums")
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":True,"source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2662/src/zeros3.go || [[ $? == 1 ]]) >ma2662/remote-lease-sealed-addon.patch
cp "$original" "$tmp/zeros3.go"
patch --batch --fuzz=0 "$tmp/zeros3.go" <ma2662/remote-lease-sealed-addon.patch
cmp "$tmp/zeros3.go" ma2662/src/zeros3.go
cd ma2662/src
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go shared_test.go drain_test.go reopen_test.go zeros3_df88_test.go)"
tests='^(TestMA2575SharedReaderWhileClosingOtherHandle|TestMA2575RootLeaseWaitsOnlyForOwnDrain|TestMA2662ReopenWaitsForOwnLastStoreClose|TestDF88CloseDrainsFillInFlight|TestDF88CloseAdmissionInProgress|TestDF88CloseBoundsFailedRemote|TestDF88CloseAfterShortResponses|TestDF88SettleAndCloseConcurrent|TestDF88WarmRestartAfterReadahead)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=145s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=140s
run_phase producer ../raw/producer.log go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=135s
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
