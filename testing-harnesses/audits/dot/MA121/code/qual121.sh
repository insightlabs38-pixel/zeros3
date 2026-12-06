#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"; m="$1"; shift
source "$p/code/inputs121.sh"
a="$d/lr67/tmp/reacquire"; r="$d/ma100/tmp"; l="$d/lr59/tmp"; x="$d/lr60/tmp"; y="$d/lr61/tmp"; z="$d/lr63/tmp"; w="$d/lr64/tmp"
old="$d/ma119/tmp/logs"
export GOMAXPROCS=1 GOGC=100
native() {
  MA100_MANAGED="$2" taskset -c "$3" "$p/$m-native.test" -test.v -test.run '^TestMA100NativeManaged$' > "$p/logs/$m-$1.log"
  python "$p/code/compare-wire.py" "$old/final-$1.log" "$p/logs/$m-$1.log" "$4" > "$p/logs/$m-$1.tsv"
}
case "${1:-native}" in
native)
  native native "$r/qual/testing-harnesses/z3/dexz3/testdata/*.dex:$r/qual/testing-harnesses/z3/clrz3/testdata/*.dll:$r/holdout/*:$l/holdout/*.dex:$x/holdout/*.dex:$y/holdout/*.dex:$z/holdout/*.dll:$w/holdout/*.dll" 6 174
  native held "$a/holdout/*.dll" 6 54
  native new "$d/lr70/tmp/inputs/*.dll" 6 54
  ;;
whole)
  taskset -c 7 "$p/$m-native.test" -test.v -test.run '^TestMA120WholeNative$' > "$p/logs/$m-whole.log"
  grep '^WIRE120' "$p/logs/$m-whole.log" | cut -f2- | sort > "$p/logs/$m-whole.tsv"
  grep '^WIRE120' "$d/ma120/tmp/logs/wire-baseline.log" | cut -f2- | sort > "$p/logs/prior-whole.tsv"
  cmp "$p/logs/$m-whole.tsv" "$p/logs/prior-whole.tsv"
  ;;
esac
