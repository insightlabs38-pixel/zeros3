#!/usr/bin/env bash
# F27 maintenance follow-up (rules in raw/maint-prereg.md). Usage: maint.sh OUT SCRATCH
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_CA_BUNDLE
OUT=$1 S=$2 B=/home/user/f27/bin
mkdir -p "$OUT" "$S"
envof() { case $1 in split) echo "";; txn) echo "ZEROS3_PUBLICATION=txn";; esac; }
run() { # cohort rep arm
  local c=$1 r=$2 a=$3 e; e=$(envof "$a"); local st="$S/st-$c-$a" lab="$c-r$r-$a"
  case $c in
    c1) args=(-content files -files /home/user/f27/ab/c.files -conc 1);;
    v4) args=(-n 150 -size 4096 -versions 4 -edit 0.05 -delete 0.3 -conc 4 -seed 2701);;
  esac
  rm -rf "$st"
  "$B/iobench" put -bin "$B/z3" -store "$st" -dev vda -out "$OUT/put.jsonl" -label "$lab" ${e:+-env "$e"} "${args[@]}" > /dev/null
  local d0 d1 d2
  d0=$(du -sb "$st" | cut -f1)
  env $e "$B/z3" gc -store "$st" -apply -json > "$OUT/$lab-gc.json" 2>&1
  d1=$(du -sb "$st" | cut -f1)
  env $e "$B/z3" repack -store "$st" -apply -json > "$OUT/$lab-repack.json" 2>&1
  d2=$(du -sb "$st" | cut -f1)
  echo "$lab $d0 $d1 $d2" | tee -a "$OUT/du.txt"
  rm -rf "$st"
}
for r in 1 2; do
  case $r in 1) order="split txn";; 2) order="txn split";; esac
  for c in c1 v4; do for a in $order; do run $c $r $a; done; done
done
echo MAINT_DONE
