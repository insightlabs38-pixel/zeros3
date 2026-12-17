#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";root="$PWD";d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f ma4562/run.exit || exit 0
base="$root/owner-df119120/upstream"
manifest="$root/owner-df119120/manifest.json"
test "$(git hash-object "$base/zeros3.go")" = dc48b2fff2f3525a0684f5f6f88d0eee66e28d7a
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2000000000 --age-hours .50 >&2
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=on GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma4562/{raw,tmp}
tmp="$(mktemp -d /tmp/zs-df119120.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp"
python3 - "$manifest" "$base" >ma4562/raw/manifest.txt <<'PY'
import sys,json,hashlib,pathlib
a,b=map(pathlib.Path,sys.argv[1:])
s=json.loads(a.read_text())
assert s["revision"]=="4b7e0994261e6f816ebd23e873824d4ab6fb2f01" and len(s["files"])==391
for n in s["files"]:
    x=(b/n["path"]).read_bytes()
    assert hashlib.sha1(f"blob {len(x)}\0".encode()+x).hexdigest()==n["git_blob"],n["path"]
print(f'Exact {len(s["files"])} root inputs: {s["revision"]} engine {s["engine"]}')
PY
output="$root/ma4562"
cd "$base"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$manifest");$(cat "$output/raw/manifest.txt")"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "$output/raw/$p.log" go test "${args[@]}" -count=1 -v -run '^TestDF(119|120)' .
done
for a in amd64 arm64;do
 run_executable_phase "linux-$a" "$output/raw/linux-$a.log" "$output/tmp/build-$a" env GOOS=linux GOARCH="$a" CGO_ENABLED=0 go build -o "$output/tmp/build-$a" zeros3.go
done
(cd "$output" && sha256sum tmp/build-{amd64,arm64}) >"$output/raw/builds.sha256"
printf '0\n' >"$output/run.exit"
