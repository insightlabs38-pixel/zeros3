#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
for _ in {1..180};do
  [[ ! -f ma2731/run.exit ]] || break
  sleep 10
done
test "$(cat ma2731/run.exit)" = 0
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2733/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2733/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
base="$r/ma2705/src";source="$r/ma2731/src/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2731/raw/engine.blob)"
python3 ma2733/toggle.py "$source" ma2733/stage/zeros3.go
gofmt -w ma2733/stage/zeros3.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$source" ma2733/stage/zeros3.go);$GOMAXPROCS"
(cd ma2733/stage; run_phase cli ../raw/cli.log env GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o ../tmp/diag zeros3.go)
export MA2733_STOCK="$r/ma2705/tmp/build-amd64" MA2733_DIAG="$r/ma2733/tmp/diag"
export MA2731_LIBARCHIVE="$r/lr803/fixture/libarchive-3.8.9.tar.gz"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2733/src/;done
cp "$base/zeros3.go" ma2733/src/
gofmt -w ma2733/placebo_test.go
cp ma2718/paired_verify_cli_test.go ma2731/ring_only_test.go ma2733/placebo_test.go ma2733/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2733/src/{zeros3.go,placebo_test.go,paired_verify_cli_test.go,ring_only_test.go} "$MA2733_STOCK" "$MA2733_DIAG" "$MA2731_LIBARCHIVE");$GOMAXPROCS"
cd ma2733/src
run_phase focus ../raw/focus.log go test -short -v -run '^TestMA2733IdenticalBinaryControls$' -count=1 -timeout=240s
printf '0\n' >../run.exit
