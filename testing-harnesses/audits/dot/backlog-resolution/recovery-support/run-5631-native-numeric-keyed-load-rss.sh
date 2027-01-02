#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r";out=studies/5631/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_RDF5625=/tmp/zs-rdf5603/terms.bin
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
 mkdir -p /tmp/zs-rdf5603
 if ! sha256sum -c studies/5603/out/fixture.sha256;then curl -fLsS --retry 2 --max-time 120 https://en-word.net/static/english-wordnet-2026.ttl.gz -o /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz;fi
 sha256sum -c studies/5603/out/fixture.sha256
 if ! PYTHONPATH=/tmp/zs-rdf5602/lib python -c 'import pyoxigraph;assert pyoxigraph.__version__=="0.5.14"';then python -m pip install --target /tmp/zs-rdf5602/lib --no-deps pyoxigraph==0.5.14;fi
 PYTHONPATH=/tmp/zs-rdf5602/lib python studies/5603/spool.py /tmp/zs-rdf5603/english-wordnet-2026.ttl.gz "$ZS_RDF5625" > "$out/recovered-producer.txt"
fi
sha256sum -c "$out/fixture.sha256"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
build=$(mktemp -d "$TMPDIR/journal5631.XXXXXX");trap 'rm -rf -- "$build"' EXIT
cp owner263/zeros3.go studies/5631/reference_test.go "$build/"
patch --batch --fuzz=0 -p1 -d "$build" < studies/5625/lab.patch > "$out/replay.txt"
test "$(git hash-object "$build/zeros3.go")" = 1a2a9097523bb96e5dcc88b0a9a6b75fb8d066f2
printf 'f13d2b54641b97b9ae1d9313c4a7030a1b1c9982e15afc7a0c359ddfa44b6fff  %s\n' "$build/zeros3.go"|sha256sum -c - >> "$out/replay.txt"
echo 0 > "$out/replay.exit"
set +e
(cd "$build";GOGC=90 go test -c -o "$build/testbin" zeros3.go reference_test.go) >"$out/build.txt" 2>&1
rc=$?;echo "$rc" > "$out/build.exit";if [[ "$rc" != 0 ]];then exit "$rc";fi
for spec in "0 false" "1 true" "2 true" "3 false";do
 read -r i mode <<< "$spec"
 GOGC=90 python studies/5608/timed.py "$out/arm-$i-time.json" "$build/testbin" -test.v -test.run "^TestNumericKeyedGraphLoad5631$/^$mode$" -test.timeout=20m > "$out/arm-$i.txt" 2>&1
 rc=$?;echo "$rc" > "$out/arm-$i.exit";if [[ "$rc" != 0 ]];then exit "$rc";fi
done
python - <<'P2' > "$out/native-stage.txt"
import pathlib,re,json
p=pathlib.Path('studies/5631/out');roots=[]
for i,mode in enumerate(('false','true','true','false')):
 s=(p/f'arm-{i}.txt').read_text();m=re.search(r'fast%s [^\n]*root([0-9a-f]{64}) exact'%mode,s);assert m,s;roots.append(m[1])
 d=json.loads((p/f'arm-{i}-time.json').read_text());print(i,mode,m[0],d)
assert len(set(roots))==1
print('four separate native processes exact root')
P2
rc=$?;echo "$rc" > "$out/native-reference.exit";exit "$rc"
