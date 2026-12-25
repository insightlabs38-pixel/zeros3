#!/bin/bash
# Response admission on AP, under the same workload as fair-build.sh X.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
lab=$PWD/$D/code/pace.go.txt
[[ $(git hash-object "$lab") == db9800baa0039a4a90c4c353b6255c42e1362849 ]]
pulse=$(realpath "$D/code/pulse.go.txt")
[[ $(git hash-object "$pulse") == 7445288b88539700428f0a8216b3048f76aff86d ]]
d=$(realpath "$1")
[[ $(git hash-object "$d/zeros3.go") == f2791fbe72295705451222908d439a51f8e61b31 ]]
files=(zeros3.go zeros3_astra_service_test.go)
git hash-object "$d/zeros3.go" "$d/zeros3_astra_service_test.go" "$lab" "$pulse"
python3 - "$lab" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[2])/n) for n in sys.argv[3:]}
src[str(root/"zeros3_astra_lab_test.go")]=sys.argv[1]
src[str(root/"zeros3_astra_pulse_test.go")]=str(pathlib.Path(sys.argv[1]).resolve().with_name("pulse.go.txt"))
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off ${3:-} -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
