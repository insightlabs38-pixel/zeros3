#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF110/code/build.sh
export W=/home/user/df110 DATA=/home/user/df110data
run(){ echo "== $*"; bash $B "$@" 2>&1 | grep -E 'optimize|BYTES|FORMS|CHECK|FAIL|panic'; }
BIN=b5 DF110_NOENTROPY=1 run d-pythia default ogk b5ne
BIN=b5 run d-pythia nozn7 ogk b5nz
for f in d-pyx d-gguf h-smolq c-rand; do run $f default ogk a; run $f default ogk b5; done
run d-pythia default ogk b5
echo QUEUE1 DONE
