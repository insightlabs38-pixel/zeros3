#!/usr/bin/env bash
set -euo pipefail
d=${1:?scratch root};o="$d/lr272"
exec 9>"$d/.small-native-compiler.lock";flock 9
mkdir -p "$o/native" "$o/owned-ext4-temp"
test "$(stat -f -c %T "$o/owned-ext4-temp")" = ext2/ext3
test -s "$o/native/zeros3.go" || cp -al "$d/ma524/native/." "$o/native/"
cd "$o/native"
sha256sum -c "$d/ma524/raw/source.sha256"
cp zeros3.go independent.tmp;mv independent.tmp zeros3.go
git apply --no-index --check "$o/code/lr270-disable-read-ahead-for-measurement.patch"
git apply --no-index "$o/code/lr270-disable-read-ahead-for-measurement.patch"
sha256sum zeros3.go >"$o/raw/source.sha256"
cp "$o/code/"*.go .
export GOCACHE="$d/cache-resume" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local MA492_DATA="$d/ma492/data"
go="$d/toolchain/go/bin/go"
"$go" test -c -o "$o/raw/native.test" >"$o/raw/compile.log" 2>&1
(cd "$o/raw";sha256sum native.test)> "$o/raw/binary.sha256"
for k in normal random random normal; do
 TMPDIR="$o/owned-ext4-temp" GOMAXPROCS=1 LR272_ADVICE="$k" "$o/raw/native.test" -test.run '^TestLR272CachedPackAdvice$' -test.v -test.count=1 >>"$o/raw/$k.log" 2>&1
done
python3 "$o/code/summarize.py" "$o/raw" > "$o/raw/summary.tsv"
