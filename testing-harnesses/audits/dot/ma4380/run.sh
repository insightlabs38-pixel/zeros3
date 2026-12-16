#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4380/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4380/src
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
python3 ma4380/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go" ma4368/generate.py ma4374/generate.py
sed -e s/MA4374/MA4380/g -e s/TestSQLite4374Signed/TestSQLite4380Signed/g ma4374/check.go >ma4380/src/shape_test.go
cat ma4380/scoped_check.go.txt >>ma4380/src/shape_test.go
cd ma4380/src;gofmt -w "$tmp/unstamped.go" shape_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go);$(sha256sum "$MA4364_DB"|cut -d' ' -f1)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
 grep -q 'MA4380 exact signed SQLite structural ranges=' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-sqlite-scoped-body-clipping.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-sqlite-scoped-body-clipping.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-sqlite-scoped-body-clipping.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-sqlite-scoped-body-clipping.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-sqlite-scoped-body-clipping.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
