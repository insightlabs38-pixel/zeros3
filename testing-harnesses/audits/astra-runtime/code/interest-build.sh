#!/bin/bash
# Identical or non-overlapping per-client ranges. Use on X with AH
# exported via verify-trial.sh AH scratch.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
root=$(mktemp -d "${TMPDIR:?}/stripes.XXXXXX")
[[ $(git hash-object zeros3.go) == 01be1ec879cfad2cbe9329d0d890301d85d01a5c ]]
[[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
python3 - "$D/code/pace.go.txt" "$root/striped.txt" <<'PY'
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='lo := (i*791969 + 313) % (len(body) - size + 1)'
assert s.count(a)==1
s=s.replace(a,'''lo:=313
                    if os.Getenv("APART")=="1" {
                        // Fixed disjoint ranges separated by at least one
                        // entire chunk on the fixture. Refuse any wrap.
                        lo+=j*(size+(512<<10))
                    }
                    if lo+size>len(body){t.Errorf("short fixture");return}
''')
Path(sys.argv[2]).write_text(s)
PY
lab=$root/striped.txt
[[ $(git hash-object "$lab") == 4dfaa885a3b4d3ad3c4e9132d163c2cee632f9d1 ]]
python3 "$D/code/demand.py" "$lab" "$root/demand.txt"
d=$(realpath "$1")
[[ $(git hash-object "$d/zeros3.go") == 23c03530bc927c296febbe87c1c00d3c08c80540 ]]
files=(zeros3.go zeros3_astra_interest_test.go)
git hash-object "$d/zeros3.go" "$d/zeros3_astra_interest_test.go" "$lab" "$root/demand.txt"
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
src[str(root/"zeros3_astra_demand_test.go")]=str(pathlib.Path(sys.argv[1]).with_name("demand.txt"))
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
