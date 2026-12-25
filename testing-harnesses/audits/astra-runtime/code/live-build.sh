#!/bin/bash
# AP vs BA on the same compacted signed client. AP omits the BA overlay.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
lab=$PWD/$D/code/packed.go.txt
[[ $(git hash-object "$lab") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
census=$PWD/$D/code/census.go.txt
[[ $(git hash-object "$census") == 3dc356facd744757b9e1dae0184debcf708cc71c ]]
if [[ "$1" == AP ]];then
 d=$PWD
 files=()
 git hash-object zeros3.go "$lab" "$census"
else
 d=$(realpath "$1")
 [[ $(git hash-object "$d/zeros3.go") == 3606d1b68e2642cf309cac2d618edc0c4cde90e6 ]]
 files=(zeros3.go zeros3_astra_live_test.go)
 git hash-object "$d/zeros3.go" "$d/zeros3_astra_live_test.go" "$lab" "$census"
fi
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
src[str(root/"zeros3_astra_census_test.go")]=str(pathlib.Path(sys.argv[1]).with_name("census.go.txt"))
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
