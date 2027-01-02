#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5661/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=90 ZS_CAIDA5661=/tmp/zs-caida5484/windows/as-caida20071015.txt ZS_EPINIONS5661=/tmp/zs-directed5554/soc-Epinions1.txt.gz
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -f owner267/zeros3.go ]];then mkdir -p owner267;curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/cd62e7e792a79ee058d6b00142d87c5ba508c3fa/zeros3.go -o owner267/zeros3.go;fi
test "$(git hash-object owner267/zeros3.go)" = 08ae5dfe8dfbe46c8d827c5d97676c5ae8282722
printf 'cfab7ef914e208323a4cd56882931d2ed6ab5d5b791541dadcc6187ce18adfed  owner267/zeros3.go\n'|sha256sum -c -
export PATH=/tmp/zs-go1275/go/bin:$PATH;test "$(go version)" = "go version go1.27.5 linux/amd64"
sha256sum -c "$out/inputs-preflight.sha256"
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-directed5554 /tmp/zs-caida5484/windows
 for n in web-Google soc-Epinions1;do curl -fLsS --retry 2 --max-time 120 "https://snap.stanford.edu/data/$n.txt.gz" -o "/tmp/zs-directed5554/$n.txt.gz";done
 curl -fLsS --retry 2 --max-time 120 https://snap.stanford.edu/data/as-caida.tar.gz -o /tmp/zs-caida5484/as-caida.tar.gz
 python - <<'PY2'
import tarfile,pathlib
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz') as t:
 for m in t:
  if pathlib.Path(m.name).name=='as-caida20071015.txt':pathlib.Path('/tmp/zs-caida5484/windows/as-caida20071015.txt').write_bytes(t.extractfile(m).read());break
PY2
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/motif5661.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner267/zeros3.go studies/5661/reference_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5661/candidate.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = da3bf8b822f110de061768c78de18fba3b676d3a
printf 'e30780fec65dc282b1a906f97888362b2d71564e99b7b83c860eb7bbe03eaea8  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt";echo 0 > "$out/replay.exit"
set +e;(cd "$build";go test -v -run '^Test(NativeMotifEstimate|MotifControls)5661$' -timeout 20m zeros3.go reference_test.go) > "$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/normal.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;(cd "$build";GOMAXPROCS=1 GOGC=20 GOMEMLIMIT=3GiB go test -race -p 1 -c -o "$build/race" zeros3.go reference_test.go) > "$out/race-build.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/race-build.exit";if [[ "$rc" != 0 ]];then echo "$rc" > "$out/native-reference.exit";exit "$rc";fi
set +e;GOMAXPROCS=2 GOGC=90 "$build/race" -test.v -test.run '^TestMotifControls5661$' -test.timeout 20m > "$out/race.txt" 2>&1
rc=$?;set -e;echo "$rc" > "$out/race.exit";echo "$rc" > "$out/native-reference.exit";exit "$rc"
