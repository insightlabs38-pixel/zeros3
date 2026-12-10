#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="$PWD/recovery-df67/src"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object "$base/zeros3.go")" = 69fe59f69f83f946e624d04e9aa0627115785280
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1131/tmp"
for m in base candidate;do
 cp "$base"/{go.mod,*.go} "ma1131/$m/"
 cp ma1127/receipt_test.go "ma1131/$m/ma1127_helpers_test.go"
 cp ma1131/receipt_test.go "ma1131/$m/ma1131_test.go"
 gofmt -w "ma1131/$m/ma1131_test.go" "ma1131/$m/ma1127_helpers_test.go"
done
patch --batch --fuzz=0 -p1 -d ma1131/candidate <recovery-df67/audit/MA29/patches/fifo-only.patch >ma1131/raw/rebase.log
gofmt -w ma1131/candidate/zeros3.go
. ./recovery-df67/audit/run-tools/run_phase.sh
for m in base candidate;do
 export MA1131_FIXED=0
 [ "$m" = candidate ] && export MA1131_FIXED=1
 export AUDIT_INPUT_KEY="$(go version);$MA1131_FIXED;$(sha256sum ma1131/"$m"/{zeros3,ma1127_helpers_test,ma1131_test}.go)"
 (cd "ma1131/$m"; run_phase "$m" "../raw/$m.log" go test -short -v -run '^TestMA1131SignedRootIncarnation$' -count=1 -timeout=115s)
 grep -q '^--- PASS: TestMA1131SignedRootIncarnation ' "ma1131/raw/$m.log"
done
(cd ma1131/candidate; run_phase race ../raw/race.log go test -race -short -v -run '^TestMA1131SignedRootIncarnation$' -count=1 -timeout=145s)
grep -q '^--- PASS: TestMA1131SignedRootIncarnation ' ma1131/raw/race.log
printf '0\n' >ma1131/run.exit
