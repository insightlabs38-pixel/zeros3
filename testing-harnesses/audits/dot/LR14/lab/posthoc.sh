#!/usr/bin/env bash
set -euo pipefail
go=$1
export GOMAXPROCS=2 GOGC=100 GOMEMLIMIT=off
sha256sum -c posthoc.sha256
"$go" test -c -o lr14-posthoc.test zeros3.go lr14_*_test.go >raw/posthoc-build.log 2>&1
./lr14-posthoc.test -test.run '^TestLR14HealthyTurnover$' -test.v -test.timeout=2m >raw/turnover.log
./lr14-posthoc.test -test.run '^TestLR14Intermediate$' -test.v -test.timeout=2m >raw/intermediate.log
./lr14-posthoc.test -test.run '^$' -test.bench '^BenchmarkLR14WarmGzip$' -test.benchmem -test.count=5 -test.benchtime=100ms -test.timeout=2m >raw/gzip-warm.bench
"$go" test -race -c -o lr14-posthoc-race.test zeros3.go lr14_*_test.go >raw/posthoc-race-build.log 2>&1
./lr14-posthoc-race.test -test.run '^TestLR14(HealthyTurnover|Intermediate)$' -test.v -test.timeout=2m >raw/turnover-race.log
python3 cost_models.py >modeled-grid.tsv
