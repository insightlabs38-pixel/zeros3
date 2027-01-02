#!/bin/bash
# Build the ES patch on the immutable engine. Hide all later root
# test changes, including the changed P2 fixture. No new Git refs.
set -euo pipefail
D=testing-harnesses/audits/astra-runtime
base=f668c49236441474132e17cf0bc7d65d3a42db9d
d=$(mktemp -d "${TMPDIR:?}/duplex.XXXXXX")
src=$(realpath "$1")
out=$(realpath "$2")
lab="$D/code/upload.go.txt"
[[ $(git hash-object "$lab") == 2df4829154eb58a6fb3be3cda51b8bf6d66b6aa7 ]]
diff -u "$D/raw/es-source.txt" <(git hash-object "$src/zeros3.go" "$src/zeros3_astra_duplex_test.go")
flags=()
engine=$src/zeros3.go
case "$3" in
 es|esr)
  if [[ $3 == esr ]];then flags=(-race);fi
  cat "$D/raw/es-source.txt"
  git hash-object "$lab";;
 esp)
  git show "$base:zeros3.go" > "$d/zeros3.go"
  engine=$d/zeros3.go
  [[ $(git hash-object "$engine") == 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a ]]
  git hash-object "$engine" "$lab";;
 esi)
  python3 "$D/code/duplex-probe.py" "$src" "$d" "$lab"
  gofmt -w "$d"/{zeros3,lab}.go
  engine=$d/zeros3.go
  lab=$d/lab.go
  git hash-object "$engine" "$lab" "$D/code/duplex-probe.py" > "$d/stamp"
  diff -u "$D/raw/esi-source.txt" "$d/stamp"
  cat "$d/stamp";;
 *) exit 2;;
esac
git diff --exit-code "$base" -- go.mod go.sum ":(top,glob)*.go" ":!zeros3.go" ":!zeros3_astra*_test.go" ":!zeros3_p2_read_test.go"
git show "$base:zeros3_p2_read_test.go" > "$d/p2.go"
python3 - "$engine" "$lab" "$src" "$d" "$3" > "$out.json" <<'PY'
import json,sys,pathlib
root=pathlib.Path.cwd()
engine,lab,src,d=map(pathlib.Path,sys.argv[1:5])
m={str(p):"" for p in root.glob('zeros3_astra*_test.go')}
m[str(root/'zeros3.go')]=str(engine.resolve())
m[str(root/'zeros3_p2_read_test.go')]=str(d/'p2.go')
m[str(root/'zeros3_astra_lab_test.go')]=str(lab.resolve())
if sys.argv[5] in ('es','esr'):
 m[str(root/'zeros3_astra_duplex_test.go')]=str(src/'zeros3_astra_duplex_test.go')
print(json.dumps(dict(Replace=m)))
PY
go test -vet=off "${flags[@]}" -overlay "$out.json" -c -o "$out" .
"$out" -test.list '^TestAstraUpload$'
