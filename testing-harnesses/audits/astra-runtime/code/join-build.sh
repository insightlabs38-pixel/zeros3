#!/bin/bash
# In private AP root. Include both targeted contract fixtures for
# lifecycle checks in combined mode only.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
diff -u <(head -3 "$D/raw/au-source.txt") <(git hash-object "$1"/zeros3{,_astra_fan_test}.go "$D/code/packed.go.txt")
diff -u <(head -3 "$D/raw/ba-source.txt") <(git hash-object "$2"/zeros3{,_astra_live_test}.go "$D/code/packed.go.txt")
dir=$(mktemp -d "${TMPDIR:?}/join.XXXXXX")
python3 "$D/code/join.py" "$1" "$2" "$D/code/packed.go.txt" "$dir"
gofmt -w "$dir"/{zeros3,lab,fan_test}.go
git hash-object "$dir"/{zeros3,lab,fan_test}.go "$D/code/join.py"
python3 - "$dir" "$1" "$2" > "$3.json" <<'PY'
import sys,json,pathlib
root=pathlib.Path.cwd()
d,f,l=[pathlib.Path(x).resolve() for x in sys.argv[1:]]
src={str(root/'zeros3.go'):str(d/'zeros3.go'),str(root/'zeros3_astra_lab_test.go'):str(d/'lab.go')}
for name,parent in [('fan',f),('live',l)]:
    test='zeros3_astra_'+name+'_test.go'
    src[str(root/test)]=str(d/"fan_test.go" if name=="fan" else parent/test)
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off -overlay "$3.json" -c -o "$3" .
"$3" -test.list '^TestAstraLab$'
