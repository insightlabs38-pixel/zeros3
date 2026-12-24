#!/bin/bash
# Identical or non-overlapping per-client ranges. Use on X with AE
# exported via verify-trial.sh AE scratch.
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
cp "$1/zeros3.go" "$root/zeros3.go"
src="$root/zeros3.go"
case $(git hash-object "$src") in
 01be1ec879cfad2cbe9329d0d890301d85d01a5c|c49ae8d46615bd7eb40386b6dd685e7ec619fcf9) ;;
 *) exit 2;;
esac
git hash-object "$src" "$root/striped.txt"
printf '{"Replace":{"%s/zeros3.go":"%s","%s/zeros3_astra_lab_test.go":"%s/striped.txt"}}\n' "$PWD" "$src" "$PWD" "$root" > "$2.json"
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
