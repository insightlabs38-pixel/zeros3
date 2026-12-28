#!/bin/bash
# From native CF, overlay the verified CI trial with diagnostic-only counters.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == de200412d1c13afaee9ac6c7a92abec80ab1ef68 ]]
d=$(mktemp -d "${TMPDIR:?}/prefix-turns.XXXXXX")
src=$(realpath "$1")
diff -u "$D/raw/ci-source.txt" <(cd "$src";git hash-object zeros3.go zeros3_astra_repeat_test.go)
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
diff -u <(tail -3 "$D/raw/cf-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
python3 "$D/code/prefix-turns.py" "$d" "$src"
gofmt -w "$d/"*.go
if [[ ${3:-} == matched ]];then
 diff -u "$D/raw/cj-source.txt" <(git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/prefix-turns.py")
 python3 "$D/code/matched.py" "$d/lab.go"
 gofmt -w "$d/lab.go"
 if [[ -n ${4:-} ]];then
  diff -u "$D/raw/co-source.txt" <( git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/prefix-turns.py" "$D/code/matched.py")
  src=$(realpath "$4")
  diff -u "$D/raw/cp-source.txt" <(cd "$src";git hash-object zeros3.go zeros3_astra_repeat_test.go)
  python3 "$D/code/chain-turns.py" "$d" "$src"
  gofmt -w "$d/"*.go
   git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/prefix-turns.py" "$D/code/matched.py" "$D/code/chain-turns.py"
 else
   git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/prefix-turns.py" "$D/code/matched.py"
 fi
else
 git hash-object "$d/zeros3.go" "$d/lab.go" "$D/code/prefix-turns.py"
fi
python3 - "$d" "$src" > "$2.json" <<'PY'
from pathlib import Path
import json,sys
d,src=map(Path,sys.argv[1:])
files={'zeros3.go':d/'zeros3.go','zeros3_astra_repeat_test.go':src/'zeros3_astra_repeat_test.go','zeros3_astra_lab_test.go':d/'lab.go'}
print(json.dumps(dict(Replace={str(Path.cwd()/k):str(v) for k,v in files.items()})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
