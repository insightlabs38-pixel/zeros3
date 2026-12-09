#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d=$(dirname "$r")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$r/ma703/tmp"
test "$(sha256sum df58/zeros3.go|cut -d' ' -f1)" = 89cf57384bab749827bbd4aaf92f3a4c8b3eabe1661b96247efe368d24b32a7f
for m in stock diag clean;do cp -l df58/go.mod df58/*_test.go "ma703/$m/";done
python3 evidence/MA700/prepare.py df58/zeros3.go ma703/clean/zeros3.go
python3 evidence/MA699/prepare.py ma703/clean/zeros3.go ma703/diag/zeros3.go
python3 evidence/MA699/prepare.py df58/zeros3.go ma703/stock/zeros3.go
cp evidence/MA699/ma699_test.go ma703/stock/
cp evidence/MA700/ma700_test.go ma703/diag/
gofmt -w ma703/{stock,diag,clean}/zeros3.go
df -T "$TMPDIR" >ma703/raw/filesystem.txt
set +e
(cd ma703/stock;go test -v -run '^(TestMA699BallastProcessCuts|TestDF55SpaceBallastLifecycle)$' -count=1 -timeout=40s)>ma703/raw/stock.log 2>&1
status=$?
set -e
echo "$status" >ma703/raw/stock.exit
test "$status" = 1
test "$(grep -c 'reclaim left' ma703/raw/stock.log)" = 3
(cd ma703/diag;go test -race -v -run '^(TestMA700BallastProcessCuts|TestMA700LiveStagingLease|TestMA700SpecialFileIsNotOrphan|TestDF55SpaceBallastLifecycle)$' -count=2 -timeout=50s)>ma703/raw/diag.log 2>&1
(cd ma703/clean;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma703/raw/producers.log 2>&1
diff -u <(sed -n '/BEGIN rgProducerSums/,/END rgProducerSums/p' df58/zeros3.go | head -16) <(sed -n '/BEGIN rgProducerSums/,/END rgProducerSums/p' ma703/clean/zeros3.go |head -16)>ma703/raw/producer-diff.txt
(cd ma703/clean;go test -v -run '^(TestDF45ProducerIdentity|TestDF55SpaceBallastLifecycle|TestDF26InsufficientStorage)$' -count=1; go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma703/raw/guard.log 2>&1
sha256sum df58/zeros3.go ma703/clean/zeros3.go ma703/zeros3 >ma703/raw/sha256.txt
