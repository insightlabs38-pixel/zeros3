#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma630";src="$r/ma627/composed";gold="$r/ma616/gold"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma627/composed-source.sha256")
(cd "$gold";sha256sum -c "$r/ma616/gold.sha256") >"$o/old-gold-verify.log"
for a in base native;do
 mkdir -p "$o/$a";test -s "$o/$a/zeros3.go"||cp -al "$src/." "$o/$a/"
 cd "$o/$a";cp "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go
 rm -f ma630_policy_fixture_linux_test.go ma630_stem_exact_linux_test.go
 cp "$o/ma630_policy_fixture_linux_test.go" "$o/ma630_stem_exact_linux_test.go" .
 if test "$a" = native;then
  python "$o/stem_candidate.py" "$src/zeros3.go" tmp.go.bak;mv tmp.go.bak zeros3.go;gofmt -w zeros3.go
  sha256sum -c "$o/stem-pregen.sha256"
  ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
 fi
 sha256sum zeros3.go >"$o/$a.source.sha256"
 go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
 "$o/$a.test" -test.v -test.run '^TestMA630StemResolverExact$' >"$o/$a.exact.log" 2>&1
done
seed="$o/seed";test ! -e "$seed" || seed="$o/seed-$(date +%s)"
mkdir -p "$seed"; cd "$o/base"
MA630_CREATE="$seed" "$o/base.test" -test.v -test.run '^TestMA630CreateLongPolicySeeds$' >"$o/create.log" 2>&1
(cd "$seed";find -type f ! -name LOCK -print0|sort -z|xargs -0 sha256sum) >"$o/seed.sha256"
(cd "$seed";sha256sum -c "$o/seed.sha256") >"$o/seed-verify.log"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias);if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  v=$a;test "$v" != alias || v=base
  cd "$o/$v"
  MA630_SEED="$seed" MA620_GOLD="$gold" MA627_REVERSE=$i MA620_REVERSE=$i     GOMAXPROCS=1 taskset -c "${cpus[i]}" "$o/$v.test" -test.v -test.run '^(TestMA630NativeLongPolicyCompare|TestMA620FullDryRunPaired)$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
