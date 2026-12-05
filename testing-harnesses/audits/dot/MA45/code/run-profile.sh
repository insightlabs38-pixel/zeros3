#!/bin/bash
set -euo pipefail
test -d full
python3 code/trace-window.py base/zeros3.go full/zeros3.go
cp code/{profile,window}_test.go full/
gofmt -w full/zeros3.go
(
 cd full
 GOMAXPROCS=3 go test -count=1 -timeout 4m -v -run '^TestMA45WindowProgramTrace$' .
)>raw/program-trace.log 2>&1
rm full/profile_test.go
