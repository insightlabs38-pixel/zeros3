#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
test "$(cat ma3782/run.exit)" = 0
test ! -f ma3848/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2200000000 --age-hours .75 >&2
. ./run-tools/run_phase.sh
mkdir -p ma3848/{src,tmp,raw}
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma3848/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=100 GOFLAGS="-p=1 -buildvcs=false"
export MA3848_GO="$PWD/ma3790/tmp" MA3848_C="$PWD/ma3820/tmp" MA3848_GO_OFS="$PWD/ma3818/tmp/ofs.pack"
for f in "$PWD"/ma3782/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3848/src/;done
bash ma3790/build-fixture.sh >&2
bash ma3818/ofs-fixture.sh >&2
bash ma3820/zlib-fixture.sh >&2
python3 ma3848/generate.py ma3782/upstream/zeros3.go ma3848/tmp/unstamped.go
mkdir -p ma3848/src/testing-harnesses/testdata/i1c-git
ln -sfn "$PWD/ma3782/upstream/testing-harnesses/testdata/i1c-git/lab-git.json" ma3848/src/testing-harnesses/testdata/i1c-git/lab-git.json
cp ma3848/ma3848_test.go ma3848/src/audit_history_prune_typed_test.go
cd ma3848/src
gofmt -w ../tmp/unstamped.go audit_history_prune_typed_test.go
. ../../run-tools/stamp-df108-clean.sh
audit_df108_stamp ../tmp/unstamped.go zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../../ma3782/owner-root.json zeros3.go audit_history_prune_typed_test.go "$MA3848_GO/receipt.sha256" "$MA3848_C/receipt.sha256" "$MA3848_GO_OFS" "$MA3848_C/ofs.sha256" testing-harnesses/testdata/i1c-git/lab-git.json);$GOMAXPROCS"
race_targets='^Test(MA3848GitFullRootStream|RepGitLabWireAndReaderAt)$'
targets='^Test(MA3848GitFullRootStream|RepGitLabWireAndReaderAt|DF45ProducerIdentity)$'
run_phase focus ../raw/focus.log go test -short -v -run "$targets" -count=1 -timeout=380s
run_phase race ../raw/race.log env MA3848_RACE=1 go test -short -race -v -run "$race_targets" -count=1 -timeout=460s
for p in focus race;do test "$(grep -c 'MA3848 exact' "../raw/$p.log")" = 6;done
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 3
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 2
for arch in amd64 arm64;do
 run_executable_phase "linux-$arch" "../raw/linux-$arch.log" "../tmp/build-$arch" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
src=../../ma3782/upstream/zeros3.go
forward=../candidate-git-full-root-stream.patch
reverse=../reverse-git-full-root-stream.patch
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go "$src" zeros3.go >"$forward"||rc=$?;test "$rc" = 1
rc=0; diff -u --label a/zeros3.go --label b/zeros3.go zeros3.go "$src" >"$reverse"||rc=$?;test "$rc" = 1
patch --batch -o "$tmp/forward" "$src" "$forward" >&2
patch --batch -o "$tmp/inverse" zeros3.go "$reverse" >&2
cmp "$tmp/forward" zeros3.go
cmp "$tmp/inverse" "$src"
sha256sum ../tmp/build-{amd64,arm64} "$forward" "$reverse" >../raw/build-patches.sha256
printf '0\n' >../run.exit
