#!/bin/bash
set -euo pipefail
W="$1";Q="$W/table1602-study";D="$W/fixture-tmp-1602-final/src";base=/tmp/zs-base199/zeros3.go
[ "$(git hash-object "$base")" = 70e64a20b2d40d1ffc9bbb1d9b13b62156fa763e ]
for f in build panel producer-build producer-update race-build race;do [ "$(cat "$Q/$f.exit")" = 0 ];done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" "$D/zeros3.go" > "$Q/candidate.patch" || [ "$?" = 1 ]
r=$(mktemp -d /tmp/zs-replay1602.XXXX);trap 'rm -f "$r/zeros3.go";rmdir "$r"' EXIT;cp "$base" "$r/zeros3.go"
(cd "$r";patch --fuzz=0 -p1 < "$Q/candidate.patch";cmp zeros3.go "$D/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go)
