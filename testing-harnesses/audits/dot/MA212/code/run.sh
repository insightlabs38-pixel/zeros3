#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73 ZEROS3_NAMESPACE_CHECKPOINT=on ZEROS3_JOURNAL_FORMAT=
root=$(realpath ../..)
modes=(base anchored fill)
profiles=(noop early-insert hot scattered boundary-churn append)
for n in 4096 16384; do
 base="$root/lr137/tmp/ext4/base-$n"
 for seed in 17 43; do
  for pi in 0 1 2 3 4 5; do
   profile=${profiles[$(((pi+seed)%6))]}
   for i in 0 1 2;do
    m=${modes[$(((i+seed+pi)%3))]}
    f="raw/run-$n-$profile-$seed-$m.log"
    if test -f "$f" && tail -1 "$f" | grep -qx PASS; then continue; fi
    clone=$(mktemp -d "$PWD/ext4/case.XXXXXX")
    cp -a --reflink=auto "$base/." "$clone/"
    if LR137_EXPORT="" LR139_EXPORT="" LR137_STORE="$clone" LR137_BASE=$n LR137_PROFILE=$profile LR137_SEED=$seed taskset -c 0,1 ./"$m.test" -test.run '^TestLR139ExactPages$' -test.v > "$f"; then
     rm -r "$clone"
    else
     echo "$clone"; exit 1
    fi
   done
  done
 done
done
