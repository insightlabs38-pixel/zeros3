#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d=$(dirname "$r")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$r/ma704/tmp"
test "$(sha256sum df60/zeros3.go|cut -d' ' -f1)" = d24a489d38535c7bdf055e92bd235975783d1ca5b90761c4cb13871808584635
for m in stock diag clean;do cp -l df60/go.mod df60/*_test.go "ma704/$m/";done
python3 evidence/MA700/prepare.py df60/zeros3.go ma704/clean/zeros3.go
python3 evidence/MA699/prepare.py ma704/clean/zeros3.go ma704/diag/zeros3.go
python3 evidence/MA699/prepare.py df60/zeros3.go ma704/stock/zeros3.go
cp evidence/MA699/ma699_test.go ma704/stock/
cp evidence/MA700/ma700_test.go ma704/diag/
gofmt -w ma704/{stock,diag,clean}/zeros3.go
df -T "$TMPDIR" >ma704/raw/filesystem.txt
set +e
(cd ma704/stock;go test -v -run '^(TestMA699BallastProcessCuts|TestDF55SpaceBallastLifecycle)$' -count=1 -timeout=40s)>ma704/raw/stock.log 2>&1
status=$?
set -e
echo "$status" >ma704/raw/stock.exit
test "$status" = 1
test "$(grep -c 'reclaim left' ma704/raw/stock.log)" = 3
(cd ma704/diag;go test -race -v -run '^(TestMA700BallastProcessCuts|TestMA700LiveStagingLease|TestMA700SpecialFileIsNotOrphan|TestDF55SpaceBallastLifecycle)$' -count=2 -timeout=50s)>ma704/raw/diag.log 2>&1
(cd ma704/clean;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma704/raw/producers.log 2>&1
diff -u <(sed -n '/BEGIN rgProducerSums/,/END rgProducerSums/p' df60/zeros3.go | head -16) <(sed -n '/BEGIN rgProducerSums/,/END rgProducerSums/p' ma704/clean/zeros3.go |head -16)>ma704/raw/producer-diff.txt
(cd ma704/clean;go test -v -run '^(TestDF45ProducerIdentity|TestDF55SpaceBallastLifecycle|TestDF26InsufficientStorage)$' -count=1; go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma704/raw/guard.log 2>&1
sha256sum df60/zeros3.go ma704/clean/zeros3.go ma704/zeros3 >ma704/raw/sha256.txt
