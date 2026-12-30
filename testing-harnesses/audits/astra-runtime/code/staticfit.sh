#!/bin/bash
# Offline differential and service cost. No pack selection or disk claim.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == de200412d1c13afaee9ac6c7a92abec80ab1ef68 ]]
d=$(mktemp -d "${TMPDIR:?}/batch.XXXXXX")
bash "$D/code/verify-trial.sh" DV "$d/trial"
python3 "$D/code/staticfit.py" zeros3.go "$d/trial/zeros3.go" "$D/code/staticfit.go.txt" > "$d/main.go"
gofmt -w "$d/main.go"
git hash-object zeros3.go "$d/main.go" "$D/code/staticfit.py" "$D/code/staticfit.go.txt"
go build -o "$d/test" "$d/main.go"
g=$(go env GOROOT)
"$d/test" "$g/bin/go" "$g/pkg/tool/linux_amd64/compile" "$g/pkg/tool/linux_amd64/vet" /usr/lib/x86_64-linux-gnu/libicudata.so.76.1
