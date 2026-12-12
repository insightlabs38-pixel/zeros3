#!/usr/bin/env bash
# putlane.sh TAG TREE RTT MBIT: ordinary-PUT control. s3tool uploads TREE to
# b/p through A's shaper with 8 concurrent signed PUTs, fresh and again
# (an identical re-upload), each checked against the tree.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 TREE=$2 RTT=$3 MBIT=$4
fresh; rm -rf "$W/tree"; cp -a "$TREE" "$W/tree"; find "$W/tree" -type l -delete
P="$T/s3tool -endpoint http://127.0.0.1:$APX -ak $AK -sk $SK put $W/tree b p"
chk() { sa check "$W/tree" b p >"$W/chk.out" 2>"$W/chk.err" || { echo "CHECK FAIL $TAG $1" >&2; head -3 "$W/chk.err" >&2; }; }
step $TAG-fresh $RTT $MBIT -- $P; chk fresh
step $TAG-again $RTT $MBIT -- $P; chk again
