#!/bin/bash
# F47 dev trials (sequential; no other benchmark runs concurrently)
B=/home/user/f47code/bench.py; S=${1:-/home/user/data/st-git}; O=${2:-/home/user/f47raw/trials-git.jsonl}; SEEDS=${3:-101,102,103,104,105}
python3 $B trial $S zspar1,L8m1,L8m2,L8m1s16384,peer sec8,sec32,burst64,burst256,burst1024 $SEEDS >> $O 2>>$O.err
python3 $B trial $S zspar1,L8m1,peer,D3k2m1,D4k2m2,D6k4m2 lose1 $SEEDS >> $O 2>>$O.err
python3 $B trial $S peer,D3k2m1,D4k2m2,D6k4m2 loseall+dom $SEEDS >> $O 2>>$O.err
echo done >> $O.err
