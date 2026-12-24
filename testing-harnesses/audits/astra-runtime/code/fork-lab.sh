#!/bin/bash
# Isolate a change to Q with identical fixture code and the original Q test set.
# Scratch directory has the changed engine and only one new source test.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
ref=a44cfbfad77c7741f902d969c16b5944b84092ab
lab=serve
case $2 in
 response) src=9a29953b3e6ccfd1c8a4b050091632aa217a1baa ;;
 serialbatch) src=e30d4697300ec2ca7649e32f945652b84e8642fe ;;
 pressure) src=0102ac06eeebb4ea5f68ae242cb86c9c77fadf55 ;;
 ingest) src=578298384f996c8b18f6bc4cd58a212fb11d43cd; lab=upload ;;
 *) exit 2;;
esac
t=zeros3_astra_${2}_test.go
dir=$(realpath "$1")
out=$(realpath "$3")
scratch=$(mktemp -d "${TMPDIR:?}/isolated.XXXXXX")
[[ $(git hash-object "$dir/zeros3.go") == "$src" ]]
case "$lab" in
 serve) [[ $(git hash-object "$D/code/serve.go.txt") == 3b0b3ceb376e51a8aec099b0335d905b8806dc71 ]];;
 upload) [[ $(git hash-object "$D/code/upload.go.txt") == 2df4829154eb58a6fb3be3cda51b8bf6d66b6aa7 ]];;
esac
git diff --exit-code "$ref" -- '*.go' ':!testing-harnesses' ':!zeros3.go' ':!zeros3_astra*_test.go'
while read -r f;do
 git show "$ref:$f" > "$scratch/$f"
done < <(git ls-tree --name-only "$ref" |grep '^zeros3_astra.*_test.go$')
cp "$dir/zeros3.go" "$dir/$t" "$scratch/"
cp "$D/code/$lab.go.txt" "$scratch/zeros3_astra_lab_test.go"
python3 - "$scratch" > "$out.json" <<'PY'
import json,pathlib,sys
d=pathlib.Path(sys.argv[1])
base=pathlib.Path.cwd()
f={str(x):"" for x in base.glob("zeros3_astra*_test.go")}
f.update({str(base/x.name):str(x) for x in d.glob('*.go')})
print(json.dumps(dict(Replace=f)))
PY
git hash-object "$scratch/zeros3.go" "$scratch/$t" "$scratch/zeros3_astra_lab_test.go"
go test -vet=off ${4:-} -overlay "$out.json" -c -o "$out" .
"$out" -test.list '^(TestAstraLab|TestAstraUpload)$'
