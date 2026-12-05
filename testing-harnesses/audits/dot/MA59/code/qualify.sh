#!/usr/bin/env bash
set -euo pipefail
src=$1
fixtures=$2
out=$3
export MA59_EXPECT_HIT=1
(cd "$src"; MA59_FIXTURES="$fixtures" MA59_FAMILY=text-wide go test -v -count=1 -timeout 5m -run '^TestMA59RefineNative$') >"$out/composed-native.txt" 2>&1
(cd "$src"; go test -race -v -count=1 -timeout 10m -run '^TestMA59(TargetReadRecovery|RefineSmall|RefineWarmApply|PlanWriterExact)$|^TestDF24PlanCacheExact$') >"$out/composed-race.txt" 2>&1
(cd "$src"; go vet && echo PASS) >"$out/composed-vet.txt" 2>&1
target="$out/../tmp/standalone-zeros3"
(cd "$src"; go build -trimpath -o "$target" zeros3.go; sha256sum zeros3.go "$target" | sed 's| .*/standalone-zeros3| standalone-zeros3|') >"$out/standalone.sha256" 2>&1
