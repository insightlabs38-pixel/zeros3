#!/bin/bash
# Compile the two-patch alternative with the immutable source and tests.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
dir=$(mktemp -d "${TMPDIR:?}/pieces.XXXXXX")
out=$(realpath "$1")
git diff --exit-code "$pin" -- '*.go' ':!testing-harnesses' ':!zeros3.go' ':!zeros3_astra*_test.go'
bash "$D/code/long-only.sh" pieces > "$dir/diff"
(
 export GIT_INDEX_FILE=$dir/index
 git read-tree "$pin"
 git apply --cached "$dir/diff"
 git checkout-index --prefix="$dir/" -- zeros3.go zeros3_astra_{run,direct}_test.go
)
cp "$D/code/serve.go.txt" "$dir/zeros3_astra_lab_test.go"
[[ $(git hash-object "$dir/zeros3.go") == c7de9927213162fd68d1c4a7a7f10ee7a73b1e52 ]]
[[ $(git hash-object "$dir/zeros3_astra_lab_test.go") == 3b0b3ceb376e51a8aec099b0335d905b8806dc71 ]]
git hash-object "$dir"/zeros3*.go
python3 - "$dir" > "$out.json" <<'PY'
import pathlib,json,sys
root=pathlib.Path.cwd()
files={str(x):'' for x in root.glob('zeros3_astra*_test.go')}
files.update({str(root/x.name):str(x) for x in pathlib.Path(sys.argv[1]).glob('*.go')})
print(json.dumps(dict(Replace=files)))
PY
go test -vet=off ${2:-} -overlay "$out.json" -c -o "$out" .
"$out" -test.list '^TestAstraLab$'
