#!/usr/bin/env bash
set -euo pipefail
cd /tmp/zs-resume
base=/workspace/scratch/59970b1bf780
w=$(mktemp -d "$base/zs-native-stage-tmp/git4090.XXXXXX");trap 'rm -rf "$w"' EXIT
python studies/4090/producer.py "$w/source"
