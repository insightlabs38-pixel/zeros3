#!/bin/bash
# On CF. DO modes with shared fixture and offer accounting.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
base=de200412d1c13afaee9ac6c7a92abec80ab1ef68
[[ $(git hash-object zeros3.go) == "$base" ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/bounded.XXXXXX")
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
src=$(realpath "$1")
files=(zeros3.go zeros3_astra_demand_test.go)
stamp=do
diff -u "$D/raw/$stamp-source.txt" <(cd "$src";git hash-object "${files[@]}")
# Only reflection names differ from the BR control. Retain both generated hashes.
diff -u <(tail -3 "$D/raw/bvc-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
sed -i -e 's/"OutputReaders"/"DemandRuns"/g' -e 's/"OutputCapacity"/"DemandLogical"/g' -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"DemandMiss"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
diff -u <(tail -3 "$D/raw/dl-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
python3 "$D/code/spans-cold.py" "$d" "$src"
gofmt -w "$d/"*.go
diff -u "$D/raw/doi-source.txt" <(git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/spans-cold.py")
python3 "$D/code/pack-advice.py" "$d"
gofmt -w "$d/"*.go
git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/pack-advice.py"
diff -u "$D/raw/advice-source.txt" <(git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/pack-advice.py")
python3 - "$d" "$src" > "$2.json" <<'PY'
from pathlib import Path
import json,sys
d,src=map(Path,sys.argv[1:])
files={'zeros3.go':d/'zeros3.go','zeros3_astra_lab_test.go':d/'lab.go'}
print(json.dumps(dict(Replace={str(Path.cwd()/k):str(v) for k,v in files.items()})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
