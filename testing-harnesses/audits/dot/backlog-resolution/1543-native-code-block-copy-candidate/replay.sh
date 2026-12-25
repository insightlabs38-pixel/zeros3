#!/bin/bash
set -euo pipefail
W="$1"; Q="$W/packcodec1543-study"; D="$W/fixture-tmp-1543-final/src"
base=/tmp/zs-base195/zeros3.go
[ "$(git hash-object "$base")" = e687561ede6df4cdab74ffe2b3c47e942ab2922c ]
[ "$(cat "$Q/race.exit")" = 0 ]
[ "$(cat "$Q/native.exit")" = 0 ]
[ "$(cat "$Q/fuzz.exit")" = 0 ]
[ "$(cat "$Q/producer-update.exit")" = 0 ]
diff -u --label a/zeros3.go --label b/zeros3.go "$base" "$D/zeros3.go" > "$Q/candidate.patch" || [ "$?" = 1 ]
r=$(mktemp -d /tmp/zs-replay1543.XXXX); cp "$base" "$r/zeros3.go"
(cd "$r"; patch --fuzz=0 -p1 < "$Q/candidate.patch"; cmp zeros3.go "$D/zeros3.go"; git hash-object zeros3.go; sha256sum zeros3.go)
