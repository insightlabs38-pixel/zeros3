#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
cp "$base"/{go.mod,*.go} lr422/src/
cp lr422/receipt_test.go lr422/src/lr422_test.go
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr422/tmp"
gofmt -w lr422/src/lr422_test.go
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr422/src/{zeros3,lr422_test}.go)"
cd lr422/src
run_phase focused ../raw/focused.log go test -short -v -run '^TestLR422RootCharge$' -count=1 -timeout=120s
grep -q '^--- PASS: TestLR422RootCharge ' ../raw/focused.log
printf '0\n' >../run.exit
