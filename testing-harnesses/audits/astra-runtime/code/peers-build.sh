#!/bin/bash
# AT vs BE on the same compacted signed client. AT omits the BE overlay.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 24553cab42476242205de8c977e28e9424999ad0 ]]
lab=$PWD/$D/code/packed.go.txt
[[ $(git hash-object "$lab") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
if [[ "$1" == AT ]];then
 d=$PWD
 files=()
 git hash-object zeros3.go "$lab"
else
 d=$(realpath "$1")
 [[ $(git hash-object "$d/zeros3.go") == 88d3cea5e618e4499644ca26acb94ec15270720b ]]
 files=(zeros3.go zeros3_astra_peers_test.go)
 git hash-object "$d/zeros3.go" "$d/zeros3_astra_peers_test.go" "$lab"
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
