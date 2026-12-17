#!/usr/bin/env bash
# synclane.sh TAG TREE RTT MBIT [sync flags...]: directory sync lane. A fresh
# store on A; sync TREE to b/s fresh, identical, after a 1% and after a 5%
# change of its files. Every step is checked by s3tool against the local tree.
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 TREE=$2 RTT=$3 MBIT=$4; shift 4
S="$ZB sync -endpoint http://127.0.0.1:$APX -access-key $AK -secret-key $SK -region $REG $*"
fresh; rm -rf "$W/tree"; cp -a "$TREE" "$W/tree"
chk() { sa check "$W/tree" b s >"$W/chk.out" 2>"$W/chk.err" || { echo "CHECK FAIL $TAG $1" >&2; head -3 "$W/chk.err" >&2; }; }
step $TAG-fresh $RTT $MBIT -- $S "$W/tree" s3://b/s/; chk fresh
step $TAG-ident $RTT $MBIT -- $S "$W/tree" s3://b/s/; chk ident
"$T/s3tool" mutate "$W/tree" 1 11 >/dev/null
step $TAG-c1 $RTT $MBIT -- $S "$W/tree" s3://b/s/; chk c1
"$T/s3tool" mutate "$W/tree" 5 12 >/dev/null
step $TAG-c5 $RTT $MBIT -- $S "$W/tree" s3://b/s/; chk c5
