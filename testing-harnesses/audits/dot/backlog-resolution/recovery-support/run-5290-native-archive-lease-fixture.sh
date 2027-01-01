#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5290/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5177="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
export PATH=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH
test "$(go version)" = "go version go1.27.0 linux/amd64"
export ZS_GO_ROOT="$(go env GOROOT)"
sha256sum -c "$out/inputs-preflight.sha256"
test "$(git hash-object owner247/zeros3.go)" = 022cfe98d3b9732637255e36028201648bcdcb7b
printf '0a54d87fa3bde61e7b47e7896390547c151665c425f1c86a0a5781a386ad30b9  owner247/zeros3.go\n'|sha256sum -c -
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/archive-lease5290.XXXXXX");trap 'rm -rf -- "$build"' EXIT
export ZS_LEASE_FIXTURE5290="$build/fixture"
cp owner247/zeros3.go studies/5290/reference_test.go owner_helpers1467_test.go "$build/"
go version >"$out/go-version.txt"
set +e
(cd "$build"; GOGC=90 go test -v -run '^TestCaptureAuthorityLeaseFixture5290$' -timeout=15m zeros3.go reference_test.go owner_helpers1467_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-stage.exit";if [[ "$rc" != 0 ]];then echo "$rc" >"$out/native-reference.exit";exit "$rc";fi
python - "$ZS_LEASE_FIXTURE5290" "$out" <<'PY'
import json, hashlib, pathlib, sys, zipfile
p=pathlib.Path(sys.argv[1]); out=pathlib.Path(sys.argv[2]); rows=json.loads((p/'lease-index.json').read_bytes()); parts={}
for row in rows:
    for part in row['Parts']:
        name=part['Kind']+'/'+part['SHA256']
        data=(p/name).read_bytes()
        assert len(data)==part['Length'] and hashlib.sha256(data).hexdigest()==part['SHA256'], name
        parts[name]=len(data)
with zipfile.ZipFile(out/'lease-fixture.zip','w',compression=zipfile.ZIP_DEFLATED) as z:
    for f in sorted(p.rglob('*')):
        if f.is_file(): z.write(f,str(f.relative_to(p)))
print(json.dumps({'versions':len(rows),'physical_parts':len(parts),'union_bytes':sum(parts.values()),'logical_bytes':sum(q['Length'] for r in rows for q in r['Parts'])},indent=2))
PY
echo 0 >"$out/native-reference.exit"
