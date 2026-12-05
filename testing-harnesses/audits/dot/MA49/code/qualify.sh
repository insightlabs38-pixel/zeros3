#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full tmp raw patches patch-check
bash code/prepare.sh selected
for m in refine convert cost pin serial combined compressor selected; do
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "variants/$m/zeros3.go" >"patches/$m.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/zeros3.go
 (cd patch-check; git apply --check "../patches/$m.patch";git apply "../patches/$m.patch";cmp zeros3.go "../variants/$m/zeros3.go";sha256sum zeros3.go)
 sha256sum "patches/$m.patch"
done >raw/patch-verify.txt
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
cp code/{planner_test.go,native_test.go} full/
for m in stock selected; do
 if [ "$m" = stock ];then a=stock;else a=work;fi
 cp "code/$a-adapter.txt" full/ma49adapter_test.go
 cp "variants/$m/zeros3.go" full/
 (cd full;go test -c -o "../tmp/native-$m.test")
 "tmp/native-$m.test" -test.v -test.count=1 -test.timeout 5m -test.run '^TestMA49NativePublish$' >"raw/nativex-$m.txt" 2>&1
done
for m in stock selected; do
 grep -oE 'MA49(PUBLISH|STORED) .*' "raw/nativex-$m.txt" >"raw/native-plans-$m.txt"
done
cmp raw/native-plans-stock.txt raw/native-plans-selected.txt
for i in 1 2 3; do
 case "$i" in 1) cpu=5; ms=(stock selected);; 2) cpu=2;ms=(selected stock);; 3) cpu=5;ms=(stock selected);; esac
 for m in "${ms[@]}"; do
  GOMAXPROCS=1 taskset -c "$cpu" "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkMA49NativePlans$' -test.benchmem -test.benchtime 2x >"raw/nativebench-$m-$i.txt"
 done
done
python3 code/summarize.py nativebench >raw/native-summary.tsv
(
 cd full
 ../tmp/native-selected.test -test.v -test.count=1 -test.timeout 7m -test.run '^(TestMA49|TestAuthority(DeltaLifecycleAndReclaim|MigrationChargesChunksRetainedByPins|RejectedCandidateDoesNotPublishPins|PlannerReusesPlansAndReverts|WindowedDelta|WindowedMigrationReportsStagingENOSPC)|TestB9GroupedLifecycle)$|^TestMA49'
 go test -race -count=1 -timeout 8m -run '^(TestMA49|TestAuthority(RejectedCandidateDoesNotPublishPins|MigrationChargesChunksRetainedByPins))'
 go build -trimpath -o ../tmp/ma49-engine zeros3.go
 sha256sum zeros3.go ../tmp/ma49-engine
)>raw/qualify.txt 2>&1
cmp raw/native-plans-stock.txt <(grep -oE 'MA49(PUBLISH|STORED) .*' raw/qualify.txt)
