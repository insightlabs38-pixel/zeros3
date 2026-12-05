#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1");shift
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
export TMPDIR="$PWD/tmp"
for m in "$@";do
 dir="tmp/root-$m";mkdir -p "$dir"
 git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '^zeros3.*_test.go$') | tar -xf - -C "$dir"
 cp "tmp/variants/$m/zeros3.go" "$dir/"
 cp code/authority_fixture.go.txt "$dir/ma65_native_test.go"
 cp code/lab_test.go "$dir/lr41_lab_test.go"
 python3 code/phase_instrument.py "$dir/zeros3.go"
 python3 code/lab.py "$dir/zeros3.go"
 python3 - "$dir/ma65_native_test.go" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text().replace('func ma65NativeObs()', 'var lr41Observer func(byte,*rgEval,[]int32)\n\nfunc ma65NativeObs()',1)
assert s.count('switch event {')==1
p.write_text(s.replace('switch event {','if lr41Observer!=nil {lr41Observer(event,e,ids)}\n switch event {',1))
PY
 gofmt -w "$dir/zeros3.go" "$dir/ma65_native_test.go"
 ( cd "$dir"; taskset -c "${BUILD_CPUS:-3,4}" go test -p=2 -c -o "../native-$m.test" . ) >"raw/build-$m.txt" 2>&1 || { cat "raw/build-$m.txt"; exit 1; }
done
