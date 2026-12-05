#!/bin/bash
set -euo pipefail
repo=${1:?repository}
read -ra choices <raw/selected.txt
test -n "${choices[*]}"
prev=9e787351cc23c12fcd5177b05a4c84be57a3a3f2:testing-harnesses/audits/dot/MA57/patches/composed.patch
git -C "$repo" show "$prev" >tmp/ma57.patch
mkdir -p tmp/ma57
cp base/zeros3.go tmp/ma57/
(cd tmp/ma57;git apply --check ../ma57.patch;git apply ../ma57.patch)
cp code/native_test.go full/ma58_native_test.go
cp code/qualification_test.go full/ma58_qualification_test.go
affected='^TestMA58|^TestAuthoritySimilarityIndexedCandidatesScopeAndFallback$|^TestDF24PlanCache(Exact|Incremental|Restart|ApplyEquivalent)$|^TestDF28PlanCache(ScopedKeeps|Retention)$|^TestDF17(SurvivorShadow|DefaultPlanUnchanged)$'
for q in stock selected composed blob;do
 case "$q" in
  stock) cp base/zeros3.go full/zeros3.go;;
  selected) python3 code/variants.py base/zeros3.go full/zeros3.go "${choices[@]}";;
  composed) python3 code/variants.py tmp/ma57/zeros3.go full/zeros3.go "${choices[@]}";;
  blob) python3 code/variants.py base/zeros3.go full/zeros3.go blob;;
 esac
 gofmt -w full/zeros3.go
 if [ "$q" != stock ] && [ "$q" != blob ];then
  diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go full/zeros3.go >"patches/$q.patch" || [ "$?" = 1 ]
  cp base/zeros3.go tmp/zeros3.go
  (cd tmp;git apply --check "../patches/$q.patch";git apply "../patches/$q.patch";cmp zeros3.go ../full/zeros3.go;sha256sum zeros3.go) >"raw/patch-$q.sha256"
 fi
 (
  cd full
  go test -v -count=1 -timeout 10m -run "$affected"
  if [ "$q" = stock ] || [ "$q" = blob ];then go test -c -o "../tmp/qualify-$q.test";fi
  if [ "$q" = composed ];then go test -race -count=1 -timeout 8m -run '^TestMA58|^TestAuthoritySimilarityIndexedCandidatesScopeAndFallback$|^TestDF24PlanCacheExact$';fi
  if [ "$q" != stock ];then
   go build -trimpath -o "../tmp/zeros3-ma58-$q" zeros3.go
   sha256sum zeros3.go "../tmp/zeros3-ma58-$q"
  fi
 ) >"raw/qualify-$q.txt" 2>&1
 grep -oE 'MA58(RANK|BUILD|BLOB|PLAN|TIE) .*' "raw/qualify-$q.txt" | awk '!seen[$0]++' >"raw/qualify-$q.receipt"
 if [ "$q" != stock ];then cmp raw/qualify-stock.receipt "raw/qualify-$q.receipt";fi
done

for i in {1..4};do
 if ((i%2==0));then c=5;ms=(blob stock);else c=2;ms=(stock blob);fi
 for m in "${ms[@]}";do
  GOMAXPROCS=1 taskset -c "$c" "tmp/qualify-$m.test" -test.run '^$' -test.bench '^BenchmarkMA58Blob$' -test.benchtime 220ms -test.benchmem >"raw/blob-$m-$i.txt"
 done
done
python3 code/pairs.py blob >raw/blob-pairs.tsv
