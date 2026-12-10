#!/bin/sh
# ab.sh ROUNDS SPEC BIN... : interleaved rounds of TestDF67Put (DF67_PUT=SPEC)
# over the given test binaries, binary order rotated each round; run from the
# repository root. Prints "bin<TAB>result line".
rounds=$1; spec=$2; shift 2
for r in $(seq 1 "$rounds"); do
  set -- "$@" "$1"; shift   # rotate
  for b in "$@"; do
    DF67_PUT="$spec" "$b" -test.run 'TestDF67Put$' -test.v 2>&1 | grep -o 'DF67PUT.*' | sed "s|^|$(basename "$b")\tr$r\t|"
  done
done
