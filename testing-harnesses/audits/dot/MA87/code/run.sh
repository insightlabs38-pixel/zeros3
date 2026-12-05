#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
repo=$(cd "${1:?ZeroS3 clone with DF40}" && pwd)
archives=$(cd "${2:?LR50 Go and SQLite archives}" && pwd)
ma86=$(cd ../MA86 && pwd)
# Builds pinned Pebble and regenerates the small physical input inventory from MA86.
"$ma86/code/run.sh" "$repo" "$archives"
mkdir -p tmp/{control,final,big-assets} raw/repro
cp "$ma86/tmp/selected/zeros3.go" tmp/control/
cp tmp/control/zeros3.go tmp/final/
(cd tmp/final; patch -p1 --batch --fuzz=0 <../../patches/qualified-after-ma86.patch)
sha256sum tmp/{control,final}/zeros3.go
python3 code/makebig.py tmp/ops "$archives/go1.25.0.tar.gz" "$archives/sqlite-3.50.4.tar.gz"
(cd "$ma86/tmp/prod"; ./pebblegen "$OLDPWD/tmp/ops" "$OLDPWD/tmp/big-out" "$OLDPWD/tmp/big-work")
i=0
for f in tmp/big-out/pebble/go-plain/final/*.sst; do
  i=$((i+1)); cp "$f" "tmp/big-assets/go-big-plain-$i.sst"
done
sha256sum -c raw/big.sha256
mkdir -p tmp/accuracy-assets
ln -sfn "$ma86/tmp/assets/"*.sst "$PWD/tmp/big-assets/"*.sst tmp/accuracy-assets/
export MA86_ASSETS="$PWD/tmp/accuracy-assets" MA87_ASSETS="$ma86/tmp/assets" MA87_BIG="$PWD/tmp/big-assets" MA86_STRICT=yes
for v in control final; do
  cp code/sst87_test.go "$ma86"/code/{sst_test.go,bridge_test.go} "tmp/$v/"
  (cd "tmp/$v"; go test -race -c -o audit.test zeros3.go sst87_test.go sst_test.go bridge_test.go; ./audit.test -test.v -test.run='^Test(MA86|MA87)') >"raw/repro/$v.txt"
  sed -n 's/^.*\(wire .*recipe=.*\)/\1/p;s/^.*\(bridge .*query=.*\)/\1/p;s/^.*\(root .*recipe=.*\)/\1/p;s/^.*\(signed .*hash=.*\)/\1/p;s/^.*\(footer .*identity=.*\) calls=.*/\1/p;s/^.*\(table .*identity=.*\) calls=.*/\1/p' "raw/repro/$v.txt" | sort >"raw/repro/$v.receipts"
done
diff -u raw/repro/{control,final}.receipts
(cd tmp/final; go build -trimpath -o standalone zeros3.go; go vet zeros3.go)
if [ "${MA87_BENCH:-0}" = 1 ]; then
  for v in control final; do
    (cd "tmp/$v"; go test -c -o bench.test zeros3.go sst87_test.go sst_test.go bridge_test.go)
  done
  export GOMAXPROCS=1 GOGC=100
  for r in 1 2 3 4 5; do
    if [ $((r%2)) = 1 ]; then order="control final"; else order="final control"; fi
    for v in $order; do
      "tmp/$v/bench.test" -test.run='^$' -test.bench='^BenchmarkMA87' -test.benchmem -test.benchtime=125ms >"raw/pair-$r-$v.txt"
    done
  done
  python3 code/summarize.py
fi
