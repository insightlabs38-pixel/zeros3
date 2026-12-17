#!/bin/bash
# usage: lanes.sh SPLIT OUT.jsonl "label:bin[:envs]" ...   (ingest once per split, lanes sequential)
W=/tmp/claude-0/-home-user-zeros3/ba8d7770-6857-5228-a317-f073d647a05c/scratchpad/w
split=$1; out=$2; shift 2
st=$W/stores/$split; mkdir -p $W/stores
if [ ! -d $st ]; then
  F18_CORPUS=$W/panel F18_SPLIT=$split F18_STORE=$st F18_OUT=$W/raw/ingest.jsonl $W/bin/f18.test -test.run '^TestF18Ingest$' -test.count=1 -test.timeout 0 >/dev/null || exit 1
fi
for lane in "$@"; do
  IFS=: read label bin envs <<< "$lane"
  env GOMEMLIMIT= F18_READTEST=$W/bin/f18.test F18_CORPUS=$W/panel F18_SPLIT=$split F18_READ_REPEAT=1 $envs \
    python3 -I $W/code/engine_lane34.py $W/bin/$bin $st $W/stores/work-$split $out $split:$label || echo "LANE FAIL $label"
done
rm -rf $W/stores/work-$split
