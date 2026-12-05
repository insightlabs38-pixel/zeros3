#!/usr/bin/env bash
set -euo pipefail
mode=$1 repo=$(realpath "$2") here=$PWD
df=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p base tmp raw
export TMPDIR="$here/tmp" GOMAXPROCS=2
for var in MA66_CAPTURE MA66_FIXTURES;do
 if [[ -n ${!var:-} ]];then export "$var=$(realpath "${!var}")";fi
done
git -C "$repo" show "$df:zeros3.go" >base/zeros3.go
sed -n '95448,96224p' base/zeros3.go >base/scope.go.txt
sha256sum -c raw/scope.sha256
pair_a=${CPU_1:-6} pair_b=${CPU_2:-7}
nativecpus=${NATIVE_CPU_SET:-2,5}
prepare() {
 local m=$1 dir="tmp/repro-unit-$1"
 mkdir -p "$dir";cp base/zeros3.go "$dir/"
 if [[ $m != stock ]];then (cd "$dir";git apply --check "$here/patches/$m.patch";git apply "$here/patches/$m.patch");fi
 cp code/{kernels_test,share_test,captured_bench_test,resident_test,fallback_test}.go "$dir/"
 ( cd "$dir";go test -p=2 -c -o "../repro-unit-$m.test" zeros3.go kernels_test.go share_test.go captured_bench_test.go resident_test.go fallback_test.go )
}
native() {
 local name=$1 mode=$2 fam=$3 file=$4
 MA66_FAMILY="$fam" MA66_WARM="$mode" MA66_APPLY=1 taskset -c "$nativecpus" "tmp/native-$name.test" -test.v -test.run '^TestMA66NativeRegion$' -test.timeout 10m >"$file"
}
case "$mode" in
kernels)
 for m in stock inline inline-copy rolling inline-roll scatter pack48 groups groups-dir scatter-bounded scatter-groups scatter-groups-bounded range rank-heap coverage share-fast coverage-share rank-core inline-copy-roll region-core;do
  prepare "$m"
  "tmp/repro-unit-$m.test" -test.v -test.run '^TestMA66(WindowFeatures|PlannerFeatures|Postings|Ranking|CapturedIndexes|ExactShare|UniformCoverage|DisorderedLargeBucket)$' >"raw/repro-proof-$m.txt"
  if [[ $m != stock ]];then
   cmp <(grep -oE 'MA66(SCAN|FEATURE|POST|RANK|CAPTUREX) [a-f0-9]+' raw/repro-proof-stock.txt) <(grep -oE 'MA66(SCAN|FEATURE|POST|RANK|CAPTUREX) [a-f0-9]+' "raw/repro-proof-$m.txt")
  fi
 done
 for suite in feature index rank group captured bounded follow copyroll;do
  case $suite in
   feature) v='stock inline inline-copy rolling inline-roll';b='^BenchmarkMA66Features$';;
   index) v='stock scatter pack48 groups';b='^BenchmarkMA66Index$';;
   rank) v='stock range rank-heap coverage';b='^BenchmarkMA66Ranking$';;
   group) v='stock groups groups-dir scatter-groups';b='^BenchmarkMA66Index$';;
   captured) v='stock groups groups-dir scatter-groups';b='^BenchmarkMA66Captured$';: "${MA66_CAPTURE:?required for captured suite}";;
   bounded) v='stock scatter-groups scatter-bounded scatter-groups-bounded';b='^BenchmarkMA66Captured$/^build$';;
   follow) v='stock share-fast coverage-share rank-core';b='^BenchmarkMA66(ShareDensity|UniformMarginal)$';;
   copyroll) v='stock inline-copy-roll';b='^BenchmarkMA66Features$';;
  esac
  read -r -a a <<<"$v"
  for i in 1 2 3 4 5;do
   if ((i%2));then c=$pair_a;z=("${a[@]}");else c=$pair_b;z=();for ((j=${#a[@]}-1;j>=0;j--));do z+=("${a[j]}");done;fi
   for m in "${z[@]}";do
    GOMAXPROCS=1 taskset -c "$c" "tmp/repro-unit-$m.test" -test.cpu=1 -test.run '^$' -test.bench "$b" -test.benchmem -test.benchtime=120ms >"raw/bench-$suite-$m-$i.txt"
   done
  done
  python3 code/summarize.py "$suite" >"raw/$suite-pairs.tsv"
 done
 ;;
resident)
 : "${MA66_CAPTURE:?explicit LR40 cache capture path required}"
 for v in stock inline inline-copy-roll scatter-groups-bounded;do prepare "$v";done
 for i in 1 2 3;do
  if ((i%2));then z='stock inline inline-copy-roll scatter-groups-bounded';else z='scatter-groups-bounded inline-copy-roll inline stock';fi
  for v in $z;do taskset -c "$nativecpus" "tmp/repro-unit-$v.test" -test.v -test.run '^TestMA66(FeatureResident|IndexResident)$' -test.timeout 8m >"raw/resident-$v-$i.txt";done
 done
 python3 code/resident_summary.py >raw/resident-pairs.tsv
 ;;
native)
 : "${MA66_FIXTURES:?fresh LR37 fixture parent required}"
 bash code/build_native.sh "$repo" stock groups-dir scatter-groups inline-copy range inline-copy-roll rank-core region-core
 for f in df32 text-wide ladder-wide binary-wide;do
  for m in stock groups-dir scatter-groups;do native "$m" 1 "$f" "raw/native-$f-$m-1.txt";done
 done
 for f in df32 text-wide ladder-wide;do for m in inline-copy range;do native "$m" 1 "$f" "raw/native-$f-$m-1.txt";done;done
 python3 code/summarize.py native 1 groups-dir,scatter-groups df32 text-wide ladder-wide binary-wide >raw/native-index-first.tsv
 python3 code/summarize.py native 1 inline-copy,range df32 text-wide ladder-wide >raw/native-leaf-first.tsv
 for i in 1 2 3;do
  case $i in 1)z='stock inline-copy-roll rank-core region-core';;2)z='region-core rank-core inline-copy-roll stock';;*)z='rank-core stock region-core inline-copy-roll';;esac
  for f in df32 text-wide ladder-wide;do for m in $z;do native "$m" 1 "$f" "raw/native2-$f-$m-$i.txt";done;done
 done
 MA66_NATIVE_PREFIX=native2 python3 code/summarize.py native 3 inline-copy-roll,rank-core,region-core df32 text-wide ladder-wide >raw/native-core-pairs.tsv
 ;;
warm)
 : "${MA66_FIXTURES:?fresh LR37 fixture parent required}"
 bash code/build_native.sh "$repo" stock scatter-groups-bounded
 for m in stock scatter-groups-bounded;do
  cp code/warm_test.go "tmp/root-$m/ma66_warm_test.go"
  (cd "tmp/root-$m";go test -p=2 -c -o "../warm-$m.test" .)
 done
 for f in text-wide ladder-wide binary-wide;do for m in stock scatter-groups-bounded;do
  MA66_PHASE=seed MA66_SEED_STORE="$here/tmp/seed-$f-$m" MA66_FAMILY=$f taskset -c "$nativecpus" "tmp/warm-$m.test" -test.v -test.run '^TestMA66WarmOnly$' -test.timeout 8m >"raw/seed-$f-$m.txt"
 done;done
 for i in 1 2 3 4 5;do
  if ((i%2));then z='stock scatter-groups-bounded';c=$pair_a;else z='scatter-groups-bounded stock';c=$pair_b;fi
  for f in text-wide ladder-wide binary-wide;do for m in $z;do
   GOMAXPROCS=1 MA66_PHASE=warm MA66_SEED_STORE="$here/tmp/seed-$f-$m" MA66_FAMILY=$f taskset -c "$c" "tmp/warm-$m.test" -test.v -test.run '^TestMA66WarmOnly$' -test.timeout 8m >"raw/warm-$f-$m-$i.txt"
  done;done
 done
 python3 code/warm_summary.py >raw/warm-pairs.tsv
 ;;
shape)
 : "${MA66_FIXTURES:?fresh LR37 fixture parent required}"
 bash code/build_native.sh "$repo" stock
 cp code/rank_shape_test.go tmp/root-stock/ma66_rank_shape_test.go
 python3 code/rank_trace.py tmp/root-stock/zeros3.go
 gofmt -w tmp/root-stock/zeros3.go
 (cd tmp/root-stock;go test -p=2 -c -o ../native-shape.test .)
 for f in df32 text-wide ladder-wide binary-wide;do MA66_FAMILY=$f taskset -c "$nativecpus" tmp/native-shape.test -test.v -test.run '^TestMA66RankShape$' -test.timeout 8m >"raw/rank-shape-$f.txt";done
 ;;
rank-replay)
 : "${MA66_FIXTURES:?fresh LR37 fixture parent required}"
 : "${MA66_CAPTURE:?native capture root required}"
 for m in stock feature-rank;do
  prepare "$m"
  d="tmp/repro-unit-$m"
  cp code/captured_rank_test.go "$d/"
  (cd "$d";go test -p=2 -c -o "../repro-rankcapture-$m.test" zeros3.go kernels_test.go captured_rank_test.go)
 done
 for i in 1 2 3 4 5;do
  if ((i%2));then z='stock feature-rank';c=$pair_a;else z='feature-rank stock';c=$pair_b;fi
  for m in $z;do
   GOMAXPROCS=1 taskset -c "$c" "tmp/repro-rankcapture-$m.test" -test.run '^$' -test.cpu=1 -test.bench '^BenchmarkMA66CapturedRank$' -test.benchmem -test.benchtime=130ms >"raw/bench-rankcapture-$m-$i.txt"
  done
 done
 python3 code/summarize.py rankcapture >raw/rankcapture-pairs.tsv
 bash code/build_native.sh "$repo" stock feature-rank
 for f in df32 text-wide ladder-wide;do for m in stock feature-rank;do native "$m" 1 "$f" "raw/featurelane-$f-$m-1.txt";done;done
 MA66_NATIVE_PREFIX=featurelane python3 code/summarize.py native 1 feature-rank df32 text-wide ladder-wide >raw/featurelane-pairs.tsv
 ;;
qualify)
 for m in scatter-groups-bounded inline-copy-roll rank-core region-core;do
  prepare "$m"
  (cd "tmp/repro-unit-$m";go vet zeros3.go kernels_test.go share_test.go;go test -race -p=2 -count=1 -v -run '^TestMA66' zeros3.go kernels_test.go share_test.go fallback_test.go;go build -trimpath -p=2 -o "../standalone-$m" zeros3.go)
 done
 bash code/build_native.sh "$repo" scatter-groups-bounded region-core
 for m in scatter-groups-bounded region-core;do
  (cd "tmp/root-$m";go vet .;MA66_FAMILY=df32 MA66_WARM=1 MA66_APPLY=1 go test -race -p=2 -count=1 -v -timeout 12m -run '^Test(MA66NativeRegion|B7(FeaturesDeterministic|FeaturesBounded|IndexReference|ComplementaryRetrieval|OptimizeMultiBase|NegativeControls|DiscoveryDeterministic))$' .)
 done
 ;;
*)exit 2;;
esac
