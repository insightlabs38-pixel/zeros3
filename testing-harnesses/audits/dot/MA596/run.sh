#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma596";p="$d/ma591";control="$d/ma599"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data" MA551_FIXTURES="$d/ma551/frozen"
go="$d/toolchain/go/bin/go"
(cd "$control/raw"; sha256sum -c binaries.sha256)
(cd "$control/base"; sha256sum -c "$p/raw/source.sha256")
for a in native;do
 mkdir -p "$o/$a"; test -s "$o/$a/zeros3.go"||cp -al "$p/native/." "$o/$a/"
 cd "$o/$a"
 cp "$o/code/ma599_full_retire_linux_test.go" .
 if test "$a" = native;then
  if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
   sha256sum -c "$p/raw/source.sha256"
   cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
   git apply --no-index "$o/code/ma595-reserve-mandatory-check-table.patch"
   sha256sum -c "$o/raw/pinned-pregen.sha256"
   ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
   sha256sum zeros3.go >"$o/raw/source.sha256"
  fi
 else
  sha256sum -c "$p/raw/source.sha256"
 fi
 "$go" test -c -o "$o/raw/$a.test" >"$o/raw/$a.compile.log" 2>&1
done
sha256sum "$control/raw/base.test" "$o/raw/native.test">"$o/raw/binaries.sha256"
mapfile -t cpus < <(python3 -c 'import os;a=sorted(os.sched_getaffinity(0));assert len(a)>1;print(a[0]);print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v=$k;test "$k" != alias||v=base
  path="$o";test "$v" != base||path="$control"
  cd "$path/$v"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" "$path/raw/$v.test" -test.run '^TestMA599WholeRetirementProof$' -test.v -test.count=1 >>"$raw/$k.log" 2>&1
 done
 python3 "$o/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestMA580ActualSnapshotGraph|TestDF49.*|TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity|TestDF45ProducerIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
"$go" test -race -v -run '^(TestMA599WholeRetirementProof|TestDF49GraphConcurrentWrites|TestDF49GraphMatchesFullScan)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma596-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma596-alone)>"$o/raw/standalone.sha256"
