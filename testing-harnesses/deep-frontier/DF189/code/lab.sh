#!/bin/sh
# lab.sh PIN_BINARY NEW_BINARY STORE ROUNDS MODE NAME >> out.jsonl: interleaved, the order changing by round, with a second pin run (A/A).
# Each run gets a fresh copy of STORE.
[ -d "$3" ] || { echo "no store $3" >&2; exit 1; }
for r in $(seq "$4"); do
  case $((r % 3)) in 0) o="pin new pin2" ;; 1) o="new pin pin2" ;; 2) o="pin pin2 new" ;; esac
  for w in $o; do
    b=$1; [ $w = new ] && b=$2
    rm -rf "$3.w"; cp -r "$3" "$3.w"
    DF189LAB=$5 DF189DIR=$3.w "$b" -test.run '^TestDF189Lab$' -test.timeout 20m 2>&1 | sed -n -e "s/^{/{\"in\":\"$6\",\"who\":\"$w\",\"round\":$r,/p" -e '/^\(---\|FAIL\|panic\)/p'
  done
done
rm -rf "$3.w"
