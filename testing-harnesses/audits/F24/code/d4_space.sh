#!/bin/sh
# d4_space.sh SIZE CASE...: run d4_space.py inside a private mount namespace on a SIZE tmpfs (e.g. 64m).
# The tmpfs is visible only to this process tree and vanishes with it; the host disk is never filled.
set -eu
SIZE=$1; shift
export MNT=${MNT:-/home/user/w/d4/mnt}
mkdir -p "$MNT"
exec unshare -m --propagation private sh -c 'mount -t tmpfs -o size="$0" f24space "$MNT" && exec python3 /home/user/f24/code/d4_space.py "$@"' "$SIZE" "$@"
