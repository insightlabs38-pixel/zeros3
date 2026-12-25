#!/bin/bash
# AP vs AU on the same compacted signed client. AP omits the AU overlay.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
lab=$PWD/$D/code/packed.go.txt
[[ $(git hash-object "$lab") == 255ec99ee15c039c7ae07c0a9bfd2bf95661b3f5 ]]
if [[ "$1" == AP ]];then
 d=$PWD
 files=()
 git hash-object zeros3.go "$lab"
else
 d=$(realpath "$1")
 [[ $(git hash-object "$d/zeros3.go") == 35d2a3a4979c5e74019fdac7272dc1ea9c991ee1 ]]
 files=(zeros3.go zeros3_astra_fan_test.go)
 git hash-object "$d/zeros3.go" "$d/zeros3_astra_fan_test.go" "$lab"
fi
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
