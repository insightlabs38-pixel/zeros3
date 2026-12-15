#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr907/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3320/run.exit)" = 0
owner=ma3306/upstream/zeros3.go
test "$(git hash-object "$owner")" = be277f7dbbd5c1720a7eabbebb97b1e6712ebdf9
mkdir -p lr907/{src,tmp,raw,testtmp}
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .75
test "$(cat lr904/run.exit)" = 0; cp lr904/raw/input-receipt.jsonl lr907/raw/input-receipt.jsonl
test "$(wc -l <lr907/raw/input-receipt.jsonl)" = 2
python3 - <<'CHECK'
from pathlib import Path
import json, hashlib
for line in Path("lr907/raw/input-receipt.jsonl").read_text().splitlines():
    row = json.loads(line)
    assert row["type"] in {"ext4", "squashfs"}
    for ext, label in (("gz", "compressed"), ("raw", "raw")):
        p = Path("lr904/tmp") / (row["type"] + "." + ext)
        with p.open("rb") as f:
            assert hashlib.file_digest(f, "sha256").hexdigest() == row[label + "_sha256"]
        assert p.stat().st_size == row[label + "_b"]
CHECK
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/lr907/testtmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=2800MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3306/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" lr907/src/;done
python3 ma3320/generate.py "$owner" lr907/src/zeros3.go lr900/skip.go
cp lr907/cold_test.go lr907/src/audit_openwrt_cold_test.go
export LR907_IMG="$r/lr904/tmp"
cd lr907/src
gofmt -w zeros3.go audit_openwrt_cold_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../run.sh zeros3.go audit_openwrt_cold_test.go ../../lr904/inputs.json ../raw/input-receipt.jsonl);$GOMAXPROCS"
targets='^TestLR907FreshSignedStore$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=240s
run_phase race ../raw/race.log env LR907_SHORT_LANE=1 go test -short -race -v -run "$targets" -count=1 -timeout=280s
test "$(grep -c 'LR907 exact' "../raw/focus.log")" = 48
test "$(grep -c 'LR907 exact' "../raw/race.log")" = 16
printf '0\n' >../run.exit
