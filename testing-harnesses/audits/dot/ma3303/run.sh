#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3303/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat ma3259/run.exit)" = 0
test "$(git hash-object ma3259/upstream/zeros3.go)" = aa73397937384e88f2646b2417ef8ce3327ffb0d
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 1750000000 --age-hours .75
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3303/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3303/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3303/src/$n";done
test ! -L ma3303/src/zeros3.go
python3 ma3303/generate.py ma3259/upstream/zeros3.go ma3303/src/zeros3.go ma3303/memo.go.txt
cp ma3303/ma3303_test.go ma3303/src/audit_writer_mu_test.go
python3 lr898/fixture.py lr737/fixture/curl-8.24.0.tar.gz ma3303/tmp/curl.raw >ma3303/raw/fixture.txt
export MA3303_CURL="$r/ma3303/tmp/curl.raw"
cd ma3303/src
gofmt -w zeros3.go audit_*test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*test.go "$MA3303_CURL");$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA3303(MemoProof|SignedSerialIngest)$' -count=1 -timeout=220s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3303(MemoProof|SignedSerialIngest)$' -count=1 -timeout=260s
for p in focus race;do
 test "$(grep -c 'MA3303 exact corpus=' "../raw/$p.log")" = 48
 grep -q 'MA3303 exact digest proof cases=33792' "../raw/$p.log"
done
printf '0\n' >../run.exit
