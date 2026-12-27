#!/bin/bash
# Run on BR with CA overlay. Only the common probe and dispatch code change.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 619b95bfc2d4d4eaf3f2f71701354ce3077ae390 ]]
diff -u "$D/raw/ca-source.txt" <(git hash-object "$1"/zeros3{,_astra_fanout_test,_astra_rolling_test}.go)
d=$(mktemp -d "${TMPDIR:?}/dispatch.XXXXXX")
cp "$1/zeros3.go" "$d"
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
diff -u <(tail -3 "$D/raw/bvc-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
python3 "$D/code/dispatch.py" "$d"
gofmt -w "$d/"{zeros3,lab}.go
git hash-object "$d/"{zeros3,lab}.go "$D/code/dispatch.py"
python3 - "$d" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/a):str(src/b) for a,b in [('zeros3.go','zeros3.go'),('zeros3_astra_lab_test.go','lab.go')]})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
