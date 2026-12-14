#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$r")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3066/run.exit || exit 0
test "$(cat ma3062/run.exit)" = 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3066/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOFLAGS="-p=2 -buildvcs=false" GOPROXY=off GOSUMDB=off
test "$(git hash-object ma3062/src/zeros3.go)" = 5b26f4bbe9120694084db55cb7cb761681b8af66
base="$(git hash-object ma3062/src/zeros3_df92_test.go)"
test -x ma3062/tmp/t1run
python3 - "$base" <<'PY244'
import json,sys
from pathlib import Path
e=json.loads(Path("ma3062/raw/fast-summary.json").read_text())
assert e["selected"]==2290 and e["statuses"]["fail"]==10 and e["official_inventory_test"][0]["status"]=="pass"
names=sorted(set(e["failed"]+["TestDF92LooseInventoryConcurrentPublish"]))
assert len(names)==11 and Path("ma3066/test-names.txt").read_text().splitlines()==names
print("Exact test-file blob:",sys.argv[1])
PY244
python3 ma3062/prepare-fixtures.py restore-690e/base.tar.gz ma3066/vector.git-blobs ma3062/src --strict >ma3066/raw/vector-proof.txt
v="$(go version | awk '{print $3}')"
cache="$r/ma3062/tmp/fast-cache"
mkdir -p "$cache/oldbin" "$r/ma3066/tmp/home"
while read -r sha commit file;do
 if [[ "$file" == go.mod ]];then cp -L ma3062/src/go.mod "ma3066/upstream/$commit/go.mod";fi
 test "$(git hash-object "ma3066/upstream/$commit/$file")" = "$sha"
done <ma3066/old-engine.git-blobs
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma3066/old-engine.git-blobs ma3066/vector.git-blobs ma3066/test-names.txt);$base"
while read -r h commit;do
 path="$cache/oldbin/$commit-$v"
 run_phase "legacy-${commit:0:12}" "ma3066/raw/legacy-${commit:0:12}.log" go build -C "$r/ma3066/upstream/$commit" -o "$path.stage" .
 if [[ -f "$path.stage" ]];then mv "$path.stage" "$path";fi
 test -x "$path"
 printf '%s %s %s %s\n' "$commit" "$h" "$v" "$(sha256sum "$path" | cut -d' ' -f1)"
done < <(awk '$3=="zeros3.go"{print $1,$2}' ma3066/old-engine.git-blobs) >ma3066/raw/binaries.txt
rc=0
timeout --kill-after=15s 600s env -i PATH="$PATH" HOME="$r/ma3066/tmp/home" TMPDIR="$TMPDIR" GOTMPDIR="$GOTMPDIR" GOCACHE="$GOCACHE" GOTOOLCHAIN=local GOFLAGS="$GOFLAGS" GOPROXY=off GOSUMDB=off GOMAXPROCS=2 \
 "$r/ma3062/tmp/t1run" -root "$r/ma3062/src" -mode normal -tests "$r/ma3066/test-names.txt" -fresh -jobs 2 -mem-mib 4300 -disk-mib 870 -test-timeout 115s -cache "$cache" -costs "$r/ma3062/upstream/testing-harnesses/z4/t1/costs-normal.json" -evidence "$r/ma3066/tmp/evidence.json" -summary "$r/ma3066/tmp/per-test.tsv" >ma3066/tmp/runner.log 2>&1 || rc=$?
printf '%s\n' "$rc" >ma3066/raw/process.exit
python3 ma3062/summarize.py ma3066/tmp/evidence.json ma3066/raw/process.exit >ma3066/raw/retest-summary.json
printf '0\n' >ma3066/run.exit
