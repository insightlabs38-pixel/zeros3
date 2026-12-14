#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
base=ma3121/upstream/zeros3.go
test "$(git hash-object "$base")" = f116e8feb7e5f94ae39034b7d017d6f2b774aee7
tmp="$(mktemp -d ma3259/pin.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
cp "$base" "$tmp/zeros3.go"
(cd "$tmp"; patch --batch --fuzz=0 -p1 <../owner-root.patch)
for pair in zeros3.go:aa73397937384e88f2646b2417ef8ce3327ffb0d zeros3_df97_test.go:320fd83c6783767e0995d0978a53ab3d070cca2c zeros3_df98_test.go:baed5f2fdc72d2ad591aff8b40320a11d67965a0;do
 n="${pair%:*}"
 h="${pair#*:}"
 test "$(git hash-object "$tmp/$n")" = "$h"
 if [[ -e ma3259/upstream/"$n" ]];then cmp "$tmp/$n" ma3259/upstream/"$n";else cp "$tmp/$n" ma3259/upstream/"$n";fi
 printf '%s %s\n' "$h" "$n"
done
