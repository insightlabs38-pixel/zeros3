#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r");o="$r/ma627";src="$r/ma621/native"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local PATH="$d/toolchain/go/bin:$PATH"
(cd "$src";sha256sum -c "$r/ma621/native.source.sha256")
for a in base alias native; do
  mkdir -p "$o/$a"
  test -s "$o/$a/zeros3.go" || cp -al "$src/." "$o/$a/"
  cd "$o/$a"; cp "$src/zeros3.go" tmp.go.bak; mv tmp.go.bak zeros3.go
  rm -f ma627_apply_linux_test.go
  cp "$o/ma627_apply_linux_test.go" .
  if test "$a" = native; then
    git apply --no-index "$o/ma627-rebalance-live.patch";sha256sum -c "$o/pinned-pregen.sha256"
    ZEROS3_PRODUCER_UPDATE=1 "$r/restore-producer.test" -test.run '^TestDF45ProducerIdentity$' -test.count=1
  fi
  sha256sum zeros3.go >"$o/$a.source.sha256"
  go test -c -o "$o/$a.test" >"$o/$a.compile.log" 2>&1
done
cd "$o/base"
base="$o/seed"; test ! -e "$base" || base="$o/seed-$(date +%s)"
mkdir -p "$base"/{smoke,scale}
export MA627_CREATE="$base/smoke"
"$o/base.test" -test.v -test.run '^TestMA627CreateSeeds$' >"$o/create-smoke.log" 2>&1
(cd "$MA627_CREATE"; find -type f ! -name LOCK -print0|sort -z|xargs -0 sha256sum ) >"$o/seed-smoke.sha256"
(cd "$MA627_CREATE";sha256sum -c "$o/seed-smoke.sha256") >"$o/seed-smoke-verify.log"
for a in base native alias;do
  cd "$o/$a"
  MA627_SEED="$MA627_CREATE" "$o/$a.test" -test.v -test.run '^TestMA627ApplyPaired$' >"$o/smoke-$a.log" 2>&1
done
cd "$o/base"
export MA627_CREATE="$base/scale" MA627_SCALE=1
"$o/base.test" -test.v -test.run '^TestMA627CreateSeeds$' >"$o/create-scale.log" 2>&1
(cd "$MA627_CREATE";find -type f ! -name LOCK -print0|sort -z|xargs -0 sha256sum) >"$o/seed-scale.sha256"
(cd "$MA627_CREATE";sha256sum -c "$o/seed-scale.sha256") >"$o/seed-scale-verify.log"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));print(a[0]);print(a[-1])')
for i in 0 1;do
 mkdir -p "$o/pin-${cpus[i]}"
 order=(base native alias)
 if test "$i" = 1;then order=(alias native base);fi
 for a in "${order[@]}";do
  cd "$o/$a"
  GOMAXPROCS=1 MA627_SEED="$MA627_CREATE" MA627_REVERSE=$i taskset -c "${cpus[i]}" "$o/$a.test" -test.v -test.run '^TestMA627ApplyPaired$' >"$o/pin-${cpus[i]}/$a.log" 2>&1
 done
done
