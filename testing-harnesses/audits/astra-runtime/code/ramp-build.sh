#!/bin/bash
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/abandon.XXXXXX")
python3 "$D/code/abandon.py" "$D/code/packed.go.txt" "$d/lab.go"
gofmt -w "$d/lab.go"
diff -u <(tail -2 "$D/raw/bb-source.txt") <(git hash-object "$d/lab.go" "$D/code/abandon.py")
files=()
if [[ $1 == AP ]];then
 git hash-object zeros3.go "$d/lab.go" "$D/code/abandon.py"
else
 files=(zeros3.go zeros3_astra_ramp_test.go)
 diff -u <(head -2 "$D/raw/bb-source.txt") <(git hash-object "$1/zeros3.go" "$1/zeros3_astra_ramp_test.go")
 cat "$D/raw/bb-source.txt"
fi
python3 - "$d/lab.go" "$1" "${files[@]}" > "$2.json" <<'PY'
import sys,json,pathlib
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2]).resolve()/n) for n in sys.argv[3:]}
src[str(root/'zeros3_astra_lab_test.go')]=sys.argv[1]
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
