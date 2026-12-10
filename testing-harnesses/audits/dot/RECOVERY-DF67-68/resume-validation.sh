#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=$(dirname "$PWD");r="$PWD/recovery-df67"
exec 9>native-stage-0329.lock;flock -w 1200 9
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache"
base="$PWD/df6566/pristine"
[ "$(git hash-object "$base/zeros3.go")" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08 ]
. "$r/audit/run-tools/run_phase.sh"
for n in "$@";do
 case "$n" in
 ma1117) generator="$n/generate.py"; parent=ma1116; pat='^Test(MA1117ServingCompact|DF45ProducerIdentity)$'; patchfile=parquet-wrapper-charge-after-ma1116.patch;;
 ma1120) generator="$n/generate.py"; parent=ma1112; pat='^Test(MA1120SSTServingMemo|DF45ProducerIdentity)$';patchfile=sst-compact-after-ma1112.patch;;
 ma1125) generator="$n/generate.py"; parent=ma1117;pat='^Test(MA1125SixProjectedRecipes|DF45ProducerIdentity)$';patchfile=mixed-wrapper-and-sst-after-ma1117.patch;;
 ma1126) generator="$n/generate.py"; parent=ma1120;pat='^Test(MA1126(SSTServingMemo|BlocksPlan)|DF45ProducerIdentity)$';patchfile=sst-row-union-after-ma1120.patch;;
 *) exit 2;;
 esac
 mkdir -p "$n"/{src,raw,tmp}
 export TMPDIR="$PWD/$n/tmp"
 cp "$base"/{go.mod,*_test.go} "$n/src/"
 if [ ! -e "$n/src/testdata" ];then ln -s "$base/testdata" "$n/src/testdata";fi
 cp "$n/receipt_test.go" "$n/src/${n}_test.go"
 python3 "$generator" > "$n/raw/rebase-recovery.log" 2>&1
 gofmt -w "$n/src/zeros3.go" "$n/src/${n}_test.go"
 cp "$n/src/zeros3.go" "$n/tmp/before.go"
 (cd "$n/src"; ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>"$n/raw/stamp-recovery.log" 2>&1
 for f in "$n/src/zeros3.go" "$n/tmp/before.go";do sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$f" >"${f%.go}.nostamp";done
 cmp "$n"/{src/zeros3,tmp/before}.nostamp
 diff -u --label a/zeros3.go --label b/zeros3.go "$parent/src/zeros3.go" "$n/src/zeros3.go" >"$n/$patchfile" || [ "$?" = 1 ]
 mkdir -p "$n/reconstructed"
 cp "$parent/src/zeros3.go" "$n/reconstructed/"
 patch --batch --fuzz=0 -p1 -d "$n/reconstructed" <"$n/$patchfile" >"$n/raw/zero-fuzz.log"
 cmp "$n"/{src,reconstructed}/zeros3.go
 sha256sum "$parent/src/zeros3.go" "$n"/{src,reconstructed}/zeros3.go >"$n/raw/source-pins.txt"
 sha256sum ma863/data/wide_{plain,snappy}.parquet ma866/data/{wide_plain,wide_snappy,rocksdb_lz4hc_small}.sst ma1095/fixture/v2-brotli.parquet >"$n/raw/input-pins.txt"
 export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$n/src/zeros3.go" "$n/src/${n}_test.go" "$n/raw/input-pins.txt")"
 (cd "$n/src";
 run_phase focused ../raw/focused.log go test -short -v -run "$pat" -count=1 -timeout=165s;
 run_phase race ../raw/race.log go test -race -short -v -run "$pat" -count=1 -timeout=200s)
 grep -q "^--- PASS: Test${n^^}" "$n/raw/focused.log"
 grep -q "^--- PASS: Test${n^^}" "$n/raw/race.log"
 printf '0\n' >"$n/run.exit"
done
