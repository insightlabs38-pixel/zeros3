#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test "$(git hash-object owner-df117118/upstream/zeros3.go)" = b63eed58c66386e6246ed503663f5459e3a4c486
test ! -f ma4390/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .55 >&2
. ./run-tools/run_phase.sh
mkdir -p ma4390/src
tmp="$(mktemp -d /tmp/zs-sqlite-native.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
export MA4364_DB="$tmp/fixture.db"
python3 - <<'PY'
import sqlite3,os,random
c=sqlite3.connect(os.environ['MA4364_DB'])
c.execute('pragma page_size=4096')
c.execute('create table t(k integer primary key,value blob)')
r=random.Random(4364)
c.executemany('insert into t values(?,?)',((i,r.randbytes(11000+i%7)) for i in range(3650)))
c.commit()
assert c.execute('pragma integrity_check').fetchone()==('ok',)
c.close()
PY
python3 ma4390/generate.py owner-df117118/upstream/zeros3.go "$tmp/unstamped.go" ma4384/generate.py ma4372/generate.py ma4366/generate.py
gofmt ma4384/check.go | sed -e 's/TestMA4384RealOneShot/TestMA4390RealOneShot/g' -e 's/MA4384 exact/MA4390 exact/g' -e '/"sync\/atomic"/d' -e '/^var ma4384OneShot/d' -e '/before := ma4384OneShot.Load()/d' -e '/b4 := ma4384OneShot.Load()/d' -e 's/|| ma4384OneShot.Load() != b4//' -e 's/sqliteColdRosterRange/sqliteOneShotRootRange/g' >ma4390/src/shape_test.go
python3 ma4390/tests.py ma4390/src/shape_test.go
cd ma4390/src;gofmt -w "$tmp/unstamped.go" shape_test.go
. ../../run-tools/stamp-df108-stable.sh
audit_df108_stamp "$tmp/unstamped.go" zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go shape_test.go);$(sha256sum "$MA4364_DB"|cut -d' ' -f1)"
for p in focus race;do
 args=();if [[ "$p" == race ]];then args+=(-race);fi
 run_phase "$p" "../raw/$p.log" go test "${args[@]}" -count=1 -v zeros3.go shape_test.go
 grep -q 'MA4390 exact signed top-level SQLite one-shot path' "../raw/$p.log"
done
mkdir -p ../tmp
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
done
src=../../owner-df117118/upstream/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >../candidate-sqlite-one-shot-root-roster.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >../reverse-sqlite-one-shot-root-roster.patch || test "$?" = 1
patch --batch -o "$tmp/forward" "$src" ../candidate-sqlite-one-shot-root-roster.patch
patch --batch -o "$tmp/inverse" zeros3.go ../reverse-sqlite-one-shot-root-roster.patch
cmp "$tmp/forward" zeros3.go;cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} ../{candidate,reverse}-sqlite-one-shot-root-roster.patch >../raw/build-patches.sha256
printf '0\n' >../run.exit
