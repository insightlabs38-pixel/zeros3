#!/bin/bash
set -euo pipefail
repo=${1:?repo}
mkdir -p patches patch-check
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
git -C "$repo" show "$pin":zeros3.go >tmp/df39.go
for mode in capint saturate project;do
 diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "variants/$mode/zeros3.go" >"patches/$mode.patch" || [ "$?" = 1 ]
 cp base/zeros3.go patch-check/zeros3.go
 (cd patch-check;git apply --check "../patches/$mode.patch";git apply "../patches/$mode.patch";cmp zeros3.go "../variants/$mode/zeros3.go";sha256sum zeros3.go)
done >raw/patch-verify.txt
diff -u --label a/zeros3.go --label b/zeros3.go tmp/df39.go variants/project/zeros3.go >patches/project-composed-df39.patch || [ "$?" = 1 ]
cp tmp/df39.go patch-check/zeros3.go
(cd patch-check;git apply --check ../patches/project-composed-df39.patch;git apply ../patches/project-composed-df39.patch;cmp zeros3.go ../variants/project/zeros3.go;sha256sum zeros3.go)>>raw/patch-verify.txt
sha256sum patches/*.patch >>raw/patch-verify.txt
mapfile -t f <tmp/fixtures.paths
for m in baseline saturate project;do
 MA50_CLONE_REBASE="${f[1]}" "tmp/native-$m.test" -test.v -test.run '^TestMA50RebaseReceipt$/^true$' >"raw/wide-applied-$m.txt"
 grep -oE 'MA50REBASE(WIRE)? .*' "raw/wide-applied-$m.txt" >"raw/wide-applied-$m.receipt"
done
test "$(wc -l <raw/wide-applied-baseline.receipt)" -eq 4
for m in saturate project;do cmp raw/wide-applied-baseline.receipt "raw/wide-applied-$m.receipt";done
for m in baseline project;do
 q=$(mktemp -d "$PWD/tmp/profile-store.XXXXXXXX")
 cp -a "${f[1]}/group-true" "$q/"
 LR34_NATIVE_FIXTURE="$q" GOMAXPROCS=1 taskset -c 2 "tmp/native-$m.test" -test.run '^$' -test.bench '^BenchmarkLR34NativeRebase$' -test.benchtime 2s -test.cpuprofile "$PWD/tmp/cpu-$m.prof" >"raw/profile-$m.txt"
 go tool pprof -top -nodecount=22 "tmp/native-$m.test" "tmp/cpu-$m.prof" >>"raw/profile-$m.txt"
 rm -rf -- "$q"
done
cp code/{project_test.go,project_native_test.go,ownership_test.go} full/
python3 code/adapter.py full/lr34_ownership_adapter_test.go project
gofmt -w full/lr34_ownership_adapter_test.go
rm -f full/lr34_project_native_test.go
(
 cd full
 MA50_CLONE_REBASE="${f[1]}" go test -v -timeout 6m -run '^TestLR34|^TestFB13LocalizedRebaseRecovery$|^TestAuthorityRepFormAcrossStructuralKinds$'
 MA50_CLONE_REBASE="${f[1]}" go test -race -count=1 -timeout 7m -run '^TestLR34(ProjectionGuard|ProjectionOnPersistedFixture|RepresentationStillValidated|WidePlan)$|^TestFB13LocalizedRebaseRecovery$'
 go build -trimpath -o ../tmp/lr34-engine zeros3.go
 sha256sum zeros3.go ../tmp/lr34-engine
)>raw/qualify.txt 2>&1
