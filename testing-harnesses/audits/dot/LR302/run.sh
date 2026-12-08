#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/lr302";src="$r/ma621/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
export LR302_SEED="${LR302_SEED:-$r/ma627/seed/scale/loose}"
test -s "$LR302_SEED/TIER.json" || test -d "$LR302_SEED/packs"
mkdir -p "$o/native";test -s "$o/native/zeros3.go" || cp -al "$src/." "$o/native/"
cd "$o/native";python "$o/instrument.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
gofmt -w zeros3.go
sha256sum -c "$o/pinned-pregen.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
sha256sum zeros3.go >"$o/native.source.sha256"
rm -f lr302_reload_linux_test.go
cp "$o/lr302_reload_linux_test.go" .
go test -c -o "$o/native.test" >"$o/compile.log" 2>&1
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
  GOMAXPROCS=1 MA627_REVERSE=$i taskset -c "${cpus[i]}" "$o/native.test" -test.run '^TestLR302ActualApplyCosts$' -test.v >"$o/affinity-${cpus[i]}.log" 2>&1
done
