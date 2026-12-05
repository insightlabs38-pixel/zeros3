#!/usr/bin/env bash
set -euo pipefail
: >raw/native-exact.txt
for f in df32 text-wide ladder-wide group-true;do
 a="raw/native-stock-$f.txt"
 b="raw/native-selected-$f.txt"
 grep -q '^PASS$' "$a";grep -q '^PASS$' "$b"
 rows() { grep -E 'MA62NATIVE |MA62APPLIED ' "$1"|sed -E 's/^.*(MA62(NATIVE|APPLIED)) /\1 /'; }
 diff -u <(rows "$a") <(rows "$b")
 printf '%s identical normalized native rows: %d\n' "$f" "$(rows "$a"|wc -l)" >>raw/native-exact.txt
 rows "$a" >>raw/native-exact.txt
done
a=raw/native-stock-df32.txt
b=raw/native-report-features-df32.txt
grep -q '^PASS$' "$b"
diff -u <(grep 'MA62NATIVE ' "$a"|sed -E 's/^.*MA62/MA62/') <(grep 'MA62NATIVE ' "$b"|sed -E 's/^.*MA62/MA62/')
printf '%s\n' 'report-features independent DF32 states: identical seven bitwise report receipts' >>raw/native-exact.txt
for f in scope scope-lazy report-features report-scratch report-both report-pins;do
    diff -u <(grep -E 'MA62(SCALE|REPORT) ' raw/probe-stock.txt|sed -E 's/^.*MA62/MA62/') <(grep -E 'MA62(SCALE|REPORT) ' "raw/probe-$f.txt"|sed -E 's/^.*MA62/MA62/')
done
diff -u <(grep 'MA62SCALE ' raw/probe-stock.txt|sed -E 's/^.*MA62/MA62/') <(grep 'MA62SCALE ' raw/probe-scope-oracle.txt|sed -E 's/^.*MA62/MA62/')
for f in signature signature-gated;do
    diff -u <(grep 'MA62SIG ' raw/sig-stock.txt|sed -E 's/^.*MA62/MA62/') <(grep 'MA62SIG ' "raw/sig-$f.txt"|sed -E 's/^.*MA62/MA62/')
done
grep 'MA62NATIVEPIN' raw/native-stock-df32.txt raw/native-selected-df32.txt >>raw/native-exact.txt
