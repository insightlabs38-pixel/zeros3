#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1265/run.exit)" = 0
printf '%s  %s\n' 2191b89d5deeb8626109538af7efbe992121f78913956eefde46650b10f1f5e5 ma1265/src/zeros3.go | sha256sum -c -
sha256sum -c lr430/raw/archives.sha256
sha256sum -c ma1171/raw/archives.sha256
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1265/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1265/src/{zeros3,ma1248_test,ma1257_test,ma1258_test}.go)"
cd ma1265/src
run_phase extra-normal ../raw/guard-holdout.log go test -short -v -run '^TestMA1248GuardedMetadataHoldout$' -count=1 -timeout=130s
run_phase extra-race ../raw/guard-holdout-race.log go test -race -short -v -run '^TestMA1248GuardedMetadataHoldout$' -count=1 -timeout=170s
grep -q '^--- PASS: TestMA1248GuardedMetadataHoldout ' ../raw/guard-holdout.log
grep -q '^--- PASS: TestMA1248GuardedMetadataHoldout ' ../raw/guard-holdout-race.log
printf '0\n' >../holdout.exit
