#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object "$2/zeros3.go") == cdd3f4bba0587cf5fc1eebb8a2378f2c08c09b0e ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(mktemp -d "${TMPDIR:?}/loan.XXXXXX")
python3 "$D/code/frontview-turns.py" "$d" "$2/zeros3.go" "$D/code/pace.go.txt"
gofmt -w "$d"/{zeros3,zeros3_astra_lab_test}.go
git hash-object "$d"/{zeros3,zeros3_astra_lab_test}.go "$D"/code/frontview-turns.py > "$d/source"
diff -u "$D/raw/ewi-source.txt" "$d/source"
cat "$d/source"
python3 - "$d" > "$d/overlay" <<'PY'
import json,sys,pathlib
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/p.name):str(p) for p in d.glob('*.go')})))
PY
go test -vet=off -c -overlay "$d/overlay" -o "$1" .
"$1" -test.list '^TestAstraLab$'
