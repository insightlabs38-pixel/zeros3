#!/bin/bash
# Build the exact trial or the independently stamped diagnostics on BJ.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 0c1d2af883ba5c88889ae318c8a3813b208d2cfb ]]
src=$(realpath "$1")
diff -u "$D/raw/bl-source.txt" <(git hash-object "$src"/zeros3{,_astra_borrow_test}.go)
flags=()
case ${3:-} in
 lab)
  [[ $(git hash-object "$D/code/pace.go.txt") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
  d=$(mktemp -d "${TMPDIR:?}/borrow.XXXXXX")
  python3 "$D/code/borrow.py" "$d" "$src" "$D/code/pace.go.txt"
  gofmt -w "$d/"{zeros3,lab}.go
  diff -u "$D/raw/bli-source.txt" <(git hash-object "$d/"{zeros3,lab}.go "$D/code/"borrow.py)
  cat "$D/raw/bli-source.txt"
  cp "$d/lab.go" "$d/zeros3_astra_lab_test.go"
  test=lab;;
 ''|-race)
  if [[ ${3:-} == -race ]];then flags+=(-race);fi
  cat "$D/raw/bl-source.txt"
  d=$src
  test=borrow;;
 *) exit 2;;
esac
python3 - "$d" "$test" > "$2.json" <<'PY'
import sys,json,pathlib
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/n):str(d/n) for n in ['zeros3.go','zeros3_astra_'+sys.argv[2]+'_test.go']})))
PY
go test -vet=off "${flags[@]}" -overlay "$2.json" -c -o "$2" .
if [[ $test == lab ]];then "$2" -test.list '^TestAstraLab$';else "$2" -test.list '^TestAstraBorrowedPieces$';fi
