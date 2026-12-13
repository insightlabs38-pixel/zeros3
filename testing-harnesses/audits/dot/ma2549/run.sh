#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2549/run.exit ] || exit 0
test "$(cat ma2546/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2549/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/ma2508/tmp/base"
root="$PWD/ma2549"
original="$PWD/ma2546/src/zeros3.go"
sealed="$PWD/ma2527/src/zeros3.go"
test "$(git hash-object "$sealed")" = a59582f6b3b7ef0dcf1209542c705f9ea1554913
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(git hash-object "$original")" = 7deb17ded503057da5fe971f954a53d35aba2b47
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2549/src/;done
cp ma2483/ma2483_test.go ma2484/ma2484_test.go ma2491/ma2491_test.go ma2549/src/
map="$PWD/ma2510/tmp/srcmap.py"
if [ ! -f "$map" ];then
 curl -fsSL --connect-timeout 15 --max-time 80 --retry 1 'https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/b51a46e774bd71e13486f32218390466a57d5fce/testing-harnesses/z4/c1/srcmap.py' -o "$map"
fi
test "$(git hash-object "$map")" = 7e63c0e23d232da5e420bdc9b86fe249ae293881
updater="$root/tmp/official-updater"
if [ ! -x "$updater" ];then rm -f "$root/raw/updater.log.updater.sha256";fi
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2502/integration-root-manifest.json "$map" "$original");$GOMAXPROCS"
(cd "$base";run_phase updater "$root/raw/updater.log" go test -c -o "$updater")
test -x "$updater"
if [ ! -s "$root/raw/stamped.hashes" ]||[ ! -s "$root/src/zeros3.go" ]||[ "$(git hash-object "$root/src/zeros3.go")" != "$(head -1 "$root/raw/stamped.hashes")" ];then
 cp "$original" "$root/src/zeros3.go"
 (cd "$root/src"; python3 "$map" zeros3.go)
 rm -f "$root/raw/seed.log.seed.sha256"
 (cd "$root/src";run_phase seed "$root/raw/seed.log" env ZEROS3_PRODUCER_UPDATE=1 "$updater" -test.v -test.run '^TestDF45ProducerIdentity$' -test.count=1 -test.timeout=220s)
 (cd "$root/src"; git hash-object zeros3.go; sha256sum zeros3.go)> "$root/raw/stamped.hashes"
fi
python3 - "$original" "$root/src/zeros3.go" <<'PY' >"$root/raw/generated.json"
import re,sys,json
from pathlib import Path
a,b=[Path(x).read_text() for x in sys.argv[1:]]
def remaining(s):
    s=re.sub(r"(// Source map\n(?:.*\n)*?)(?=// =+\n)","// Source map\n",s,count=1)
    return re.sub(r"(// BEGIN (rgProducerSums|rgProducerSource)\n).*?(\n// END \2)",r"\1\3",s,flags=re.S)
assert remaining(a)==remaining(b), "code changed outside generated source-map / producer regions"
def block(s,key):
    return s.split("// BEGIN "+key+"\n",1)[1].split("\n// END "+key,1)[0]
print(json.dumps({"only_generated_regions_changed":True,"producer_closures_unchanged":block(a,"rgProducerSums")==block(b,"rgProducerSums"),
   "source_stamp_changed":block(a,"rgProducerSource")!=block(b,"rgProducerSource")}))
PY
(cd "$root/src"; git hash-object zeros3.go)> "$root/raw/verified-input.blob"
(diff -u --label a/zeros3.go --label b/zeros3.go "$sealed" "$root/src/zeros3.go" || [[ $? == 1 ]]) > "$root/typed-dispatch-digest-roster-sealed.patch"
cp "$sealed" "$tmp/zeros3.go"
patch --batch --fuzz=0 -d "$tmp" -p1 <"$root/typed-dispatch-digest-roster-sealed.patch"
cmp "$tmp/zeros3.go" "$root/src/zeros3.go"
cd "$root/src"
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum zeros3.go)"
run_phase producer ../raw/producer.log go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=225s
grep -q '^--- PASS: TestDF45ProducerIdentity' ../raw/producer.log
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
printf '0\n' >../run.exit
