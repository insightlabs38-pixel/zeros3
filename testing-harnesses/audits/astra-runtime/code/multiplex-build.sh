#!/bin/bash
# On CF. CI overlay with the CF HTTP probe.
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
files=(zeros3.go zeros3_astra_repeat_test.go)
case ${4:-ci} in
 ci) stamp=ci ;;
 ea) stamp=ea; files=(zeros3.go zeros3_astra_regional_test.go) ;;
 ed) stamp=ed; files=(zeros3.go zeros3_astra_islands_test.go) ;;
 ek) stamp=ek; files=(zeros3.go zeros3_astra_islands_test.go) ;;
 ey) stamp=ey; files=(zeros3.go zeros3_astra_islands_test.go) ;;
 dx) stamp=dx; files=(zeros3.go zeros3_astra_bands_test.go) ;;
 ec) stamp=ec; files=(zeros3.go zeros3_astra_crossing_test.go) ;;
 eg) stamp=eg; files=(zeros3.go zeros3_astra_detached_test.go) ;;
 ei) stamp=ei; files=(zeros3.go zeros3_astra_moves_test.go) ;;
 egh) stamp=egh; files=(zeros3.go zeros3_astra_detached_test.go zeros3_astra_repeat_test.go) ;;
 ef) stamp=ef; files=(zeros3.go zeros3_astra_earned_test.go) ;;
 ep) stamp=ep; files=(zeros3.go zeros3_astra_lead_test.go) ;;
 ex) stamp=ex; files=(zeros3.go zeros3_astra_lead_test.go) ;;
 eu) stamp=eu; files=(zeros3.go zeros3_astra_lead_test.go) ;;
 dz) stamp=dz; files=(zeros3.go zeros3_astra_partner_test.go) ;;
 cp) stamp=cp ;;
 cw) stamp=cw ;;
 dd) stamp=dd ;;
 dw) stamp=dw ;;
 *) exit 2;;
esac
diff -u "$D/raw/$stamp-source.txt" <(cd "$src";git hash-object "${files[@]}")
# Only reflection names differ from the BR control. Retain both generated hashes.
diff -u <(tail -3 "$D/raw/bvc-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
sed -i -e 's/"OutputGroups"/"SerialPeers"/g' -e 's/"OutputCharged"/"SerialCapacity"/g' -e 's/"OutputRefused"/"SerialRefused"/g' -e 's/"OutputBytes"/"SerialShared"/g' "$d/lab.go"
if [[ $stamp == cp || $stamp == cw || $stamp == egh || $stamp == dd || $stamp == dw ]];then
 # Expose copied SHA work through the existing optional lab counters.
 diff -u <(tail -3 "$D/raw/ci-build.txt"|head -2) <(git hash-object "$d/lab.go" "$D/code/bounded.py")
 sed -i '/g0, b0, d0 := counter/i\        joined0:=counter("PrefixJoined")
 /fmt.Printf("cohort=/a\        fmt.Printf("clonedB=%d\\n",counter("PrefixJoined")-joined0)
 ' "$d/lab.go"
 grep -q 'joined0:=' "$d/lab.go"
 grep -q 'clonedB=' "$d/lab.go"
 gofmt -w "$d/lab.go"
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
