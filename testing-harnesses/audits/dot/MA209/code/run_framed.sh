#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73
modes=(base direct predigest bounded combined)
for profile in irregular large; do
 if test ! -s "ext4/source-$profile"; then
  MA209_ROOT="$PWD/ext4" MA209_PROFILE=$profile MA209_BUILD=1 taskset -c 0,1 ./base-framed.test -test.run '^TestMA209FramedSeal$' -test.v > "raw/build-$profile.log"
 fi
 for round in {0..4}; do
  for i in 0 1 2 3 4; do
   mode=${modes[$(((i+round)%5))]}
   MA209_ROOT="$PWD/ext4" MA209_PROFILE=$profile MA209_MODE=$mode MA209_SAMPLES=1 taskset -c 0,1 ./"$mode-framed.test" -test.run '^TestMA209FramedSeal$' -test.v >> "raw/framed-$profile.log"
  done
 done
done
