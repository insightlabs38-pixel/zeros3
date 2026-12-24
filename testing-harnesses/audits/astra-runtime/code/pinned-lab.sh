#!/bin/bash
# Compile a previous candidate with today's benchmark, from the same pin.
# Use when only zeros3.go and the Astra tests differ.
set -euo pipefail
ref=$(git rev-parse --verify "$1^{commit}")
case ${3:-serve} in
 serve) sel='^TestAstraLab$';;
 upload) sel='^TestAstraUpload$';;
 access) sel='^(TestAstraAccess|TestAstraShape)$';;
 *) exit 2 ;;
esac
lab=$(realpath "$(dirname "$0")/${3:-serve}.go.txt")
out=$(realpath "$2")
scratch=$(mktemp -d "${TMPDIR:?}/baseline.XXXXXX")
git diff --exit-code "$ref" -- '*.go' ':!testing-harnesses' ':!zeros3.go' ':!zeros3_astra*_test.go'
for f in zeros3.go zeros3_astra*_test.go; do
 if git cat-file -e "$ref:$f" 2>/dev/null; then
  git show "$ref:$f" > "$scratch/$f"
 fi
done
python3 - "$scratch" "$lab" > "$out.json" <<'PY'
import json, pathlib,sys
d=pathlib.Path(sys.argv[1])
base=pathlib.Path.cwd()
files={**{str(base/f.name):"" for f in base.glob("zeros3_astra*_test.go")}, **{str(base/f.name):str(f) for f in d.glob("*.go")}}
files[str(base/"zeros3_astra_lab_test.go")]=sys.argv[2]
print(json.dumps(dict(Replace=files)))
PY
git hash-object "$scratch/zeros3.go" "$lab"
go test -vet=off -overlay "$out.json" -c -o "$out" .
"$out" -test.list "$sel"
