#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma608";src="$r/ma607"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src/native";sha256sum -c "$src/native.source.sha256")
for arm in direct batch; do
 mkdir -p "$o/$arm";(cd "$src/native";find . -mindepth 1 -maxdepth 1 ! -name zeros3.go -exec cp -al -t "$o/$arm/" {} +)
 cd "$o/$arm"
 cp "$o/ma608_captured_loose_linux_test.go" .
 python3 "$o/prepare.py" "$src/native/zeros3.go" "$arm" zeros3.go
 gofmt -w zeros3.go;sha256sum -c "$o/$arm.pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 sha256sum zeros3.go >"$o/$arm.source.sha256"
 go test -c -o "$o/$arm.test" >"$o/$arm.compile.log" 2>&1
 "$o/$arm.test" -test.run '^(TestMA608CapturedLooseOrder|TestMA605FullProofWithTransientOrDeadRows|TestDF45ProducerIdentity)$' -test.count=1 -test.v >"$o/$arm.exact.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for pin in 0 1;do
 raw="$o/pin-${cpus[pin]}";mkdir -p "$raw"
 order=(base direct batch alias alias batch direct base)
 if test "$pin" = 1;then order=(alias batch direct base base direct batch alias);fi
 for arm in "${order[@]}";do
  cd "$src/native"; bin="$src/native.test"
  if test "$arm" != base && test "$arm" != alias;then cd "$o/$arm";bin="$o/$arm.test";fi
  GOMAXPROCS=1 taskset -c "${cpus[pin]}" "$bin" -test.run '^TestMA599WholeRetirementProof$' -test.v -test.count=1 >>"$raw/$arm.log" 2>&1
 done
done
