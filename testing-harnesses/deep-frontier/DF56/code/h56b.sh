#!/usr/bin/env bash
# DF56 frozen confirmation h56b (fresh inputs for the final engine) (see LEDGER "frozen h56"). Usage: h56.sh BIN_DIR OUT_DIR SCRATCH
set -euo pipefail
B=$1 OUT=$2 S=$3
mkdir -p "$OUT" "$S"
GOROOT_SRC=/usr/share
# H1 corpus: regular files <=256 KiB under GOROOT/src, sorted by path, first 1500 (selected after the freeze)
[ -f "$OUT/h1.files" ] || find "$GOROOT_SRC" -type f -size -257k | LC_ALL=C sort | head -1500 > "$OUT/h1.files" || true
arm() { # arm name -> binary + env
  case $1 in df55) echo "$B/zeros3-df55|";; split) echo "$B/zeros3-df56|";; txn) echo "$B/zeros3-df56|ZEROS3_PUBLICATION=txn";; esac; }
cohort() { # cohort rep arm
  local c=$1 r=$2 a=$3 bin env; IFS='|' read -r bin env < <(arm "$a")
  local st="$S/st-$c-$a" lab="$c-r$r-$a"
  case $c in
    h1c1)  args=(-content files -files "$OUT/h1.files" -conc 1);;
    h1c16) args=(-content files -files "$OUT/h1.files" -conc 16);;
    h2)    args=(-n 600 -sizes 512,1024,4096,16384,65536,300000 -content rand -conc 16 -seed 5701);;
    h3)    args=(-n 150 -size 4096 -versions 4 -edit 0.05 -delete 0.3 -conc 4 -seed 5702);;
    h4)    args=(-n 40 -size 2097152 -content rand -conc 4 -seed 5703);;
  esac
  "$B/iobench" put -bin "$bin" -store "$st" -out "$OUT/put.jsonl" -label "$lab" ${env:+-env "$env"} "${args[@]}" | tail -1
  if [ "$c" = h1c1 ]; then # R6: verify (not deep) wall on the stopped store, 3 runs
    for i in 1 2 3; do
      t0=$(date +%s.%N); env $env "$bin" verify -store "$st" >/dev/null; t1=$(date +%s.%N)
      echo "{\"label\":\"$lab\",\"verify_wall_s\":$(echo "$t1 - $t0" | bc)}" >> "$OUT/verify.jsonl"
    done
  fi
  if [ "$r" = 1 ]; then # R1: deep verify by the candidate binary
    env $env "$B/zeros3-df56" verify -deep -store "$st" > "$OUT/deep-$lab.txt" 2>&1 || echo "DEEP FAIL $lab" | tee -a "$OUT/fail.txt"
  fi
  rm -rf "$st"
}
for r in 1 2 3; do
  case $r in 1) order="df55 split txn";; 2) order="txn df55 split";; 3) order="split txn df55";; esac
  for c in h1c1 h1c16 h2 h3 h4; do for a in $order; do cohort $c $r $a; done; done
done
