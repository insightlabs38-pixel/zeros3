#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f ma3782/run.exit || exit 0
. ./run-tools/run_phase.sh
mkdir -p ma3782/{raw,tmp}
python3 ma3782/hydrate.py |tee ma3782/raw/owner.log
bash ma3782/hydrate-fixture.sh >ma3782/raw/fixture.gitblob
test "$(git hash-object ma3782/upstream/zeros3.go)" = e2c932bf3eee8a0f2dc6aff50bfde26d0fc24d47
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 2300000000 --age-hours .75
tmp=$(mktemp -d /tmp/zeros3-build.XXXXXX);trap 'rm -rf "$tmp"' EXIT
export TMPDIR="$tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=78 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/go-fixture-no-vcs.sh
audit_go_fixture_novcs "$tmp/bin"
cd ma3782/upstream
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ../owner-root.json zeros3.go ../raw/fixture.gitblob);$GOMAXPROCS;fixture-build=$(sha256sum "$tmp/bin/go" "$tmp/bin/audit-test-exec" | cut -d" " -f1)"
run_phase focus ../raw/focus.log go test -exec "$tmp/bin/audit-test-exec" -short -v -run '^(TestDF10[89].*|TestDF45ProducerIdentity)$' -count=1 -timeout=380s
test "$(grep -c '^--- PASS: Test' ../raw/focus.log)" = 7
run_phase race ../raw/race.log go test -exec "$tmp/bin/audit-test-exec" -short -race -v -run '^TestDF10[89].*$' -count=1 -timeout=460s
test "$(grep -c '^--- PASS: Test' ../raw/race.log)" = 6
for arch in amd64 arm64;do
 run_phase "linux-$arch" "../raw/linux-$arch.log" env GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -o "../tmp/build-$arch" zeros3.go
 test -x "../tmp/build-$arch"
done
file ../tmp/build-{amd64,arm64} >../raw/build-artifacts.txt
sha256sum ../tmp/build-{amd64,arm64} >>../raw/build-artifacts.txt
printf '0\n' >../run.exit
