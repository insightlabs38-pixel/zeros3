#!/bin/bash
# skip resident output collection on AP, under the same workload as fair-build.sh X.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
lab=$PWD/$D/code/pace.go.txt
[[ $(git hash-object "$lab") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(realpath "$1")
[[ $(git hash-object "$d/zeros3.go") == 1c5023eee7f4c2cd4c7e3f41c0e8b95f23c3694d ]]
files=(zeros3.go zeros3_astra_vacant_test.go)
git hash-object "$d/zeros3.go" "$d/zeros3_astra_vacant_test.go" "$lab"
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
