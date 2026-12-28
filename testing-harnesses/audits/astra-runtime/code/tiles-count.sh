#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object "$2/zeros3.go") == 18b02f3ee33e35debaf008068de72c035b01aa83 ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(mktemp -d "${TMPDIR:?}/census.XXXXXX")
python3 "$D/code/shapeq.py" "$d" "$2/zeros3.go" "$D/code/pace.go.txt"
python3 "$D/code/tiles-count.py" "$d"
gofmt -w "$d"/{zeros3,zeros3_astra_lab_test}.go
git hash-object "$d"/{zeros3,zeros3_astra_lab_test}.go "$D"/code/{shapeq,tiles-count}.py > "$d/source"
diff -u "$D/raw/bwi-source.txt" "$d/source"
if [[ ${3:-} == joined ]];then
 python3 "$D/code/tiles-drain.py" "$d"
 gofmt -w "$d/zeros3_astra_lab_test.go"
 git hash-object "$d"/{zeros3,zeros3_astra_lab_test}.go "$D"/code/{shapeq,tiles-count,tiles-drain}.py > "$d/source"
 diff -u "$D/raw/bwj-source.txt" "$d/source"
fi
cat "$d/source"
python3 - "$d" > "$d/overlay" <<'PY'
import json,sys,pathlib
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/p.name):str(p) for p in d.glob('*.go')})))
PY
go test -vet=off -c -overlay "$d/overlay" -o "$1" .
"$1" -test.list '^TestAstraLab$'
