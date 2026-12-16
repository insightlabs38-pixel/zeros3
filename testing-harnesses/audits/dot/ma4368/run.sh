#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4368/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4368/src
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4364_DB="$tmp/fixture.db"
python3 - <<'PY'
import sqlite3,os,random
c=sqlite3.connect(os.environ['MA4364_DB'])
c.execute('pragma page_size=4096')
c.execute('create table t(k integer primary key,value blob)')
r=random.Random(4364)
c.executemany('insert into t values(?,?)',((i,r.randbytes(11000+i%7)) for i in range(70)))
c.commit()
assert c.execute('pragma integrity_check').fetchone()==('ok',)
c.close()
PY
python3 ma4368/generate.py owner-df117118/upstream/zeros3.go ma4368/src/zeros3.go
cp ma4368/check.go ma4368/src/shape_test.go
{ echo 'package main'; echo 'import "io"'; sed -n '/^type sqlite4364Src /,/^type sqlite4364Pref /p' ma4364/check.go | head -n -1; } >ma4368/src/adapter_test.go
cd ma4368/src;gofmt -w zeros3.go shape_test.go adapter_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go adapter_test.go);$(sha256sum "$MA4364_DB"|cut -d' ' -f1)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go adapter_test.go
done
printf '0\n' >../run.exit
