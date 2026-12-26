#!/bin/bash
# On AT. Use the original BI implementation with the BJ expiry test.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 24553cab42476242205de8c977e28e9424999ad0 ]]
orig="$1/zeros3.go"
test="$2/zeros3_astra_inherit_test.go"
diff -u <(head -1 "$D/raw/bi-source.txt";sed -n '2p' "$D/raw/bj-source.txt") <(git hash-object "$orig" "$test")
git hash-object "$orig" "$test"
python3 - "$orig" "$test" > "$3.json" <<'PY'
import sys,json,pathlib
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/p.name):str(p.resolve()) for p in map(pathlib.Path,sys.argv[1:])})))
PY
go test -vet=off -overlay "$3.json" -c -o "$3" .
[[ $("$3" -test.list '^TestAstraServedOutput$') == TestAstraServedOutput ]]
export ZEROS3_G1_RETIRE_ALL=1
"$3" -test.run '^TestAstraServedOutput$/^age$' -test.v
