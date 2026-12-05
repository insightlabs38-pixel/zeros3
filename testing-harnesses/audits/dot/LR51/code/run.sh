#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?repository clone with pinned DF40 commit}" && pwd)
mkdir -p tmp/{native,selected,models,gotmp} raw/repro
export LR51_MODELS="$PWD/tmp/models" TMPDIR="$PWD/tmp/gotmp"
export GOMAXPROCS="${GOMAXPROCS:-2}"
p=71441eebdf2d614abc7c912fd19a150460d65c1b
git -C "$repo" show "$p:zeros3.go" >tmp/native/zeros3.go
echo "c33bf091e34ad50b64a982f9f0783415efa5b0ba2ca9945a6c3122077cda5432  tmp/native/zeros3.go"|sha256sum -c -
(cd tmp/native
 for patch_name in LR50/patches/capped.patch MA84/patches/selected-after-lr50.patch MA85/patches/selected-after-ma84.patch;do patch -p1 --batch --fuzz=0 <"../../../$patch_name";done)
python3 code/reproduce_corpus.py raw/corpus.tsv tmp/models "${2:-tmp/models}"
cp tmp/native/zeros3.go tmp/selected/
(cd tmp/selected;patch -p1 --batch --fuzz=0 <../../patches/selected-after-ma85.patch)
for v in native selected;do
 cp code/{shuffle_test.go,native_wire_test.go} "tmp/$v/"
 (cd "tmp/$v";go test -race -v zeros3.go shuffle_test.go native_wire_test.go) >"raw/repro/wire-$v.txt"
done
for v in native selected;do sed -n 's/^.*\(native .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p;s/^.*\(shuffle w=.*\)/\1/p' "raw/repro/wire-$v.txt"|sort >"raw/repro/receipt-$v.txt";done
diff -u raw/repro/receipt-native.txt raw/repro/receipt-selected.txt
cp code/{layout_test.go,followup_test.go} tmp/native/
(cd tmp/native;go test -v zeros3.go layout_test.go followup_test.go) >raw/repro/storage.txt
if [ "${LR51_RUNTIME:-0}" = 1 ];then
 (cd tmp/native;GOMAXPROCS=1 go test zeros3.go layout_test.go followup_test.go -run='^$' -bench='BenchmarkLR51' -benchmem -benchtime=145ms -count=5) >raw/repro/runtime.txt
fi
