#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?repository clone with the pinned DF40 commit}" && pwd)
archive=$(cd "${2:?directory with LR50 public Go/SQLite source archives}" && pwd)
p=71441eebdf2d614abc7c912fd19a150460d65c1b
mkdir -p tmp/{control,selected,assets,ops,prod,producer-out,producer-work,gomod} raw/repro
export GOMAXPROCS="${GOMAXPROCS:-2}" MA86_ASSETS="$PWD/tmp/assets" GOMODCACHE="$PWD/tmp/gomod"
git -C "$repo" show "$p:zeros3.go" >tmp/control/zeros3.go
echo "c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  tmp/control/zeros3.go"|sha256sum -c -
(cd tmp/control
 for f in LR50/patches/capped.patch MA84/patches/selected-after-lr50.patch MA85/patches/selected-after-ma84.patch LR51/patches/selected-after-ma85.patch;do
  patch -p1 --batch --fuzz=0 <"../../../$f"
 done)
copy_sst() {
 git -C "$repo" ls-tree -r --name-only "$p" -- testing-harnesses/z3/sstz3/testdata|grep -E '\.(sst|ldb)$'|while read -r f;do
  git -C "$repo" show "$p:$f" >"tmp/assets/$(basename "$f")"
 done
}
copy_sst
base=testing-harnesses/z3/oracle/sst/pebblegen
for f in main.go exec.go go.mod go.sum;do git -C "$repo" show "$p:$base/$f" >"tmp/prod/$f"; done
python3 code/makeops.py tmp/ops "$archive/go1.25.0.tar.gz" "$archive/sqlite-3.50.4.tar.gz"
(cd tmp/prod;go build -buildvcs=false -o pebblegen .;./pebblegen ../ops ../producer-out ../producer-work)
for k in go-plain go-snappy sqlite-zstd;do
 i=0
 for f in tmp/producer-out/pebble/"$k"/final/*.sst; do i=$((i+1)); cp "$f" "tmp/assets/$k-$i.sst"; done
done
sha256sum tmp/assets/*.sst >raw/repro/fixtures.sha256
cp tmp/control/zeros3.go tmp/selected/
(cd tmp/selected;patch -p1 --batch --fuzz=0 <../../patches/qualified-after-lr51.patch)
for v in control selected;do
 cp code/{sst_test.go,bridge_test.go,profile_test.go} "tmp/$v/"
 if [ "$v" = selected ];then cp code/hint_test.go "tmp/$v/";export MA86_STRICT=yes
 else export MA86_STRICT=no;fi
 (cd "tmp/$v";go test -race -v zeros3.go *_test.go -run '^TestMA86') >"raw/repro/$v.txt"
 sed -n 's/^.*\(wire .*recipe=.*\)/\1/p;s/^.*\(bridge .*query=.*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p' "raw/repro/$v.txt"|sort >"raw/repro/receipt-$v.txt"
done
diff -u raw/repro/receipt-control.txt raw/repro/receipt-selected.txt
if [ "${MA86_BENCH:-0}" = 1 ];then
 for v in control selected;do
  (cd "tmp/$v";GOMAXPROCS=1 go test zeros3.go *_test.go -run='^$' -bench='BenchmarkMA86(Profile|Bridge|Logical)' -benchmem -benchtime=150ms -count=5) >"raw/repro/bench-$v.txt"
 done
fi
