#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
scope="${1:-}"
case "$scope" in ma1173|ma1174) ;; *) exit 64;; esac
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat "$scope/run.exit")" = 0
cmp "$scope"/{reconstructed,src}/zeros3.go
test ! -s "$scope/raw/producer-key-diff.log"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1175/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$scope/src/zeros3.go")"
out="$PWD/ma1175/raw"
for arch in amd64 arm64; do
  run_phase "$arch" "$out/$scope-$arch.log"    bash -c 'set -e; CGO_ENABLED=0 GOOS=linux GOARCH="$1" go build -o "$2" "$3"; go version -m "$2"; sha256sum "$2"; rm "$2"'    -- "$arch" "$PWD/ma1175/tmp/$scope-$arch" "$PWD/$scope/src/zeros3.go"
  grep -Eq 'GOOS=linux' "$out/$scope-$arch.log"
  grep -Eq "GOARCH=$arch" "$out/$scope-$arch.log"
done
printf '0\n' >"ma1175/$scope.exit"
