#!/usr/bin/env bash
set -euo pipefail
p=$1; suite=$2; shift 2
mkdir -p "$p/bench-$suite"
mapfile -t modes < <(printf '%s\n' "$@")
N=${#modes[@]}
for i in 0 1 2 3 4; do
 for j in $(seq 0 $((N-1))); do
  if ((i%2 == 0)); then m=${modes[$(((i+j)%N))]}; else m=${modes[$(((i+N-j)%N))]}; fi
  case "$suite" in
   slots) pat='BenchmarkMA111(Slots|Count)'; duration=16x ;;
   *) pat=BenchmarkMA100NativeManaged; duration=3x ;;
  esac
  GOMAXPROCS=1 GOGC=100 taskset -c "${MA111_CPU:-8}" "$p/$m.test" -test.run '^$' -test.bench "$pat" -test.benchtime "$duration" -test.benchmem -test.count 1 > "$p/bench-$suite/$m.$i.log"
 done
done
