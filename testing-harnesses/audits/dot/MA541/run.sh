#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma541"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/input"
for file in "$d/lr254/input/curl-8.21.0.tar.gz" "$d/lr254/input/lua-5.4.9.tar.gz" "$d/lr222/tmp/input/nginx-1.28.3.tar.gz"; do
  dest="$o/input/${file##*/}"
  if test ! "$file" -ef "$dest"; then ln -f "$file" "$dest"; fi
done
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$o/input" MA534_INPUTS="$o/input" MA492_DATA="$d/ma492/data" MA495_DATA="$d/ma495/data" MA522_DATA="$d/ma522/data"
go="$d/toolchain/go/bin/go"
(cd "$MA538_INPUTS";sha256sum *.tar.gz)> "$o/raw/input.sha256"
for k in base native; do
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$d/ma524/native/." "$o/$k/"
 (cd "$d/ma524/native"; sha256sum -c "$d/ma524/raw/source.sha256")
 cd "$o/$k"
 if test "$k" = native; then cp "$d/ma524/native/zeros3.go" candidate-pristine.tmp; mv candidate-pristine.tmp zeros3.go; fi
 sha256sum -c "$d/ma524/raw/source.sha256"
 cp "$o/code/"*.go .
done
cd "$o/native"
cp zeros3.go independent.tmp; mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/ma534-prefix-point-lookup.patch"
git apply --no-index "$o/code/ma534-prefix-point-lookup.patch"
sha256sum zeros3.go >"$o/raw/before-id.sha256"
ZEROS3_PRODUCER_UPDATE=1 "$go" test -run '^TestDF45ProducerIdentity$' -count=1 >"$o/raw/identity-refresh.log" 2>&1
sha256sum zeros3.go >"$o/raw/source.sha256"
for k in base native; do
 cd "$o/$k"
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
cd "$o/native"
"$o/raw/native.test" -test.run '^(TestDF45ProducerIdentity|TestMA534FrontcodedPoints|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestMA524PlainValueCapacity|TestRepParquetParallelReplayIsExact)$' -test.v -test.count=1 >"$o/raw/exact.log" 2>&1
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA538RealNamespacePoints$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" > "$o/raw/summary.tsv"
