#!/bin/bash
# Build both controls from CN using only the different production
# source. Pulse adds one test and one private child entry point.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 2115df97b77a29ea61768b88979a95d25ba3d329 ]]
lab=$(realpath "$D/code/pulse.go.txt")
source=$(realpath "$1")
git hash-object "$source" "$lab"
python3 - "$source" "$lab" > "$2.json" <<'PY'
from pathlib import Path
import json,sys
print(json.dumps(dict(Replace={str(Path.cwd()/n):v for n,v in
             zip(('zeros3.go','zeros3_astra_pulse_test.go'),sys.argv[1:]) if str(Path.cwd()/n)!=v})))
PY
go test -vet=off -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraPulse(Side)?$'
