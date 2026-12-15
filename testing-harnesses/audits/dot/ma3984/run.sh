#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3984/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3984/{raw,tmp}
python3 ma3984/hydrate.py |tee ma3984/raw/owner.log
test "$(git hash-object ma3984/upstream/zeros3.go)" = f5d66b7ca7c1fbc9c8c08b4dd808d8e2d145e62e
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2300000000 --age-hours .75
tmp=$(mktemp -d /tmp/zeros3-build.XXXXXX);trap 'rm -rf "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
cd ma3984/upstream
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" | cut -d" " -f1)"
run_phase focus ../raw/focus.log go test -exec "$tmp/bin/audit-test-exec" -short -v -run '^(Test(Authority)?DF11[01].*|TestDF45ProducerIdentity)$' -count=1 -timeout=380s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 9
run_phase race ../raw/race.log go test -exec "$tmp/bin/audit-test-exec" -short -race -v -run '^Test(Authority)?DF11[01].*$' -count=1 -timeout=460s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 8
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
