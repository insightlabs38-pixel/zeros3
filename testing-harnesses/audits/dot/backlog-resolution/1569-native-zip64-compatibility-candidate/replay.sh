#!/bin/bash
set -euo pipefail
W="$1";Q="$W/zip1569-study";D="$W/fixture-tmp-1569-final/src";base=/tmp/zs-base195/zeros3.go
[ "$(git hash-object "$base")" = e687561ede6df4cdab74ffe2b3c47e942ab2922c ]
for f in build panel holdout-build holdout producer-update race-build race fuzz;do [ "$(cat "$Q/$f.exit")" = 0 ];done
diff -u --label a/zeros3.go --label b/zeros3.go "$base" "$D/zeros3.go" > "$Q/candidate.patch" || [ "$?" = 1 ]
r=$(mktemp -d /tmp/zs-replay1569.XXXX);trap 'rm -f "$r/zeros3.go";rmdir "$r"' EXIT;cp "$base" "$r/zeros3.go"
(cd "$r";patch --fuzz=0 -p1 < "$Q/candidate.patch";cmp zeros3.go "$D/zeros3.go";git hash-object zeros3.go;sha256sum zeros3.go)
