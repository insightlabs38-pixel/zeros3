#!/usr/bin/env bash
# authprep.sh CACHE V1 V2: build authlane.sh's stores once (unshaped): A = b/r with V1 then V2, migrated;
# B1 = c/r with V1, migrated.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
CACHE=$1 V1=$2 V2=$3
tree() { rm -rf "$W/$1"; mkdir -p "$W/$1"; (cd "$2" && find . -type f -not -path '*/__pycache__/*' -not -path '*-packages/*' -not -path '*/test/*' -not -path '*/tests/*' -size -2M -print0 | tar --null -cf - -T -) | (cd "$W/$1" && tar xf -); }
migrate() { "$ZB" authority migrate -store "$W/$1" -apply -bucket $2 -min-saving 0.05 >"$CACHE/mig-$1.json" 2>>"$W/mig-$1.log"; }
mkdir -p "$CACHE"; fresh
tree t1 "$V1"; tree t2 "$V2"
sa put "$W/t1" b r >/dev/null; sa put "$W/t2" b r >/dev/null
sb put "$W/t1" c r >/dev/null
stop_all; migrate a b; migrate b c
rm -rf "$CACHE/a" "$CACHE/b1"; cp -a "$W/a" "$CACHE/a"; cp -a "$W/b" "$CACHE/b1"
