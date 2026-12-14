#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3280/run.exit || exit 0
. ./run-tools/run_phase.sh
for stage in ma3259 ma3270 ma3274; do test "$(cat "$stage/run.exit")" = 0; done
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1900000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3280/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3280/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go; do ln -sfn "$r/ma3121/upstream/$n" "ma3280/src/$n"; done
test ! -L ma3280/src/zeros3.go
python3 ma3280/generate.py ma3270/src/zeros3.go ma3280/src/zeros3.go
python3 ma3280/build-applied.py ma3274/ma3274_test.go ma3280/src/audit_proof_applied_test.go
cp ma3259/upstream/zeros3_df97_test.go ma3280/src/
python3 ma3270/build-test.py ma3264/ma3264_test.go ma3280/tmp/proof.go
for f in ma3280/tmp/proof.go ma3270/ma3270_failure_test.go; do
 name="$(basename "$f" .go)"
 python3 - "$f" "ma3280/src/audit_$name.test.go" <<'PY'
from pathlib import Path
import re,sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s,n=re.subn(r'(func TestMA3270[^\n]*{\n)',r'\1ma3280Lazy.Store(true)\ndefer ma3280Lazy.Store(false)\n',s)
assert n>0
s=s.replace(".ma3270Piece(", ".ma3280Piece(")
b.with_name(b.name.replace(".test.go","_test.go")).write_text(s)
PY
done
cd ma3280/src
gofmt -w zeros3.go audit_*_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA(3270|3280)' -count=1 -timeout=420s
run_phase race ../raw/race.log go test -short -race -v -run '^TestMA(3270|3280)' -count=1 -timeout=470s
for p in focus race; do
  test "$(grep -c 'MA3280 exact applied' "../raw/$p.log")" = 96
  test "$(grep -c 'MA3270 exact proofs' "../raw/$p.log")" = 2
  grep -q 'MA3270 exact failure retried' "../raw/$p.log"
  grep -q '^--- PASS: TestMA3270PriorDF97ProofContract' "../raw/$p.log"
done
printf '0\n' >../run.exit
