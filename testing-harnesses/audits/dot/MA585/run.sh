#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/ma585";p="$d/ma580";r="$d/ma561"
exec 9>"$d/.small-native-compiler.lock";flock 9
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA551_FIXTURES="$d/ma551/frozen" LR273_INPUTS="$d/lr254/input"
export MA550_DATA="$d/ma550/data" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data" MA504_INPUT="$d/ma504/data"
go="$d/toolchain/go/bin/go"
mkdir -p "$o/native"; test -s "$o/native/zeros3.go" || cp -al "$p/native/." "$o/native/"
(cd "$p/raw";sha256sum -c binaries.sha256)
cd "$o/native"
if test -s "$o/raw/source.sha256";then sha256sum -c "$o/raw/source.sha256";else
 sha256sum -c "$p/raw/source.sha256"
 cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
 git apply --no-index "$o/code/ma578-lazy-snapshot-subject.patch"
 sha256sum -c "$o/raw/pinned-pregen.sha256"
 ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
 sha256sum zeros3.go >"$o/raw/source.sha256"
fi
"$go" test -c -o "$o/raw/native.test" >"$o/raw/native.compile.log" 2>&1
sha256sum "$o/raw/native.test" "$p/raw/native.test" >"$o/raw/binaries.sha256"
mapfile -t cpus < <(python3 -c 'import os; a=sorted(os.sched_getaffinity(0)); assert len(a)>1; print(a[0]); print(a[-1])')
for i in 0 1;do
 raw="$o/raw/pin-${cpus[i]}";mkdir -p "$raw"
 order=(base native alias alias native base)
 if test "$i" = 1;then order=(alias native base base native alias);fi
 for k in "${order[@]}";do
  v="$o";test "$k" = native || v="$p"
  cd "$v/native"
  GOMAXPROCS=1 taskset -c "${cpus[i]}" bash -c 'grep "^Cpus_allowed_list:" /proc/self/status;exec "$@"' _ "$v/raw/native.test" -test.run '^TestMA561NativeVerifyRefs$' -test.v -test.count=1 >>"$raw/$k.bench.log" 2>&1
 done
 python3 "$r/code/summarize.py" "$raw" >"$raw/summary.tsv"
done
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestVerify_DeepWholeObjectDigest.*|TestP3_DeepVerifyFindsCorruptionBetweenPasses|TestSnapshotRestore_DeepVerifyGreenAfterRestore|TestDF49GraphSnapshotDelete|TestVerify_.*Snapshot.*|TestDF45ProducerIdentity)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
"$o/raw/native.test" -test.run '^(TestMA533SignedNativeRanges|TestMA556SignedCatalogRanges|TestMA486RecipeIdentity)$' -test.v -test.count=1 >"$o/raw/signed.log" 2>&1
"$o/raw/native.test" -test.run '^TestMA580ActualSnapshotGraph$' -test.v -test.count=1 >"$o/raw/graph-native.log" 2>&1
"$go" test -race -v -run '^(TestDF49GraphSnapshotDelete|TestSnapshotRestore_DeepVerifyGreenAfterRestore|TestVerify_DeepWholeObjectDigest.*)$' -count=1 >"$o/raw/race.log" 2>&1
"$go" vet . >"$o/raw/vet.log" 2>&1
"$go" build -o "$o/raw/ma585-alone" zeros3.go >"$o/raw/build.log" 2>&1
(cd "$o/raw";sha256sum ma585-alone)> "$o/raw/standalone.sha256"
