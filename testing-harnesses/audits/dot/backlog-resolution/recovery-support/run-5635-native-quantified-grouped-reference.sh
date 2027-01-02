#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5635/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_CAIDA5635=/tmp/zs-caida5484/windows/as-caida20071015.txt ZS_EPINIONS5635=/tmp/zs-directed5554/soc-Epinions1.txt.gz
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
if ! sha256sum -c "$out/fixture.sha256";then
 mkdir -p /tmp/zs-directed5554 /tmp/zs-caida5484/windows
 for f in web-Google.txt.gz soc-Epinions1.txt.gz;do if ! test -f "/tmp/zs-directed5554/$f";then curl -fLsS --retry 2 --max-time 120 "https://snap.stanford.edu/data/$f" -o "/tmp/zs-directed5554/$f";fi;done
 if ! test -f "$ZS_CAIDA5635";then
  if ! test -f /tmp/zs-caida5484/as-caida.tar.gz;then curl -fLsS --retry 2 --max-time 120 https://snap.stanford.edu/data/as-caida.tar.gz -o /tmp/zs-caida5484/as-caida.tar.gz;fi
  printf '6e06d0f4345d9e7f30bbe44bad9f67424abb956f8324bc2ce99c76a852f6c116  /tmp/zs-caida5484/as-caida.tar.gz\n'|sha256sum -c -
  python - <<'P2'
import tarfile,pathlib
p=pathlib.Path('/tmp/zs-caida5484/windows/as-caida20071015.txt')
with tarfile.open('/tmp/zs-caida5484/as-caida.tar.gz') as t:
 for m in t:
  if pathlib.Path(m.name).name==p.name and m.isfile():p.write_bytes(t.extractfile(m).read());break
P2
 fi
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/journal5635.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5635/reference_test.go "$build/"
set +e;(cd "$build";GOGC=90 go test -v -run '^TestNativeQuantifiedJoin5635$' -timeout=20m zeros3.go reference_test.go) >"$out/native-stage.txt" 2>&1
rc=$?;set -e;echo "$rc" >"$out/native-reference.exit";exit "$rc"
