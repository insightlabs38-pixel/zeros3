#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma639";src="$r/ma637/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma637/source.sha256")
for a in guard composed;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a";cp "$o/receipt_linux_test.go" ma639_receipt_linux_test.go
 if test "$a" = composed;then
  python3 "$o/prepare.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
  sha256sum zeros3.go >"$o/composed-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
  sha256sum zeros3.go >"$o/composed-source.sha256"
 fi
 MA635_LAZY=1 go test -v -count=1 -run '^(TestMA639.*|TestMA637DisabledRetainsEagerSnapshot|TestLR311NativePendingPage|TestDF26RemoteLowDisk|TestDF45ProducerIdentity|TestDF23NativeRemoteSpans|TestF12CloseReleasesRemoteClient|TestDF22RemoteOffloadReadRecallCollect)$' . >"$o/$a.qualify.log" 2>&1
 if ! go test -v -count=1 -run '^TestF12RemoteDiskCacheHandleBound$' . >"$o/$a.f12.log" 2>&1;then
  printf 'Nonpassing inherited F12; compare actual source/diagnostic across both arms\n' >>"$o/$a.f12.log"
 fi
done
cd "$o/composed"
MA635_LAZY=1 go test -race -v -count=1 -run '^(TestMA639.*|TestDF26RemoteLowDisk|TestDF23NativeRemoteSpans|TestF12CloseReleasesRemoteClient)$' . >"$o/race.log" 2>&1
go vet . >"$o/vet.log" 2>&1
go build -o "$o/zeros3" zeros3.go >"$o/build.log" 2>&1
sha256sum "$o/zeros3" >"$o/build.sha256"
