#!/bin/bash
set -eu
d=$(realpath "$(dirname "$0")")
out=$(realpath "$1")
printf '{"Replace":{"%s/zeros3_astra_lab_test.go":"%s/serve.go.txt"}}\n' "$PWD" "$d" > "$out.json"
go test -vet=off -overlay "$out.json" -c -o "$out" .
"$out" -test.list '^TestAstraLab$'
