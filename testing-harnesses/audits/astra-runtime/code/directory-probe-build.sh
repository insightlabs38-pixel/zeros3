#!/bin/bash
# Run from AP. No gated tests, a single lab driver on the AT source.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
[[ $(git hash-object "$1/zeros3.go") == 24553cab42476242205de8c977e28e9424999ad0 ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(mktemp -d "${TMPDIR:?}/directory-probe.XXXXXX")
python3 "$D/code/directory-probe.py" "$d" "$1" "$D/code/pace.go.txt"
git hash-object "$d"/{zeros3,lab}.go "$D/code/directory-probe.py"
python3 - "$d" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/"zeros3.go"):str(d/"zeros3.go"),str(root/"zeros3_astra_lab_test.go"):str(d/"lab.go")})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
