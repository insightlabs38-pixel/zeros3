#!/bin/sh
# run1.sh BIN SRC BG [extra env...]: fresh copy of SRC, one DF96Mix run
bin=$1; src=$2; bg=$3; shift 3
w=/tmp/df96/work; rm -rf $w; cp -a $src $w; sync
env "$@" DF96_DIR=$w DF96_BG=$bg $bin -test.run '^TestDF96Mix$' -test.timeout 30m 2>&1 | grep -E '^DF96MIX|FAIL|panic' 
