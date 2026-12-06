#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73 ZEROS3_JOURNAL_FORMAT= ZEROS3_NAMESPACE_CHECKPOINT=on
for spec in 512:0:0 4096:0:0 4096:0:16 4096:1:0 4096:1:64 16384:0:0 16384:1:32; do
 IFS=: read -r n unique ops <<< "$spec"
 base="$PWD/ext4/base-$n-$unique-$ops"
 if test ! -f "$base/FORMAT.json"; then
  MA211_STORE="$base" MA211_SIZE=$n MA211_UNIQUE=$unique MA211_OPS=$ops MA211_PREP=1 taskset -c 0,1 ./base.test -test.run '^TestMA211Checkpoint$' -test.v > "raw/build-$n-$unique-$ops.log"
 fi
 modes=(base small mid lazy both)
 f="raw/native-$n-$unique-$ops.log"
 if test -f "$f" && test "$(grep -cx PASS "$f")" = 25; then continue; fi
 > "$f"
 for round in 0 1 2 3 4; do
  for i in 0 1 2 3 4; do
   mode=${modes[$(((round+i)%5))]}
   clone=$(mktemp -d "$PWD/ext4/work.XXXXXX")
   cp -a --reflink=auto "$base/." "$clone/"
   reps=1; if test "$ops" = 0; then reps=5; fi
   if MA211_REPS=$reps MA211_MODE=$mode MA211_STORE="$clone" MA211_SIZE=$n MA211_UNIQUE=$unique MA211_OPS=$ops taskset -c 0,1 ./"$mode.test" -test.run '^TestMA211Checkpoint$' -test.v >> "$f"; then
    rm -r "$clone"
   else
    printf 'failure clone: %s\n' "$clone"
    exit 1
   fi
  done
 done
done
