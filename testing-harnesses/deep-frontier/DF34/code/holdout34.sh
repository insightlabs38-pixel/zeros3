#!/bin/bash
# DF34 frozen holdout lanes (FROZEN.md). Strictly sequential.
W=/tmp/claude-0/-home-user-zeros3/ba8d7770-6857-5228-a317-f073d647a05c/scratchpad/w
O=$W/raw/holdout34.jsonl
ingest() { # name families
  [ -d $W/stores/$1 ] || F18_CORPUS=$W/panel F18_SPLIT=df34 F18_FAMILIES=$2 F18_STORE=$W/stores/$1 F18_OUT=$W/raw/ingest34.jsonl \
    $W/bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null || echo "INGEST FAIL $1"
}
lane() { # store label bin envs
  env F18_READTEST=$W/bin/f18.test F18_CORPUS=$W/panel F18_SPLIT=df34 F18_FAMILIES=$5 F18_READ_REPEAT=1 $4 \
    python3 -I $W/code/engine_lane34.py $W/bin/$3 $W/stores/$1 $W/stores/work34 $O $2 || echo "LANE FAIL $2"
}
ingest df34 ""
lane df34 whole:base zeros3-base "" ""
lane df34 whole:df34 zeros3-df34 "" ""
lane df34 whole-cold:base zeros3-base "DF34_COLD=1" ""
lane df34 whole-cold:df34 zeros3-df34 "DF34_COLD=1" ""
for f in ech-js bab-js tw-node emoji-json; do
  ingest df34-$f $f
  lane df34-$f $f:base zeros3-base "" $f
  lane df34-$f $f:df34 zeros3-df34 "" $f
done
rm -rf $W/stores/work34; echo HOLDOUT-DONE
