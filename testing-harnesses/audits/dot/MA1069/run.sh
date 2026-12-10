#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1069/run.exit ] && [ "$(cat ma1069/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1069/run.exit.tmp; mv ma1069/run.exit.tmp ma1069/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
for q in ma1056 ma1057 ma1060 ma1065 ma1066;do test "$(cat "$q/run.exit")" = 0;done
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1069/tmp"
cp ma879/pristine/*_test.go ma1069/src/
cp df6566/pristine/{go.mod,zeros3.go,*_test.go} ma1069/src/
cp ma1056/src/{ma1056_ref_test.go,ma1056_test.go} ma1069/src/
cp ma1057/src/{ma1057_ref_test.go,ma1057_checkpoint_test.go,ma1057_test.go} ma1069/src/
cp ma1060/src/{ma1060_ref_test.go,ma1060_test.go} ma1069/src/
cp ma1065/src/{ma1065_ref_test.go,ma1065_test.go} ma1069/src/
cp ma1066/src/{ma1066_real_test.go,ma1066_test.go} ma1069/src/
printf 'package main\nimport "testing"\nfunc ma1065Real(t testing.TB)([]byte,[]byte){return ma1055Real(t)}\n' >ma1069/src/ma1069_loader_test.go
: >ma1069/raw/apply.log
for q in ma1056 ma1057 ma1060 ma1065 ma1066;do
 echo "$q/change.patch" >>ma1069/raw/apply.log
 patch --batch --fuzz=0 -p1 -d ma1069/src <"$q/change.patch" >>ma1069/raw/apply.log
done
sha256sum ma1069/src/zeros3.go >ma1069/raw/source-pin.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1069/src/zeros3.go >ma1069/combined.patch || [ "$?" = 1 ]
(cd ma1069/src;go test -short -v -run '^Test(MA1056(RealRows|Edges)|MA1057Exact|MA1060(Proxy|Narrow)Exact|MA1065ExactFPE|MA1066(NarrowWindow|RealZN7)|AuthorityZN7ModelHistory|AuthorityZN7BaseRetentionRevertAndFeature|AuthorityZN7LlamaCrossFormatAliases|AuthorityZN7QuantizedDerivationKeepsSourceAndImatrixAlive|ZN7EncoderStoresNonportableWindowsAsBytes)$' -count=1 -timeout=265s)>ma1069/raw/focused.log 2>&1
(cd ma1069/src;go test -race -short -v -run '^Test(MA1056RealRows|MA1057Exact|MA1060ProxyExact|MA1065ExactFPE|MA1066NarrowWindow|AuthorityZN7ModelHistory|ZN7EncoderStoresNonportableWindowsAsBytes)$' -count=1 -timeout=210s)>ma1069/raw/race.log 2>&1
(cd ma1069/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1069/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1069/tmp/zeros3-linux-* >ma1069/raw/binary-pins.txt
