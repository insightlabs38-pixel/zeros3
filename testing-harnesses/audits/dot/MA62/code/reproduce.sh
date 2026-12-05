#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$2
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base tmp raw patches
export TMPDIR="$PWD/tmp" GOMAXPROCS=3
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
sha256sum -c raw/source.sha256
python3 code/variants.py base/zeros3.go tmp/variants tmp
mkdir -p tmp/variants/{selected,signature,signature-gated,scope-oracle}
for m in selected scope-oracle;do cp base/zeros3.go "tmp/variants/$m/";done
p="$PWD"
(cd tmp/variants/selected;git apply "$p/patches/selected.patch")
(cd tmp/variants/scope-oracle;git apply "$p/patches/scope-oracle-composed.patch")
for m in signature signature-gated;do
  cp base/zeros3.go "tmp/variants/$m/"
  (cd "tmp/variants/$m";git apply "$p/patches/$m.patch")
done
case "$mode" in
model|benchmark)
 for m in stock scope scope-lazy report-both report-features report-scratch report-pins scope-oracle signature signature-gated;do
   cp code/{probe_test,signature_test}.go "tmp/variants/$m/"
   (cd "tmp/variants/$m";go test -c -o "../../$m.test" zeros3.go probe_test.go signature_test.go)
   expect=;if [[ "$m" = report-pins ]];then expect=1;fi
   MA62_EXPECT_PIN_FIX="$expect" "tmp/$m.test" -test.v -test.run '^TestMA62' >"raw/replay-$m.txt"
 done
 if [[ "$mode" = benchmark ]];then
    bash code/bench.sh
    for c in scope report;do python3 code/summarize.py "$c" >"raw/$c-pairs.tsv"; done
    bash code/stack-signature.sh
 fi
 ;;
native|qualify)
 for m in stock selected report-features signature-gated;do
   out="tmp/native-$m";mkdir -p "$out"
   git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$')|tar -xf - -C "$out"
   cp "tmp/variants/$m/zeros3.go" "$out/"
   for f in native_test.go native_timing_test.go;do cp "code/$f" "$out/ma62_$f";done
   (cd "$out";go test -c -o "../native-$m.test")
 done
 if [[ "$mode" = qualify ]]; then
   (cd tmp/native-selected; MA62_EXPECT_PIN_FIX=1 go test -race -v -timeout 8m -run '^TestMA62(Native|PublishedNativePins)$')
   (cd tmp/native-selected; go vet .;go build -o ../zeros3-ma62 zeros3.go)
   (cd tmp/native-selected;go test -v -timeout 4m -run '^TestC2ArchiveFinish(ReopensAndRepeats|FailsClosed|ProcessKill)$')
 else
   for m in stock selected report-features;do
      fix=;if [[ "$m" = selected ]];then fix=1;fi
      MA62_EXPECT_PIN_FIX="$fix" "tmp/native-$m.test" -test.v -test.timeout 8m -test.run '^TestMA62(Native|PublishedNativePins)$' >"raw/replay-native-$m.txt"
   done
   for m in stock signature-gated;do
      "tmp/native-$m.test" -test.v -test.timeout 5m -test.run '^TestDF24IncrementalLifecycle$' >"raw/replay-cache-$m.txt"
   done
   if MA62_EXPECT_PIN_FIX=1 tmp/native-stock.test -test.v -test.run '^TestMA62PublishedNativePins$' >raw/replay-stock-pin-negative.txt;then exit 15;fi
   grep -q 'required external pin not counted' raw/replay-stock-pin-negative.txt
   if [[ -n "${MA62_TEXT_ROOT:-}" && -n "${MA62_GROUP_ROOT:-}" ]]; then
     for fam in text-wide ladder-wide group-true;do
       from="$MA62_TEXT_ROOT";if [[ "$fam" = group-true ]];then from="$MA62_GROUP_ROOT";fi
       for m in stock selected;do
          fix=;if [[ "$m" = selected ]];then fix=1;fi
          MA62_EXPECT_PIN_FIX="$fix" MA62_FIXTURES="$from" MA62_FAMILY="$fam" "tmp/native-$m.test" -test.v -test.timeout 8m -test.run '^TestMA62Native$' >"raw/replay-native-$m-$fam.txt"
       done
     done
     bash code/native-timing.sh
     python3 code/receipts.py native >raw/native-timing-pairs.tsv
   fi
 fi
 ;;
*) echo "invalid reproduction mode $mode" >&2;exit 2;;
esac
