#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
d=ma3121
owner=ma3044/upstream/zeros3.go
test "$(git hash-object "$owner")" = 5b26f4bbe9120694084db55cb7cb761681b8af66
cp "$d/source/zeros3_df92_test.go.pristine" "$d/upstream/zeros3_df92_test.go"
for f in zeros3.go zeros3_df95_test.go zeros3_df96_test.go;do
 p="$d/upstream/$f"
 test ! -L "$p"
 if [[ "$f" == zeros3.go ]];then cp "$owner" "$p";else rm -f -- "$p";fi
 patch --batch --fuzz=0 "$p" <"$d/source/$f.udiff"
done
python3 "$d/verify.py" . | tee "$d/raw/exact-source.log"
