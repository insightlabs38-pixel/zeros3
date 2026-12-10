#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1113/run.exit ] && [ "$(cat ma1113/run.exit)" = 0 ];then exit 0;fi
exit_path="$PWD/ma1113/run.exit"
trap 'r=$?;printf "%s\n" "$r" >"$exit_path.tmp";mv "$exit_path.tmp" "$exit_path"' EXIT
for p in ma1106 ma1112;do test "$(cat "$p/run.exit")" = 0;done
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1113/tmp"
cp ma879/pristine/*_test.go ma1113/src/
cp df6566/pristine/{go.mod,*_test.go} ma1113/src/
cp ma1113/receipt_test.go ma1113/src/ma1113_test.go
python3 ma1113/generate.py >ma1113/raw/rebase.log 2>&1
gofmt -w ma1113/src/{zeros3,ma1113_test}.go
sha256sum ma863/data/{wide_plain,wide_snappy}.parquet ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst ma1095/fixture/v2-brotli.parquet >ma1113/raw/input-pins.txt
. ./resume-native-test/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$GOMAXPROCS;$GOGC;$GOMEMLIMIT;$GOFLAGS;$(sha256sum ma1113/src/*.go ma1113/raw/input-pins.txt)"
cd ma1113/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestMA1113TwoStructuredKinds$' -count=1 -timeout=185s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1113TwoStructuredKinds$' -count=1 -timeout=210s
