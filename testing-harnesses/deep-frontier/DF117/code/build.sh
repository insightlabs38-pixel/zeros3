#!/bin/bash
# build.sh TREE OUT [base]: build the DF117 lab into OUT from engine tree TREE (base: the baseline tree's stubs).
# Lab files are .go.txt so ordinary test discovery skips them; they are copied in and removed again.
set -e
D=$(cd "$(dirname "$0")" && pwd); T=$1; OUT=$2
cp "$D/df117lab_test.go.txt" "$T/zeros3_df117lab_test.go"
if [ "$3" = base ]; then cp "$D/df117labbase_test.go.txt" "$T/zeros3_df117labbase_test.go"; TAGS="df117lab df117base"
else cp "$D/df117labshim_test.go.txt" "$T/zeros3_df117labshim_test.go"; TAGS=df117lab; fi
(cd "$T" && go test -c -tags "$TAGS" -o "$OUT" .)
rm -f "$T"/zeros3_df117lab*_test.go
