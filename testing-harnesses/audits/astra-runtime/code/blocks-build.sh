#!/bin/bash
# Balanced decoder policies on one BPI fixture, using the stamped BP overlay.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 0c1d2af883ba5c88889ae318c8a3813b208d2cfb ]]
src=$(realpath "$1")
diff -u "$D/raw/bp-source.txt" <(git hash-object "$src"/zeros3{,_astra_rolling_test}.go)
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/wave.XXXXXX")
python3 "$D/code/competition.py" "$d" "$src" "$D/code/packed.go.txt"
python3 "$D/code/wave.py" "$d"
python3 "$D/code/rolling.py" "$d"
gofmt -w "$d/"{zeros3,lab}.go
diff -u "$D/raw/bpi-source.txt" <(git hash-object "$d/"{zeros3,lab}.go "$D/code/"{competition,wave,rolling}.py)
python3 "$D/code/blocks.py" "$d"
gofmt -w "$d"/{zeros3,lab}.go
diff -u "$D/raw/bpt-source.txt" <(git hash-object "$d"/{zeros3,lab}.go "$D/code/"{competition,wave,rolling,blocks}.py)
cat "$D/raw/bpt-source.txt"
cp "$d/lab.go" "$d/zeros3_astra_lab_test.go"
test=lab
python3 - "$d" "$test" > "$2.json" <<'PY'
import sys,json,pathlib
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/n):str(d/n) for n in ['zeros3.go','zeros3_astra_'+sys.argv[2]+'_test.go']})))
PY
go test -vet=off "${flags[@]}" -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
