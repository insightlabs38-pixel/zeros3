#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF110/code/build.sh
export W=/home/user/df110 DATA=/home/user/df110data
run(){ echo "== $*"; bash $B "$@" 2>&1 | grep -E 'optimize|maint|BYTES|FORMS|CHECK|FAIL|panic'; }
BIN=b5 DF110_NOENTROPY=1 run h-smolq default ogk b5ne
BIN=b5 DF110_NOENTROPY=1 run d-gguf default ogk b5ne
echo QUEUE2 DONE
