#!/bin/bash
set -euo pipefail
repo=${1:?local repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
helper=65737a259ed11e76cf064fc56126ac715593a2ff:testing-harnesses/audits/dot/MA50/code
mkdir -p full
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
cp code/native_test.go full/lr34_native_test.go
git -C "$repo" show "$helper/native_test.go" >full/ma50_native_test.go
git -C "$repo" show "$helper/order_test.go" >full/ma50_order_test.go
git -C "$repo" show "$helper/visit-adapter.txt" >full/ma50_adapter_test.go
for m in baseline saturate project;do
 cp "variants/$m/zeros3.go" full/
 if [ "$m" = project ];then cp code/project_native_test.go full/lr34_project_native_test.go;fi
 (cd full;go test -c -o "../tmp/native-$m.test")
done
thin=$(mktemp -d "$PWD/tmp/thin.XXXXXXXX");wide=$(mktemp -d "$PWD/tmp/wide.XXXXXXXX")
printf '%s\n%s\n' "$thin" "$wide" >tmp/fixtures.paths
env MA50_SAVE_REBASE="$thin" tmp/native-baseline.test -test.run '^TestMA50RebaseReceipt$' -test.v >raw/prep-thin.txt 2>&1
env MA50_CLONE_REBASE="$thin" LR34_PREPARE_WIDE="$wide" tmp/native-baseline.test -test.run '^TestLR34PrepareWide$' -test.v >raw/prep-wide.txt 2>&1
for m in baseline saturate project;do
 env MA50_CLONE_REBASE="$thin" tmp/native-$m.test -test.run '^TestMA50RebaseReceipt$|^TestLR34ProjectionOnPersistedFixture$' -test.v >"raw/native-thin-$m.txt" 2>&1
 env MA50_CLONE_REBASE="$wide" tmp/native-$m.test -test.run '^TestLR34WidePlan$|^TestLR34ProjectionOnPersistedFixture$' -test.v >"raw/native-wide-$m.txt" 2>&1
done
for m in saturate project;do
 diff -u <(grep -oE 'MA50REBASE(WIRE)? .*' raw/native-thin-baseline.txt) <(grep -oE 'MA50REBASE(WIRE)? .*' "raw/native-thin-$m.txt")
 diff -u <(grep -oE 'LR34WIDE .*' raw/native-wide-baseline.txt) <(grep -oE 'LR34WIDE .*' "raw/native-wide-$m.txt")
done
