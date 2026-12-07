#!/bin/sh
# h4.sh SIZE TAG: run holdout H4 inside a private mount namespace on a SIZE tmpfs (e.g. 64m). The tmpfs is visible
# only to this process tree and vanishes with it; the host disk is never filled.
set -eu
SIZE=$1; export H4TAG=$2
export W=${W:-/home/user/w/holdout/h4}
export MNT=$W/mnt-$H4TAG
mkdir -p "$MNT"
exec unshare -m --propagation private sh -c 'mount -t tmpfs -o size="$0" f24h4 "$MNT" && exec python3 /home/user/f24/code/h4_pressure.py' "$SIZE"
