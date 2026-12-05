#!/bin/bash
set -euo pipefail
repo=${1:?repository};shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
a49=28db290f7151a2df000a7a30528be4bc2b8ef489:testing-harnesses/audits/dot/MA49/code
a50=65737a259ed11e76cf064fc56126ac715593a2ff:testing-harnesses/audits/dot/MA50/code
r34=a3f2c029229d9f7480f690542f465acf608f4a4e:testing-harnesses/audits/dot/LR34/code
if [ ! -f full/ma49_planner_test.go ];then
 mkdir -p full
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$')|tar -xf - -C full
 git -C "$repo" show "$a49/planner_test.go" >full/ma49_planner_test.go
 git -C "$repo" show "$a49/stock-adapter.txt" >full/ma49_adapter_test.go
 git -C "$repo" show "$a50/native_test.go" >full/ma50_native_test.go
 git -C "$repo" show "$a50/order_test.go" >full/ma50_order_test.go
 git -C "$repo" show "$a50/stock-adapter.txt" >full/ma50_adapter_test.go
 git -C "$repo" show "$r34/native_test.go" >full/lr34_native_test.go
fi
cp code/native_test.go full/lr35_native_test.go
for mode in "$@"; do
 cp "variants/$mode/zeros3.go" full/
 (cd full;go test -c -o "../tmp/native-$mode.test")
 MA50_CLONE_REBASE="$LR35_WIDE" "tmp/native-$mode.test" -test.v -test.count=1 -test.timeout 6m -test.run '^TestMA49Best$|^TestMA50RebaseReceipt$/^true$|^TestLR34WidePlan$|^TestLR35SelectedBaseline$' >"raw/native-$mode.txt"
 grep -oE 'MA49BEST .*|MA50REBASE(WIRE)? .*|LR34WIDE .*|LR35NATIVE .*' "raw/native-$mode.txt" >"raw/native-$mode.receipt"
 if [ "$mode" != stock ];then cmp raw/native-stock.receipt "raw/native-$mode.receipt";fi
done
