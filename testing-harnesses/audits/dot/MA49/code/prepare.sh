#!/bin/bash
set -euo pipefail
mkdir -p tmp raw variants
for mode in "$@"; do
 mkdir -p "variants/$mode"
 cp base/go.mod code/planner_test.go "variants/$mode/"
 case "$mode" in
  stock) flags=(); q=stock;;
  cost|pin) flags=("$mode"); q=work;;
  combined) flags=(refine convert cost pin serial);q=work;;
  selected) read -r -a flags <raw/selected-modes.txt; q=work;;
  refine|convert|serial|compressor) flags=("$mode"); q=stock;;
 esac
 python3 code/variants.py base/zeros3.go "variants/$mode/zeros3.go" "${flags[@]}"
 cp "code/$q-adapter.txt" "variants/$mode/adapter_test.go"
 (cd "variants/$mode"; gofmt -w zeros3.go adapter_test.go;go test -c -o "../../tmp/$mode.test")
 "tmp/$mode.test" -test.v -test.run '^TestMA49' >"raw/exact-$mode.txt" 2>&1
 if [ "$mode" != stock ]; then diff <(grep -o 'MA49[A-Z]* .*' raw/exact-stock.txt) <(grep -o 'MA49[A-Z]* .*' "raw/exact-$mode.txt");fi
done
