#!/bin/bash
# AT vs BE or BF on the same compacted signed client. AT omits the overlay.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 24553cab42476242205de8c977e28e9424999ad0 ]]
lab=$PWD/$D/code/packed.go.txt
[[ $(git hash-object "$lab") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
tmp=$(mktemp -d "${TMPDIR:?}/peer.XXXXXX")
gen=$D/code/cohort.py
python3 "$gen" "$lab" "$tmp/lab.go"
lab=$tmp/lab.go
gofmt -w "$lab"
diff -u <(tail -2 "$D/raw/be-source.txt") <(git hash-object "$lab" "$gen")
files=()
if [[ "$1" == AT ]];then
 d=$PWD
 git hash-object zeros3.go "$lab" "$gen"
else
 d=$(realpath "$1")
 case "$(git hash-object "$d/zeros3.go")" in
  88d3cea5e618e4499644ca26acb94ec15270720b) name=peers;stamp=be;;
  ff1552f5e79d9aab6fc44761bfb0be1b8236bf5b) name=cohort;stamp=bf;;
  *) exit 2;;
 esac
 files=(zeros3.go "zeros3_astra_${name}_test.go")
 diff -u "$D/raw/$stamp-source.txt" <(git hash-object "$d/zeros3.go" "$d/${files[1]}" "$lab" "$gen")
 cat "$D/raw/$stamp-source.txt"
fi
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
