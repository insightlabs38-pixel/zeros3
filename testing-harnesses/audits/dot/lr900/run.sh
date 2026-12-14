#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr900/run.exit || exit 0
. ./run-tools/run_phase.sh
owner=ma3259/upstream/zeros3.go
test "$(git hash-object "$owner")" = aa73397937384e88f2646b2417ef8ce3327ffb0d
mkdir -p lr900/{src,tmp,raw}
export GO111MODULE=off GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export LR900_curl="$r/lr900/tmp/curl.tar-prefix" LR900_compiler="$d/toolchain/go/bin/go" LR900_sqlite="$r/lr900/tmp/mixed.sqlite"
python3 lr898/fixture.py lr737/fixture/curl-8.24.0.tar.gz "$LR900_curl" >lr900/raw/fixtures.txt
rm -f -- "$LR900_sqlite.new"
python3 - "$LR900_sqlite" >>lr900/raw/fixtures.txt <<'PY'
import hashlib,os,sqlite3,sys
f=sys.argv[1]
s=sqlite3.connect(f+".new")
s.execute("PRAGMA page_size=4096")
s.execute("CREATE TABLE payloads(id INTEGER PRIMARY KEY,kind TEXT,v BLOB NOT NULL)")
for i in range(1024):
    v=bytes(4000) if i%3 else hashlib.shake_128(i.to_bytes(4,"little")).digest(4000)
    s.execute("INSERT INTO payloads VALUES (?,?,?)",(i,"zero" if i%3 else "derived",v))
s.commit()
assert s.execute("PRAGMA integrity_check").fetchone()==("ok",)
s.close()
os.replace(f+".new",f)
print("SQLite",sqlite3.sqlite_version,hashlib.sha256(open(f,"rb").read()).hexdigest())
PY
sha256sum "$LR900_compiler" | cut -d' ' -f1 >>lr900/raw/fixtures.txt
python3 lr900/extract.py "$owner" lr900/src/reference.go
cp lr900/{skip.go,cdc_test.go} lr900/src/
cd lr900/src
gofmt -w ./*.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ./*.go "$LR900_curl" "$LR900_compiler" "$LR900_sqlite");$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -v -run '^Test(StableRunState|FrozenStreamingBoundaries)$' -count=1 -timeout=120s
run_phase race ../raw/race.log go test -race -v -run '^Test(StableRunState|FrozenStreamingBoundaries)$' -count=1 -timeout=150s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkFrozenBoundary$' -benchtime=100ms -count=4 -timeout=150s
for p in focus race;do
 test "$(grep -c 'LR900 exact streaming corpus=' "../raw/$p.log")" = 8
 grep -q 'LR900 exact scan-and-state cases=1781760' "../raw/$p.log"
done
test "$(grep -c '^BenchmarkFrozenBoundary/' ../raw/bench.log)" = 160
printf '0\n' >../run.exit
