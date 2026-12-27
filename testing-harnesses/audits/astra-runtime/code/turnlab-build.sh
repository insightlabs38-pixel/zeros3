#!/bin/bash
# Source is BR plus the AXG hunks on the same local server/reader
# boundaries. Omit its source map, regenerate on the lab copy.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
[[ $(git hash-object zeros3.go) == 0c1d2af883ba5c88889ae318c8a3813b208d2cfb ]]
diff -u "$D/raw/br-source.txt" <(git hash-object "$1"/zeros3{,_astra_splice_test}.go "$D/code/pace.go.txt")
d=$(mktemp -d "${TMPDIR:?}/turnlab.XXXXXX")
cp "$1"/zeros3{,_astra_splice_test}.go "$d/"
gzip -dc "$D/patches/alternatives/AXG-demand.patch.gz" > "$d/axg"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$d/axg" >&2
awk '/^@@ /{omit=($2=="-109,58")} !omit {print}' "$d/axg" > "$d/body"
(cd "$d";git apply --check body;git apply body)
test "$(git hash-object "$d/zeros3_astra_service_test.go")" == "$(sed -n 2p "$D/raw/axg-source.txt")"
python3 "$D/code/turnlab.py" "$d" "$D/code/pace.go.txt"
gofmt -w "$d"/{zeros3,zeros3_astra_lab_test}.go
python3 testing-harnesses/z4/c1/srcmap.py "$d/zeros3.go"
git hash-object "$d"/zeros3{,_astra_service_test,_astra_splice_test,_astra_lab_test}.go "$D/code/turnlab.py" > "$d/source"
cat "$d/source"
diff -u "$D/raw/bt-source.txt" "$d/source"
python3 - "$d" > "$d/overlay" <<'PY'
import json,sys,pathlib
d=pathlib.Path(sys.argv[1])
print(json.dumps(dict(Replace={str(pathlib.Path.cwd()/p.name):str(p) for p in d.glob('*.go')})))
PY
go test -vet=off -c -overlay "$d/overlay" -o "$2" .
"$2" -test.list '^TestAstraLab$'
