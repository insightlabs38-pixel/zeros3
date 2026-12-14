#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3136/run.exit || exit 0
test "$(cat ma3127/run.exit)" = 0
test "$(cat ma3120/run.exit)" = 0
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3136/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3136/src/;done
for n in zeros3_df92_test.go zeros3_df95_test.go zeros3_df96_test.go;do ln -sfn "$r/ma3121/upstream/$n" "ma3136/src/$n";done
test ! -L ma3136/src/zeros3.go
test "$(git hash-object ma3121/upstream/zeros3.go)" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
python3 ma3127/generate.py ma3121/upstream/zeros3.go ma3136/src/zeros3.go
cp ma3136/holdout_test.go ma3136/src/audit_holdout_test.go
cp ma3127/lifetime_test.go ma3136/src/audit_fixture_lifetime_test.go
cp ma3120/history_pages_test.go ma3136/src/audit_fixture_pages_test.go
export MA3136_FIXTURES="$r"
printf "%s  %s\n" 7efaccde8c5a6b2968bad6ce0fe60e19b6e10701a12fce948c2bf79bac8a11e9 lr752/tmp/cmake-4.2.3.tar.gz | sha256sum -c
(cd lr735/fixture;sha256sum -c ../raw/archives.sha256)
cd ma3136/src
gofmt -w zeros3.go audit_holdout_test.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_*_test.go ../../lr735/raw/archives.sha256);$GOMAXPROCS"
for family in curl cmake;do
  run_phase "$family" "../raw/$family.log" go test -short -v -run "^TestMA3136ReleaseWarmLifetime$/^${family}$" -count=1 -timeout=240s
  test "$(grep -c "MA3136_LANE family=$family" "../raw/$family.log")" = 4
  grep -q 'MA3136 exact held-out graph comparisons=4' "../raw/$family.log"
done
cat ../raw/{curl,cmake}.log >../raw/focus.log
test "$(grep -c MA3136_LANE ../raw/focus.log)" = 8
printf 'MA3136 exact held-out graph comparisons=8
' >>../raw/focus.log
printf '0
' >../run.exit
