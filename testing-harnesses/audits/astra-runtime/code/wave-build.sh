#!/bin/bash
# Build the exact trial or the independently stamped diagnostics on AT.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 24553cab42476242205de8c977e28e9424999ad0 ]]
src=$(realpath "$1")
diff -u "$D/raw/bh-source.txt" <(git hash-object "$src"/zeros3{,_astra_wave_test}.go)
flags=()
case ${3:-} in
 lab)
  [[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
  d=$(mktemp -d "${TMPDIR:?}/wave.XXXXXX")
  python3 "$D/code/competition.py" "$d" "$src" "$D/code/packed.go.txt"
  python3 "$D/code/wave.py" "$d"
  gofmt -w "$d/"{zeros3,lab}.go
  diff -u "$D/raw/bhi-source.txt" <(git hash-object "$d/"{zeros3,lab}.go "$D/code/"{competition,wave}.py)
  cat "$D/raw/bhi-source.txt"
  cp "$d/lab.go" "$d/zeros3_astra_lab_test.go"
  test=lab;;
 ''|-race)
  if [[ ${3:-} == -race ]];then flags+=(-race);fi
  cat "$D/raw/bh-source.txt"
  d=$src
  test=wave;;
 *) exit 2;;
esac
python3 - "$d" "$test" > "$2.json" <<'PY'
import sys,json,pathlib
root=pathlib.Path.cwd()
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(root/n):str(d/n) for n in ['zeros3.go','zeros3_astra_'+sys.argv[2]+'_test.go']})))
PY
go test -vet=off "${flags[@]}" -overlay "$2.json" -c -o "$2" .
if [[ $test == lab ]];then "$2" -test.list '^TestAstraLab$';else "$2" -test.list '^TestAstraPreparedCredits$';fi
