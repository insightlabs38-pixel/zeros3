#!/bin/bash
# From native CD, overlay the verified CF trial with diagnostic-only counters.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == f8138a5577bbcb985e9f02d3e21f7dec7901a80a ]]
d=$(mktemp -d "${TMPDIR:?}/cfi.XXXXXX")
src=$(realpath "$1")
diff -u "$D/raw/cf-source.txt" <(cd "$src";git hash-object zeros3.go zeros3_astra_pages_test.go)
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
diff -u <(tail -3 "$D/raw/cf-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
python3 "$D/code/subrun-controls.py" "$d" "$src"
gofmt -w "$d/"*.go
git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/subrun-controls.py"
python3 - "$d" "$src" > "$2.json" <<'PY'
from pathlib import Path
import json,sys
d,src=map(Path,sys.argv[1:])
files={'zeros3.go':d/'zeros3.go','zeros3_astra_pages_test.go':src/'zeros3_astra_pages_test.go','zeros3_astra_lab_test.go':d/'lab.go'}
print(json.dumps(dict(Replace={str(Path.cwd()/k):str(v) for k,v in files.items()})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
