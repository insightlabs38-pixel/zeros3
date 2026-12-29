#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object "$2/zeros3.go") == 9b595b2e00d8889a5553e0de341c549adfeee6f0 ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
[[ $(git hash-object "$3/zeros3.go") == 777919a145c58501427648c2d626ac3d94234538 ]]
d=$(mktemp -d "${TMPDIR:?}/census.XXXXXX")
python3 "$D/code/pledge-turns.py" "$d" "$2/zeros3.go" "$D/code/pace.go.txt" "$3/zeros3.go"
gofmt -w "$d"/{zeros3,zeros3_astra_lab_test}.go
git hash-object "$d"/{zeros3,zeros3_astra_lab_test}.go "$D"/code/pledge-turns.py > "$d/source"
diff -u "$D/raw/dji-source.txt" "$d/source"
cat "$d/source"
python3 - "$d" > "$d/overlay" <<'PY'
import json,sys,pathlib
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/p.name):str(p) for p in d.glob('*.go')})))
PY
go test -vet=off -c -overlay "$d/overlay" -o "$1" .
"$1" -test.list '^TestAstraLab$'
