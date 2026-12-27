#!/bin/bash
# AP overlay. Use the AXH terminal regression against AXG first.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
testdir=$(realpath "$1")
src=$testdir/zeros3.go
names=("$testdir/zeros3_astra_service_test.go" "$PWD/$D/code/pace.go.txt" "$PWD/$D/code/pulse.go.txt")
diff -u "$D/raw/axh-source.txt" <(git hash-object "$src" "${names[@]}")
flags=()
case ${3:-} in
 -race) flags=(-race);;
 '') ;;
 red) src=$(realpath "$4/zeros3.go")
   [[ $(git hash-object "$src") == $(head -1 "$D/raw/axg-source.txt") ]];;
 *) exit 2;;
esac
git hash-object "$src" "${names[@]}"
python3 - "$src" "${names[@]}" > "$2.json" <<'PY'
import json,sys,pathlib
files=['zeros3.go','zeros3_astra_service_test.go','zeros3_astra_lab_test.go','zeros3_astra_pulse_test.go']
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/n):p for n,p in zip(files,sys.argv[1:],strict=True)})))
PY
go test -vet=off "${flags[@]}" -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraTerminalRead$'
