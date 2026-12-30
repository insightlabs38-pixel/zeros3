#!/bin/bash
# On CF. DR, DS or DU overlay with the CF HTTP probe.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
base=de200412d1c13afaee9ac6c7a92abec80ab1ef68
[[ $(git hash-object zeros3.go) == "$base" ]]
[[ $(git hash-object "$D/code/packed.go.txt") == a78ce3c3cda410054af7d2a87019924c9fa5814a ]]
d=$(mktemp -d "${TMPDIR:?}/bounded.XXXXXX")
python3 "$D/code/bounded.py" "$d/lab.go" "$D/code/packed.go.txt"
gofmt -w "$d/lab.go"
flags=()
src=$(realpath "$1")
files=(zeros3.go zeros3_astra_pickup_test.go)
case ${4:-DR} in DR) stamp=dr;; DR2) stamp=dr2;; DS|DU) stamp=${4,,};files=(zeros3.go zeros3_astra_headroom_test.go);; *) exit 2;; esac
diff -u "$D/raw/$stamp-source.txt" <(cd "$src";git hash-object "${files[@]}")
# Only reflection names differ from the BR control. Retain both generated hashes.
diff -u <(tail -3 "$D/raw/bvc-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
if [[ $stamp == ds || $stamp == du ]];then
 sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
else
 sed -i -e 's/"OutputReaders"/"Pickups"/g' -e 's/"OutputCapacity"/"HandoffBytes"/g' -e 's/"OutputGroups"/"OfferedRecords"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"TakenRecords"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
fi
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
