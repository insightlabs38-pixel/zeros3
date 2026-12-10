#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
base="$PWD/df6566/pristine"
test "$(git hash-object "$base/zeros3.go")" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
sha256sum -c recovery-df67/audit/MA1122/raw/input-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
. ./recovery-df67/audit/run-tools/run_phase.sh
for n in ma1124 ma1123;do
 export TMPDIR="$PWD/$n/tmp"
 cp "$base"/{go.mod,*_test.go} "$n/src/"
 cp "$n/receipt_test.go" "$n/src/${n}_test.go"
 python3 "$n/generate.py"
 gofmt -w "$n/src/zeros3.go" "$n/src/${n}_test.go"
 if [ "$n" = ma1124 ]; then
  pat='^Test(MA1124PageColumnServing|DF45ProducerIdentity)$'
  cp recovery-df67/audit/MA1122/raw/input-pins.txt "$n/raw/input-pins.txt"
  cp "$n/src/zeros3.go" "$n/tmp/before.go"
  (cd "$n/src"; ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)> "$n/raw/stamp.log" 2>&1
  for f in "$n/src/zeros3.go" "$n/tmp/before.go";do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
  cmp "$n"/{src/zeros3,tmp/before}.nostamp
  diff -u --label a/zeros3.go --label b/zeros3.go ma1106/src/zeros3.go "$n/src/zeros3.go" >"$n/parquet-single-column-after-ma1106.patch" || [ "$?" = 1 ]
  mkdir -p "$n/reconstructed"
  cp ma1106/src/zeros3.go "$n/reconstructed/"
  patch --batch --fuzz=0 -p1 -d "$n/reconstructed" <"$n/parquet-single-column-after-ma1106.patch" >"$n/raw/zero-fuzz.log"
  cmp "$n"/{src,reconstructed}/zeros3.go
  sha256sum ma1106/src/zeros3.go "$n"/{src,reconstructed}/zeros3.go >"$n/raw/source-pins.txt"
 else
  pat='^TestMA1123ReuseProjected$'
  sha256sum ma863/data/wide_{plain,snappy}.parquet ma1095/fixture/v2-brotli.parquet >"$n/raw/input-pins.txt"
 fi
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$n/src/zeros3.go" "$n/src/${n}_test.go" "$n/raw/input-pins.txt")"
 (cd "$n/src";run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=160s;run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=190s)
 grep -q "^--- PASS: Test${n^^}" "$n/raw/focused.log"
 grep -q "^--- PASS: Test${n^^}" "$n/raw/race.log"
 printf '0\n' >"$n/run.exit"
done
