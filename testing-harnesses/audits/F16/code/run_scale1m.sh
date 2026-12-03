#!/bin/bash
# F16 metadata scale point: 10^6 synthetic ~1 KB objects (f16Synth seed 16), engine v1 with maintenance and
# OT-1b (DEFLATE direct records) and OT-1 16 KiB DEFLATE blocks. B=<test binary> W=<work dir>
B=${B:?}; W=${W:?}; mkdir -p $W/stores $W/raw; S=$(dirname $0)
fam=synth:1000000:1000:16
E=$B C=- W=$W OUT=$W/raw/cost.jsonl FAMS=$fam LANES=v1 bash $S/run_engine_cost.sh
rm -rf "$W/stores/$fam-v1"
printf 'flate-direct flate 0 65536 0\nflate16k flate 16384 65536 0\n' > $W/m.txt
T=$B C=- W=$W OUT=$W/raw/ot.jsonl FAMS=$fam MATRIX=$W/m.txt bash $S/run_ot_matrix.sh
echo done
