#!/bin/bash
# AP + BU with selectors for production testing and a distinct scheduling lab.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
p=$(realpath "$1")
lab=$PWD/$D/code
diff -u "$D/raw/bu-source.txt" <(git hash-object "$p"/zeros3{,_astra_service_test}.go "$lab"/{pace,pulse}.go.txt)
args=()
case ${3:-} in
 lab)
  d=$(mktemp -d "${TMPDIR:?}/elastic.XXXXXX")
  python3 "$lab/elastic.py" "$d" "$p/zeros3.go" "$lab/pace.go.txt"
  gofmt -w "$d"/zeros3{,_astra_lab_test}.go
  git hash-object "$d"/zeros3{,_astra_lab_test}.go "$lab/elastic.py" > "$d/stamp"
  cat "$d/stamp"
  diff -u "$D/raw/bui-source.txt" "$d/stamp"
  files=("$d/zeros3.go" "$d/zeros3_astra_lab_test.go")
  test=TestAstraLab;;
 ''|-race)
  if [[ ${3:-} == -race ]];then args=(-race);fi
  cat "$D/raw/bu-source.txt"
  files=("$p/zeros3.go" "$lab/pace.go.txt" "$p/zeros3_astra_service_test.go" "$lab/pulse.go.txt")
  test=TestAstraGateReturn;;
 *) exit 2;;
esac
python3 - "${files[@]}" > "$2.json" <<'PY'
import json,sys,pathlib
files=['zeros3.go','zeros3_astra_lab_test.go','zeros3_astra_service_test.go','zeros3_astra_pulse_test.go']
assert len(sys.argv) in (3,5)
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/n):p for n,p in zip(files,sys.argv[1:])})))
PY
go test -vet=off "${args[@]}" -c -overlay "$2.json" -o "$2" .
"$2" -test.list "^$test$"
