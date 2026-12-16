#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4456/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4456/src ma4456/raw
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
test "$(cat lr1066/run.exit)" = 0
test "$(cat ma4454/run.exit)" = 0
python3 ma4450/materialize.py "$tmp/parquet" >ma4456/raw/materialize.log
mkdir -p "$root/ma4456/stores"
export MA4450_MANIFEST="$tmp/parquet/manifest.json"
export MA4450_PHYS_ROOT="$root/ma4456/stores"
cp owner-df117118/upstream/zeros3.go ma4456/src/zeros3.go
cp ma4454/src/shape_test.go ma4456/src/shape_test.go
python3 ma4456/prepare.py ma4456/src/shape_test.go
cd ma4456/src;gofmt -w zeros3.go shape_test.go
fixture_key="$(python3 -c 'import hashlib,json,os; r=json.load(open(os.environ["MA4450_MANIFEST"])); [f.pop("path") for x in r for ar in ("old","current") for f in x[ar]];print(hashlib.sha256(json.dumps(r,sort_keys=True).encode()).hexdigest())')"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go);$fixture_key"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
done
printf '0\n' >../run.exit
