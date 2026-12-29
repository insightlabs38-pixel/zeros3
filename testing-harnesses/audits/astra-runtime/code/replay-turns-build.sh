#!/bin/bash
# Build one traced CF/CP/CW diagnostic. Both non-bypass modes use
# identical checkpointed readers, only CW can retain digest work between cohorts.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == de200412d1c13afaee9ac6c7a92abec80ab1ef68 ]]
src=$(realpath "$1")
diff -u "$D/raw/cw-source.txt" <(cd "$src";git hash-object zeros3.go zeros3_astra_repeat_test.go)
d=$(mktemp -d "${TMPDIR:?}/replay.XXXXXX")
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
diff -u <(tail -3 "$D/raw/cf-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
python3 "$D/code/matched.py" "$d/lab.go"
python3 "$D/code/replay-turns.py" "$d" "$src"
gofmt -w "$d/"*.go
git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/matched.py" "$D/code/replay-turns.py" > "$d/stamp"
cat "$d/stamp"
diff -u "$D/raw/cwi-source.txt" "$d/stamp"
python3 - "$d" "$src" > "$2.json" <<'PY'
from pathlib import Path
import json,sys
d,src=map(Path,sys.argv[1:])
files={'zeros3.go':d/'zeros3.go','zeros3_astra_repeat_test.go':src/'zeros3_astra_repeat_test.go','zeros3_astra_lab_test.go':d/'lab.go'}
print(json.dumps(dict(Replace={str(Path.cwd()/k):str(v) for k,v in files.items()})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
