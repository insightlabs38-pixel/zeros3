#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma647";src="$r/ma639/composed"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
test "$(cat "$o/run.exit")" = 0
(cd "$src";sha256sum -c "$r/ma639/composed-source.sha256")
mkdir -p "$o/composed";test -s "$o/composed/zeros3.go"||cp -al "$src/." "$o/composed/"
cd "$o/composed"
python3 "$r/ma644/prepare.py" "$src/zeros3.go" trial.go.bak
python3 "$o/activate.py" trial.go.bak tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
sha256sum zeros3.go >"$o/composed-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/composed-source.sha256"
cp "$r/ma644/abort_linux_test.go" ma644_abort_linux_test.go
cp "$r/ma645/native_linux_test.go" ma645_native_linux_test.go
MA635_LAZY=1 go test -v -count=1 -run '^(TestMA64[45].*|TestMA639PhysicalReceiptAcrossHandleTransitions|TestMA637DisabledRetainsEagerSnapshot|TestDF22RemoteOffloadReadRecallCollect|TestDF23NativeRemoteSpans|TestF12CloseReleasesRemoteClient|TestDF45ProducerIdentity)$' . >"$o/qualify.log" 2>&1
MA635_LAZY=1 go test -race -v -count=1 -run '^(TestMA64[45].*|TestMA639PhysicalReceiptAcrossHandleTransitions)$' . >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/zeros3" zeros3.go >"$o/build.log" 2>&1
sha256sum "$o/zeros3" >"$o/build.sha256"
