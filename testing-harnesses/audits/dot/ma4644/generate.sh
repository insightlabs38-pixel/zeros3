#!/bin/bash
set -euo pipefail
base="$1"; out="$2"; work="$3"
python3 ma4592/prepare.py "$base" "$work/registry-roster.go"
python3 ma4594/generate.py "$base" "$work/registry-guard.go"
python3 ma4618/generate.py "$work/registry-guard.go" "$work/registry-checked.go" "$work/registry-roster.go"
python3 ma4624/generate.py "$work/registry-checked.go" "$out"
