#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/git4082.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4082/producer.py "$w/source"
