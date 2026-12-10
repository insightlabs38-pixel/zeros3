#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1075/run.exit ] && [ "$(cat ma1075/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1075/run.exit.tmp; mv ma1075/run.exit.tmp ma1075/run.exit' EXIT
test "$(cat ma1069/run.exit)" = 0
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1075/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1075/base/
cp df6566/pristine/go.mod ma1075/stack/
cp ma1069/src/zeros3.go ma1075/stack/
python3 ma1075/generate.py
for p in base stack;do
 (cd "ma1075/$p";gofmt -w ma1075_test.go;go test -c -o "../tmp/$p.test")
done
sha256sum ma1075/{base,stack}/zeros3.go ma1075/tmp/{base,stack}.test >ma1075/raw/build-pins.txt
: >ma1075/raw/matrix.log
for r in 0 1 2 3;do
 if (( r%2 == 0 ));then seq=(base stack base);else seq=(stack base base);fi
 for p in "${seq[@]}";do
  (cd "ma1075/$p";MA1075_LANE="$p:$r" ../tmp/"$p.test" -test.v -test.run '^TestMA1075RealZN7$' -test.timeout 120s) >>ma1075/raw/matrix.log 2>&1
 done
done
python3 - <<'PY'
import re,collections as c
D=c.defaultdict(set)
for line in open('ma1075/raw/matrix.log'):
 m=re.search(r'MA1075 step=(\d+) win=(\d+).* hash=([0-9a-f]{64})',line)
 if m:D[m[1],m[2]].add(m[3])
assert len(D)==4 and all(len(v)==1 for v in D.values()),D
PY
