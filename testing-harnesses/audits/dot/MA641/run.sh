#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma641"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
test "$(cat "$r/ma639/qualify.exit")" = 0
for a in guard composed;do
 src="$r/ma639/$a"
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a"
 hash="$r/ma637/source.sha256";if test "$a" = composed;then hash="$r/ma639/composed-source.sha256";fi
 sha256sum -c "$hash"
 python3 "$o/prepare.py" "$src/zeros3_f12_diskcache_linux_test.go" tmp.go.bak
 mv tmp.go.bak zeros3_f12_diskcache_linux_test.go;gofmt -w zeros3_f12_diskcache_linux_test.go
 sha256sum zeros3_f12_diskcache_linux_test.go >"$o/$a.test-source.sha256"
 go test -v -count=2 -run '^TestF12(RemoteDiskCacheHandleBound|CloseReleasesRemoteClient)$' . >"$o/$a.log" 2>&1
done
go test -race -v -count=1 -run '^(TestF12RemoteDiskCacheHandleBound|TestMA639PhysicalReceiptAcrossHandleTransitions)$' . >"$o/race.log" 2>&1
