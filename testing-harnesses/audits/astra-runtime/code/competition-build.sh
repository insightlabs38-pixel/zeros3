#!/bin/bash
# Run from AP. One lab driver on the BC source, alternate startup policies.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
[[ $(git hash-object "$1/zeros3.go") == 7619c2ffb74840d88429f08ce18a4945aaae70e0 ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/competition.XXXXXX")
python3 "$D/code/competition.py" "$d" "$1" "$D/code/packed.go.txt"
gofmt -w "$d"/{zeros3,lab}.go
git hash-object "$d"/{zeros3,lab}.go "$D/code/competition.py"
python3 - "$d" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/"zeros3.go"):str(d/"zeros3.go"),str(root/"zeros3_astra_lab_test.go"):str(d/"lab.go")})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
