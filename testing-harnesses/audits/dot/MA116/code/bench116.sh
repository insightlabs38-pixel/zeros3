#!/usr/bin/env bash
set -euo pipefail
r=$1
core=${MA116_CPU:-8}
mode=${2:-stage}
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
mkdir -p "$r/timing"
export TIMEFORMAT=$'%U\t%S\t%R'
if [[ $mode == stage ]]; then
  order=(base hash bounds heap row take ordered alias combo comboalias)
  for round in 0 1 2; do
    for (( j=0; j<${#order[@]}; j++ )); do
      k=$(( (j+round*3)%${#order[@]} ))
      v=${order[k]}
      { time taskset -c "$core" "$r/$v.test" -test.run '^$' -test.bench '^BenchmarkMA116Directory$/./^(str|blob-all|row)$' -test.benchmem -test.benchtime=65ms > "$r/timing/stage-$round-$v.log"; } 2> "$r/timing/stage-$round-$v.cpu"
    done
  done
elif [[ $mode == native ]]; then
  # Two same-base controls and four matched pairs, alternating order.
  order=(base-native base-native final-qual base-native base-native final-qual final-qual base-native base-native final-qual base-native base-native)
  for i in "${!order[@]}"; do
    v=${order[i]}
    { time taskset -c "$core" "$r/$v.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchmem -test.benchtime=1x > "$r/timing/native-$i-$v.log"; } 2> "$r/timing/native-$i-$v.cpu"
  done
else
  echo "expected stage or native" >&2
  exit 2
fi
