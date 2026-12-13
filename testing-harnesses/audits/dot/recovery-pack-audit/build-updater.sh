#!/usr/bin/env bash
# Build the producer updater only when a new stamped patch needs it.
set -euo pipefail
cd "${1:?workspace prepared by prepare.py}"
r="$PWD";d="$(dirname "$r")"
exec 9>native-stage-0329.lock
flock -w 3600 9
. ./run-tools/run_phase.sh
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
mkdir -p ma2567/tmp
out="$r/ma2567/tmp/official-updater"
log="$r/ma2567/tmp/audit-updater.log"
key="$r/ma2567/tmp/audit-updater.sha256"
if [[ ! -x "$out" ]] || [[ ! -f "$key" ]] || ! sha256sum --status -c "$key"; then
    rm -f -- "$log.updater.sha256"
fi
cd ma2729/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$d/toolchain/go/bin/go" go.mod *.go)"
build() {
    go test -c -o "$out.new" .
    mv -- "$out.new" "$out"
    sha256sum "$out" >"$key"
}
run_phase updater "$log" build
sha256sum --status -c "$key"
