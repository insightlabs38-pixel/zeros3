#!/usr/bin/env bash
set -euo pipefail
engine=$(realpath "${1:?DF33 root test tree already carrying MA28/LR18 and LR18 full tests}")
go=$(command -v "${GO:-go}")
export GOMAXPROCS=4 LR18_WIRES="${2:?stock catalog/wide native bundle fixtures}" LR18_NATIVE_WIRES="${3:?LR18 native writer fixtures}"
root=$(pwd)
mkdir -p variants/cumulative
cp "$engine/zeros3.go" variants/cumulative/
(cd variants/cumulative; git apply --check "$root/patches/final.patch"; git apply "$root/patches/final.patch")
python3 - "$engine" "$root" > variants/cumulative.json <<'PY'
import json,sys
e,r=sys.argv[1:]
print(json.dumps({'Replace':{e+'/zeros3.go':r+'/variants/cumulative/zeros3.go',e+'/ma29_audit_test.go':r+'/ma29_test.go',e+'/ma29_root_test.go':r+'/root_test.go'}}))
PY
(cd "$engine"; "$go" test -overlay="$root/variants/cumulative.json" -count=1 -v -run '^(TestLR18FullProof|TestMA29(RootFIFO|IndexAndRecipe|RootCodec|Graph))$' .)
