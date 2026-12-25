#!/bin/bash
# AP to a standalone comparator. The encoder is native, boundaries
# are fixed for replay. No pack reads are being timed here.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 1f338bb824df6e33fd6cfe0395bcc6b5118308b6 ]]
d=$(mktemp -d "${TMPDIR:?}/columns.XXXXXX")
python3 "$D/code/columns.py" zeros3.go "$D/code/columns.go.txt" > "$d/main.go"
gofmt -w "$d/main.go"
git hash-object zeros3.go "$d/main.go" "$D/code/columns.py" "$D/code/columns.go.txt"
go build -o "$d/test" "$d/main.go"
g=$(go env GOROOT)
"$d/test" "$g/bin/go" "$g/pkg/tool/linux_amd64/compile" "$g/pkg/tool/linux_amd64/vet"
