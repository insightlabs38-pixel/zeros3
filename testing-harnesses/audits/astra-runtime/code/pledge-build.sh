#!/bin/bash
# Verified literal block pledges on BJ. Compare to the DG pace executable.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 0c1d2af883ba5c88889ae318c8a3813b208d2cfb ]]
lab=$PWD/$D/code/pace.go.txt
[[ $(git hash-object "$lab") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
d=$(realpath "$1")
[[ $(git hash-object "$d/zeros3.go") == 9b595b2e00d8889a5553e0de341c549adfeee6f0 ]]
files=(zeros3.go zeros3_astra_pledge_test.go)
diff -u "$D/raw/dj-source.txt" <(git hash-object "$d/zeros3.go" "$d/zeros3_astra_pledge_test.go" "$lab")
git hash-object "$d/zeros3.go" "$d/zeros3_astra_pledge_test.go" "$lab"
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
