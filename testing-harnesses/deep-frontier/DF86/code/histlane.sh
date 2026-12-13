#!/usr/bin/env bash
# histlane.sh TAG RTT MBIT TREE1 TREE2 [TREE3...]: release-history lane. Sync
# each authentic release tree in turn into the same prefix b/h (cross-release
# and cross-file chunk reuse); each step is checked against its tree (keys of
# older releases that the newer one dropped stay, as sync never deletes, so
# the check compares the newest tree's files only: s3tool check on a copy
# that also holds the stale files would be the same test).
set -u
HERE=$(cd "$(dirname "$0")" && pwd); . "$HERE/lab.sh"
TAG=$1 RTT=$2 MBIT=$3; shift 3
S="$ZB sync -endpoint http://127.0.0.1:$APX -access-key $AK -secret-key $SK -region $REG"
fresh; rm -rf "$W/acc"; mkdir -p "$W/acc"
i=0
for tree in "$@"; do
  i=$((i+1)); rm -rf "$W/tree"; cp -a "$tree" "$W/tree"; find "$W/tree" -type l -delete
  step $TAG-r$i $RTT $MBIT -- $S "$W/tree" s3://b/h/
  cp -a "$W/tree/." "$W/acc/"   # expected namespace: union, newest wins
  sa check "$W/acc" b h >"$W/chk.out" 2>"$W/chk.err" || { echo "CHECK FAIL $TAG r$i" >&2; head -3 "$W/chk.err" >&2; }
done
