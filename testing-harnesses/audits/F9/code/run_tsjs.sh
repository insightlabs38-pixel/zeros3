#!/bin/bash
set -e
cd /home/user/w
export ZEROS3_B6_FX=/home/user/w/fx ZEROS3_B6_CORPUS=/home/user/f9corpus
ZEROS3_B6_FAMILIES=ts-js ./p.test -test.run '^TestDF25Build$' >/dev/null
ZEROS3_B6_FAMILIES=ts-js ZEROS3_B6_OUT=/home/user/w/raw/lanes_tsjs.jsonl ZEROS3_B6_LANES=cdc,ex-archive,def-archive ./p.test -test.run '^TestDF25Lanes$' >/dev/null
for d in fx/ts-js/*; do Z=/home/user/w/zeros3 bash /home/user/src/testing-harnesses/deep-frontier/DF25/cold.sh $d /home/user/w/cold/ts-js-$(basename $d); done > raw/cold_tsjs.txt
V=$(ls /home/user/f9corpus/df20/typescript-*.js | paste -sd,)
cd /home/user/src
for L in def-archive ex-archive; do rm -rf /home/user/w/insp-ts-$L; cp -a /home/user/w/cold/ts-js-$L /home/user/w/insp-ts-$L; rm -f /home/user/w/insp-ts-$L/LOCK
F9_STORE=/home/user/w/insp-ts-$L F9_VERSIONS=$V F9_OUT=/home/user/f9raw/delta_tsjs_$L.jsonl F9_DUMP=/home/user/w/dump-ts-$L go test -tags f9delta -run TestF9Delta -count=1 . >/dev/null; done
python3 -I /home/user/f9code/delta_oracle.py /home/user/f9corpus/df20 /home/user/f9raw/delta_tsjs_def-archive.jsonl /home/user/w/dump-ts-def-archive /home/user/f9raw/delta_oracle_tsjs_def-archive.jsonl
echo done
