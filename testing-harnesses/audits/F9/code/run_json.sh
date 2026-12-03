#!/bin/bash
# F9: DF25 lanes for the JSON families (can-json, mime-json), cold recode, delta decomposition and LZMA oracles
set -e
cd /home/user/w
export ZEROS3_B6_FX=/home/user/w/fx ZEROS3_B6_CORPUS=/home/user/f9corpus
for FAM in mime-json can-json; do
ZEROS3_B6_FAMILIES=$FAM ./p.test -test.run '^TestDF25Build$' >/dev/null
ZEROS3_B6_FAMILIES=$FAM ZEROS3_B6_OUT=/home/user/w/raw/lanes_$FAM.jsonl ZEROS3_B6_LANES=cdc,ex-archive,def-archive ./p.test -test.run '^TestDF25Lanes$' >/dev/null
for d in fx/$FAM/*; do Z=/home/user/w/zeros3 bash /home/user/src/testing-harnesses/deep-frontier/DF25/cold.sh $d /home/user/w/cold/$FAM-$(basename $d); done > raw/cold_$FAM.txt
case $FAM in can-json) V=$(ls /home/user/f9corpus/df20/caniuse-1.0.300017[258]0.json /home/user/f9corpus/df20/caniuse-1.0.30001800.json | paste -sd,);; mime-json) V=$(ls /home/user/f9corpus/df20/mime-db-1.5[0-2].0.json /home/user/f9corpus/df20/mime-db-1.49.0.json | paste -sd,);; esac
( cd /home/user/src
for L in def-archive ex-archive; do rm -rf /home/user/w/insp-$FAM-$L; cp -a /home/user/w/cold/$FAM-$L /home/user/w/insp-$FAM-$L; rm -f /home/user/w/insp-$FAM-$L/LOCK
F9_STORE=/home/user/w/insp-$FAM-$L F9_VERSIONS=$V F9_OUT=/home/user/f9raw/delta_${FAM}_$L.jsonl F9_DUMP=/home/user/w/dump-$FAM-$L go test -tags f9delta -run TestF9Delta -count=1 . >/dev/null; done )
python3 -I /home/user/f9code/delta_oracle.py /home/user/f9corpus/df20 /home/user/f9raw/delta_${FAM}_def-archive.jsonl /home/user/w/dump-$FAM-def-archive /home/user/f9raw/delta_oracle_${FAM}_def-archive.jsonl
echo "$FAM done"
done
