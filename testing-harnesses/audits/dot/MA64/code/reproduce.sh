#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$(realpath "$2") here=$PWD
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p tmp raw base
export TMPDIR="$PWD/tmp"
if [[ -n ${MA64_FIXTURES:-} ]]; then export MA64_FIXTURES=$(realpath "$MA64_FIXTURES"); fi
if [[ -n ${MA64_FEATS:-} ]]; then export MA64_FEATS=$(realpath "$MA64_FEATS"); fi
git -C "$repo" show "$pin:zeros3.go" >base/zeros3.go
echo '4c796ba796b25b23ec94b718ef19056a8059a193cf4720fa11c8abc0c813737d  base/zeros3.go' | sha256sum -c
src() {
 mkdir -p "$2"
 cp base/zeros3.go "$2/"
 if [[ $1 != stock ]]; then
   ( cd "$2"; git apply --check "$here/patches/$1.patch"; git apply "$here/patches/$1.patch" )
 fi
}
native_build() {
 local v=$1 name=$2 dir="tmp/$2-dir"
 src "$v" "$dir"
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin" | grep '^zeros3.*_test.go$') | tar -xf - -C "$dir"
 cp code/native_test.go "$dir/ma64_native_test.go"
 if [[ $name == isolated-* ]]; then cp code/warm_isolation_test.go "$dir/ma64_warm_isolation_test.go"; fi
 if [[ $name == fixed-* ]]; then cp code/cache_fixed_test.go "$dir/ma64_cache_fixed_test.go"; fi
 ( cd "$dir"; go test -p=2 -c -o "../$name.test" )
}
unit_build() {
 local v=$1 suffix=$2 files=$3 dir="tmp/unit-$1"
 src "$v" "$dir"
 for f in codec_test.go $files; do cp "code/$f" "$dir/"; done
 ( cd "$dir"; go test -p=2 -c -o "../$suffix.test" zeros3.go codec_test.go $files )
}
case "$mode" in
codec)
 for v in stock ids-encode ids-decode layout selected feature-hint feature-exact; do
  unit_build "$v" "$v" ""
  "tmp/$v.test" -test.v -test.run '^TestMA64' >"raw/proof-$v.txt"
 done
 for v in ids-encode ids-decode layout selected feature-hint feature-exact; do
  cmp <(grep -oE 'MA64[A-Z]+ exact=[a-f0-9]+' raw/proof-stock.txt) <(grep -oE 'MA64[A-Z]+ exact=[a-f0-9]+' "raw/proof-$v.txt")
 done
 bash code/bench.sh
 for x in wire feature; do python3 code/summarize.py "$x" >"raw/$x-pairs.tsv"; done
 ;;
captured)
 : "${MA64_FEATS:?LR40 capture output required}"
 for v in stock feature-hint feature-exact feature-upper; do
  unit_build "$v" "realfeat-$v" feature_layout_test.go
  "tmp/realfeat-$v.test" -test.v -test.run '^TestMA64(Features|ExperimentalFeatureWire)$' >"raw/realfeat-proof-$v.txt"
 done
 tmp/realfeat-stock.test -test.v -test.run '^TestMA64NativeFeatureStorage$' >raw/native-feature-storage.txt
 for v in stock estimate-key; do
  unit_build "$v" "estkey-$v" estkey_test.go
  "tmp/estkey-$v.test" -test.v -test.run '^TestMA64EstimateKey$' >"raw/proof-estkey-$v.txt"
 done
 for i in 1 2 3 4; do
  if ((i%2)); then f='stock feature-hint feature-exact feature-upper'; e='stock estimate-key'; cpu=${CPU_1:-6}; else f='feature-upper feature-exact feature-hint stock'; e='estimate-key stock'; cpu=${CPU_2:-7}; fi
  for v in $f; do GOMAXPROCS=1 taskset -c "$cpu" "tmp/realfeat-$v.test" -test.cpu=1 -test.run '^$' -test.bench '^BenchmarkMA64RealFeatureEncode$' -test.benchmem -test.benchtime=130ms >"raw/bench-realfeat-$v-$i.txt"; done
  for v in $e; do GOMAXPROCS=1 taskset -c "$cpu" "tmp/estkey-$v.test" -test.cpu=1 -test.run '^$' -test.bench '^BenchmarkMA64EstimateKey$' -test.benchmem -test.benchtime=130ms >"raw/bench-estkey-$v-$i.txt"; done
 done
 for x in realfeat estkey; do python3 code/native_summary.py "$x" >"raw/$x-pairs.tsv"; done
 ;;
native)
 : "${MA64_FIXTURES:?fresh LR37 fixture parent required}"
 for kind in final fixed; do
  if [[ $kind == final ]]; then alt=selected; suffix=''; else alt=fixed-native; suffix=Feature; fi
  native_build stock "$kind-stock"
  native_build "$alt" "$kind-$alt"
  for v in stock "$alt"; do "tmp/$kind-$v.test" -test.v -test.run '^TestDF24IncrementalLifecycle$' >"raw/$kind-lifecycle-$v.txt"; done
  for i in 1 2 3; do
   if ((i%2)); then runs="stock $alt"; cpu=${CPU_1:-2}; else runs="$alt stock"; cpu=${CPU_2:-5}; fi
   for f in df32 text-wide ladder-wide; do for v in $runs; do
    MA64_FAMILY=$f GOMAXPROCS=1 taskset -c "$cpu" "tmp/$kind-$v.test" -test.v -test.run "^TestMA64Native${suffix}Cache$" -test.timeout 7m >"raw/$kind-$f-$v-$i.txt"
   done; done
  done
 done
 for x in cache fixed; do python3 code/native_summary.py "$x" >"raw/$x-pairs.tsv"; done
 ;;
warm)
 : "${MA64_FIXTURES:?fresh LR37 fixture parent required}"
 for v in stock selected; do native_build "$v" "isolated-$v"; done
 for f in text-wide ladder-wide; do for v in stock selected; do
  MA64_FAMILY=$f MA64_WARM_PHASE=seed MA64_WARM_STORE="$PWD/tmp/isolated-$f-$v" GOMAXPROCS=1 taskset -c "${CPU_1:-0}" "tmp/isolated-$v.test" -test.run '^TestMA64IsolatedWarm$' -test.v >"raw/isolated-seed-$f-$v.txt"
 done; done
 for i in 1 2 3 4; do
  if ((i%2)); then runs='stock selected'; cpu=${CPU_1:-0}; else runs='selected stock'; cpu=${CPU_2:-1}; fi
  for f in text-wide ladder-wide; do for v in $runs; do
   MA64_FAMILY=$f MA64_WARM_PHASE=warm MA64_WARM_STORE="$PWD/tmp/isolated-$f-$v" GOMAXPROCS=1 taskset -c "$cpu" "tmp/isolated-$v.test" -test.run '^TestMA64IsolatedWarm$' -test.v >"raw/isolated-$f-$v-$i.txt"
  done; done
 done
 python3 code/warm_summary.py >raw/isolated-pairs.tsv
 ;;
qualify)
 for v in selected fixed-native; do
  f=; if [[ $v == fixed-native ]]; then f='feature_layout_test.go fixed_native_test.go'; fi
  unit_build "$v" "proof-$v" "$f"
  ( cd "tmp/unit-$v"; go vet zeros3.go codec_test.go $f; go test -p=2 -race -v zeros3.go codec_test.go $f -run '^TestMA64'; go build -p=2 -trimpath -o "../qualify-$v" zeros3.go )
 done
 ;;
*) exit 2 ;;
esac
