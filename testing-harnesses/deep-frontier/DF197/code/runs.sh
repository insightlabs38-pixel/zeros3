# runs.sh WORK ZEROS3 PIN RESTIC RELAY: the held-out runs, one at a time; the order of the arms turns with the round
H="python3 $(dirname $0)/holdout.py $1 $2 $3 $4 $5 run"
arms=(tree restic objects offline rsync tree2)
for r in 0 1 2; do for s in small large system; do for k in 0 1 2 3 4 5; do a=${arms[$(((k + 2 * r) % 6))]}; $H $s 0 $r $a || echo "FAILED $s 0 $r $a"; done; done; done
for s in small large; do for a in tree restic objects rsync; do $H $s 100 0 $a || echo "FAILED $s 100 0 $a"; done; done
echo done
