#!/bin/bash
# On BR for CD and CE, on CD for CF. Engine sources and matching tests with common HTTP probe.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
base=619b95bfc2d4d4eaf3f2f71701354ce3077ae390
if [[ ${4:-CD} == CF ]];then base=f8138a5577bbcb985e9f02d3e21f7dec7901a80a;fi
[[ $(git hash-object zeros3.go) == "$base" ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/bounded.XXXXXX")
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
flags=()
src=$(realpath "$1")
files=(zeros3.go zeros3_astra_pages_test.go)
stamp=cd
case ${4:-CD} in CD) ;; CE) stamp=ce;; CF) stamp=cf;; *) exit 2;; esac
diff -u "$D/raw/$stamp-source.txt" <(cd "$src";git hash-object "${files[@]}")
# Only reflection names differ from the BR control. Retain both generated hashes.
diff -u <(tail -3 "$D/raw/bvc-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
case ${3:-} in '') ;; -race) flags+=(-race);; *) exit 2;; esac
(cd "$src";git hash-object "${files[@]}")
git hash-object "$d/lab.go" "$D/code/bounded.py"
python3 - "$src" "$d" "${files[@]}" > "$2.json" <<'PY'
import json,pathlib,sys
root=pathlib.Path.cwd()
src={str(root/n):str(pathlib.Path(sys.argv[1])/n) for n in sys.argv[3:] if root!=pathlib.Path(sys.argv[1])}
src[str(root/"zeros3_astra_lab_test.go")]=str(pathlib.Path(sys.argv[2])/'lab.go')
print(json.dumps(dict(Replace=src)))
PY
go test -vet=off "${flags[@]}" -overlay "$2.json" -c -o "$2" .
"$2" -test.list '^TestAstraLab$'
