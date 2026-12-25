#!/bin/bash
# Run from CN. No gated tests, a single lab driver on the AJd source.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 2115df97b77a29ea61768b88979a95d25ba3d329 ]]
[[ $(git hash-object "$1/zeros3.go") == d40d8eca2c0e7bad29d14bd7c6e0e2bf7a3a226b ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(mktemp -d "${TMPDIR:?}/split.XXXXXX")
python3 "$D/code/split.py" "$d" "$1" "$D/code/pace.go.txt"
git hash-object "$d"/{zeros3,lab}.go "$D/code/split.py"
python3 - "$d" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/"zeros3.go"):str(d/"zeros3.go"),str(root/"zeros3_astra_lab_test.go"):str(d/"lab.go")})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
