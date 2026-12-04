#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
scratch=$3
inputs=$4
here=$(cd "$(dirname "$0")" && pwd)
[[ "$(uname -s)" == Linux ]]
"$go" version | grep -q ' go1.27.0 '
mkdir -p "$scratch"
cd "$scratch"
cp "$here"/* .
export GOCACHE="$PWD/cache"
ln -s "$inputs" input
git -C "$repo" show 923d85ad260e35c603cdb0a66255267dc7682605:zeros3.go >base.go.txt
[[ "$(sha256sum base.go.txt | cut -d' ' -f1)" == 1bcf2c86335c546006a95e2db044c9c12505aa8360fb940c9c9bef6db7b324c0 ]]
sha256sum -c "$here/../raw/inputs.sha256"
sha256sum -c freeze.sha256
bash run.sh "$go" build
bash run.sh "$go" screen
python3 summarize.py raw screen >screen.tsv 2>screen-gate.tsv
bash run.sh "$go" holdout
python3 summarize.py raw >holdout.tsv 2>gate.tsv
bash followup.sh "$go"
sha256sum -c "$here/../raw/fresh-inputs.sha256"
sha256sum -c fresh-freeze.sha256
bash confirm.sh
python3 confirm.py >confirm.tsv
python3 writer.py
"$(dirname "$go")/gofmt" -w writer/zeros3.go
cp lr13_test.go writer_fast_test.go writer_transport_test.go writer/
diff -u --label a/zeros3.go --label b/zeros3.go selected/zeros3.go writer/zeros3.go > reproduced.patch || test $? = 1
cmp reproduced.patch write-through.patch
GOMAXPROCS=4 "$go" test -C writer -c -o "$PWD/writer.test" zeros3.go lr13_test.go writer_fast_test.go writer_transport_test.go
GO="$go" bash writer.sh
python3 writer_summary.py >writer.tsv
GOMAXPROCS=4 "$go" test -C writer -race -c -o "$PWD/writer-race.test" zeros3.go lr13_test.go writer_fast_test.go writer_transport_test.go
LR13_FAMILY=go-1 LR13_TOPO=split LR13_LANE=primary GOGC=100 GOMEMLIMIT=off GOMAXPROCS=2 ./writer-race.test -test.v -test.run '^(TestLR13Cell|TestLR13WriterKeepsCloseOwnership|TestBulkUpload_WaitsForTransportToReleaseFrame)$' > writer-race.log
