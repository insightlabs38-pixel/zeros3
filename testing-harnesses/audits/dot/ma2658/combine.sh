#!/bin/bash
set -euo pipefail
expected="$(cat ma2646/raw/engine.blob)"
test "$(git hash-object ma2646/src/zeros3.go)" = "$expected"
python3 ma2643/patch.py ma2646/src/zeros3.go ma2658/tmp/report.go report-only
python3 ma2656/patch.py ma2658/tmp/report.go ma2658/src/zeros3.go ma2655/budget_test.go
