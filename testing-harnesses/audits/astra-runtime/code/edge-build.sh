#!/bin/bash
# Recreate the M + edges engine for access.sh, without N's admission change.
# Pass an output filename to compile. No output argument checks source only.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
s=$(mktemp -d "${TMPDIR:?}/edges.XXXXXX")
ref=334fe00c06c343b6cec6a056e3719b3a31d249af
export GIT_INDEX_FILE=$s/index
git read-tree "$ref"
gzip -dc "$D/patches/0015-edges.patch.gz" > "$s/full"
grep -Fx 'From: insightlabs38-pixel <insightlabs38@gmail.com>' "$s/full"
awk '/^@@ / {omit=($2=="-153,14")} !omit {print}' "$s/full" > "$s/diff"
git apply --cached "$s/diff"
git ls-files -z -- 'zeros3.go' 'zeros3_astra*_test.go' | git checkout-index --prefix="$s/" -z --stdin
unset GIT_INDEX_FILE
python3 testing-harnesses/z4/c1/srcmap.py "$s/zeros3.go"
lab=$(realpath "$D/code/access.go.txt")
git hash-object "$s/zeros3.go" "$lab" "$s/zeros3_astra_edge_test.go" > "$s/hashes"
diff -u <(head -3 "$D/raw/pa-build.txt") "$s/hashes"
cat "$s/hashes"
[[ $# == 1 ]] || exit 0
git diff --exit-code "$ref" -- '*.go' ':!testing-harnesses' ':!zeros3.go' ':!zeros3_astra*_test.go'
python3 - "$s" "$lab" > "$1.json" <<'PY'
import json,pathlib,sys
d=pathlib.Path(sys.argv[1])
base=pathlib.Path.cwd()
files={str(f):"" for f in base.glob("zeros3_astra*_test.go")}
files.update({str(base/f.name):str(f) for f in d.glob("*.go")})
files[str(base/"zeros3_astra_lab_test.go")]=sys.argv[2]
print(json.dumps(dict(Replace=files)))
PY
go test -vet=off -overlay "$1.json" -c -o "$1" .
"$1" -test.list '^TestAstraAccess$'
