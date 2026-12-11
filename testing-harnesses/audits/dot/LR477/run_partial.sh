#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
a="$(df -B1 . | awk 'NR==2{print $4}')"; if [ "$a" -lt 1450000000 ];then python3 maintenance-0044/cache_trim.py "$d/cache";fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
base="$PWD/recovery-df7172/src"
test "$(git hash-object "$base/zeros3.go")" = 6eacd949501922ae8a80a1a84cfdabaf6434440a
cp "$base"/{go.mod,*.go} lr477/src/
test "$(cat lr473/run.exit)" = 0
python3 lr477/generate.py
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr477/tmp"
gofmt -w lr477/src/lr477_rank_stage_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr477/src/{zeros3,lr477_rank_stage_test}.go)"
cd lr477/src
run_phase partial ../raw/partial.log go test -short -v -run '^TestLR477RankStage$/^16384-1$' -count=1 -timeout=300s
grep -q '^--- PASS: TestLR477RankStage ' ../raw/partial.log
printf '0\n' >../partial.exit
