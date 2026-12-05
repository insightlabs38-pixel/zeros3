#!/bin/bash
set -euo pipefail
GOMAXPROCS=1 taskset -c 2 tmp/stock.test -test.run '^$' -test.bench '^BenchmarkMA55Query$/^overlap$/^R128$/^fa04f8$' -test.benchtime 250ms -test.memprofile tmp/query-stock.mem >raw/query-profile-run.txt 2>&1
go tool pprof -top -alloc_space tmp/stock.test tmp/query-stock.mem >raw/alloc-query.txt
go tool pprof -alloc_space -list 'lookupNewest' tmp/stock.test tmp/query-stock.mem >raw/alloc-query-lines.txt
