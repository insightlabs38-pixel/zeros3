#!/bin/bash
# life.sh ENGINE_TREE OUTBIN : DF85 lab + DF101 lifetime-class arm, built on an engine tree with carryclass.patch.txt applied.
set -e
T=$1; OUT=$2; D=$(cd "$(dirname "$0")" && pwd); L=$D/../../DF85/code
sed 's/^\trep, err := l.s.maintainOnline(l.t.Context(), opt)$/\tdf85PrePass(l)\n&/' "$L/zeros3_df85lab_test.go.txt" > "$T/zeros3_df85lab_test.go"
grep -q 'df85PrePass(l)' "$T/zeros3_df85lab_test.go"
cp "$D/zeros3_df101life_test.go.txt" "$T/zeros3_df101life_test.go"
(cd "$T" && go test -tags df85lab -c -o "$OUT" .)
rm -f "$T/zeros3_df85lab_test.go" "$T/zeros3_df101life_test.go"
