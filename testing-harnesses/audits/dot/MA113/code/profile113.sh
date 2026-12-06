#!/usr/bin/env bash
set -euo pipefail
p=$1; mkdir -p "$p/profile"; cd "$p/profile"
GOMAXPROCS=1 GOGC=100 taskset -c "${MA113_CPU:-8}" "$p/base.test" -test.run '^$' -test.bench 'BenchmarkMA100NativeManaged/decode' -test.benchtime=24x -test.cpuprofile cpu.prof -test.memprofile mem.prof > sample.log
go tool pprof -top -nodecount=28 "$p/base.test" cpu.prof > cpu-top.txt
go tool pprof -alloc_space -top -nodecount=28 "$p/base.test" mem.prof > mem-top.txt
go tool pprof -list repCLDecodeFrom "$p/base.test" cpu.prof > cpu-lines.txt
go tool pprof -alloc_space -list repCLDecodeFrom "$p/base.test" mem.prof > mem-lines.txt
