#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root}; o="$d/ma538"
exec 9>"$d/.small-native-compiler.lock"; flock 9
mkdir -p "$o/input"
ln -f "$d/lr254/input/curl-8.21.0.tar.gz" "$d/lr254/input/lua-5.4.9.tar.gz" "$d/lr222/tmp/input/nginx-1.28.3.tar.gz" "$o/input/"
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA538_INPUTS="$o/input"
go="$d/toolchain/go/bin/go"
(cd "$MA538_INPUTS";sha256sum *.tar.gz)> "$o/raw/input.sha256"
for k in base native; do
 from="$d/ma519/native"; hash="$d/ma519/raw/source.sha256"
 if test "$k" = native; then from="$d/ma534/native"; hash="$d/ma534/raw/source.sha256"; fi
 mkdir -p "$o/$k"
 test -s "$o/$k/zeros3.go" || cp -al "$from/." "$o/$k/"
 cd "$o/$k"
 sha256sum -c "$hash"
 cp "$o/code/ma538_real_namespace_points_linux_test.go" .
 "$go" test -c -o "$o/raw/$k.test" >"$o/raw/$k.compile.log" 2>&1
done
(cd "$o/raw";sha256sum base.test native.test)> "$o/raw/binaries.sha256"
for k in base native alias alias native base;do
 v="$k"; test "$k" != alias || v=base
 cd "$o/$v"
 GOMAXPROCS=1 "$o/raw/$v.test" -test.run '^TestMA538RealNamespacePoints$' -test.v -test.count=1 >>"$o/raw/$k.bench.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" > "$o/raw/summary.tsv"
