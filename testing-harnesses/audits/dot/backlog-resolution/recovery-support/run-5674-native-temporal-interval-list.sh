#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5674/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_WINDOWS5674="$r/studies/5674/out/windows.sha256"
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner267/zeros3.go ]];then mkdir -p owner267;curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cd62e7e792a79ee058d6b00142d87c5ba508c3fa/zeros3.go -o owner267/zeros3.go;fi
test "$(git hash-object owner267/zeros3.go)" = 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722
printf 'cfab7ef914e208323a4cd56882931d2ed6ab5d5b791541dadcc6187ce18adfed  owner267/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! test -f /tmp/zs-caida5484/as-caida.tar.gz;then mkdir -p /tmp/zs-caida5484;curl -fLsS --retry 2 --max-time 120 https://snap.stanford.edu/data/as-caida.tar.gz -o /tmp/zs-caida5484/as-caida.tar.gz;fi
sha256sum -c "$out/fixture.sha256"
if ! sha256sum -c "$out/windows.sha256";then
 python - "$out/windows.sha256" <<'PY2'
import pathlib,tarfile,sys,hashlib
p=pathlib.Path('/tmp/zs-caida5484/windows');p.mkdir(parents=True,exist_ok=True);want={pathlib.Path(x.split(None,1)[1].strip()).name:x.split()[0]for x in pathlib.Path(sys.argv[1]).read_text().splitlines()}
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz')as tar:
 for m in tar:
  n=pathlib.Path(m.name).name
  if n in want and m.isfile():
   b=tar.extractfile(m).read();assert hashlib.sha256(b).hexdigest()==want[n];(p/n).write_bytes(b)
PY2
fi
sha256sum -c "$out/windows.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/temporal5674.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner267/zeros3.go studies/5674/reference_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5674/candidate.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = 4203be91730b1c65e524503a94278c2873a0dc42
printf '75fbb2a6104d8c89b92bc139c20fbfaf651c4e55ae057eb1c7b0d1ef6f63f53e  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt";echo 0 > "$out/replay.exit"
set +e;(cd "$build";go test -v -run '^Test(NativeTemporalIntervalLists|TemporalIntervalListControls|TemporalIntervalTimeAndPeriods)5674$' -timeout 20m zeros3.go reference_test.go) > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/normal.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;(cd "$build";GOMAXPROCS=1 GOGC=40 GOMEMLIMIT=4GiB /usr/bin/time -v go test -race -p 1 -c -o "$build/race" zeros3.go reference_test.go) > "$out/race-build-first.txt" 2>&1
first=$?;echo "$first" > "$out/race-build-first.exit"
if [[ "$first" == 0 ]];then cp "$out/race-build-first.txt" "$out/race-build.txt";rc=0;else
(cd "$build";GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=2GiB /usr/bin/time -v go test -race -p 1 -c -o "$build/race" zeros3.go reference_test.go) > "$out/race-build.txt" 2>&1;rc=$?
fi
set -e;echo "$rc" > "$out/race-build.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;GOMAXPROCS=2 GOGC=90 "$build/race" -test.v -test.run '^Test(NativeTemporalIntervalLists|TemporalIntervalListControls|TemporalIntervalTimeAndPeriods)5674$' -test.timeout 20m > "$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/race.exit";echo "$rc" > "$out/native-reference.exit";exit "$rc"
