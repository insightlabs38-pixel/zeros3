#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma977/run.exit ] && [ "$(cat ma977/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma977/run.exit.tmp; mv ma977/run.exit.tmp ma977/run.exit' EXIT
test "$(cat ma973/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES'|sha256sum -c >ma977/raw/input-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma977/tmp"
python3 ma977/generate.py
for a in base candidate;do
 if [ -s "ma977/raw/$a.sha" ] && sha256sum -c "ma977/raw/$a.sha">/dev/null 2>&1;then continue;fi
 cp ma879/pristine/{go.mod,*_test.go} ma977/"$a"/
 gofmt -w ma977/"$a"/{zeros3.go,ma977_test.go}
 (cd ma977/"$a";go test -c -o "../$a.test")>"ma977/raw/$a.build.log" 2>&1
 sha256sum "ma977/$a.test" >"ma977/raw/$a.sha"
done
for round in {0..3};do
 if ((round%2));then arms=(candidate base);else arms=(base candidate);fi
 for a in "${arms[@]}";do
  out="ma977/raw/$round-$a.log"
  if [ -s "$out" ] && grep -q '^PASS$' "$out";then continue;fi
  (cd ma977/"$a"; MA977_ARM="$a" "../$a.test" -test.short -test.v -test.run '^(TestMA977StoredRange|TestMA977StoredFanoutPeer)$' -test.timeout=120s)>"$out.pending" 2>&1
  mv "$out.pending" "$out"
 done
done
