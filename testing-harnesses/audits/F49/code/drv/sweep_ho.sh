#!/bin/bash
# F49 held-out runs, as frozen in FROZEN.md. Arm order rotates per round; nothing else runs meanwhile.
OUT=/home/user/f49raw/ho/ho.jsonl
C=/home/user/f49bin/zeros3-cand
P=/home/user/f49bin/zeros3-pin
R=/home/user/f49tools/drv/run_arm.py
run() { python3 -I $R "$@" >> $OUT || echo "FAILED $*" >&2; }
for round in 1 2 3; do
for S in ho-logs ho-tele; do
  SP=/home/user/f49spec/$S.json; Q=/home/user/f49spec/q/$S-64k.json
  b1=("append" "obj" "locallog")
  b16=("append" "obj" "locallog" "rewrite" "pinobj")
  rot=$(( (round-1) ))
  for i in 0 1 2; do
    arm=${b1[$(( (i+rot) % 3 ))]}
    run --bin $C --spec $SP --arm $arm --batch 1 --roll 8388608 --label h-$arm-$S-1-r$round --ranges 30
  done
  for i in 0 1 2 3 4; do
    arm=${b16[$(( (i+rot) % 5 ))]}
    case $arm in
      append|obj) run --bin $C --spec $SP --arm $arm --batch 16 --roll 8388608 --queries $Q --label h-$arm-$S-16-r$round --ranges 30 ;;
      locallog) run --bin $C --spec $SP --arm locallog --batch 16 --roll 8388608 --label h-locallog-$S-16-r$round --ranges 30 ;;
      rewrite) run --bin $C --spec $SP --arm rewrite --batch 16 --roll 1048576 --keepver 0 --label h-rewrite-$S-16-r$round --ranges 30 ;;
      pinobj) run --bin $P --spec $SP --arm obj --batch 16 --label h-pinobj-$S-16-r$round --ranges 30 ;;
    esac
  done
  if [ $round -le 2 ]; then
    for i in 0 1 2; do
      arm=${b1[$(( (i+rot) % 3 ))]}
      run --bin $C --spec $SP --arm $arm --batch 256 --roll 8388608 --label h-$arm-$S-256-r$round --ranges 30
    done
  fi
done
done
echo done
