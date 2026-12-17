#!/bin/bash
# run1.sh BIN MANIFEST SCRIPT OUT [env...]
bin=$1; man=$2; script=$3; out=$4; shift 4
d=$(mktemp -d /home/user/w122/st.XXXX)
env "$@" F40_MANIFEST="$man" F40_SCRIPT="$script" F40_KEEPDIR="$d" GOMAXPROCS=4 \
  "$bin" -test.run '^TestF40Lab$' -test.v -test.timeout 2h > "$out" 2>&1
rc=$?
rm -rf "$d"
echo "rc=$rc" >> "$out"
