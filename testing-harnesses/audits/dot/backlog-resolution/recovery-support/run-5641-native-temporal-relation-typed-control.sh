#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5641/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_FIRST5634=/tmp/zs-caida5484/windows/as-caida20051107.txt ZS_LAST5634=/tmp/zs-caida5484/windows/as-caida20071015.txt
mkdir -p "$GOCACHE" "$TMPDIR" "$out";exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/native-reference.exit" || exit "$(cat "$out/native-reference.exit")"
if [[ ! -e owner263/zeros3.go ]];then
 mkdir -p owner263
 tmp=$(mktemp owner263/owner.XXXXXX)
 curl -fLsS --retry 2 --max-time 120 https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/df9687830115e23c66b70d36935ec02c67afbb3a/zeros3.go -o "$tmp"
 test "$(git hash-object "$tmp")" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
 printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  %s\n' "$tmp"|sha256sum -c -
 mv -n "$tmp" owner263/zeros3.go
fi
test "$(git hash-object owner263/zeros3.go)" = 0aea3e26d79dfd120d5dcc56eddc52635883f081
printf '11e006971ba29b081599024a52ff739fc1e69f319c8431418f056e135ac1cb5e  owner263/zeros3.go\n'|sha256sum -c -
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
build=$(mktemp -d "$TMPDIR/adj5555.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5641/reference_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5634/lab.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = da9e7965f3582630e6c95f2be05402477ba22c58
printf '29d48bc91262701f84d966832b05b82f18bb521257542b20d8e207d05a2d0657  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e;(cd "$build";GOGC=90 go test -v -run '^TestTemporalRelationLab5641$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
