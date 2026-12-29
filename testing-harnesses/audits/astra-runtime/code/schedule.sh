#!/bin/bash
# Standalone comparison, no serving workload or qualification.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == de200412d1c13afaee9ac6c7a92abec80ab1ef68 ]]
d=$(mktemp -d "${TMPDIR:?}/schedule.XXXXXX")
python3 "$D/code/schedule.py" > "$d/main.go"
gofmt -w "$d/main.go"
git hash-object zeros3.go "$d/main.go" "$D/code"/{columns,schedule}.{py,go.txt}
go build -o "$d/test" "$d/main.go"
g=$(go env GOROOT)
python3 "$D/code/noise.py" "$d/test" "$g/bin/go" "$g/pkg/tool/linux_amd64/compile" "$g/pkg/tool/linux_amd64/vet"
