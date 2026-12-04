#!/usr/bin/env bash
set -euo pipefail
go=$(command -v "${GO:-go}")
export GOMAXPROCS=4 MA31_FIXTURES="$PWD/fixtures"
bin=variants/stock.test
"$bin" -test.run '^$' -test.bench '^BenchmarkMA31Merkle$/^treeSHA3$/^BuildProof$' -test.benchtime=900ms -test.cpuprofile=variants/merkle.cpu -test.memprofile=variants/merkle.mem > raw/profile-bench.log
"$go" tool pprof -top -nodecount=22 "$bin" variants/merkle.cpu > raw/profile-cpu.txt
"$go" tool pprof -top -alloc_space -nodecount=22 "$bin" variants/merkle.mem > raw/profile-alloc.txt
sed -i -E '/^File:|^Build ID:|^Time:/d' raw/profile-{cpu,alloc}.txt
