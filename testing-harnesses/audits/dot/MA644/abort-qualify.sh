#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma644"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
cd "$r/ma645/native"
sha256sum -c "$r/ma645/source.sha256"
cp "$o/abort_linux_test.go" ma644_abort_linux_test.go
go test -v -count=2 -run '^TestMA644OnlineReportOnCancel$' . >"$o/abort-qualified.log" 2>&1
