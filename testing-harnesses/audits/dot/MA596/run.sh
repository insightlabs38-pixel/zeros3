#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
r="$PWD";d=$(dirname "$r");o="$r/retire-resume"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
for arm in base witness reserve;do
 mkdir -p "$o/$arm"
 test -s "$o/$arm/zeros3.go"||cp -al "$r/df50-full/." "$o/$arm/"
 cd "$o/$arm"
 cp "$r/chain50/zeros3.go" zeros3.new;mv zeros3.new zeros3.go
 if ! test -f .applied-audit-test-adapters;then
  for p in "$r/overlays/MA449/patches/test-adapter.patch";do
   while read -r path;do test -f "$path" && { cp "$path" "$path.own"; mv "$path.own" "$path"; };done < <(awk '/^--- a\//{sub(/^--- a\//,"");print}' "$p")
   git apply --no-index "$p"
  done
  touch .applied-audit-test-adapters
 fi
 cp "$o/ma483_clock_linux_test.go" "$r/overlays/MA599/ma599_full_retire_linux_test.go" .
 case "$arm" in
 base) expected=ce61f6f9048012082fe0db480bc6780c1ca3b0edeb481841a12e3a48502fc4f3;;
 witness) git apply --no-index "$r/overlays/MA599/ma594-exact-retirement-witness.patch";expected=ee1f9f4a1f0dec75cf2c00fe1e2fddb6d0783f4f82c799122721cdab3f2cf555;;
 reserve) git apply --no-index "$r/overlays/MA596/ma595-reserve-mandatory-check-table.patch";expected=5c3631d1505ed655bb84fddd184be63f73497cf82211403cd27275965f8efb0b;;
 esac
 echo "$expected  zeros3.go"|sha256sum -c
 if test "$arm" != base;then ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1;fi
 sha256sum zeros3.go >"$o/$arm.source.sha256"
 go test -c -o "$o/$arm.test" >"$o/$arm.compile.log" 2>&1
done
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base witness reserve alias alias reserve witness base)
 if test "$i" = 1;then order=(alias reserve witness base base witness reserve alias);fi
 for a in "${order[@]}";do
  v="$a";test "$a" != alias||v=base;cd "$o/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.run '^TestMA599WholeRetirementProof$' -test.v -test.count=1 >>"$raw/$a.log" 2>&1
 done
done
for v in witness reserve;do
 (cd "$o/$v";"$o/$v.test" -test.run '^(TestDF49Graph.*|TestDF45ProducerIdentity)$' -test.v -test.count=1)>"$o/$v.exact.log" 2>&1
done
