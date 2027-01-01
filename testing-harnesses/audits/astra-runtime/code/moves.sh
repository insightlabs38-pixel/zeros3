#!/bin/bash
# Run from the verified CF engine. Never mix with the signed timings.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == de200412d1c13afaee9ac6c7a92abec80ab1ef68 ]]
d=$(mktemp -d "${TMPDIR:?}/moves.XXXXXX")
python3 "$D/code/moves.py" "$@" > "$d/main.go"
gofmt -w "$d/main.go"
git hash-object zeros3.go "$d/main.go" "$D/code/moves.py" "$D/code/staticfit.go.txt" "$@"
go build -o "$d/test" "$d/main.go"
g=$(go env GOROOT)
"$d/test" "$g/bin/go" "$g/pkg/tool/linux_amd64/compile" "$g/pkg/tool/linux_amd64/vet" /usr/lib/x86_64-linux-gnu/libicudata.so.76.1
