#!/bin/bash
# Checked cached intervals on X, under the same workload as fair-build.sh X.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 01be1ec879cfad2cbe9329d0d890301d85d01a5c ]]
lab=$PWD/$D/code/pace.go.txt
[[ $(git hash-object "$lab") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(realpath "$1")
[[ $(git hash-object "$d/zeros3.go") == 1cf94b283d3724b6a3b8aaa93318196583fa629c ]]
files=(zeros3.go zeros3_astra_bridge_test.go)
git hash-object "$d/zeros3.go" "$d/zeros3_astra_bridge_test.go" "$D/code/segments.go.txt" "$lab"
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
src[str(root/"zeros3_astra_segments_test.go")]=str(pathlib.Path(sys.argv[1]).with_name("segments.go.txt"))
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
