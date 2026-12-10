#!/usr/bin/env bash
# F27 publication-path A/B (rules frozen in raw/ab-prereg.md). Usage: ab.sh OUT SCRATCH
set -euo pipefail
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_CA_BUNDLE
OUT=$1 S=$2 B=/home/user/f27/bin
mkdir -p "$OUT" "$S"
envof() { case $1 in split) echo "";; txn) echo "ZEROS3_PUBLICATION=txn";; j2) echo "ZEROS3_JOURNAL_FORMAT=j2";; loose) echo "ZEROS3_SMALL_OBJECT_STORAGE=off";; esac; }
run() { # cohort rep arm
  local c=$1 r=$2 a=$3 e; e=$(envof "$a"); local st="$S/st-$c-$a" lab="$c-r$r-$a"
  case $c in
    c1)  args=(-content files -files /home/user/f27/ab/c.files -conc 1);;
    c16) args=(-content files -files /home/user/f27/ab/c.files -conc 16);;
    v4)  args=(-n 150 -size 4096 -versions 4 -edit 0.05 -delete 0.3 -conc 4 -seed 2701);;
    big) args=(-n 20 -size 2097152 -content rand -conc 4 -seed 2702);;
  esac
  rm -rf "$st"
  "$B/iobench" put -bin "$B/z3" -store "$st" -dev vda -out "$OUT/put.jsonl" -label "$lab" ${e:+-env "$e"} "${args[@]}" | tail -1
  local du; du=$(du -sb "$st" | cut -f1)
  local stats; stats=$(env $e "$B/z3" stats -store "$st" -json 2>/dev/null | tr -d '\n' | head -c 20000 || echo '{}')
  echo "{\"label\":\"$lab\",\"du_bytes\":$du,\"stats\":${stats:-{\}}}" >> "$OUT/foot.jsonl"
  rm -rf "$st"
}
for r in 1 2 3; do
  case $r in 1) order="split txn j2 loose";; 2) order="loose split txn j2";; 3) order="j2 loose split txn";; esac
  for c in c1 c16 v4 big; do for a in $order; do run $c $r $a; done; done
done
echo AB_DONE
