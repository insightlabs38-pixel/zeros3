#!/bin/bash
# run1.sh FAMILY ARM TAG [ENV...]: one lab run of a family's frozen script; output runs/<family>-<tag>.txt,
# per-record lifecycle runs/<family>-<tag>.rec.tsv. ARM = F40_CLASS. Families and scripts: families.sh.
set -e
F=$1; ARM=$2; TAG=$3; shift 3
D=$(cd "$(dirname "$0")" && pwd); . "$D/families.sh"
fam "$F"
mkdir -p /home/user/f40/runs /home/user/f40/stores
env "$@" F40_CLASS=$ARM F40_KEEP=$KEEP F40_MANIFEST="$MAN" F40_SCRIPT="$SCRIPT" F40_RECOUT=/home/user/f40/runs/$F-$TAG.rec.tsv \
  F40_KEEPDIR=/home/user/f40/stores/$F-$TAG ${LAB:-/home/user/f40/lab/lab.test} -test.run '^TestF40Lab$' -test.v -test.timeout 6h 2>&1 \
  | grep -v '^=== ' > /home/user/f40/runs/$F-$TAG.txt
rm -rf /home/user/f40/stores/$F-$TAG
tail -2 /home/user/f40/runs/$F-$TAG.txt | head -1
